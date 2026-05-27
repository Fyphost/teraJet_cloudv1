# Fyphost — Storage

## 1. Goals

- Predictable: one root directory, one obvious layout.
- Cheap migration: today local NVMe, tomorrow S3 / R2 / B2, with no
  schema or handler changes.
- Streaming-friendly: range-able local files, no proprietary formats.
- Cleanup-friendly: every byte on disk is owned by a DB row.

## 2. Interface

```go
// internal/storage/storage.go
type Storage interface {
    // Put streams `r` to the backend at `key` and returns the number of
    // bytes written and the sha256 of the content.
    Put(ctx context.Context, key string, r io.Reader, contentType string) (PutResult, error)

    // Open returns a ReadSeekCloser. For S3 we wrap a presigned-GET +
    // ranged reads; for local it's *os.File.
    Open(ctx context.Context, key string) (ReadSeekCloser, error)

    Stat(ctx context.Context, key string) (Stat, error)
    Delete(ctx context.Context, key string) error
    URL(ctx context.Context, key string, ttl time.Duration) (string, error) // optional
}

type PutResult struct {
    Bytes  int64
    SHA256 [32]byte
}

type Stat struct {
    Bytes   int64
    ModTime time.Time
}

type ReadSeekCloser interface {
    io.Reader
    io.Seeker
    io.Closer
}
```

`URL` returns a presigned URL for backends that support it (S3); local
returns an empty string and `ErrUnsupported`. Handlers must therefore
fall back to `Open` + `http.ServeContent` for local streaming.

## 3. Local layout

`STORAGE_ROOT=/var/lib/fyphost/storage` (production) or
`./backend/storage/` (dev).

```
{root}/
├── media/
│   └── {user_id}/
│       └── {media_id}/
│           └── {variant_id}.mp4         ← saved media variant
├── thumb/
│   └── {media_id}.jpg                   ← downloaded thumbnail
├── cache/
│   └── {sha1(upstream_url)[:2]}/{sha1(upstream_url)}.bin
├── tmp/
│   └── {save_job_id}/                   ← in-flight; renamed on success
└── lost+found/                          ← orphans found by reaper
```

Properties:

- File names contain only IDs we control. No user input on disk.
- Saves happen in `tmp/{job_id}/{variant_id}.mp4.partial`. On success
  we `fsync` then `os.Rename` into `media/...`. Rename within the same
  filesystem is atomic.
- Thumbnails are flat under `thumb/`; one per media id.
- The cache prefix uses a 2-char shard to avoid huge directories on
  legacy filesystems (less critical on modern ext4/xfs but cheap).

## 4. Save workflow (write path)

```
worker: media:save({saved_id})
  1. SELECT FOR UPDATE saved_media WHERE id = $1
     → must be state=pending, else exit (idempotent)
  2. UPDATE saved_media SET state='downloading', started_at=now()
  3. resolve upstream URL via media_variants
  4. open upstream HTTP GET (range probe optional)
  5. tmpPath = tmp/{job}/{variant}.mp4.partial
     storage.Put(ctx, tmpPath, resp.Body, "video/mp4")
       - writes in 1 MiB chunks
       - hashes inline (sha256)
       - tracks bytes for progress
       - emits progress every N MiB → Redis key
         `save:progress:{saved_id}` with TTL 5m
  6. final = media/{user}/{media}/{variant}.mp4
     storage.Rename(tmpPath, final)
  7. UPDATE saved_media SET state='ready', storage_path=final,
                            bytes=N, sha256=S, completed_at=now()
  8. UPDATE users SET used_bytes = used_bytes + N
  9. enqueue thumbnail:fetch (if not already stored)
  10. on any error:
        UPDATE saved_media SET state='failed', error_message=...
        rm -rf tmp/{job}
        Asynq retries with backoff (max 5)
```

Quota check happens at step 1 before flipping to `downloading`. If the
upstream `Content-Length` is known and would exceed remaining quota, we
fail fast with `quota_exceeded`.

## 5. Read path

| Caller                          | Method                       |
|---------------------------------|------------------------------|
| `GET /media/:id/stream`         | `Open` + `http.ServeContent` |
| `GET /media/:id/download`       | `Open` + `ServeContent` w/ `Content-Disposition: attachment` |
| `GET /thumbnails/:media_id.jpg` | `Open` + `ServeContent` (long max-age) |

For S3, `URL(...)` returns a presigned URL and the handler 302s. For
local, we always do passthrough — keeps auth + observability central.

## 6. Cleanup workflows

Three janitors run periodically (Asynq cron):

| Task                  | Interval | What                                                     |
|-----------------------|----------|----------------------------------------------------------|
| `cleanup:tmp`         | 15 min   | rm -rf `tmp/*` older than 1 h                            |
| `cleanup:cache`       | 1 h      | LRU evict `cache_entries` until `cache_bytes` < soft cap |
| `media:integrity`     | 24 h     | sample 1 % of `saved_media`, recompute sha256, alert mismatch |
| `cleanup:orphans`     | 7 d      | walk `media/`; any file without a `saved_media` row → `lost+found/` |

`cleanup:cache` is mostly a placeholder for the hot-cache feature; it's
safe to ship without that feature on day one.

## 7. Quotas and overflow

- Per-user soft quota: `users.quota_bytes`. 0 = unlimited.
- Global cache cap: `CACHE_SOFT_CAP_BYTES`, default 20 GiB.
- When a save would exceed the user quota: 402-ish `quota_exceeded`
  response from `POST /library/save` (we check before enqueuing).

## 8. Migration to S3 / R2 / B2

The interface above is already S3-shaped (it has `URL`). Steps:

1. Implement `internal/storage/s3.go` using `aws-sdk-go-v2`.
2. Set `STORAGE_BACKEND=s3` and provide creds.
3. Backfill: a one-shot tool walks `media/` and uploads each file,
   updating `saved_media.storage_path` to its new key.
4. Switch over with a feature flag per route: writes go to S3, reads
   try S3 then fall back to local until backfill completes.
5. Remove local fallback after verification.

The DB schema does not change. `storage_path` is opaque to the handler
layer; only the backend interprets it.

## 9. Why not just stream from upstream forever

- Upstream URLs expire / get rate-limited.
- We can't add CDN caching on upstream URLs we don't control.
- Saved media must work without upstream cooperation (the whole point
  of Fyphost).
- Permanent storage de-risks future upstream provider takedowns.
