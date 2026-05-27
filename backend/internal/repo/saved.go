package repo

import (
	"context"

	"github.com/Fyphost/fyphost/backend/internal/models"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

// SavedMediaRepo handles a user's library aggregate.
type SavedMediaRepo struct{ pool *pgxpool.Pool }

// ListPage returns saved-media for a user with pagination + filters.
//
// TODO(fyphost): implement when /library is wired. SQL shape:
//   SELECT s.*, m.name, m.size_bytes, mv.quality
//   FROM saved_media s
//   JOIN media m            ON m.id = s.media_id
//   JOIN media_variants mv  ON mv.id = s.variant_id
//   WHERE s.user_id = $1
//     AND ($2::text IS NULL OR m.name ILIKE '%' || $2 || '%')
//   ORDER BY s.completed_at DESC NULLS LAST, s.enqueued_at DESC
//   LIMIT $3 OFFSET $4
func (r *SavedMediaRepo) ListPage(_ context.Context, _ uuid.UUID, _ ListSavedFilter) ([]models.SavedMedia, int, error) {
	return nil, 0, nil
}

// Insert inserts a new saved-media row in PENDING state.
//
// TODO(fyphost): implement; UNIQUE(user_id, media_id, variant_id) enforces idempotency.
func (r *SavedMediaRepo) Insert(_ context.Context, _ *models.SavedMedia) error { return nil }

// MarkState updates state and optional fields atomically.
//
// TODO(fyphost): implement.
func (r *SavedMediaRepo) MarkState(_ context.Context, _ uuid.UUID, _ models.SaveState, _ map[string]any) error {
	return nil
}

// FindByID returns a saved-media row.
//
// TODO(fyphost): implement.
func (r *SavedMediaRepo) FindByID(_ context.Context, _ uuid.UUID) (*models.SavedMedia, error) {
	return nil, ErrNotFound
}

// Delete removes a row (handler also deletes the file).
//
// TODO(fyphost): implement.
func (r *SavedMediaRepo) Delete(_ context.Context, _ uuid.UUID) error { return nil }

// ListSavedFilter narrows ListPage results.
type ListSavedFilter struct {
	Query    string
	Quality  string
	State    models.SaveState
	Page     int
	PageSize int
}
