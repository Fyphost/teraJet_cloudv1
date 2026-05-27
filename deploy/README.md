# Fyphost — Deployment files

Reference configs for a single-VM production install. See
[`docs/DEPLOYMENT.md`](../docs/DEPLOYMENT.md) for the full runbook.

## Files

```
deploy/
├── nginx/
│   └── fyphost.conf                # vhost: TLS, SPA static, /api proxy,
│                                   # streaming-aware buffering rules.
└── systemd/
    ├── fyphost-api.service         # api process unit (hardened)
    └── fyphost-worker.service      # asynq worker unit (hardened)
```

## Install steps

```bash
# 1. user + dirs
sudo useradd --system --home-dir /var/lib/fyphost --shell /usr/sbin/nologin fyphost
sudo mkdir -p /var/lib/fyphost/storage /var/log/fyphost /etc/fyphost
sudo chown -R fyphost:fyphost /var/lib/fyphost /var/log/fyphost
sudo chmod 0750 /var/lib/fyphost /var/log/fyphost

# 2. binaries
sudo install -m 0755 ./bin/fyphost-api    /usr/local/bin/fyphost-api
sudo install -m 0755 ./bin/fyphost-worker /usr/local/bin/fyphost-worker

# 3. env files (template each from backend/.env.example)
sudo install -m 0640 -o root -g fyphost /tmp/api.env    /etc/fyphost/api.env
sudo install -m 0640 -o root -g fyphost /tmp/worker.env /etc/fyphost/worker.env

# 4. systemd units
sudo cp deploy/systemd/fyphost-api.service    /etc/systemd/system/
sudo cp deploy/systemd/fyphost-worker.service /etc/systemd/system/
sudo systemctl daemon-reload
sudo systemctl enable --now fyphost-api fyphost-worker

# 5. nginx vhost
sudo cp deploy/nginx/fyphost.conf /etc/nginx/sites-available/fyphost.conf
sudo ln -s /etc/nginx/sites-available/fyphost.conf /etc/nginx/sites-enabled/
sudo nginx -t && sudo systemctl reload nginx

# 6. TLS
sudo certbot --nginx -d fyphost.tld -d www.fyphost.tld
```

## Environment file split

`api.env` and `worker.env` can mostly be copies of each other. Worth
keeping them split so you can:

- restart only the API for an HTTP-only config change,
- give the worker different `LOG_LEVEL` (e.g. `debug`) without spamming
  request logs on the API,
- in the future, give the worker a different DB pool sizing or
  concurrency knob.
