// Package storage abstracts persistent media storage. Local NVMe is the
// default backend; the interface is shaped so an S3 (R2/B2) backend can
// drop in later without touching handlers.
package storage

import (
	"context"
	"errors"
	"io"
	"time"
)

// ErrNotFound is returned by Open/Stat/Delete when the key doesn't exist.
var ErrNotFound = errors.New("storage: not found")

// ErrUnsupported is returned by URL on backends that cannot presign.
var ErrUnsupported = errors.New("storage: operation not supported")

// PutResult summarises a successful write.
type PutResult struct {
	Bytes  int64
	SHA256 [32]byte
}

// Stat is the metadata returned by Stat.
type Stat struct {
	Bytes   int64
	ModTime time.Time
}

// ReadSeekCloser is the read-side primitive used for ranged streaming.
type ReadSeekCloser interface {
	io.Reader
	io.Seeker
	io.Closer
}

// Storage is the persistence interface. All methods are safe for
// concurrent use.
type Storage interface {
	// Put streams r to backend storage at key, returning bytes and sha256.
	// Implementations should write to a tmp location and atomically
	// promote on success.
	Put(ctx context.Context, key string, r io.Reader, contentType string) (PutResult, error)

	// Open returns a read+seek handle suitable for http.ServeContent.
	Open(ctx context.Context, key string) (ReadSeekCloser, error)

	// Stat returns metadata for key.
	Stat(ctx context.Context, key string) (Stat, error)

	// Delete removes key. Missing keys are not an error.
	Delete(ctx context.Context, key string) error

	// URL returns a presigned URL where supported, else ErrUnsupported.
	URL(ctx context.Context, key string, ttl time.Duration) (string, error)
}
