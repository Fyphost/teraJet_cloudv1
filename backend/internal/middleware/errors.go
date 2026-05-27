package middleware

import (
	"github.com/Fyphost/fyphost/backend/internal/apperr"
	"github.com/gofiber/fiber/v2"
	"github.com/rs/zerolog"
)

// ErrorHandler turns any error returned by handlers into the standard
// envelope: {"error": {"code","message","details"}}.
func ErrorHandler(l zerolog.Logger) fiber.ErrorHandler {
	return func(c *fiber.Ctx, err error) error {
		if e := apperr.As(err); e != nil {
			status := apperr.HTTPStatus(e.Code)
			if status >= 500 {
				l.Error().Err(err).
					Str("rid", str(c.Locals("rid"))).
					Str("path", c.Path()).Msg("server error")
			}
			return c.Status(status).JSON(fiber.Map{"error": e})
		}

		// Fiber-native errors (e.g. 404 on unknown route).
		if fe, ok := err.(*fiber.Error); ok {
			return c.Status(fe.Code).JSON(fiber.Map{"error": fiber.Map{
				"code":    "http_error",
				"message": fe.Message,
			}})
		}

		l.Error().Err(err).Str("path", c.Path()).Msg("unhandled error")
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": fiber.Map{
			"code":    apperr.CodeInternal,
			"message": "internal error",
		}})
	}
}
