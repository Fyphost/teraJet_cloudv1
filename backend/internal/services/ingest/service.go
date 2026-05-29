// Package ingest orchestrates the end-to-end resolve-a-URL flow:
//
//   1. dedupe via media.source_url_hash
//   2. on miss / stale, call the existing extractor worker
//   3. persist Media + MediaVariants
//   4. issue per-quality stream tokens and (optionally) a download token
//   5. stash upstream URLs in Redis keyed on token hash so they never
//      reach the browser
//
// Returns a Descriptor that the frontend can use directly: it carries
// stable IDs, signed tokens, and human-friendly fields.
package ingest

import (
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/Fyphost/fyphost/backend/internal/apperr"
	"github.com/Fyphost/fyphost/backend/internal/extractor"
	"github.com/Fyphost/fyphost/backend/internal/models"
	"github.com/Fyphost/fyphost/backend/internal/repo"
	"github.com/Fyphost/fyphost/backend/internal/signer"
	"github.com/Fyphost/fyphost/backend/internal/streaming"
	"github.com/google/uuid"
)

// Quality is one entry in Descriptor.Qualities. The frontend uses
// `stream_token` directly to build a stream URL.
type Quality struct {
	Quality     string `json:"quality"`
	Kind        string `json:"kind"` // "hls" | "mp4"
	StreamToken string `json:"stream_token"`
}

// MediaSummary is the public-facing view of a Media row.
type MediaSummary struct {
	ID             uuid.UUID `json:"id"`
	Name           string    `json:"name"`
	SizeBytes      int64     `json:"size_bytes"`
	SizeHuman      string    `json:"size_human"`
	Mime           string    `json:"mime,omitempty"`
	ThumbnailURL   string    `json:"thumbnail_url,omitempty"`
	DefaultQuality string    `json:"default_quality,omitempty"`
}

// Descriptor is the JSON envelope returned by POST /ingest.
type Descriptor struct {
	Media         MediaSummary `json:"media"`
	Qualities     []Quality    `json:"qualities"`
	DownloadToken string       `json:"download_token,omitempty"`
}

// Service orchestrates the ingest pipeline.
type Service struct {
	Extractor   *extractor.Client
	Media       *repo.MediaRepo
	Sessions    *streaming.SessionStore
	Signer      *signer.Signer
	StreamTTL   time.Duration
	DownloadTTL time.Duration
	// ReuseTTL is how long a previously-extracted Media row is considered
	// fresh. Older rows trigger a re-extract.
	ReuseTTL time.Duration
}

// New builds a Service.
func New(
	ext *extractor.Client,
	media *repo.MediaRepo,
	sessions *streaming.SessionStore,
	sig *signer.Signer,
	streamTTL, downloadTTL, reuseTTL time.Duration,
) *Service {
	return &Service{
		Extractor:   ext,
		Media:       media,
		Sessions:    sessions,
		Signer:      sig,
		StreamTTL:   streamTTL,
		DownloadTTL: downloadTTL,
		ReuseTTL:    reuseTTL,
	}
}

// Resolve takes a (validated) source URL and returns a Descriptor. The
// userID is optional — uuid.Nil means anonymous.
func (s *Service) Resolve(ctx context.Context, srcURL string, userID uuid.UUID) (*Descriptor, error) {
	hash := sha256.Sum256([]byte(srcURL))
	urlHash := hash[:]

	// 1. Look up existing Media row.
	media, err := s.Media.FindByURLHash(ctx, urlHash)
	stale := err == nil && time.Since(media.ExtractedAt) > s.ReuseTTL

	// 2. (Re)extract if missing or stale.
	if errors.Is(err, repo.ErrNotFound) || stale {
		ex, exErr := s.Extractor.Resolve(ctx, srcURL)
		if exErr != nil {
			return nil, apperr.Wrap(apperr.CodeExtractorFailed, "extractor failed", exErr)
		}
		incoming := buildMediaFromExtractor(srcURL, ex)
		media, err = s.Media.Upsert(ctx, incoming, urlHash)
		if err != nil {
			return nil, apperr.Wrap(apperr.CodeInternal, "persist media", err)
		}
		variants := buildVariantsFromExtractor(media.ID, ex)
		if err := s.Media.UpsertVariants(ctx, media.ID, variants); err != nil {
			return nil, apperr.Wrap(apperr.CodeInternal, "persist variants", err)
		}
	} else if err != nil {
		return nil, apperr.Wrap(apperr.CodeInternal, "lookup media", err)
	}

	// 3. Load variants (we need their IDs for tokens).
	variants, err := s.Media.ListVariants(ctx, media.ID)
	if err != nil {
		return nil, apperr.Wrap(apperr.CodeInternal, "load variants", err)
	}
	if len(variants) == 0 {
		return nil, apperr.New(apperr.CodeExtractorFailed, "no playable variants for this URL")
	}

	// 4. Issue tokens and stash sessions.
	now := time.Now()
	streamExp := now.Add(s.StreamTTL)
	downloadExp := now.Add(s.DownloadTTL)

	d := &Descriptor{
		Media: MediaSummary{
			ID:             media.ID,
			Name:           media.Name,
			SizeBytes:      media.SizeBytes,
			SizeHuman:      HumanSize(media.SizeBytes),
			Mime:           media.Mime,
			ThumbnailURL:   media.ThumbnailURL,
			DefaultQuality: media.DefaultQuality,
		},
	}

	for _, v := range variants {
		if v.Kind != "hls" {
			continue
		}
		token, err := s.issueAndStore(ctx,
			signer.PurposeStream, media.ID, v.ID, userID,
			v.UpstreamURL, "", streamExp,
		)
		if err != nil {
			return nil, err
		}
		d.Qualities = append(d.Qualities, Quality{
			Quality:     v.Quality,
			Kind:        v.Kind,
			StreamToken: token,
		})
	}

	// Pick the first MP4 variant as the canonical "download" URL.
	for _, v := range variants {
		if v.Kind != "mp4" {
			continue
		}
		token, err := s.issueAndStore(ctx,
			signer.PurposeDownloadProxy, media.ID, v.ID, userID,
			v.UpstreamURL, media.Name, downloadExp,
		)
		if err != nil {
			return nil, err
		}
		d.DownloadToken = token
		break
	}

	return d, nil
}

// issueAndStore signs a token and pushes the upstream URL into Redis.
func (s *Service) issueAndStore(
	ctx context.Context,
	purpose signer.Purpose,
	mediaID, variantID, userID uuid.UUID,
	upstreamURL, filename string,
	exp time.Time,
) (string, error) {
	claims := signer.Claims{
		P:   purpose,
		M:   mediaID,
		V:   variantID,
		U:   userID,
		Exp: exp.Unix(),
	}
	token, err := s.Signer.Issue(claims)
	if err != nil {
		return "", apperr.Wrap(apperr.CodeInternal, "sign token", err)
	}
	sess := streaming.Session{
		MediaID:     mediaID,
		VariantID:   variantID,
		UserID:      userID,
		UpstreamURL: upstreamURL,
		Filename:    filename,
		Purpose:     string(purpose),
		ExpiresAt:   exp,
	}
	if err := s.Sessions.Put(ctx, token, sess); err != nil {
		return "", apperr.Wrap(apperr.CodeInternal, "persist session", err)
	}
	return token, nil
}

// buildMediaFromExtractor maps an extractor response into a Media row.
func buildMediaFromExtractor(srcURL string, ex *extractor.Response) *models.Media {
	return &models.Media{
		Source:         "terabox",
		SourceURL:      srcURL,
		Name:           strings.TrimSpace(ex.Name),
		SizeBytes:      ParseHumanSize(ex.Size),
		ThumbnailURL:   ex.Thumbnail,
		Mime:           "video/mp4",
		DefaultQuality: ex.Quality,
		ExtractedAt:    time.Now(),
		ExtractorMeta:  ex.Raw,
	}
}

// buildVariantsFromExtractor maps an extractor response into one HLS
// variant per quality, plus an optional MP4 download variant.
func buildVariantsFromExtractor(mediaID uuid.UUID, ex *extractor.Response) []models.MediaVariant {
	out := make([]models.MediaVariant, 0, len(ex.Streams)+1)

	for q, u := range ex.Streams {
		if q == "" || u == "" {
			continue
		}
		out = append(out, models.MediaVariant{
			MediaID:     mediaID,
			Quality:     q,
			Kind:        "hls",
			UpstreamURL: u,
		})
	}

	// Fallback when the extractor only fills the singular `stream` field.
	if len(out) == 0 && ex.Stream != "" {
		out = append(out, models.MediaVariant{
			MediaID:     mediaID,
			Quality:     fallback(ex.Quality, "default"),
			Kind:        "hls",
			UpstreamURL: ex.Stream,
		})
	}

	if ex.Download != "" {
		out = append(out, models.MediaVariant{
			MediaID:     mediaID,
			Quality:     fallback(ex.Quality, "default"),
			Kind:        "mp4",
			UpstreamURL: ex.Download,
		})
	}
	return out
}

func fallback(s, def string) string {
	if strings.TrimSpace(s) == "" {
		return def
	}
	return s
}

// ValidateURL returns a normalised URL or an apperr.Validation error.
// We keep it permissive (any https://) for now; in production consider
// host-allowlisting *.terabox.com et al here.
func ValidateURL(s string) (string, error) {
	s = strings.TrimSpace(s)
	if s == "" {
		return "", apperr.Validation("url is required")
	}
	if !strings.HasPrefix(s, "https://") {
		return "", apperr.Validation("url must use https://")
	}
	if len(s) > 2048 {
		return "", apperr.Validation("url too long")
	}
	// Basic shape check.
	if !strings.Contains(s, ".") || strings.Contains(s, "\n") {
		return "", apperr.Validation("malformed url")
	}
	_ = fmt.Sprintf // reserved for future detailed errors
	return s, nil
}
