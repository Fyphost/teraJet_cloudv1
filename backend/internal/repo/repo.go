// Package repo holds data-access types for each aggregate. Implementations
// use pgx directly; the shapes are sqlc-friendly so we can migrate to a
// generated layer when the call sites stabilise.
package repo

import (
	"github.com/jackc/pgx/v5/pgxpool"
)

// Repos bundles every repository so handlers and services can pull what
// they need from a single dependency.
type Repos struct {
	Users   *UserRepo
	Media   *MediaRepo
	Saved   *SavedMediaRepo
	Session *SessionRepo
}

// New builds a Repos given a connected pool.
func New(pool *pgxpool.Pool) *Repos {
	return &Repos{
		Users:   &UserRepo{pool: pool},
		Media:   &MediaRepo{pool: pool},
		Saved:   &SavedMediaRepo{pool: pool},
		Session: &SessionRepo{pool: pool},
	}
}
