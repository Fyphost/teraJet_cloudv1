package streaming

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"
)

// Session is the server-side state attached to a stream/download token.
//
// Tokens are HMAC-signed; the *upstream URL* is held only on the server
// (here) so it never leaves the process for stream tokens. (Segment
// sub-tokens carry the URL inside their HMAC payload by design — see
// docs/STREAMING.md.)
type Session struct {
	MediaID     uuid.UUID `json:"m"`
	VariantID   uuid.UUID `json:"v"`
	UserID      uuid.UUID `json:"u,omitempty"`
	UpstreamURL string    `json:"url"`
	Filename    string    `json:"f,omitempty"` // optional, used for downloads
	Purpose     string    `json:"p"`           // mirrors signer.Purpose
	ExpiresAt   time.Time `json:"exp"`
}

// SessionStore is a Redis-backed token-to-session map. Keys are
// `stream:session:<sha256(token)>` so the raw token never lands in Redis
// either — even a leaked Redis snapshot can't be replayed against us.
type SessionStore struct {
	rdb *redis.Client
}

// ErrSessionNotFound is returned when no session matches the token.
var ErrSessionNotFound = errors.New("streaming: session not found")

// NewSessionStore constructs a SessionStore.
func NewSessionStore(rdb *redis.Client) *SessionStore {
	return &SessionStore{rdb: rdb}
}

// Put stores the session keyed on sha256(token) with TTL = time-until-Exp.
// Returns an error if the session has already expired.
func (s *SessionStore) Put(ctx context.Context, token string, sess Session) error {
	ttl := time.Until(sess.ExpiresAt)
	if ttl <= 0 {
		return fmt.Errorf("streaming: session already expired")
	}
	body, err := json.Marshal(sess)
	if err != nil {
		return fmt.Errorf("streaming: marshal session: %w", err)
	}
	if err := s.rdb.Set(ctx, sessionKey(token), body, ttl).Err(); err != nil {
		return fmt.Errorf("streaming: redis set: %w", err)
	}
	return nil
}

// Get retrieves a session by token, returning ErrSessionNotFound if
// absent or already expired.
func (s *SessionStore) Get(ctx context.Context, token string) (*Session, error) {
	body, err := s.rdb.Get(ctx, sessionKey(token)).Bytes()
	if errors.Is(err, redis.Nil) {
		return nil, ErrSessionNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("streaming: redis get: %w", err)
	}
	var sess Session
	if err := json.Unmarshal(body, &sess); err != nil {
		return nil, fmt.Errorf("streaming: unmarshal session: %w", err)
	}
	return &sess, nil
}

// Delete removes a session — used on logout / explicit revocation.
func (s *SessionStore) Delete(ctx context.Context, token string) error {
	return s.rdb.Del(ctx, sessionKey(token)).Err()
}

func sessionKey(token string) string {
	h := sha256.Sum256([]byte(token))
	return "stream:session:" + hex.EncodeToString(h[:])
}
