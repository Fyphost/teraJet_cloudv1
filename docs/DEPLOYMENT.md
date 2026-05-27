# Fyphost — Deployment

Target: a single Linux VM (Debian/Ubuntu). One nginx, one Postgres, one
Redis, two Go binaries (`fyphost-api`, `fyphost-worker`), one Nuxt
static bundle. Scale up by replicating that VM behind a load balancer
when needed; scale Postgres + Redis vertically first.

## 1. Layout on disk

```
/usr/local/bin/
  fyphost-api
  fyphost-worker

/etc/fyphost/
  api.env            # 0640 root:fyphost
  worker.env         # 0640 root:fyphost

/var/lib/fyphost/
  storage/           # STORAGE_ROOT
  state/             # asynq scheduler state if needed

/var/log/fyphost/
  api.log
  worker.log

/var/www/fyphost/
  current → releases/2026-05-27/   # Nuxt static output
```

## 2. systemd units

`/etc/systemd/system/fyphost-api.service`:

```ini
[Unit]
Description=Fyphost API (Fiber)
After=network-online.target postgresql.service redis-server.service
Wants=network-online.target

[Service]
Type=simple
User=fyphost
Group=fyphost
EnvironmentFile=/etc/fyphost/api.env
ExecStart=/usr/local/bin/fyphost-api
Restart=on-failure
RestartSec=2
LimitNOFILE=65536
NoNewPrivileges=true
ProtectSystem=strict
ProtectHome=true
ReadWritePaths=/var/lib/fyphost /var/log/fyphost
PrivateTmp=true

[Install]
WantedBy=multi-user.target
```

`/etc/systemd/system/fyphost-worker.service`: identical but
`ExecStart=/usr/local/bin/fyphost-worker`. Worker also needs
`ReadWritePaths=/var/lib/fyphost`.

## 3. nginx vhost

See `deploy/nginx/fyphost.conf`. Highlights:

- TLS via certbot.
- `/api/`  → `proxy_pass http://127.0.0.1:8080;` with
  `proxy_buffering off;` for streaming endpoints.
- `/`     → static Nuxt output via `try_files`.
- Long-running streams: `proxy_read_timeout 1h; proxy_send_timeout 1h;
  proxy_request_buffering off;`.
- HLS specifics: `add_header Cache-Control "no-store";` on `*.m3u8`,
  long max-age on `/thumbnails/`.

## 4. Build pipeline

GitHub Actions outline (not in this scaffold; build manually for now):

```
backend:
  go vet ./...
  go test ./...
  go build -trimpath -ldflags="-s -w" -o fyphost-api ./cmd/api
  go build -trimpath -ldflags="-s -w" -o fyphost-worker ./cmd/worker

frontend:
  pnpm install --frozen-lockfile
  pnpm build
  # output: .output/public/
```

Release: rsync to `/var/www/fyphost/releases/<ts>/`, atomic `ln -sfn`
to update `current`.

## 5. Environment variables

See `backend/.env.example` for the canonical list. Production differs
in:

- `APP_ENV=production`
- `LOG_LEVEL=info`
- `LISTEN_ADDR=127.0.0.1:8080`
- `STORAGE_ROOT=/var/lib/fyphost/storage`
- TLS cookies: `COOKIE_SECURE=true`, `COOKIE_DOMAIN=fyphost.tld`

## 6. Backups

- Postgres: nightly `pg_dump --format=custom` to off-host storage.
  Daily for a week, weekly for a month.
- Storage: rsync `/var/lib/fyphost/storage/` to a second box / B2 bucket.
- Redis: not backed up; OTPs and queue state are ephemeral.

## 7. Scaling roadmap

Stage 1 — single VM (now). Up to a few thousand active users.

Stage 2 — split: move Postgres and Redis to managed instances; keep
api+worker on one VM. Add a CDN in front of nginx for static + thumbs.

Stage 3 — horizontal api: replicate the api+worker VM behind a TCP load
balancer. Workers all consume from the same Redis; Asynq handles it.
Sticky sessions not required (state is in cookies + DB).

Stage 4 — storage offload: switch `STORAGE_BACKEND=s3`, backfill
existing files. Keep local NVMe as L1 hot cache via the
`cache_entries` machinery.

Stage 5 — edge: Cloudflare in front of `/stream/...` with cache rules
keyed on signed URLs. Move stream tokens from per-request to per-URL
to enable shared caching.

## 8. Monitoring (minimum viable)

- Uptime: external HTTP check on `/healthz` every 30 s.
- Logs: `journalctl -u fyphost-*` + a log shipper to wherever (Loki,
  CloudWatch, Papertrail — irrelevant which, just have one).
- Metrics: `prometheus` scraping `/metrics` on api and worker.
- Alert on:
  - 5xx rate > 1 % for 5 min,
  - save-job failure rate > 5 % for 15 min,
  - storage > 80 % capacity,
  - asynq archive grows > 100 in an hour.

## 9. Runbooks

Add `docs/RUNBOOKS.md` later for: storage near full, Redis OOM, OTP
delivery failing, save jobs stuck. For now, the queue and storage docs
above are the source.

## 10. Disaster recovery

- DB lost, file storage intact: restore latest `pg_dump`. Storage
  contains files referenced by `saved_media.storage_path` — but we
  cannot recreate `saved_media` rows from files alone. Acceptable
  recovery objective: 24h of saves potentially lost; users re-save.
- File storage lost, DB intact: re-save flow works because
  `media_variants.upstream_url` is preserved. Run a script that
  re-enqueues `media:save` for every `saved_media` not in `lost+found`.
