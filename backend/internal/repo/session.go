package repo

import (
	"context"

	"github.com/Fyphost/fyphost/backend/internal/auth"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

// SessionRepo persists refresh tokens.
type SessionRepo struct{ pool *pgxpool.Pool }

// InsertRefresh stores a new refresh token.
//
// TODO(fyphost): implement using INSERT INTO refresh_tokens.
func (r *SessionRepo) InsertRefresh(_ context.Context, _ auth.RefreshToken) error { return nil }

// FindRefreshByHash returns the row matching token_hash or ErrNotFound.
//
// TODO(fyphost): implement.
func (r *SessionRepo) FindRefreshByHash(_ context.Context, _ []byte) (*auth.RefreshToken, error) {
	return nil, auth.ErrSessionNotFound
}

// RevokeRefresh marks a single token revoked.
//
// TODO(fyphost): implement.
func (r *SessionRepo) RevokeRefresh(_ context.Context, _ uuid.UUID) error { return nil }

// RevokeFamily revokes every token in a family — used on detected reuse.
//
// TODO(fyphost): implement.
func (r *SessionRepo) RevokeFamily(_ context.Context, _ uuid.UUID) error { return nil }
