// Package config loads runtime configuration from environment variables.
//
// Boot rules:
//   - Required values without defaults panic the process.
//   - Strings/durations/bools/ints have safe defaults where the docs allow.
//   - .env is loaded best-effort; production should set env directly.
package config

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/joho/godotenv"
)

// Config is the parsed configuration. Pass it by pointer to subsystems.
type Config struct {
	Env           string
	LogLevel      string
	ListenAddr    string
	PublicBaseURL string

	DatabaseURL string
	RedisURL    string

	StorageBackend string
	StorageRoot    string

	ExtractorURL     string
	ExtractorTimeout time.Duration

	JWTSecret      []byte
	JWTAccessTTL   time.Duration
	RefreshTTL     time.Duration
	CookieDomain   string
	CookieSecure   bool

	OTPTTL              time.Duration
	OTPResendCooldown   time.Duration
	OTPLength           int

	SignerSecret      []byte
	StreamTokenTTL    time.Duration
	DownloadTokenTTL  time.Duration

	SMTPHost string
	SMTPPort int
	SMTPUser string
	SMTPPass string
	SMTPFrom string
	SMTPTLS  string

	MaxIngestBytes        int64
	RateLimitIngestPerMin int
	RateLimitAPIPerMin    int

	CORSOrigins []string
}

// Load reads the environment (and .env if present) and returns a Config or
// the first validation error.
func Load() (*Config, error) {
	_ = godotenv.Load() // best-effort

	c := &Config{
		Env:                   getString("APP_ENV", "development"),
		LogLevel:              getString("LOG_LEVEL", "info"),
		ListenAddr:            getString("LISTEN_ADDR", "0.0.0.0:8080"),
		PublicBaseURL:         getString("PUBLIC_BASE_URL", "http://localhost:8080"),
		DatabaseURL:           getString("DATABASE_URL", ""),
		RedisURL:              getString("REDIS_URL", "redis://localhost:6379/0"),
		StorageBackend:        getString("STORAGE_BACKEND", "local"),
		StorageRoot:           getString("STORAGE_ROOT", "./storage"),
		ExtractorURL:          getString("EXTRACTOR_URL", ""),
		ExtractorTimeout:      getDuration("EXTRACTOR_TIMEOUT_SEC", 30*time.Second, true),
		JWTSecret:             []byte(getString("JWT_SECRET", "")),
		JWTAccessTTL:          getDuration("JWT_ACCESS_TTL", 15*time.Minute, false),
		RefreshTTL:            getDuration("REFRESH_TTL", 720*time.Hour, false),
		CookieDomain:          getString("COOKIE_DOMAIN", ""),
		CookieSecure:          getBool("COOKIE_SECURE", false),
		OTPTTL:                getDuration("OTP_TTL", 10*time.Minute, false),
		OTPResendCooldown:     getDuration("OTP_RESEND_COOLDOWN", 60*time.Second, false),
		OTPLength:             getInt("OTP_LENGTH", 6),
		SignerSecret:          []byte(getString("SIGNER_SECRET", "")),
		StreamTokenTTL:        getDuration("STREAM_TOKEN_TTL", 2*time.Hour, false),
		DownloadTokenTTL:      getDuration("DOWNLOAD_TOKEN_TTL", 15*time.Minute, false),
		SMTPHost:              getString("SMTP_HOST", "localhost"),
		SMTPPort:              getInt("SMTP_PORT", 25),
		SMTPUser:              getString("SMTP_USER", ""),
		SMTPPass:              getString("SMTP_PASS", ""),
		SMTPFrom:              getString("SMTP_FROM", "Fyphost <no-reply@fyphost.local>"),
		SMTPTLS:               getString("SMTP_TLS", "none"),
		MaxIngestBytes:        getInt64("MAX_INGEST_BYTES", 8<<30),
		RateLimitIngestPerMin: getInt("RATE_LIMIT_INGEST_PER_MIN", 30),
		RateLimitAPIPerMin:    getInt("RATE_LIMIT_API_PER_MIN", 600),
		CORSOrigins:           splitCSV(getString("CORS_ORIGINS", "http://localhost:3000")),
	}

	if err := c.validate(); err != nil {
		return nil, err
	}
	return c, nil
}

func (c *Config) validate() error {
	if c.DatabaseURL == "" {
		return fmt.Errorf("DATABASE_URL is required")
	}
	if c.ExtractorURL == "" {
		return fmt.Errorf("EXTRACTOR_URL is required")
	}
	if len(c.JWTSecret) < 32 {
		return fmt.Errorf("JWT_SECRET must be at least 32 bytes")
	}
	if len(c.SignerSecret) < 32 {
		return fmt.Errorf("SIGNER_SECRET must be at least 32 bytes")
	}
	if c.OTPLength < 4 || c.OTPLength > 10 {
		return fmt.Errorf("OTP_LENGTH must be in [4,10], got %d", c.OTPLength)
	}
	switch c.StorageBackend {
	case "local", "s3":
	default:
		return fmt.Errorf("STORAGE_BACKEND must be local|s3, got %q", c.StorageBackend)
	}
	switch c.SMTPTLS {
	case "none", "starttls", "tls":
	default:
		return fmt.Errorf("SMTP_TLS must be none|starttls|tls, got %q", c.SMTPTLS)
	}
	return nil
}

// IsProd reports whether we're running with production semantics
// (stricter cookie flags, info-level logs, no debug routes).
func (c *Config) IsProd() bool { return c.Env == "production" }

// --- helpers ---

func getString(key, def string) string {
	if v, ok := os.LookupEnv(key); ok && v != "" {
		return v
	}
	return def
}

func getInt(key string, def int) int {
	if v, ok := os.LookupEnv(key); ok && v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			return n
		}
	}
	return def
}

func getInt64(key string, def int64) int64 {
	if v, ok := os.LookupEnv(key); ok && v != "" {
		if n, err := strconv.ParseInt(v, 10, 64); err == nil {
			return n
		}
	}
	return def
}

func getBool(key string, def bool) bool {
	if v, ok := os.LookupEnv(key); ok && v != "" {
		if b, err := strconv.ParseBool(v); err == nil {
			return b
		}
	}
	return def
}

// getDuration accepts either a duration string ("15m", "2h") or, when
// secondsForBareInt is true, a bare integer interpreted as seconds.
func getDuration(key string, def time.Duration, secondsForBareInt bool) time.Duration {
	v, ok := os.LookupEnv(key)
	if !ok || v == "" {
		return def
	}
	if d, err := time.ParseDuration(v); err == nil {
		return d
	}
	if secondsForBareInt {
		if n, err := strconv.Atoi(v); err == nil {
			return time.Duration(n) * time.Second
		}
	}
	return def
}

func splitCSV(s string) []string {
	if s == "" {
		return nil
	}
	parts := strings.Split(s, ",")
	out := parts[:0]
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p != "" {
			out = append(out, p)
		}
	}
	return out
}
