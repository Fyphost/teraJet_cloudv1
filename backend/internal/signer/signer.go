// Package signer issues and verifies short-lived HMAC tokens used for
// stream and download URLs. Format:
//
//	v1.<base64url(payload-json)>.<base64url(hmac-sha256)>
//
// Verification is constant-time. The package has no dependencies beyond
// the stdlib + uuid, so it's safe to import from anywhere.
package signer

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"strings"
	"time"

	"github.com/google/uuid"
)

const tokenVersion = "v1"

// Purpose distinguishes token kinds so a stream token cannot be replayed
// as a download token, and vice versa.
type Purpose string

const (
	PurposeStream         Purpose = "stream"
	PurposeStreamSegment  Purpose = "stream_segment"
	PurposeDownloadProxy  Purpose = "download_proxy"
)

// Claims is the embedded payload. Fields are intentionally short to keep
// the resulting URL compact.
type Claims struct {
	P   Purpose   `json:"p"`              // purpose
	M   uuid.UUID `json:"m,omitempty"`    // media id
	V   uuid.UUID `json:"v,omitempty"`    // variant id
	U   uuid.UUID `json:"u,omitempty"`    // user id (optional)
	URL string    `json:"url,omitempty"`  // bound upstream URL (segment tokens)
	Exp int64     `json:"exp"`            // unix seconds
	N   string    `json:"n,omitempty"`    // optional nonce
}

// Signer creates and verifies tokens.
type Signer struct {
	secret []byte
	now    func() time.Time
}

// New returns a Signer. Secret must be at least 32 bytes; the caller is
// expected to enforce that via config validation.
func New(secret []byte) *Signer {
	return &Signer{secret: append([]byte(nil), secret...), now: time.Now}
}

// Issue serialises claims and returns a signed token string.
func (s *Signer) Issue(c Claims) (string, error) {
	if c.Exp == 0 {
		return "", errors.New("signer: claims.Exp must be set")
	}
	body, err := json.Marshal(c)
	if err != nil {
		return "", err
	}
	bodyB64 := base64.RawURLEncoding.EncodeToString(body)
	mac := s.sum(tokenVersion + "." + bodyB64)
	return tokenVersion + "." + bodyB64 + "." + base64.RawURLEncoding.EncodeToString(mac), nil
}

// IssueWithTTL is a convenience that fills Exp from the current time.
func (s *Signer) IssueWithTTL(c Claims, ttl time.Duration) (string, error) {
	c.Exp = s.now().Add(ttl).Unix()
	return s.Issue(c)
}

// Verify parses the token, validates the HMAC, and checks the expiry.
// It returns an error if the token is malformed, tampered, or expired.
func (s *Signer) Verify(token string, want Purpose) (*Claims, error) {
	parts := strings.SplitN(token, ".", 3)
	if len(parts) != 3 || parts[0] != tokenVersion {
		return nil, errors.New("signer: malformed token")
	}
	expected := s.sum(parts[0] + "." + parts[1])
	got, err := base64.RawURLEncoding.DecodeString(parts[2])
	if err != nil {
		return nil, errors.New("signer: bad signature encoding")
	}
	if !hmac.Equal(expected, got) {
		return nil, errors.New("signer: signature mismatch")
	}
	body, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		return nil, errors.New("signer: bad payload encoding")
	}
	var c Claims
	if err := json.Unmarshal(body, &c); err != nil {
		return nil, errors.New("signer: bad payload json")
	}
	if c.P != want {
		return nil, errors.New("signer: wrong purpose")
	}
	if s.now().Unix() >= c.Exp {
		return nil, errors.New("signer: token expired")
	}
	return &c, nil
}

func (s *Signer) sum(input string) []byte {
	h := hmac.New(sha256.New, s.secret)
	h.Write([]byte(input))
	return h.Sum(nil)
}
