# Fyphost

A lightweight cloud media ingestion + streaming platform.

Fyphost lets users paste a TeraBox URL, instantly stream the media in the
browser, optionally save a chosen quality permanently into Fyphost storage,
and re-stream that media later from a personal library — without ads, fake
download buttons, or throttled downloads.

## Why this exists

Cloud lockers like TeraBox have hostile UX: ads, fake download buttons,
throttled bandwidth, and no real player. The TeraBox extractor we already
operate solves the *unlocking* problem. Fyphost wraps that extractor in a
real product:

- a clean mobile-first player,
- selective quality saving,
- a personal cloud library (think "Drive for video, but streaming-first"),
- and a path to CDN / object storage when scale demands it.

## Stack

| Layer        | Choice                                                |
|--------------|-------------------------------------------------------|
| Backend      | Go 1.24 + Fiber v2                                    |
| DB           | PostgreSQL 16                                         |
| Cache/Queues | Redis 7 + [Asynq](https://github.com/hibiken/asynq)   |
| Data access  | hand-rolled `pgx` repos (sqlc-friendly shape)         |
| Storage      | local NVMe (interface ready for S3 / R2 / B2)         |
| Streaming    | HLS proxy + range-aware MP4 streaming                 |
| Auth         | OTP-over-SMTP + JWT access + refresh cookie           |
| Frontend     | Nuxt 3, Vue 3, TypeScript, Tailwind, Pinia, hls.js    |
| Process mgmt | systemd (PM2 acceptable) + nginx                      |

Architecture style: **scalable modular monolith**. No microservices,
no Kubernetes, no event bus. Two long-running processes: `api` and `worker`.

## Repository layout

```
backend/    Go + Fiber API and Asynq worker
frontend/   Nuxt 3 + Vue 3 SPA-style app
deploy/     nginx vhost and systemd units
docs/       architecture, database, api, streaming, storage, queues,
            auth, deployment, security
migrations/ (lives in backend/migrations) numbered SQL migrations
```

Read [`docs/ARCHITECTURE.md`](docs/ARCHITECTURE.md) first. Other docs go
deeper into the subsystems.

## Quick start (dev)

```bash
# 1. infra
docker run -d --name fy-pg   -e POSTGRES_PASSWORD=fyphost -e POSTGRES_USER=fyphost -e POSTGRES_DB=fyphost -p 5432:5432 postgres:16
docker run -d --name fy-redis -p 6379:6379 redis:7

# 2. backend
cd backend
cp .env.example .env
make migrate
make run-api      # :8080
make run-worker   # background

# 3. frontend
cd ../frontend
cp .env.example .env
pnpm install
pnpm dev          # :3000
```

Open `http://localhost:3000`.

## Status

This commit is a **scaffold**. Every subsystem has the right shape, the
right boundaries, and a runnable skeleton. Wiring TODOs are clearly marked
in code with `// TODO(fyphost):`. The design docs in `docs/` describe the
target behaviour in detail so the skeleton can be filled in incrementally
without re-architecting.

See [`docs/ROADMAP.md`](docs/ROADMAP.md) for the staged build plan.
