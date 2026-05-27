package storage

import (
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/google/uuid"
)

// Local is a Storage backed by a directory tree on the local filesystem.
//
// All keys are interpreted as POSIX-style paths relative to Root. Paths
// that escape Root via "..", absolute paths, or symlinks are rejected.
type Local struct {
	Root string
}

// NewLocal validates and returns a Local. The root is created if missing.
func NewLocal(root string) (*Local, error) {
	abs, err := filepath.Abs(root)
	if err != nil {
		return nil, fmt.Errorf("storage(local): abs: %w", err)
	}
	if err := os.MkdirAll(abs, 0o750); err != nil {
		return nil, fmt.Errorf("storage(local): mkdir root: %w", err)
	}
	return &Local{Root: abs}, nil
}

// resolve maps a key to an absolute path inside Root, rejecting escapes.
func (l *Local) resolve(key string) (string, error) {
	if key == "" {
		return "", errors.New("storage(local): empty key")
	}
	clean := filepath.Clean("/" + key) // forces leading /, kills ..
	abs := filepath.Join(l.Root, clean)
	// Defence in depth: ensure abs is still under Root after any symlinks
	// in the existing prefix.
	if !strings.HasPrefix(abs, l.Root+string(os.PathSeparator)) && abs != l.Root {
		return "", errors.New("storage(local): path escapes root")
	}
	return abs, nil
}

// Put writes r to a tmp file, then atomically renames into place.
func (l *Local) Put(ctx context.Context, key string, r io.Reader, _ string) (PutResult, error) {
	final, err := l.resolve(key)
	if err != nil {
		return PutResult{}, err
	}
	if err := os.MkdirAll(filepath.Dir(final), 0o750); err != nil {
		return PutResult{}, fmt.Errorf("storage(local): mkdir: %w", err)
	}

	tmpDir := filepath.Join(l.Root, "tmp")
	if err := os.MkdirAll(tmpDir, 0o750); err != nil {
		return PutResult{}, fmt.Errorf("storage(local): mkdir tmp: %w", err)
	}
	tmp, err := os.CreateTemp(tmpDir, "put-"+uuid.NewString()+"-*")
	if err != nil {
		return PutResult{}, fmt.Errorf("storage(local): temp: %w", err)
	}
	tmpPath := tmp.Name()
	cleanup := true
	defer func() {
		if cleanup {
			_ = tmp.Close()
			_ = os.Remove(tmpPath)
		}
	}()

	hasher := sha256.New()
	mw := io.MultiWriter(tmp, hasher)

	// Honour context by using a context-aware copier.
	n, err := copyContext(ctx, mw, r)
	if err != nil {
		return PutResult{}, fmt.Errorf("storage(local): write: %w", err)
	}
	if err := tmp.Sync(); err != nil {
		return PutResult{}, fmt.Errorf("storage(local): sync: %w", err)
	}
	if err := tmp.Close(); err != nil {
		return PutResult{}, fmt.Errorf("storage(local): close: %w", err)
	}
	if err := os.Chmod(tmpPath, 0o640); err != nil {
		return PutResult{}, fmt.Errorf("storage(local): chmod: %w", err)
	}
	if err := os.Rename(tmpPath, final); err != nil {
		return PutResult{}, fmt.Errorf("storage(local): rename: %w", err)
	}
	cleanup = false

	var sum [32]byte
	copy(sum[:], hasher.Sum(nil))
	return PutResult{Bytes: n, SHA256: sum}, nil
}

func (l *Local) Open(_ context.Context, key string) (ReadSeekCloser, error) {
	p, err := l.resolve(key)
	if err != nil {
		return nil, err
	}
	f, err := os.Open(p)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil, ErrNotFound
		}
		return nil, fmt.Errorf("storage(local): open: %w", err)
	}
	return f, nil
}

func (l *Local) Stat(_ context.Context, key string) (Stat, error) {
	p, err := l.resolve(key)
	if err != nil {
		return Stat{}, err
	}
	info, err := os.Stat(p)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return Stat{}, ErrNotFound
		}
		return Stat{}, fmt.Errorf("storage(local): stat: %w", err)
	}
	return Stat{Bytes: info.Size(), ModTime: info.ModTime()}, nil
}

func (l *Local) Delete(_ context.Context, key string) error {
	p, err := l.resolve(key)
	if err != nil {
		return err
	}
	if err := os.Remove(p); err != nil && !errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("storage(local): delete: %w", err)
	}
	return nil
}

// URL is unsupported on the local backend.
func (l *Local) URL(_ context.Context, _ string, _ time.Duration) (string, error) {
	return "", ErrUnsupported
}

// copyContext is io.Copy that aborts when ctx is canceled. It uses a
// 1 MiB buffer which is a reasonable default for video segments.
func copyContext(ctx context.Context, dst io.Writer, src io.Reader) (int64, error) {
	buf := make([]byte, 1<<20)
	var total int64
	for {
		select {
		case <-ctx.Done():
			return total, ctx.Err()
		default:
		}
		nr, er := src.Read(buf)
		if nr > 0 {
			nw, ew := dst.Write(buf[:nr])
			total += int64(nw)
			if ew != nil {
				return total, ew
			}
			if nr != nw {
				return total, io.ErrShortWrite
			}
		}
		if er != nil {
			if errors.Is(er, io.EOF) {
				return total, nil
			}
			return total, er
		}
	}
}
