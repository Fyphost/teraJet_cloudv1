# Fyphost — Security

A focused list of decisions and controls. Not exhaustive; revisit before
launch.

## 1. Secrets

- All secrets via env. Never committed.
- `JWT_SECRET`, `SIGNER_SECRET`, `SMTP_PASS`, DB DSN, Redis URL.
- Production: load from systemd `EnvironmentFile=` with `0600` mode.
- Rotate `JWT_SECRET` and `SIGNER_SECRET` independently. Tokens are
  short-lived, so rotation is a 2-step deploy: ship a `JWT_SECRET_NEXT`
  for verify, then promote on next deploy.

## 2. Transport

- nginx terminates TLS. HSTS on. HTTP redirects to HTTPS.
- Backend listens on `127.0.0.1` only; nginx proxies to it.
- Outbound HTTP client (extractor + upstream segments) uses Go's
  default TLS verification — no `InsecureSkipVerify`.

## 3. Tokens (recap)

- Access JWT: HS256, 15-min TTL, no PII in claims beyond `sub`.
- Refresh: opaque, 32 bytes, sha256 stored, family-rotation revocation.
- Stream tokens: HMAC, 2-h TTL, scope-bound to (media, variant[, user]).
- All HMACs use SHA-256 with constant-time comparison
  (`hmac.Equal`).

## 4. Cookies

- `fy_refresh`: `HttpOnly; Secure; SameSite=Lax; Path=/api/v1/auth`.
- No other cookies. We do not put the access token in a cookie because
  we want it inert to CSRF.

## 5. CSRF

- Auth endpoints take JSON only with `Content-Type: application/json`,
  rejecting form-encoded requests via middleware. Combined with
  `SameSite=Lax`, this is sufficient for our threat model.
- A future `POST /library/save` from a different origin would still
  require the access token, which is *not* sent automatically by the
  browser.

## 6. CORS

- Same-origin in production (frontend served from same nginx vhost).
- For dev, allow `http://localhost:3000` only.
- `Access-Control-Allow-Credentials: true` only on `/api/v1/auth/*`.

## 7. Rate limits

| Surface                | Limit                         | Storage  |
|------------------------|-------------------------------|----------|
| `/auth/otp/request`    | 5/min/IP, 5/hour/email        | Redis    |
| `/auth/otp/verify`     | 5 attempts per code           | Redis    |
| `/ingest`              | 30/min/IP, 120/min/user       | Redis    |
| `/stream/...`          | 200/min/IP (token holders)    | Redis    |
| `/library/save`        | 30/hour/user                  | Redis    |
| Generic `/api/*`       | 600/min/IP                    | Redis    |

Algorithm: token bucket via `INCR` + `PEXPIRE` keyed on the surface +
client identity. Returns 429 with `Retry-After` header.

## 8. Input validation

- All JSON bodies parsed into typed structs with `validator` tags.
- URL field validated to be `https://` and resolve to an extractor-
  supported host (`*.terabox.com`, `*.1024terabox.com`, etc.). Allow-
  list lives in config.
- Path params (`:id`, `:token`) validated against ULID/HMAC regexes
  before any DB / Redis lookup.

## 9. Output safety

- All user-controlled strings sent to `Content-Disposition` are
  RFC-5987-encoded via `mime.FormatMediaType`/`url.QueryEscape`.
- HTML is rendered only on the frontend; the API never returns HTML.

## 10. Storage

- File names on disk are server-generated (UUIDs), never user input.
- `STORAGE_ROOT` is checked at boot; the process refuses to start if
  the path is missing or world-writable.
- `Open` rejects paths that escape `STORAGE_ROOT` via `..`. The local
  impl resolves and `strings.HasPrefix`-checks the absolute path.
- File `mode` set to `0640`, dirs `0750`. Owned by the service user.

## 11. SQL

- All queries use parameterised `pgx`. No string-concat SQL.
- Repos accept context with deadline; no unbounded queries.
- Migrations reviewed by hand; no auto-migrate from app boot.

## 12. SSRF

The biggest SSRF surface is the upstream-segment proxy. Protections:

- Segment URL is not user-supplied; it comes from the rewritten
  manifest, which we generated and HMAC-signed.
- The HMAC binds (segment_url, parent_token, exp). A user can't smuggle
  a different URL into `?u=`.
- Outbound HTTP client uses a custom `Dialer` that blocks
  `127.0.0.0/8`, `10.0.0.0/8`, `172.16.0.0/12`, `192.168.0.0/16`,
  `169.254.0.0/16`, `::1`, and other RFC-1918 / link-local ranges.

The same dialer is used for the extractor call. Even though the
extractor URL is static, the client should never connect to internal
hosts even if DNS were poisoned.

## 13. Headers

Backend always emits:

```
X-Content-Type-Options: nosniff
X-Frame-Options: DENY
Referrer-Policy: no-referrer
```

nginx adds (for HTML):

```
Strict-Transport-Security: max-age=63072000; includeSubDomains
Content-Security-Policy: default-src 'self'; img-src 'self' data:; media-src 'self' blob:; script-src 'self'; style-src 'self' 'unsafe-inline'; connect-src 'self'
```

`'unsafe-inline'` for styles is Tailwind's reality at build time; we
lock down everything else.

## 14. Logging hygiene

- Never log: OTP codes, JWTs, refresh tokens, signed stream tokens,
  email/password full values.
- Email is logged hashed (`sha256(lower(email))[:12]`) when a user-
  scoped log line is needed.

## 15. Abuse

- `users.quota_bytes` caps storage per user.
- `MAX_INGEST_BYTES` rejects extractor responses claiming sizes beyond
  a sane upper bound (default 8 GiB).
- A rolling counter of saves per user surfaces obvious abuse for an ops
  dashboard later.
