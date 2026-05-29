package repo

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/Fyphost/fyphost/backend/internal/models"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// MediaRepo handles the media + media_variants aggregate.
//
// All methods accept a context with a deadline; callers are responsible
// for setting it. The repo never starts goroutines.
type MediaRepo struct{ pool *pgxpool.Pool }

const mediaSelect = `
    id, source, source_url, name, size_bytes,
    COALESCE(thumbnail_url, ''),
    COALESCE(mime, ''),
    COALESCE(default_quality, ''),
    COALESCE(extracted_at, 'epoch'::timestamptz),
    COALESCE(extractor_meta, '{}'::jsonb),
    created_at, updated_at`

// FindByURLHash looks up a Media row by sha256(source_url).
func (r *MediaRepo) FindByURLHash(ctx context.Context, hash []byte) (*models.Media, error) {
	q := `SELECT ` + mediaSelect + ` FROM media WHERE source_url_hash = $1`
	row := r.pool.QueryRow(ctx, q, hash)
	return scanMedia(row)
}

// FindByID returns a Media by primary key.
func (r *MediaRepo) FindByID(ctx context.Context, id uuid.UUID) (*models.Media, error) {
	q := `SELECT ` + mediaSelect + ` FROM media WHERE id = $1`
	return scanMedia(r.pool.QueryRow(ctx, q, id))
}

// Upsert inserts or updates a Media row keyed on source_url_hash and
// returns the canonical row (with its ID).
func (r *MediaRepo) Upsert(ctx context.Context, m *models.Media, urlHash []byte) (*models.Media, error) {
	const q = `
        INSERT INTO media (
            source, source_url, source_url_hash, name, size_bytes,
            thumbnail_url, mime, default_quality, extracted_at, extractor_meta
        ) VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10)
        ON CONFLICT (source_url_hash) DO UPDATE SET
            name            = EXCLUDED.name,
            size_bytes      = EXCLUDED.size_bytes,
            thumbnail_url   = EXCLUDED.thumbnail_url,
            mime            = EXCLUDED.mime,
            default_quality = EXCLUDED.default_quality,
            extracted_at    = EXCLUDED.extracted_at,
            extractor_meta  = EXCLUDED.extractor_meta,
            updated_at      = now()
        RETURNING ` + mediaSelect

	meta := m.ExtractorMeta
	if len(meta) == 0 {
		meta = json.RawMessage("{}")
	}
	row := r.pool.QueryRow(ctx, q,
		m.Source, m.SourceURL, urlHash, m.Name, m.SizeBytes,
		nullable(m.ThumbnailURL), nullable(m.Mime), nullable(m.DefaultQuality),
		m.ExtractedAt, meta,
	)
	return scanMedia(row)
}

// UpsertVariants merges variants for a media: existing rows matching
// (media_id, quality, kind) get their upstream_url updated; new rows are
// inserted; rows not in the input are left alone (so saved_media FKs are
// preserved). The whole thing runs in one transaction.
func (r *MediaRepo) UpsertVariants(ctx context.Context, mediaID uuid.UUID, variants []models.MediaVariant) error {
	if len(variants) == 0 {
		return nil
	}
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("repo: begin tx: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	const q = `
        INSERT INTO media_variants (media_id, quality, kind, upstream_url, bytes)
        VALUES ($1,$2,$3,$4,$5)
        ON CONFLICT (media_id, quality, kind) DO UPDATE SET
            upstream_url = EXCLUDED.upstream_url,
            bytes        = COALESCE(EXCLUDED.bytes, media_variants.bytes)`

	for _, v := range variants {
		if _, err := tx.Exec(ctx, q,
			mediaID, v.Quality, v.Kind, v.UpstreamURL, nullableInt(v.Bytes),
		); err != nil {
			return fmt.Errorf("repo: upsert variant: %w", err)
		}
	}
	return tx.Commit(ctx)
}

// ListVariants returns every variant for a media, ordered by kind then
// quality.
func (r *MediaRepo) ListVariants(ctx context.Context, mediaID uuid.UUID) ([]models.MediaVariant, error) {
	const q = `
        SELECT id, media_id, quality, kind, upstream_url,
               COALESCE(bytes, 0), created_at
        FROM media_variants
        WHERE media_id = $1
        ORDER BY kind, quality`

	rows, err := r.pool.Query(ctx, q, mediaID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []models.MediaVariant
	for rows.Next() {
		var v models.MediaVariant
		if err := rows.Scan(
			&v.ID, &v.MediaID, &v.Quality, &v.Kind, &v.UpstreamURL,
			&v.Bytes, &v.CreatedAt,
		); err != nil {
			return nil, err
		}
		out = append(out, v)
	}
	return out, rows.Err()
}

// VariantByQuality finds a specific (media, quality, kind) variant.
// Used by the save handler to resolve the user's quality choice.
func (r *MediaRepo) VariantByQuality(ctx context.Context, mediaID uuid.UUID, quality, kind string) (*models.MediaVariant, error) {
	const q = `
        SELECT id, media_id, quality, kind, upstream_url,
               COALESCE(bytes, 0), created_at
        FROM media_variants
        WHERE media_id = $1 AND quality = $2 AND kind = $3`

	var v models.MediaVariant
	err := r.pool.QueryRow(ctx, q, mediaID, quality, kind).Scan(
		&v.ID, &v.MediaID, &v.Quality, &v.Kind, &v.UpstreamURL,
		&v.Bytes, &v.CreatedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return &v, nil
}

// scanMedia is the shared scanner used by every SELECT above.
func scanMedia(row pgx.Row) (*models.Media, error) {
	var m models.Media
	err := row.Scan(
		&m.ID, &m.Source, &m.SourceURL, &m.Name, &m.SizeBytes,
		&m.ThumbnailURL, &m.Mime, &m.DefaultQuality, &m.ExtractedAt,
		&m.ExtractorMeta, &m.CreatedAt, &m.UpdatedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return &m, nil
}

func nullable(s string) any {
	if s == "" {
		return nil
	}
	return s
}

func nullableInt(n int64) any {
	if n == 0 {
		return nil
	}
	return n
}
