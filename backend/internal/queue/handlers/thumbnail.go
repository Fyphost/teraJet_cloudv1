package handlers

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/Fyphost/fyphost/backend/internal/app"
	"github.com/Fyphost/fyphost/backend/internal/queue"
	"github.com/hibiken/asynq"
)

// ThumbnailFetch downloads the upstream thumbnail and stores it locally.
//
// TODO(fyphost): implement.
//   1. load Media row to get upstream thumbnail_url
//   2. http.Get with our UA
//   3. storage.Put(ctx, "thumb/<media>.jpg", body, "image/jpeg")
//   4. INSERT INTO thumbnails (...)
func ThumbnailFetch(d *app.Deps) asynq.HandlerFunc {
	return func(ctx context.Context, t *asynq.Task) error {
		var p queue.ThumbnailFetchPayload
		if err := json.Unmarshal(t.Payload(), &p); err != nil {
			return fmt.Errorf("thumbnail:fetch: bad payload: %w", err)
		}
		d.Logger.Info().Str("media_id", p.MediaID.String()).
			Msg("thumbnail:fetch not yet implemented")
		return nil
	}
}
