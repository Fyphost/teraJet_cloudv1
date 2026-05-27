// Package app holds the dependency container shared by api + worker. Its
// only job is to wire concrete impls and hand them out. No business logic
// lives here.
package app

import (
	"context"
	"fmt"

	"github.com/Fyphost/fyphost/backend/internal/auth"
	"github.com/Fyphost/fyphost/backend/internal/config"
	"github.com/Fyphost/fyphost/backend/internal/database"
	"github.com/Fyphost/fyphost/backend/internal/extractor"
	"github.com/Fyphost/fyphost/backend/internal/observability"
	"github.com/Fyphost/fyphost/backend/internal/redisx"
	"github.com/Fyphost/fyphost/backend/internal/repo"
	"github.com/Fyphost/fyphost/backend/internal/signer"
	"github.com/Fyphost/fyphost/backend/internal/storage"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"
	"github.com/rs/zerolog"
)

// Deps is the bag of dependencies. Construct once at boot, hand to layers
// that need it. Avoid adding randomly-shaped functions here; use repos /
// services for that.
type Deps struct {
	Config    *config.Config
	Logger    zerolog.Logger
	DB        *pgxpool.Pool
	Redis     *redis.Client
	Repos     *repo.Repos
	Storage   storage.Storage
	Extractor *extractor.Client
	Signer    *signer.Signer
	JWT       *auth.JWT
	OTP       *auth.OTP
	Mailer    auth.MailSender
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

	d := &Deps{
		Config:    cfg,
		Logger:    logger,
		DB:        pool,
		Redis:     rdb,
		Repos:     repo.New(pool),
		Storage:   st,
		Extractor: extractor.New(cfg.ExtractorURL, cfg.ExtractorTimeout),
		Signer:    signer.New(cfg.SignerSecret),
		JWT:       auth.NewJWT(cfg.JWTSecret, cfg.JWTAccessTTL),
		OTP:       auth.NewOTP(rdb, cfg.OTPTTL, cfg.OTPResendCooldown, cfg.OTPLength),
		Mailer: auth.NewSMTPMailer(auth.SMTPConfig{
			Host: cfg.SMTPHost, Port: cfg.SMTPPort,
			User: cfg.SMTPUser, Pass: cfg.SMTPPass,
			From: cfg.SMTPFrom, TLS: cfg.SMTPTLS,
		}),
	}

	cleanup := func() {
		_ = rdb.Close()
		pool.Close()
	}
	return d, cleanup, nil
}
