package handlers

import (
	"github.com/Fyphost/fyphost/backend/internal/app"
	"github.com/Fyphost/fyphost/backend/internal/middleware"
	"github.com/Fyphost/fyphost/backend/internal/queue"
	"github.com/gofiber/fiber/v2"
)

// Mount installs every Fiber route on the supplied app.
func Mount(f *fiber.App, d *app.Deps, e *queue.Enqueuer) {
	auth := NewAuth(d, e)
	ingest := NewIngest(d)
	lib := NewLibrary(d, e)
	stream := NewStream(d)

	// Health (unauthenticated).
	f.Get("/healthz", HealthZ(d))
	f.Get("/readyz", ReadyZ(d))

	v1 := f.Group("/api/v1")

	// Generic API rate limit (per IP).
	v1.Use(middleware.RateLimit(d.Redis, "api", d.Config.RateLimitAPIPerMin, middleware.IPKey))

	// Auth.
	authGroup := v1.Group("/auth")
	authGroup.Post("/otp/request",
		middleware.RateLimit(d.Redis, "otp_req", 5, middleware.IPKey),
		auth.RequestOTP)
	authGroup.Post("/otp/verify",
		middleware.RateLimit(d.Redis, "otp_verify", 30, middleware.IPKey),
		auth.VerifyOTP)
	authGroup.Post("/refresh", auth.Refresh)
	authGroup.Post("/logout", auth.Logout)
	authGroup.Get("/me", middleware.RequireUser(d.JWT), auth.Me)

	// Ingest (anonymous OK; rate-limited harder).
	v1.Post("/ingest",
		middleware.RateLimit(d.Redis, "ingest", d.Config.RateLimitIngestPerMin, middleware.IPKey),
		middleware.OptionalUser(d.JWT),
		ingest.Resolve)
	v1.Get("/ingest/download/:token", ingest.DownloadProxy)

	// Streaming (token-gated).
	streamGroup := v1.Group("/stream")
	streamGroup.Get("/:token/master.m3u8", stream.MasterManifest)
	streamGroup.Get("/:token/segment", stream.Segment)

	// Library (auth required).
	libGroup := v1.Group("/library", middleware.RequireUser(d.JWT))
	libGroup.Get("/", lib.List)
	libGroup.Post("/save",
		middleware.RateLimit(d.Redis, "save", 30, func(c *fiber.Ctx) string { return c.IP() }),
		lib.Save)
	libGroup.Get("/:id", lib.Get)
	libGroup.Delete("/:id", lib.Delete)

	// Saved media playback (auth required).
	mediaGroup := v1.Group("/media", middleware.RequireUser(d.JWT))
	mediaGroup.Get("/:id/stream", stream.SavedStream)
	mediaGroup.Get("/:id/download", stream.SavedDownload)

	// Thumbnails (public, signed by media id).
	v1.Get("/thumbnails/:media_id.jpg", stream.Thumbnail)
}
