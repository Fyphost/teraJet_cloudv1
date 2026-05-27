// Command fyphost-api is the HTTP server.
package main

import (
	"context"
	"errors"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/Fyphost/fyphost/backend/internal/app"
	"github.com/Fyphost/fyphost/backend/internal/config"
	"github.com/Fyphost/fyphost/backend/internal/handlers"
	"github.com/Fyphost/fyphost/backend/internal/middleware"
	"github.com/Fyphost/fyphost/backend/internal/queue"
	fiber "github.com/gofiber/fiber/v2"
	"github.com/hibiken/asynq"
	"github.com/redis/go-redis/v9"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		// stderr + exit 1; logger isn't up yet.
		_, _ = os.Stderr.WriteString("config: " + err.Error() + "\n")
		os.Exit(1)
	}

	rootCtx, stop := signal.NotifyContext(context.Background(),
		os.Interrupt, syscall.SIGTERM)
	defer stop()

	deps, cleanup, err := app.Build(rootCtx, cfg)
	if err != nil {
		_, _ = os.Stderr.WriteString("boot: " + err.Error() + "\n")
		os.Exit(1)
	}
	defer cleanup()

	// Asynq client (producer side).
	rOpt, err := redisAsynqOpt(cfg.RedisURL)
	if err != nil {
		deps.Logger.Fatal().Err(err).Msg("asynq redis opt")
	}
	asynqClient := asynq.NewClient(rOpt)
	enqueuer := queue.NewEnqueuer(asynqClient)
	defer func() { _ = enqueuer.Close() }()

	f := fiber.New(fiber.Config{
		AppName:               "fyphost-api",
		ServerHeader:          "fyphost",
		DisableStartupMessage: true,
		ReadTimeout:           30 * time.Second,
		WriteTimeout:          0, // streaming endpoints write for hours
		IdleTimeout:           60 * time.Second,
		ErrorHandler:          middleware.ErrorHandler(deps.Logger),
		// Fiber's StreamRequestBody also enables streamed responses through
		// our handlers when we use c.SendStream.
		StreamRequestBody: true,
	})

	// Global middleware in-order.
	f.Use(middleware.RequestID())
	f.Use(middleware.SecurityHeaders())
	f.Use(middleware.Logger(deps.Logger))
	f.Use(corsMiddleware(cfg.CORSOrigins))

	handlers.Mount(f, deps, enqueuer)

	// Start server.
	go func() {
		deps.Logger.Info().Str("addr", cfg.ListenAddr).
			Str("env", cfg.Env).Msg("api: listening")
		if err := f.Listen(cfg.ListenAddr); err != nil &&
			!errors.Is(err, http.ErrServerClosed) {
			deps.Logger.Fatal().Err(err).Msg("api: listen failed")
		}
	}()

	<-rootCtx.Done()
	deps.Logger.Info().Msg("api: shutting down")

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	_ = f.ShutdownWithContext(shutdownCtx)
}

// redisAsynqOpt parses the same REDIS_URL into asynq.RedisClientOpt by
// piggybacking on go-redis URL parsing.
func redisAsynqOpt(url string) (asynq.RedisClientOpt, error) {
	opt, err := redis.ParseURL(url)
	if err != nil {
		return asynq.RedisClientOpt{}, err
	}
	return asynq.RedisClientOpt{
		Addr:     opt.Addr,
		Username: opt.Username,
		Password: opt.Password,
		DB:       opt.DB,
		TLSConfig: opt.TLSConfig,
	}, nil
}

// corsMiddleware is a tiny CORS shim. We deliberately avoid Fiber's CORS
// middleware to keep dependency surface minimal and to make the rules
// explicit — Fyphost is mostly same-origin in production.
func corsMiddleware(allowed []string) fiber.Handler {
	allowSet := map[string]struct{}{}
	for _, a := range allowed {
		allowSet[strings.TrimSpace(a)] = struct{}{}
	}
	return func(c *fiber.Ctx) error {
		origin := c.Get("Origin")
		if _, ok := allowSet[origin]; ok {
			c.Set("Access-Control-Allow-Origin", origin)
			c.Set("Vary", "Origin")
			c.Set("Access-Control-Allow-Credentials", "true")
			c.Set("Access-Control-Allow-Methods", "GET,POST,DELETE,OPTIONS")
			c.Set("Access-Control-Allow-Headers", "Authorization,Content-Type,X-Request-ID")
		}
		if c.Method() == fiber.MethodOptions {
			return c.SendStatus(fiber.StatusNoContent)
		}
		return c.Next()
	}
}
