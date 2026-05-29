# Fyphost — Roadmap

The scaffold in this repo is intentionally thin. Fill it in in this order;
each phase is independently shippable.

## Phase 0 — Foundations (this PR)

- [x] Repo layout, docs, env templates.
- [x] Go module skeleton (api + worker).
- [x] Nuxt project skeleton.
- [x] SQL migrations covering all tables.
- [x] Storage interface and local impl signature.

## Phase 1 — Anonymous ingest + stream

Goal: paste URL, see player.

- [x] `POST /ingest` calls the existing extractor worker.
- [x] Persist `media` + `media_variants`.
- [x] Issue stream tokens.
- [x] HLS proxy: master + segment endpoints.
- [x] `GET /ingest/download/:token` upstream MP4 relay (attachment).
- [ ] Frontend: dashboard URL input + stream page already wired structurally;
      they begin functioning end-to-end as soon as Phase 1 ships.

Cut here for a usable demo, no auth, no save.

## Phase 2 — OTP auth

- [ ] `auth/otp/request` + `verify` + `refresh` + `logout`.
- [ ] `auth:email_otp` task + SMTP integration.
- [ ] `RequireUser` middleware; `GET /auth/me`.
- [ ] Frontend: `/login` flow, Pinia auth store, refresh on 401.

## Phase 3 — Save + library

- [ ] `POST /library/save`, `GET /library`, `DELETE /library/:id`.
- [ ] `media:save` worker handler with progress + sha + quota.
- [ ] `thumbnail:fetch` worker; `GET /thumbnails/:id`.
- [ ] Local file streaming via `http.ServeContent`.
- [ ] Frontend: `<QualityPickerModal>`, library grid, media page.

## Phase 4 — Polish

- [ ] Search across saved media.
- [ ] Continue-watching from `playback_history`.
- [ ] Mobile network bitrate cap in player.
- [ ] Skeleton loaders, infinite scroll on library.

## Phase 5 — Operations

- [ ] Prometheus metrics on api + worker.
- [ ] Periodic cleanup tasks.
- [ ] `asynq dash` exposed (auth-gated).
- [ ] Backups + monitoring per `DEPLOYMENT.md`.

## Phase 6 — Scale (only when needed)

- [ ] CDN in front of `/stream/...` and `/thumbnails/...`.
- [ ] `STORAGE_BACKEND=s3`, backfill, switch.
- [ ] Multi-node api/worker behind load balancer.
- [ ] Optional: transcoding pipeline (FFmpeg, separate worker queue).
