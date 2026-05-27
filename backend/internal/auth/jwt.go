// Package auth covers OTP, JWT access tokens, and refresh-token sessions.
package auth

import (
	"errors"
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

// Claims is the JWT claim set carried in the access token. Keep it tiny.
type Claims struct {
	jwt.RegisteredClaims
	Ver int `json:"ver"`
}

// JWT issues and verifies HS256 access tokens.
type JWT struct {
	secret []byte
	ttl    time.Duration
}

// NewJWT constructs a JWT helper. Secret length is enforced upstream.
func NewJWT(secret []byte, ttl time.Duration) *JWT {
	return &JWT{secret: append([]byte(nil), secret...), ttl: ttl}
}

// Issue mints an access token for the given user id.
func (j *JWT) Issue(userID uuid.UUID) (string, time.Time, error) {
	now := time.Now()
	exp := now.Add(j.ttl)
	c := Claims{
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   userID.String(),
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(exp),
		},
		Ver: 1,
	}
	t := jwt.NewWithClaims(jwt.SigningMethodHS256, c)
	s, err := t.SignedString(j.secret)
	if err != nil {
		return "", time.Time{}, fmt.Errorf("jwt: sign: %w", err)
	}
	return s, exp, nil
}

// Verify parses and validates the token, returning the user id on success.
func (j *JWT) Verify(token string) (uuid.UUID, error) {
	parsed, err := jwt.ParseWithClaims(token, &Claims{}, func(t *jwt.Token) (any, error) {
		if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected alg: %v", t.Method.Alg())
		}
		return j.secret, nil
	})
	if err != nil {
		return uuid.Nil, err
	}
	c, ok := parsed.Claims.(*Claims)
	if !ok || !parsed.Valid {
		return uuid.Nil, errors.New("jwt: invalid token")
	}
	id, err := uuid.Parse(c.Subject)
	if err != nil {
		return uuid.Nil, fmt.Errorf("jwt: bad sub: %w", err)
	}
	return id, nil
}
