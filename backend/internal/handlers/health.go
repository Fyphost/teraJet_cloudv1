// Package handlers implements Fiber HTTP handlers. Each handler reads
// from c.Locals (request id, optional user id), validates input, calls
// into services/repos, and emits a JSON envelope.
package handlers

import (
	"github.com/Fyphost/fyphost/backend/internal/app"
	"github.com/gofiber/fiber/v2"
)

// HealthZ is a liveness probe — fast, no dependencies.
func HealthZ(_ *app.Deps) fiber.Handler {
	return func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{"ok": true})
	}
}

// ReadyZ confirms downstreams (Postgres, Redis) are responsive.
func ReadyZ(d *app.Deps) fiber.Handler {
	return func(c *fiber.Ctx) error {
		if err := d.DB.Ping(c.Context()); err != nil {
			return c.Status(fiber.StatusServiceUnavailable).
				JSON(fiber.Map{"ok": false, "component": "database"})
		}
		if err := d.Redis.Ping(c.Context()).Err(); err != nil {
			return c.Status(fiber.StatusServiceUnavailable).
				JSON(fiber.Map{"ok": false, "component": "redis"})
		}
		return c.JSON(fiber.Map{"ok": true})
	}
}
