package repo

import (
	"context"
	"errors"

	"github.com/Fyphost/fyphost/backend/internal/models"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// UserRepo handles users CRUD.
type UserRepo struct{ pool *pgxpool.Pool }

// ErrNotFound is returned when no row matches.
var ErrNotFound = errors.New("repo: not found")

// FindByEmail returns the user with this email or ErrNotFound.
func (r *UserRepo) FindByEmail(ctx context.Context, email string) (*models.User, error) {
	const q = `
        SELECT id, email, email_verified, COALESCE(display_name,''),
               COALESCE(avatar_url,''), quota_bytes, used_bytes,
               created_at, updated_at
        FROM users
        WHERE email = $1`
	row := r.pool.QueryRow(ctx, q, email)
	var u models.User
	err := row.Scan(&u.ID, &u.Email, &u.EmailVerified, &u.DisplayName,
		&u.AvatarURL, &u.QuotaBytes, &u.UsedBytes, &u.CreatedAt, &u.UpdatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return &u, nil
}

// FindByID returns a user or ErrNotFound.
func (r *UserRepo) FindByID(ctx context.Context, id uuid.UUID) (*models.User, error) {
	const q = `
        SELECT id, email, email_verified, COALESCE(display_name,''),
               COALESCE(avatar_url,''), quota_bytes, used_bytes,
               created_at, updated_at
        FROM users WHERE id = $1`
	var u models.User
	err := r.pool.QueryRow(ctx, q, id).Scan(
		&u.ID, &u.Email, &u.EmailVerified, &u.DisplayName,
		&u.AvatarURL, &u.QuotaBytes, &u.UsedBytes, &u.CreatedAt, &u.UpdatedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return &u, nil
}

// UpsertOnVerify creates or upgrades a user after a successful OTP login,
// flipping email_verified on first verification.
func (r *UserRepo) UpsertOnVerify(ctx context.Context, email string) (*models.User, error) {
	const q = `
        INSERT INTO users (email, email_verified)
        VALUES ($1, TRUE)
        ON CONFLICT (email)
        DO UPDATE SET email_verified = TRUE, updated_at = now()
        RETURNING id, email, email_verified, COALESCE(display_name,''),
                  COALESCE(avatar_url,''), quota_bytes, used_bytes,
                  created_at, updated_at`
	var u models.User
	err := r.pool.QueryRow(ctx, q, email).Scan(
		&u.ID, &u.Email, &u.EmailVerified, &u.DisplayName,
		&u.AvatarURL, &u.QuotaBytes, &u.UsedBytes, &u.CreatedAt, &u.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	return &u, nil
}
