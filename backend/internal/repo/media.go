package repo

import (
	"context"

	"github.com/Fyphost/fyphost/backend/internal/models"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

// MediaRepo handles the media + media_variants aggregate.
//
// All methods accept a context with a deadline; callers are responsible
// for setting it. The repo never starts goroutines.
type MediaRepo struct{ pool *pgxpool.Pool }

// FindByURLHash looks up a Media row by sha256(source_url).
//
// TODO(fyphost): implement once handlers are wired. The query shape is:
//   SELECT ... FROM media WHERE source_url_hash = $1
func (r *MediaRepo) FindByURLHash(_ context.Context, _ []byte) (*models.Media, error) {
	return nil, ErrNotFound
}

// Upsert inserts or updates a Media row keyed on source_url_hash and
// returns the canonical row.
//
// TODO(fyphost): implement once handlers are wired.
func (r *MediaRepo) Upsert(_ context.Context, _ *models.Media) (*models.Media, error) {
	return nil, ErrNotFound
}

// ReplaceVariants replaces the set of variants for a media id atomically.
//
// TODO(fyphost): implement using a single transaction.
func (r *MediaRepo) ReplaceVariants(_ context.Context, _ uuid.UUID, _ []models.MediaVariant) error {
	return nil
}
