package auth

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"math/big"
	"strings"
	"time"

	"github.com/redis/go-redis/v9"
	"golang.org/x/crypto/bcrypt"
)

// OTPPurpose distinguishes the OTP context (login vs email change).
type OTPPurpose string

const (
	OTPPurposeLogin       OTPPurpose = "login"
	OTPPurposeEmailChange OTPPurpose = "email_change"
)

// otpRecord is what we persist in Redis.
type otpRecord struct {
	CodeHash  string `json:"code_hash"`
	Attempts  int    `json:"attempts"`
	IP        string `json:"ip,omitempty"`
	UserAgent string `json:"ua,omitempty"`
	CreatedAt int64  `json:"created_at"`
}

// OTP wraps Redis-backed OTP issuance and verification.
type OTP struct {
	redis    *redis.Client
	ttl      time.Duration
	cooldown time.Duration
	length   int
}

// NewOTP constructs an OTP helper.
func NewOTP(r *redis.Client, ttl, cooldown time.Duration, length int) *OTP {
	return &OTP{redis: r, ttl: ttl, cooldown: cooldown, length: length}
}

// Issue creates a code, stores its bcrypt hash in Redis, and returns the
// plain code so the caller can email it. Enforces resend cooldown.
func (o *OTP) Issue(ctx context.Context, email string, purpose OTPPurpose, ip, ua string) (string, error) {
	email = normaliseEmail(email)

	cooldownKey := fmt.Sprintf("otp:cooldown:%s:%s", purpose, email)
	ok, err := o.redis.SetNX(ctx, cooldownKey, "1", o.cooldown).Result()
	if err != nil {
		return "", fmt.Errorf("otp: cooldown set: %w", err)
	}
	if !ok {
		return "", ErrOTPCooldown
	}

	code, err := generateNumericCode(o.length)
	if err != nil {
		return "", err
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(code), bcrypt.DefaultCost)
	if err != nil {
		return "", fmt.Errorf("otp: hash: %w", err)
	}

	rec := otpRecord{
		CodeHash:  string(hash),
		Attempts:  0,
		IP:        ip,
		UserAgent: ua,
		CreatedAt: time.Now().Unix(),
	}
	body, _ := json.Marshal(rec)

	key := otpKey(purpose, email)
	if err := o.redis.Set(ctx, key, body, o.ttl).Err(); err != nil {
		return "", fmt.Errorf("otp: store: %w", err)
	}
	return code, nil
}

// Verify checks a submitted code. On success the OTP is consumed (deleted).
// Returns ErrOTPInvalid for bad codes, ErrOTPExpired for missing keys,
// ErrOTPTooManyAttempts after the 5th wrong submit.
func (o *OTP) Verify(ctx context.Context, email string, purpose OTPPurpose, code string) error {
	email = normaliseEmail(email)
	key := otpKey(purpose, email)

	body, err := o.redis.Get(ctx, key).Bytes()
	if err != nil {
		if errors.Is(err, redis.Nil) {
			return ErrOTPExpired
		}
		return fmt.Errorf("otp: get: %w", err)
	}
	var rec otpRecord
	if err := json.Unmarshal(body, &rec); err != nil {
		// Treat corruption as expired and clear it.
		_ = o.redis.Del(ctx, key).Err()
		return ErrOTPExpired
	}
	if rec.Attempts >= 5 {
		_ = o.redis.Del(ctx, key).Err()
		return ErrOTPTooManyAttempts
	}
	if err := bcrypt.CompareHashAndPassword([]byte(rec.CodeHash), []byte(code)); err != nil {
		rec.Attempts++
		// Best-effort write-back; preserve original TTL.
		ttl, _ := o.redis.TTL(ctx, key).Result()
		if ttl <= 0 {
			ttl = time.Second
		}
		if nb, mErr := json.Marshal(rec); mErr == nil {
			_ = o.redis.Set(ctx, key, nb, ttl).Err()
		}
		return ErrOTPInvalid
	}

	// Consume.
	_ = o.redis.Del(ctx, key).Err()
	return nil
}

// Sentinels.
var (
	ErrOTPInvalid          = errors.New("otp: invalid code")
	ErrOTPExpired          = errors.New("otp: expired or missing")
	ErrOTPTooManyAttempts  = errors.New("otp: too many attempts")
	ErrOTPCooldown         = errors.New("otp: resend cooldown active")
)

// generateNumericCode returns a length-digit cryptographically random code.
func generateNumericCode(length int) (string, error) {
	max := big.NewInt(10)
	out := make([]byte, length)
	for i := 0; i < length; i++ {
		n, err := rand.Int(rand.Reader, max)
		if err != nil {
			return "", fmt.Errorf("otp: rand: %w", err)
		}
		out[i] = byte('0' + n.Int64())
	}
	return string(out), nil
}

func normaliseEmail(s string) string { return strings.ToLower(strings.TrimSpace(s)) }

func otpKey(p OTPPurpose, email string) string {
	return fmt.Sprintf("otp:%s:%s", p, email)
}
