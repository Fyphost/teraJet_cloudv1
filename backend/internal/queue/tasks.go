// Package queue defines Asynq task names, queue names, and payload shapes.
// Producers (api) and consumers (worker) both import this package so the
// contract stays in one place.
package queue

import (
	"context"
	"encoding/json"
	"time"

	"github.com/google/uuid"
	"github.com/hibiken/asynq"
)

// Queue names.
const (
	QueueCritical = "critical"
	QueueDefault  = "default"
	QueueLow      = "low"
)

// Task type strings.
const (
	TaskAuthEmailOTP     = "auth:email_otp"
	TaskMediaSave        = "media:save"
	TaskThumbnailFetch   = "thumbnail:fetch"
	TaskCleanupTmp       = "cleanup:tmp"
	TaskCleanupCache     = "cleanup:cache"
	TaskCleanupOrphans   = "cleanup:orphans"
	TaskMediaIntegrity   = "media:integrity"
)

// EmailOTPPayload is sent to the SMTP worker.
type EmailOTPPayload struct {
	Email   string `json:"email"`
	Code    string `json:"code"`
	Purpose string `json:"purpose"`
	IP      string `json:"ip,omitempty"`
}

// MediaSavePayload triggers the download into permanent storage.
type MediaSavePayload struct {
	SavedID uuid.UUID `json:"saved_id"`
}

// ThumbnailFetchPayload triggers thumbnail download for a media id.
type ThumbnailFetchPayload struct {
	MediaID uuid.UUID `json:"media_id"`
}

// Enqueuer is a thin wrapper around the Asynq client used by the api.
type Enqueuer struct{ client *asynq.Client }

// NewEnqueuer constructs an Enqueuer.
func NewEnqueuer(client *asynq.Client) *Enqueuer { return &Enqueuer{client: client} }

// Close releases the client's connections.
func (e *Enqueuer) Close() error { return e.client.Close() }

// EmailOTP enqueues an OTP delivery on the critical queue.
func (e *Enqueuer) EmailOTP(ctx context.Context, p EmailOTPPayload) error {
	body, _ := json.Marshal(p)
	_, err := e.client.EnqueueContext(ctx,
		asynq.NewTask(TaskAuthEmailOTP, body),
		asynq.Queue(QueueCritical),
		asynq.MaxRetry(3),
		asynq.Timeout(30*time.Second),
		asynq.Retention(24*time.Hour),
	)
	return err
}

// MediaSave enqueues a save job on the default queue.
func (e *Enqueuer) MediaSave(ctx context.Context, savedID uuid.UUID) error {
	body, _ := json.Marshal(MediaSavePayload{SavedID: savedID})
	_, err := e.client.EnqueueContext(ctx,
		asynq.NewTask(TaskMediaSave, body),
		asynq.Queue(QueueDefault),
		asynq.MaxRetry(5),
		asynq.Timeout(30*time.Minute),
		asynq.Retention(72*time.Hour),
	)
	return err
}

// ThumbnailFetch enqueues a thumbnail download.
func (e *Enqueuer) ThumbnailFetch(ctx context.Context, mediaID uuid.UUID) error {
	body, _ := json.Marshal(ThumbnailFetchPayload{MediaID: mediaID})
	_, err := e.client.EnqueueContext(ctx,
		asynq.NewTask(TaskThumbnailFetch, body),
		asynq.Queue(QueueDefault),
		asynq.MaxRetry(3),
		asynq.Timeout(60*time.Second),
		asynq.Retention(24*time.Hour),
	)
	return err
}
