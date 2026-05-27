// Package middleware holds Fiber middleware: request id, logger, auth,
// rate limit. Each is exported as a constructor that takes the Deps it
// needs so wiring stays explicit.
package middleware

import (
	"errors"
	"strings"
	"time"

	"github.com/Fyphost/fyphost/backend/internal/apperr"
	"github.com/Fyphost/fyphost/backend/internal/auth"
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"github.com/rs/zerolog"
)

// RequestID injects an X-Request-ID and stores it in c.Locals("rid").
func RequestID() fiber.Handler {
	return func(c *fiber.Ctx) error {
		rid := c.Get("X-Request-ID")
		if rid == "" {
			rid = uuid.NewString()
		}
		c.Locals("rid", rid)
		c.Set("X-Request-ID", rid)
		return c.Next()
	}
}

// Logger emits one structured line per request.
func Logger(l zerolog.Logger) fiber.Handler {
	return func(c *fiber.Ctx) error {
		start := time.Now()
		err := c.Next()
		l.Info().
			Str("rid", str(c.Locals("rid"))).
			Str("method", c.Method()).
			Str("path", c.Path()).
			Int("status", c.Response().StatusCode()).
			Dur("dur", time.Since(start)).
			Msg("http")
		return err
	}
}

// SecurityHeaders sets the always-on security headers.
func SecurityHeaders() fiber.Handler {
	return func(c *fiber.Ctx) error {
		c.Set("X-Content-Type-Options", "nosniff")
		c.Set("X-Frame-Options", "DENY")
		c.Set("Referrer-Policy", "no-referrer")
		return c.Next()
	}
}

// RequireUser parses Authorization: Bearer <jwt> and sets c.Locals("user_id").
func RequireUser(j *auth.JWT) fiber.Handler {
	return func(c *fiber.Ctx) error {
		raw := c.Get("Authorization")
		if !strings.HasPrefix(raw, "Bearer ") {
			return apperr.Unauthenticated("missing bearer token")
		}
		uid, err := j.Verify(strings.TrimPrefix(raw, "Bearer "))
		if err != nil {
			return apperr.Unauthenticated("invalid token")
		}
		c.Locals("user_id", uid)
		return c.Next()
	}
}

// OptionalUser sets user_id when a valid token is present, otherwise no-op.
func OptionalUser(j *auth.JWT) fiber.Handler {
	return func(c *fiber.Ctx) error {
		raw := c.Get("Authorization")
		if strings.HasPrefix(raw, "Bearer ") {
			if uid, err := j.Verify(strings.TrimPrefix(raw, "Bearer ")); err == nil {
				c.Locals("user_id", uid)
			}
		}
		return c.Next()
	}
}

// UserID returns the bound user id (or uuid.Nil + ErrNoUser).
func UserID(c *fiber.Ctx) (uuid.UUID, error) {
	v, ok := c.Locals("user_id").(uuid.UUID)
	if !ok {
		return uuid.Nil, ErrNoUser
	}
	return v, nil
}

// ErrNoUser indicates the request had no authenticated user.
var ErrNoUser = errors.New("middleware: no user in context")

func str(v any) string {
	if s, ok := v.(string); ok {
		return s
	}
	return ""
}
