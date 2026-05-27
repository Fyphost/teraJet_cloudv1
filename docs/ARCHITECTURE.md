# Fyphost — Architecture

> Read this first. Everything else in `docs/` drills into a subsystem
> referenced here.

## 1. Product in one paragraph

A user pastes a TeraBox URL. Fyphost calls the existing extractor worker
(`https://throbbing-disk-7a68.ftcweb.workers.dev`), normalises the
response, and returns a media descriptor with a thumbnail, a list of
quality-tagged HLS manifests, and a direct MP4 download URL. The user can
stream any quality immediately through Fyphost's streaming proxy. If they
hit "Save", a background worker downloads the chosen quality variant into
local NVMe storage and registers it in the user's permanent library. The
saved media is then served from local storage, range-aware, with no
upstream dependency.

## 2. Architectural style

**Scalable modular monolith.** Two long-running Go processes:

- `fyphost-api` — Fiber HTTP server. All synchronous request/response.
- `fyphost-worker` — Asynq worker. All slow / retryable work.

They share Postgres, Redis, and a local storage root. Adding a third
process only happens when a real bottleneck appears (e.g. a dedicated
streaming edge node). No microservices. No service mesh. No event bus.

```
                    ┌──────────────┐
   browser ───────► │   nginx      │
                    │  (TLS, CDN)  │
                    └──────┬───────┘
                           │
                  ┌────────┴────────┐
                  │  fyphost-api    │  Fiber
                  │  (stateless)    │
                  └─┬────┬────┬─────┘
                    │    │    │
        ┌───────────┘    │    └───────────┐
        ▼                ▼                ▼
   ┌─────────┐     ┌─────────┐      ┌────────────┐
   │ Postgres│     │  Redis  │ ◄──► │ Asynq      │
   │ (state) │     │(cache,  │      │ worker     │
   │         │     │ otp,    │      │ (saves,    │
   │         │     │ queues) │      │ thumbs,    │
   └─────────┘     └─────────┘      │ cleanup)   │
                                    └─────┬──────┘
                                          │
                                          ▼
                                   ┌──────────────┐
                                   │ local NVMe   │
                                   │ storage root │
                                   │ (S3-ready)   │
                                   └──────────────┘
                       extractor worker (existing)
                       ◄──────── api / worker pull from here
```

## 3. Subsystems

| Subsystem        | Owner code path                  | Doc                       |
|------------------|----------------------------------|---------------------------|
| Config / boot    | `backend/internal/config`        | this doc §11              |
| Auth (OTP + JWT) | `backend/internal/auth`          | [`AUTH.md`](AUTH.md)      |
| Ingest           | `backend/internal/services/ingest`, `backend/internal/extractor` | [`API.md`](API.md) |
| Streaming        | `backend/internal/streaming`     | [`STREAMING.md`](STREAMING.md) |
| Save & library   | `backend/internal/services/library`, `backend/internal/queue` | [`QUEUES.md`](QUEUES.md) |
| Storage          | `backend/internal/storage`       | [`STORAGE.md`](STORAGE.md) |
| Signed URLs      | `backend/internal/signer`        | [`SECURITY.md`](SECURITY.md) |
| Persistence      | `backend/internal/repo`, `backend/migrations` | [`DATABASE.md`](DATABASE.md) |
| Observability    | `backend/internal/observability` | this doc §10              |
| Frontend         | `frontend/`                      | this doc §6–7             |
| Deployment       | `deploy/`                        | [`DEPLOYMENT.md`](DEPLOYMENT.md) |

## 4. Request lifecycles

### 4.1 Ingest (paste URL → preview)

```
POST /api/v1/ingest { url }
  └► IngestService.Resolve(ctx, url)
       ├─ hash(url) → look up existing Media row in PG
       │    └─ if fresh (< TTL_INGEST_REUSE), return it
       ├─ else call extractor worker (with timeout + retry)
       ├─ normalise into models.Media + []MediaVariant
       ├─ upsert Media + variants in PG
       └─ return MediaDescriptor with signed stream tokens
```

Latency target: p95 < 1500 ms cold, < 80 ms warm (DB hit).

### 4.2 Stream (HLS upstream)

```
GET /api/v1/stream/:token/master.m3u8
  └► verify HMAC token (signer)
       ├─ load StreamSession from Redis (token → variant URL)
       ├─ fetch upstream m3u8
       ├─ rewrite segment URIs to /api/v1/stream/:token/seg?u=<signed>
       └─ pipe back

GET /api/v1/stream/:token/seg?u=...
  └► verify token + segment-url HMAC
       ├─ open upstream segment with HTTP range pass-through
       └─ io.Copy to client (no buffering full body)
```

### 4.3 Save (selective quality)

```
POST /api/v1/library/save { media_id, quality }
  └► LibraryService.QueueSave
       ├─ insert SavedMedia row (state=PENDING)
       ├─ enqueue asynq task "media:save" payload {saved_id}
       └─ 202 Accepted

worker: media:save
  └► SaveHandler.Handle
       ├─ mark SavedMedia state=DOWNLOADING
       ├─ open upstream variant URL (range-able)
       ├─ stream-write to storage.Put(path) (chunked, fsync at end)
       ├─ compute size + sha256 inline
       ├─ enqueue "thumbnail:fetch" task
       ├─ mark state=READY, set bytes, sha
       └─ on failure: state=FAILED, scheduled retry (exp backoff)
```

### 4.4 Stream from library (post-save)

```
GET /api/v1/media/:id/stream  (auth required, ownership check)
  └► load SavedMedia, resolve local path via storage.Resolve
       └─ http.ServeContent (handles range, ETag, modtime)
```

### 4.5 Download

Two distinct flows, deliberately:

- `/api/v1/ingest/download/:token` — upstream relay. Streams the upstream
  MP4 through Fyphost using `io.Copy` with `Content-Disposition`. No
  storage touched. Token is short-lived. This is the "TeraBox downloader
  page" download button.

- `/api/v1/media/:id/download` — local file. `http.ServeContent` from
  storage. Range-safe, resume-safe, no upstream dependency. This is the
  "library page" download button.

## 5. Backend folder layout

```
backend/
├── cmd/
│   ├── api/main.go         # boots Fiber, wires deps, mounts routes
│   └── worker/main.go      # boots Asynq server, registers handlers
├── internal/
│   ├── app/                # dependency container (DB, Redis, services)
│   ├── config/             # env loading (godotenv + envconfig style)
│   ├── database/           # pgxpool + migrate runner
│   ├── redisx/             # *redis.Client factory
│   ├── auth/
│   │   ├── otp.go          # generate, store, verify OTP via Redis
│   │   ├── jwt.go          # sign/verify access tokens
│   │   ├── session.go      # refresh tokens, rotation
│   │   └── smtp.go         # send OTP email
│   ├── extractor/          # client for the existing TeraBox worker
│   ├── handlers/
│   │   ├── auth.go         # /auth/otp/request, /auth/otp/verify, /auth/refresh, /auth/logout
│   │   ├── ingest.go       # /ingest, /ingest/download/:token
│   │   ├── library.go      # /library, /library/save, /media/:id, /media/:id/delete
│   │   ├── stream.go       # /stream/:token/* and /media/:id/stream
│   │   └── thumbnail.go    # /thumbnails/:id
│   ├── middleware/
│   │   ├── auth.go         # extracts session from cookie/bearer
│   │   ├── ratelimit.go    # token-bucket via Redis
│   │   ├── requestid.go
│   │   └── logger.go
│   ├── models/             # Media, MediaVariant, SavedMedia, User, ...
│   ├── queue/
│   │   ├── tasks.go        # task type constants + payload structs
│   │   ├── enqueue.go      # producer helpers
│   │   └── handlers/       # save.go, thumbnail.go, cleanup.go, integrity.go
│   ├── repo/               # one file per aggregate
│   ├── services/
│   │   ├── ingest/         # extractor → models, caching
│   │   ├── library/        # save orchestration, list, delete
│   │   ├── thumbnail/      # download + serve
│   │   └── stream/         # token issue, manifest rewrite glue
│   ├── storage/
│   │   ├── storage.go      # interface { Put, Open, Stat, Delete, Resolve }
│   │   ├── local.go        # local NVMe impl
│   │   └── s3.go           # placeholder, not wired
│   ├── streaming/
│   │   ├── manifest.go     # m3u8 rewrite
│   │   ├── proxy.go        # range-aware reverse proxy
│   │   └── serve.go        # local file streamer
│   ├── signer/             # HMAC-SHA256 short-lived tokens
│   └── observability/
│       ├── logger.go       # zerolog setup
│       └── metrics.go      # prom registry (optional)
├── migrations/             # 0001_init.up.sql, ...
├── go.mod
├── .env.example
└── Makefile
```

## 6. Frontend architecture

Nuxt 3 with TypeScript, Tailwind, Pinia, and `hls.js`. Rendered as a
**SPA-first** Nuxt app (`ssr: false`) because:

- the experience is heavily authenticated and player-driven,
- SSR adds latency for an authenticated dashboard,
- it keeps deployment to a single static bundle behind nginx.

Nuxt is still preferred over plain Vite for: file-based routing,
auto-imports, layouts, and `useFetch`/runtime config.

### 6.1 Page tree

| Route                    | Layout   | Purpose                                  |
|--------------------------|----------|------------------------------------------|
| `/`                      | default  | Dashboard: paste URL, recents, recommend |
| `/login`                 | auth     | Email → OTP → session                    |
| `/library`               | default  | Drive-style grid of saved media          |
| `/media/[id]`            | default  | Saved media player + metadata + delete   |
| `/stream/[token]`        | default  | Upstream preview player + Save modal     |
| `/search`                | default  | Search saved library                     |

### 6.2 Component hierarchy

```
layouts/default.vue
└─ <TopBar>
└─ <Sidebar />        (desktop)
└─ <MobileNav />      (mobile bottom nav)
└─ <NuxtPage />

pages/index.vue
└─ <UrlInput @analyze="..." />
└─ <MediaGrid title="Recents" :items="recents" />

pages/stream/[token].vue
└─ <HlsPlayer :src="masterUrl" :qualities="qs" />
└─ <QualityPickerModal v-model="open" @save="..." />

pages/library/index.vue
└─ <SearchBar />
└─ <MediaGrid :items="library">
     └─ <MediaCard>
          └─ <QualityBadge />

pages/media/[id].vue
└─ <HlsPlayer> or <Mp4Player>
└─ <MediaMeta />
└─ <DangerZone @delete="..." />
```

### 6.3 State (Pinia)

- `stores/auth.ts` — current user, access token, OTP step state.
- `stores/ingest.ts` — last analysed media, available qualities, stream token.
- `stores/library.ts` — paginated saved media, save-job statuses.

### 6.4 Composables

- `useApi()` — typed fetch wrapper with auth header + 401 refresh.
- `useAuth()` — request OTP, verify, logout, watch session.
- `useHls()` — wraps `hls.js` lifecycle, exposes `levels`, `currentLevel`.
- `useIngest()` — analyse URL, fetch save-job progress.

### 6.5 Mobile-first guidelines

- Layout breakpoints: base = mobile, `md` flips to desktop sidebar.
- Touch targets ≥ 44px. Player controls auto-hide after 2 s.
- Use CSS aspect-ratio for thumbnails to avoid jank.
- Use Nuxt Image only for thumbnails (`provider: ipx`, served from API).
- HLS bitrate cap on cellular: clamp `maxAutoLevel` based on
  `navigator.connection.effectiveType` when available.
- Skeleton loaders with `<MediaSkeleton>` to mask network latency.

## 7. Data flow contracts

See [`API.md`](API.md) for full request/response shapes. Highlights:

- All list endpoints return `{ items, page, page_size, total }`.
- All errors return `{ error: { code, message, details? } }` with
  stable `code` strings.
- Stream tokens are JWS-style HMAC tokens, **not** JWTs, to avoid
  alg confusion and keep them short.

## 8. Storage abstraction

`storage.Storage` is an interface. The local NVMe impl is the only one
shipped now. Layout under `STORAGE_ROOT`:

```
{root}/
  media/{user_id}/{media_id}/{variant_id}.mp4
  thumb/{media_id}.jpg
  cache/{sha1(url)}/{seg_id}        # not used yet, reserved for hot cache
  tmp/{job_id}/                     # in-flight save tempdir
```

See [`STORAGE.md`](STORAGE.md) for migration to S3/R2.

## 9. Queues

Asynq, Redis-backed. Queues:

| Queue       | Concurrency | Tasks                           |
|-------------|-------------|---------------------------------|
| `critical`  | 4           | `auth:email_otp`                |
| `default`   | 4           | `media:save`, `thumbnail:fetch` |
| `low`       | 2           | `cleanup:cache`, `cleanup:tmp`, `media:integrity` |

Retries with exponential backoff. Failed tasks land in Asynq's archive,
inspectable via `asynq dash`. See [`QUEUES.md`](QUEUES.md).

## 10. Observability

- Structured logs via `zerolog` (one JSON line per request, plus task logs).
- Request ID middleware injects `X-Request-ID`, propagated to upstream
  extractor calls.
- `/metrics` (api + worker) exposes Prometheus counters:
  `http_requests_total`, `stream_bytes_total`, `save_jobs_total`,
  `save_job_duration_seconds`, `cache_hits_total`.
- Slow-stream diagnostic: any segment proxy that takes > 5 s logs the
  upstream URL, response code, and bytes streamed.

## 11. Configuration

12-factor. All config via env. A single `Config` struct loaded once at
boot, panicking on missing required values. See `backend/.env.example`
for the canonical list. Notable knobs:

- `STORAGE_ROOT` — local FS root.
- `EXTRACTOR_URL` — TeraBox extractor worker URL (already exists).
- `SIGNER_SECRET` — HMAC secret for stream/download tokens.
- `JWT_SECRET` — access token secret.
- `OTP_TTL` — default 10m.
- `OTP_RESEND_COOLDOWN` — default 60s.
- `RATE_LIMIT_INGEST_PER_MIN` — default 30.
- `MAX_SAVE_BYTES` — per-user soft quota; 0 = unlimited (dev).

## 12. Non-goals (intentionally)

- No transcoding. We trust upstream qualities verbatim.
- No FFmpeg dependency.
- No real-time collaboration / sharing UI (links can be added later via
  the `share_links` table that already exists in schema).
- No microservices, no Kubernetes, no service mesh.
- No SSR for authenticated pages.

## 13. Roadmap

See [`ROADMAP.md`](ROADMAP.md).
