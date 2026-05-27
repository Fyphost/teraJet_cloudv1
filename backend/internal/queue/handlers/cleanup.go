package handlers

import (
	"context"

	"github.com/Fyphost/fyphost/backend/internal/app"
	"github.com/hibiken/asynq"
)

// CleanupTmp removes /tmp residue older than 1h.
//
// TODO(fyphost): walk filepath.Join(StorageRoot, "tmp"); rm dirs older than 1h.
func CleanupTmp(d *app.Deps) asynq.HandlerFunc {
	return func(ctx context.Context, t *asynq.Task) error {
		d.Logger.Debug().Msg("cleanup:tmp tick")
		return nil
	}
}

// CleanupCache evicts the hot HLS segment cache by LRU order.
//
// TODO(fyphost): SELECT cache_entries ORDER BY last_hit_at ASC; delete file + row.
func CleanupCache(d *app.Deps) asynq.HandlerFunc {
	return func(ctx context.Context, t *asynq.Task) error {
		d.Logger.Debug().Msg("cleanup:cache tick")
		return nil
	}
}

// CleanupOrphans walks media/ and quarantines files without a saved_media row.
//
// TODO(fyphost): implement; move to lost+found/.
func CleanupOrphans(d *app.Deps) asynq.HandlerFunc {
	return func(ctx context.Context, t *asynq.Task) error {
		d.Logger.Debug().Msg("cleanup:orphans tick")
		return nil
	}
}

// MediaIntegrity samples 1% of saved_media and re-hashes them.
//
// TODO(fyphost): implement; alert on sha256 mismatches.
func MediaIntegrity(d *app.Deps) asynq.HandlerFunc {
	return func(ctx context.Context, t *asynq.Task) error {
		d.Logger.Debug().Msg("media:integrity tick")
		return nil
	}
}
