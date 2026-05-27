# Fyphost — Queues

Library: [Asynq](https://github.com/hibiken/asynq), Redis-backed. We pick
Asynq over River because:

- pure Go, no DB-side moving parts (River is Postgres-backed).
- ships an admin UI (`asynq dash`) that is genuinely useful.
- handles retries, scheduled tasks, periodic tasks, DLQ.
- battle-tested at GitHub-scale (the original use site).

## 1. Queues and concurrency

| Queue       | Concurrency | Why                                              |
|-------------|-------------|--------------------------------------------------|
| `critical`  | 4           | OTP email send. Latency-sensitive, not heavy.    |
| `default`   | 4           | Save, thumbnail. Network/IO-bound.               |
| `low`       | 2           | Cleanups, integrity checks. Background only.     |

A single worker process handles all queues. Asynq's scheduler will pull
in priority order (`critical` > `default` > `low`).

## 2. Tasks

### `auth:email_otp`
Send the OTP code via SMTP.

```go
type EmailOTPPayload struct {
    Email   string
    Code    string  // 6 digits
    Purpose string  // "login" | "signup"
    IP      string
}
```

- Queue: `critical`
- Timeout: 30 s
- Retries: 3, exp backoff (1s, 5s, 30s)
- DLQ: yes — failed sends are visible in `asynq dash`

### `media:save`
Download a chosen variant into permanent storage.

```go
type MediaSavePayload struct {
    SavedID uuid.UUID
}
```

- Queue: `default`
- Timeout: 30 min (large videos)
- Retries: 5, exp backoff (15s, 1m, 5m, 30m, 2h)
- Idempotency: handler reads `saved_media.state`; if already `ready`,
  exits successfully without re-downloading.
- Side effects: updates `saved_media`, emits Redis progress, enqueues
  `thumbnail:fetch`.

### `thumbnail:fetch`
Download thumbnail for a media id.

```go
type ThumbnailFetchPayload struct {
    MediaID uuid.UUID
}
```

- Queue: `default`
- Timeout: 1 min
- Retries: 3
- Skips if `thumbnails` row already exists.

### `cleanup:tmp`  (cron, every 15 min)
Removes `tmp/*` older than 1 h.

### `cleanup:cache`  (cron, hourly)
LRU eviction of `cache_entries`.

### `cleanup:orphans`  (cron, daily)
Walks `media/` and moves files without a matching `saved_media` row to
`lost+found/`.

### `media:integrity`  (cron, daily)
Samples 1 % of `saved_media`, recomputes sha256, logs mismatches.

## 3. Producer API

```go
// internal/queue/enqueue.go
type Enqueuer struct{ client *asynq.Client }

func (e *Enqueuer) MediaSave(ctx context.Context, savedID uuid.UUID) error {
    payload, _ := json.Marshal(MediaSavePayload{SavedID: savedID})
    _, err := e.client.EnqueueContext(ctx,
        asynq.NewTask(TaskMediaSave, payload),
        asynq.Queue(QueueDefault),
        asynq.MaxRetry(5),
        asynq.Timeout(30*time.Minute),
        asynq.Retention(72*time.Hour), // keep result for inspection
    )
    return err
}
```

## 4. Consumer wiring

```go
// cmd/worker/main.go
mux := asynq.NewServeMux()
mux.HandleFunc(queue.TaskAuthEmailOTP,    handlers.AuthEmailOTP(deps))
mux.HandleFunc(queue.TaskMediaSave,       handlers.MediaSave(deps))
mux.HandleFunc(queue.TaskThumbnailFetch,  handlers.ThumbnailFetch(deps))
mux.HandleFunc(queue.TaskCleanupTmp,      handlers.CleanupTmp(deps))
mux.HandleFunc(queue.TaskCleanupCache,    handlers.CleanupCache(deps))
mux.HandleFunc(queue.TaskCleanupOrphans,  handlers.CleanupOrphans(deps))
mux.HandleFunc(queue.TaskMediaIntegrity,  handlers.MediaIntegrity(deps))

srv := asynq.NewServer(redisOpt, asynq.Config{
    Concurrency: 10,
    Queues: map[string]int{
        queue.QueueCritical: 4,
        queue.QueueDefault:  4,
        queue.QueueLow:      2,
    },
    StrictPriority: true,
    ErrorHandler:   asynq.ErrorHandlerFunc(observability.OnTaskError),
    Logger:         observability.AsynqLogger(),
})
```

## 5. Retry strategy

Default Asynq retry uses exponential backoff with jitter
(`base = 2^retry * baseInterval`). We override on a per-task basis when
the natural cadence differs (e.g. saves wait longer between retries
because upstream might be soft-rate-limited).

Permanent failures land in Asynq's archive. `media:save` failures also
flip `saved_media.state='failed'` so the UI can surface them.

## 6. Dead-letter handling

- `asynq dash` exposes archived tasks. Operator can re-enqueue or delete.
- For `media:save`, the operator has the option to "retry" via a UI button
  later — implementation is just `e.client.Enqueue` again with the same
  payload after resetting `saved_media.state='pending'`.

## 7. Observability

Every handler:

```go
func MediaSave(d *app.Deps) asynq.HandlerFunc {
    return func(ctx context.Context, t *asynq.Task) error {
        log := observability.LoggerFromCtx(ctx).With().
            Str("task", t.Type()).Logger()
        start := time.Now()
        err := mediaSaveImpl(ctx, d, t)
        d.Metrics.SaveJobDuration.Observe(time.Since(start).Seconds())
        if err != nil {
            d.Metrics.SaveJobFailures.Inc()
            log.Error().Err(err).Msg("save failed")
        }
        return err
    }
}
```

Counters: `save_jobs_total`, `save_job_failures_total`,
`save_job_duration_seconds`.

## 8. Periodic schedule

```go
scheduler := asynq.NewScheduler(redisOpt, &asynq.SchedulerOpts{Logger: ...})
scheduler.Register("@every 15m", asynq.NewTask(queue.TaskCleanupTmp,    nil), asynq.Queue(queue.QueueLow))
scheduler.Register("@hourly",    asynq.NewTask(queue.TaskCleanupCache,  nil), asynq.Queue(queue.QueueLow))
scheduler.Register("@daily",     asynq.NewTask(queue.TaskCleanupOrphans, nil), asynq.Queue(queue.QueueLow))
scheduler.Register("@daily",     asynq.NewTask(queue.TaskMediaIntegrity, nil), asynq.Queue(queue.QueueLow))
```

The scheduler runs inside the worker process. With multiple workers,
Asynq elects a single scheduler via Redis SETNX — no double-firing.
