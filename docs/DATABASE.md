# Fyphost — Database

PostgreSQL 16. Single database. UUID primary keys (`gen_random_uuid()`
from `pgcrypto`). All timestamps are `TIMESTAMPTZ` and default to
`now()`. All foreign keys are `ON DELETE CASCADE` unless noted.

## Tables

### `users`
Account record. Email-only sign-in (OTP). Password column reserved for
future optional credential auth.

| Column          | Type            | Notes                                  |
|-----------------|-----------------|----------------------------------------|
| `id`            | UUID PK         |                                        |
| `email`         | CITEXT UNIQUE   | lowercased                             |
| `email_verified`| BOOLEAN         | flips true on first OTP success        |
| `display_name`  | TEXT            | nullable                               |
| `avatar_url`    | TEXT            | nullable                               |
| `password_hash` | TEXT            | nullable, future use                   |
| `quota_bytes`   | BIGINT          | 0 = unlimited                          |
| `used_bytes`    | BIGINT          | maintained by save worker              |
| `created_at`    | TIMESTAMPTZ     |                                        |
| `updated_at`    | TIMESTAMPTZ     |                                        |

Indexes: `users_email_idx` UNIQUE, `users_created_at_idx`.

### `otp_codes`
Short-lived email OTPs. Stored in Redis primarily; this table is the
**audit trail** (who requested, when, success/fail). Redis is source of
truth for verification.

| Column        | Type        | Notes                              |
|---------------|-------------|------------------------------------|
| `id`          | UUID PK     |                                    |
| `email`       | CITEXT      |                                    |
| `purpose`     | TEXT        | `login`, `signup`, `email_change`  |
| `code_hash`   | TEXT        | bcrypt of code (defence in depth)  |
| `attempts`    | INT         | bumped on wrong submit             |
| `consumed_at` | TIMESTAMPTZ | NULL until verified                |
| `expires_at`  | TIMESTAMPTZ |                                    |
| `created_at`  | TIMESTAMPTZ |                                    |
| `ip`          | INET        |                                    |
| `user_agent`  | TEXT        |                                    |

Indexes: `(email, created_at desc)`, `(expires_at)` for sweep.

### `refresh_tokens`
Server-side refresh token registry. Rotated on use. Revocable.

| Column       | Type        | Notes                                |
|--------------|-------------|--------------------------------------|
| `id`         | UUID PK     |                                      |
| `user_id`    | UUID FK     | → users                              |
| `token_hash` | TEXT UNIQUE | sha256 of raw token                  |
| `family_id`  | UUID        | rotation family; revoke whole family |
| `expires_at` | TIMESTAMPTZ |                                      |
| `revoked_at` | TIMESTAMPTZ |                                      |
| `ip`         | INET        |                                      |
| `user_agent` | TEXT        |                                      |
| `created_at` | TIMESTAMPTZ |                                      |

Indexes: UNIQUE(`token_hash`), `(user_id)`, `(family_id)`.

### `media`
Normalised representation of a piece of media we've ingested. One row
per *upstream URL*, deduped via `source_url_hash`.

| Column            | Type        | Notes                                |
|-------------------|-------------|--------------------------------------|
| `id`              | UUID PK     |                                      |
| `source`          | TEXT        | `terabox` for now                    |
| `source_url`      | TEXT        | original pasted URL                  |
| `source_url_hash` | BYTEA UNIQUE| sha256(source_url)                   |
| `name`            | TEXT        |                                      |
| `size_bytes`      | BIGINT      | best-effort, may be 0                |
| `thumbnail_url`   | TEXT        | upstream thumbnail (used for ingest) |
| `mime`            | TEXT        | `video/mp4` etc.                     |
| `default_quality` | TEXT        | `720p` etc.                          |
| `extracted_at`    | TIMESTAMPTZ | last successful extractor call       |
| `extractor_meta`  | JSONB       | full normalised extractor response   |
| `created_at`      | TIMESTAMPTZ |                                      |
| `updated_at`      | TIMESTAMPTZ |                                      |

Indexes: UNIQUE(`source_url_hash`), `(extracted_at)`.

### `media_variants`
A specific quality variant of a media item. Multiple per `media`.

| Column          | Type        | Notes                                |
|-----------------|-------------|--------------------------------------|
| `id`            | UUID PK     |                                      |
| `media_id`      | UUID FK     | → media                              |
| `quality`       | TEXT        | `360p`, `480p`, `720p`, `1080p`, ... |
| `kind`          | TEXT        | `hls`, `mp4`                         |
| `upstream_url`  | TEXT        | m3u8 master or direct mp4            |
| `bytes`         | BIGINT      | nullable, optional                   |
| `created_at`    | TIMESTAMPTZ |                                      |

Indexes: UNIQUE(`media_id`, `quality`, `kind`).

### `saved_media`
The user's library. One row per (user, media, quality) save action.

| Column           | Type        | Notes                                  |
|------------------|-------------|----------------------------------------|
| `id`             | UUID PK     |                                        |
| `user_id`        | UUID FK     |                                        |
| `media_id`       | UUID FK     |                                        |
| `variant_id`     | UUID FK     | which quality the user picked          |
| `state`          | TEXT        | `pending|downloading|ready|failed`     |
| `storage_path`   | TEXT        | path inside storage root, NULL until ready |
| `bytes`          | BIGINT      | filled by worker                       |
| `sha256`         | BYTEA       | filled by worker                       |
| `error_message`  | TEXT        | populated when state=failed            |
| `progress_pct`   | SMALLINT    | 0–100 best-effort                      |
| `enqueued_at`    | TIMESTAMPTZ |                                        |
| `started_at`     | TIMESTAMPTZ |                                        |
| `completed_at`   | TIMESTAMPTZ |                                        |
| `last_played_at` | TIMESTAMPTZ |                                        |

Indexes: `(user_id, completed_at desc)`, `(state)`.

Constraint: UNIQUE(`user_id`, `media_id`, `variant_id`) — re-saving the
same variant is a no-op (returns the existing row).

### `thumbnails`
Locally stored thumbnails for saved media (or for any media we want to
host).

| Column         | Type        | Notes                                |
|----------------|-------------|--------------------------------------|
| `id`           | UUID PK     |                                      |
| `media_id`     | UUID FK     |                                      |
| `storage_path` | TEXT        |                                      |
| `width`        | INT         |                                      |
| `height`       | INT         |                                      |
| `bytes`        | INT         |                                      |
| `created_at`   | TIMESTAMPTZ |                                      |

Indexes: UNIQUE(`media_id`).

### `cache_entries`
Reserved for hot-cache eviction (HLS segment cache). Tracked here so
LRU eviction can run as a SQL job.

| Column         | Type        | Notes                            |
|----------------|-------------|----------------------------------|
| `id`           | UUID PK     |                                  |
| `cache_key`    | TEXT UNIQUE | sha1 of upstream URL             |
| `storage_path` | TEXT        |                                  |
| `bytes`        | BIGINT      |                                  |
| `last_hit_at`  | TIMESTAMPTZ |                                  |
| `hit_count`    | BIGINT      |                                  |
| `expires_at`   | TIMESTAMPTZ |                                  |
| `created_at`   | TIMESTAMPTZ |                                  |

Indexes: `(last_hit_at)`, `(expires_at)`.

### `stream_sessions`
Issued stream tokens, mostly mirrored to Redis with a TTL. The PG row
is for audit and rate-limit metadata.

| Column        | Type        | Notes                              |
|---------------|-------------|------------------------------------|
| `id`          | UUID PK     |                                    |
| `user_id`     | UUID FK     | nullable for guest streams         |
| `media_id`    | UUID FK     |                                    |
| `variant_id`  | UUID FK     |                                    |
| `token_hash`  | BYTEA UNIQUE| sha256 of issued token             |
| `purpose`     | TEXT        | `stream`, `download_proxy`         |
| `expires_at`  | TIMESTAMPTZ |                                    |
| `created_at`  | TIMESTAMPTZ |                                    |
| `revoked_at`  | TIMESTAMPTZ |                                    |

Indexes: UNIQUE(`token_hash`), `(expires_at)`.

### `share_links`
Public, shareable links to a saved media item. Optional, off by default.

| Column         | Type        | Notes                              |
|----------------|-------------|------------------------------------|
| `id`           | UUID PK     |                                    |
| `saved_id`     | UUID FK     |                                    |
| `slug`         | TEXT UNIQUE | short id used in URL               |
| `password_hash`| TEXT        | nullable                           |
| `expires_at`   | TIMESTAMPTZ | nullable                           |
| `created_at`   | TIMESTAMPTZ |                                    |
| `revoked_at`   | TIMESTAMPTZ |                                    |

### `playback_history`
Per-user playback events for a "Continue watching" row later.

| Column         | Type        | Notes                              |
|----------------|-------------|------------------------------------|
| `id`           | UUID PK     |                                    |
| `user_id`      | UUID FK     |                                    |
| `saved_id`     | UUID FK     |                                    |
| `position_sec` | INT         |                                    |
| `duration_sec` | INT         |                                    |
| `played_at`    | TIMESTAMPTZ |                                    |

Indexes: `(user_id, played_at desc)`.

### `queue_jobs`
Mirror of important Asynq tasks for human inspection. Asynq itself owns
queue state in Redis; this is a denormalised audit log written by the
task handler on enter/exit. Optional.

| Column         | Type        | Notes                              |
|----------------|-------------|------------------------------------|
| `id`           | UUID PK     |                                    |
| `task_type`    | TEXT        | `media:save`, ...                  |
| `payload`      | JSONB       |                                    |
| `state`        | TEXT        | `running|done|failed`              |
| `error`        | TEXT        |                                    |
| `attempts`     | INT         |                                    |
| `started_at`   | TIMESTAMPTZ |                                    |
| `finished_at`  | TIMESTAMPTZ |                                    |

## Migration strategy

- Numbered SQL files: `000N_xxx.up.sql` / `.down.sql`.
- Applied via `migrate` (golang-migrate/migrate). Wrapped by `make migrate`.
- Forward-only in production; never edit a released up file.

## Why `pgx` repos instead of an ORM

- We have small, well-known queries.
- We want predictable SQL and `EXPLAIN`-able plans for streaming-adjacent
  hot paths.
- Easy to migrate to `sqlc` later — the repo layer is already shaped like
  sqlc-generated code.
