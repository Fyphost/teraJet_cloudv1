// Package handlers contains the Asynq HandlerFuncs for each task type.
package handlers

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/Fyphost/fyphost/backend/internal/app"
	"github.com/Fyphost/fyphost/backend/internal/queue"
	"github.com/hibiken/asynq"
)

// MediaSave downloads the chosen variant into permanent storage.
//
// Pseudocode (see docs/STORAGE.md §4 for the full state machine):
//   1. SELECT FOR UPDATE saved_media
//   2. flip state=downloading
//   3. open upstream HTTP GET (variant URL)
//   4. storage.Put(ctx, "media/<user>/<media>/<variant>.mp4", body)
//   5. flip state=ready, store bytes + sha256
//   6. update users.used_bytes
//   7. enqueue thumbnail:fetch
func MediaSave(d *app.Deps) asynq.HandlerFunc {
	return func(ctx context.Context, t *asynq.Task) error {
		var p queue.MediaSavePayload
		if err := json.Unmarshal(t.Payload(), &p); err != nil {
			return fmt.Errorf("media:save: bad payload: %w", err)
		}
		log := d.Logger.With().Str("task", t.Type()).
			Str("saved_id", p.SavedID.String()).Logger()
		log.Info().Msg("media:save not yet implemented")
		// TODO(fyphost): implement per docs/STORAGE.md §4.
		return nil
	}
}
