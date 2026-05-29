package handlers

import (
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"

	"github.com/Fyphost/fyphost/backend/internal/app"
	"github.com/Fyphost/fyphost/backend/internal/apperr"
	"github.com/Fyphost/fyphost/backend/internal/signer"
	"github.com/Fyphost/fyphost/backend/internal/streaming"
	"github.com/gofiber/fiber/v2"
)

// StreamHandlers groups /stream/:token/* and /media/:id/{stream,download}.
type StreamHandlers struct{ Deps *app.Deps }

// NewStream constructs the handlers.
func NewStream(d *app.Deps) *StreamHandlers { return &StreamHandlers{Deps: d} }

// MasterManifest serves a token-gated, rewritten HLS manifest.
//
// The current TeraBox extractor returns a per-quality m3u8 (i.e. a media
// playlist with EXTINF segments) under each `streams[quality]` key. The
// rewriter swaps every segment URI for `/stream/:token/segment?u=<sig>`
// where the inner token is HMAC-bound to the absolute upstream URL.
//
// If the extractor ever returns a master playlist (one whose segment
// "URIs" are themselves m3u8 files), our segment endpoint will serve
// those bytes back unchanged — a future improvement is to recursively
// rewrite nested manifests.
func (h *StreamHandlers) MasterManifest(c *fiber.Ctx) error {
	tokenStr := c.Params("token")
	claims, err := h.Deps.Signer.Verify(tokenStr, signer.PurposeStream)
	if err != nil {
		return apperr.Unauthenticated("invalid stream token")
	}
	sess, err := h.Deps.StreamSessions.Get(c.Context(), tokenStr)
	if err != nil {
		if errors.Is(err, streaming.ErrSessionNotFound) {
			return apperr.Unauthenticated("stream session expired")
		}
		return apperr.Internal(err)
	}

	parent, parseErr := url.Parse(sess.UpstreamURL)
	if parseErr != nil {
		return apperr.Wrap(apperr.CodeInternal, "bad upstream url", parseErr)
	}

	// Fetch the upstream manifest. We use a short header timeout (default
	// transport) and stream the body line-by-line through the rewriter.
	req, _ := http.NewRequestWithContext(c.Context(), http.MethodGet, sess.UpstreamURL, nil)
	req.Header.Set("User-Agent", "Fyphost/1.0")
	resp, err := h.Deps.HTTP.Do(req)
	if err != nil {
		return apperr.Wrap(apperr.CodeExtractorFailed, "manifest fetch failed", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 400 {
		return apperr.New(apperr.CodeExtractorFailed,
			fmt.Sprintf("upstream manifest returned %d", resp.StatusCode))
	}

	publicBase := strings.TrimRight(h.Deps.Config.PublicBaseURL, "/")
	parentExp := claims.Exp

	rewriter := &streaming.SegmentRewriter{
		ParentURL: parent,
		URLFor: func(absURL string) (string, error) {
			segClaims := signer.Claims{
				P:   signer.PurposeStreamSegment,
				M:   claims.M,
				V:   claims.V,
				U:   claims.U,
				URL: absURL,
				Exp: parentExp, // segments expire with their parent
			}
			segToken, err := h.Deps.Signer.Issue(segClaims)
			if err != nil {
				return "", err
			}
			return fmt.Sprintf("%s/api/v1/stream/%s/segment?u=%s",
				publicBase,
				url.PathEscape(tokenStr),
				url.QueryEscape(segToken),
			), nil
		},
	}

	c.Set("Content-Type", "application/vnd.apple.mpegurl")
	c.Set("Cache-Control", "no-store")

	// Pipe rewritten bytes to the response with backpressure: the
	// rewriter writes into a pipe, fasthttp drains the read side as the
	// client consumes. Errors on either side propagate via pipe close.
	pr, pw := io.Pipe()
	go func() {
		err := rewriter.Rewrite(resp.Body, pw)
		_ = pw.CloseWithError(err)
	}()
	return c.SendStream(pr, -1) // -1 = unknown size, chunked encoding
}

// Segment relays a single TS segment with HTTP range pass-through.
//
// We verify the outer stream token, then the inner segment token, and
// finally cross-check that the inner is bound to the same (media, variant,
// user) as the outer. Without that cross-check, a leaked segment token
// from one user's stream could be reused under another valid stream
// token. With it, a segment token is useless outside its origin manifest.
func (h *StreamHandlers) Segment(c *fiber.Ctx) error {
	outerStr := c.Params("token")
	outer, err := h.Deps.Signer.Verify(outerStr, signer.PurposeStream)
	if err != nil {
		return apperr.Unauthenticated("invalid stream token")
	}

	innerStr := c.Query("u")
	if innerStr == "" {
		return apperr.Validation("missing segment token")
	}
	inner, err := h.Deps.Signer.Verify(innerStr, signer.PurposeStreamSegment)
	if err != nil {
		return apperr.Unauthenticated("invalid segment token")
	}
	if inner.URL == "" {
		return apperr.Validation("segment token missing url")
	}
	if inner.M != outer.M || inner.V != outer.V || inner.U != outer.U {
		return apperr.Unauthenticated("segment / stream token mismatch")
	}

	return relay(c, h.Deps.HTTP, inner.URL)
}

// SavedStream serves a locally stored saved-media file with range support.
//
// TODO(fyphost): load saved_media, ownership check, then http.ServeContent
// via fiber's adaptor. Deferred to Phase 3.
func (h *StreamHandlers) SavedStream(c *fiber.Ctx) error {
	return apperr.NotImplemented("media:stream — see Phase 3")
}

// SavedDownload is identical to SavedStream but with attachment disposition.
//
// TODO(fyphost): same as SavedStream + Content-Disposition: attachment.
func (h *StreamHandlers) SavedDownload(c *fiber.Ctx) error {
	return apperr.NotImplemented("media:download — see Phase 3")
}

// Thumbnail serves a locally stored thumbnail (long max-age).
//
// TODO(fyphost): storage.Open("thumb/<media_id>.jpg") + ServeContent.
func (h *StreamHandlers) Thumbnail(c *fiber.Ctx) error {
	return apperr.NotImplemented("thumbnail:get — see Phase 3")
}
