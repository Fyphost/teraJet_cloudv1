// Package app holds the dependency container shared by api + worker. Its
// only job is to wire concrete impls and hand them out. No business logic
// lives here.
package app

import (
	"context"
	"fmt"
	"net/http"
	"time"

	"github.com/Fyphost/fyphost/backend/internal/auth"
	"github.com/Fyphost/fyphost/backend/internal/config"
	"github.com/Fyphost/fyphost/backend/internal/database"
	"github.com/Fyphost/fyphost/backend/internal/extractor"
	"github.com/Fyphost/fyphost/backend/internal/observability"
	"github.com/Fyphost/fyphost/backend/internal/redisx"
	"github.com/Fyphost/fyphost/backend/internal/repo"
	"github.com/Fyphost/fyphost/backend/internal/services/ingest"
	"github.com/Fyphost/fyphost/backend/internal/signer"
	"github.com/Fyphost/fyphost/backend/internal/storage"
	"github.com/Fyphost/fyphost/backend/internal/streaming"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"
	"github.com/rs/zerolog"
)

// Deps is the bag of dependencies. Construct once at boot, hand to layers
// that need it. Avoid adding randomly-shaped functions here; use repos /
// services for that.
type Deps struct {
	Config         *config.Config
	Logger         zerolog.Logger
	DB             *pgxpool.Pool
	Redis          *redis.Client
	Repos          *repo.Repos
	Storage        storage.Storage
	Extractor      *extractor.Client
	Signer         *signer.Signer
	JWT            *auth.JWT
	OTP            *auth.OTP
	Mailer         auth.MailSender
	StreamSessions *streaming.SessionStore
	HTTP           *http.Client // shared client for upstream proxy fetches
	IngestService  *ingest.Service
}

// Build constructs every dependency. Returns a cleanup function.
func Build(ctx context.Context, cfg *config.Config) (*Deps, func(), error) {
	logger := observability.NewLogger(cfg.Env, cfg.LogLevel)

	pool, err := database.New(ctx, cfg.DatabaseURL)
	if err != nil {
		return nil, nil, fmt.Errorf("app: database: %w", err)
	}

	rdb, err := redisx.New(ctx, cfg.RedisURL)
	if err != nil {
		pool.Close()
		return nil, nil, fmt.Errorf("app: redis: %w", err)
	}

	var st storage.Storage
	switch cfg.StorageBackend {
	case "local":
		ls, err := storage.NewLocal(cfg.StorageRoot)
		if err != nil {
			pool.Close()
			_ = rdb.Close()
			return nil, nil, fmt.Errorf("app: storage local: %w", err)
		}
		st = ls
	default:
		pool.Close()
		_ = rdb.Close()
		return nil, nil, fmt.Errorf("app: storage backend %q not implemented", cfg.StorageBackend)
	}

	// Shared HTTP client for upstream relays. No global timeout (streams
	// can be long); per-stage timeouts on the transport instead. Idle
	// connection reuse is important — we may issue dozens of segment
	// fetches in quick succession.
	httpClient := &http.Client{
		Timeout: 0,
		Transport: &http.Transport{
			ResponseHeaderTimeout: 10 * time.Second,
			IdleConnTimeout:       90 * time.Second,
			MaxIdleConns:          100,
			MaxIdleConnsPerHost:   16,
			ForceAttemptHTTP2:     true,
		},
	}

	repos := repo.New(pool)
	ext := extractor.New(cfg.ExtractorURL, cfg.ExtractorTimeout)
	sig := signer.New(cfg.SignerSecret)
	sessions := streaming.NewSessionStore(rdb)

	d := &Deps{
		Config:         cfg,
		Logger:         logger,
		DB:             pool,
		Redis:          rdb,
		Repos:          repos,
		Storage:        st,
		Extractor:      ext,
		Signer:         sig,
		JWT:            auth.NewJWT(cfg.JWTSecret, cfg.JWTAccessTTL),
		OTP:            auth.NewOTP(rdb, cfg.OTPTTL, cfg.OTPResendCooldown, cfg.OTPLength),
		Mailer: auth.NewSMTPMailer(auth.SMTPConfig{
			Host: cfg.SMTPHost, Port: cfg.SMTPPort,
			User: cfg.SMTPUser, Pass: cfg.SMTPPass,
			From: cfg.SMTPFrom, TLS: cfg.SMTPTLS,
		}),
		StreamSessions: sessions,
		HTTP:           httpClient,
		IngestService: ingest.New(
			ext, repos.Media, sessions, sig,
			cfg.StreamTokenTTL, cfg.DownloadTokenTTL,
			6*time.Hour, // ReuseTTL: re-extract after 6h
		),
	}

	cleanup := func() {
		_ = rdb.Close()
		pool.Close()
		httpClient.CloseIdleConnections()
	}
	return d, cleanup, nil
}
