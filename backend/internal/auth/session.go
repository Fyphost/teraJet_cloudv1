package auth

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"time"

	"github.com/google/uuid"
)

// RefreshToken describes a server-side refresh token registry entry.
//
// This package only defines the shape and helpers; the concrete persistence
// lives in internal/repo so it can be exercised against pgxpool. The
// session lifecycle (issue, rotate-on-use, revoke-family-on-reuse) is
// described in docs/AUTH.md §5.
type RefreshToken struct {
	ID        uuid.UUID
	UserID    uuid.UUID
	TokenHash []byte
	FamilyID  uuid.UUID
	ExpiresAt time.Time
	RevokedAt *time.Time
	IP        string
	UserAgent string
	CreatedAt time.Time
}

// NewRefreshToken returns a base64url raw token for the cookie and the
// sha256 digest to persist. The caller picks the FamilyID (new families on
// first login, same family on rotation).
func NewRefreshToken() (raw string, hash []byte, err error) {
	buf := make([]byte, 32)
	if _, err = rand.Read(buf); err != nil {
		return "", nil, err
	}
	raw = base64.RawURLEncoding.EncodeToString(buf)
	sum := sha256.Sum256([]byte(raw))
	return raw, sum[:], nil
}

// HashRefresh hashes a presented raw token for lookup.
func HashRefresh(raw string) []byte {
	sum := sha256.Sum256([]byte(raw))
	return sum[:]
}

// SessionStore is the persistence contract used by handlers.
type SessionStore interface {
	InsertRefresh(ctx context.Context, t RefreshToken) error
	FindRefreshByHash(ctx context.Context, hash []byte) (*RefreshToken, error)
	RevokeRefresh(ctx context.Context, id uuid.UUID) error
	RevokeFamily(ctx context.Context, familyID uuid.UUID) error
}

// ErrSessionNotFound is returned by SessionStore lookups when the token
// does not exist. Used by handlers to differentiate from infra errors.
var ErrSessionNotFound = errors.New("auth: refresh token not found")
