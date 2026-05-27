package middleware

import (
	"fmt"
	"strconv"
	"time"

	"github.com/Fyphost/fyphost/backend/internal/apperr"
	"github.com/gofiber/fiber/v2"
	"github.com/redis/go-redis/v9"
)

// RateLimit is a simple fixed-window token bucket keyed by `keyFn(c)`.
// 429 is returned with Retry-After when limit is exceeded.
func RateLimit(rdb *redis.Client, scope string, perMin int, keyFn func(c *fiber.Ctx) string) fiber.Handler {
	window := time.Minute
	return func(c *fiber.Ctx) error {
		key := fmt.Sprintf("rl:%s:%s:%d", scope, keyFn(c), time.Now().Truncate(window).Unix())
		n, err := rdb.Incr(c.Context(), key).Result()
		if err != nil {
			// Fail-open: don't block requests when redis is down.
			return c.Next()
		}
		if n == 1 {
			_ = rdb.Expire(c.Context(), key, window+5*time.Second).Err()
		}
		if int(n) > perMin {
			c.Set("Retry-After", strconv.Itoa(int(window.Seconds())))
			return apperr.New(apperr.CodeRateLimited, "rate limit exceeded")
		}
		return c.Next()
	}
}

// IPKey returns the client IP, honouring X-Forwarded-For from trusted nginx.
func IPKey(c *fiber.Ctx) string { return c.IP() }
