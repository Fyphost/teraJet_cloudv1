# Fyphost — Authentication

Email-OTP-only at launch. Designed so we can add password and OAuth
later without re-keying tokens.

## 1. Why OTP-only

- No password reset flow to build, no breach surface from stored hashes.
- The user's email *is* the identity; verifying it is the sign-up.
- Mobile-friendly: copy-paste a 6-digit code from the inbox.

We keep `users.password_hash` in the schema for the day we want a "set
a password" feature (e.g. for users who don't want repeated OTPs).

## 2. Tokens

| Token         | Type        | TTL    | Storage                       |
|---------------|-------------|--------|-------------------------------|
| Access JWT    | HS256 JWT   | 15 min | client memory + `Authorization` header |
| Refresh token | opaque ULID | 30 d   | httpOnly Secure SameSite=Lax cookie + DB |
| Stream token  | HMAC-signed | 2 h    | URL                            |
| OTP code      | 6 digits    | 10 min | Redis only                     |

JWT claims:

```json
{
  "sub": "<user_id>",
  "iat": 1716800000,
  "exp": 1716800900,
  "ver": 1
}
```

Refresh tokens are random 32-byte values, stored hashed (sha256) in
`refresh_tokens.token_hash`. Each token has a `family_id`. On rotation
we issue a new token in the same family and revoke the old. **If a
revoked token is ever presented again, the entire family is revoked**
(replay defence).

## 3. OTP workflow

```
client                 api                    redis              smtp worker
  │                     │                       │                    │
  │ POST /auth/otp/request {email,purpose}      │                    │
  │ ──────────────────► │                       │                    │
  │                     │ rate-limit check      │                    │
  │                     │ generate 6 digits     │                    │
  │                     │ SET otp:{email}:{purpose} {hash, attempts:0}  TTL=10m
  │                     │ ─────────────────────►│                    │
  │                     │ enqueue auth:email_otp                     │
  │                     │ ─────────────────────────────────────────► │
  │                     │ insert otp_codes audit row                 │
  │ ◄─ 202 {resend_after_sec:60}                                     │
  │                     │                                             │
  │                     │                              SMTP send ◄───┘
  │                     │                                             │
  │ POST /auth/otp/verify {email,code,purpose}                       │
  │ ──────────────────► │                       │                    │
  │                     │ GET otp:{email}:{purpose}                  │
  │                     │ ─────────────────────►│                    │
  │                     │ ◄────────────────────│                    │
  │                     │ if attempts > 5 → 429                      │
  │                     │ bcrypt.compare(hash, code)                 │
  │                     │ if fail: INCR attempts; 401                │
  │                     │ if ok: DEL otp:{...}                       │
  │                     │ upsert user (email_verified=true)          │
  │                     │ issue access JWT                           │
  │                     │ issue refresh token (insert refresh_tokens)│
  │ ◄─ 200 {user, access_token}, Set-Cookie: fy_refresh=...          │
```

### Redis keys

```
otp:{purpose}:{email}            → JSON {code_hash, attempts, ip, ua}, TTL=OTP_TTL
otp:cooldown:{email}             → "1", TTL=OTP_RESEND_COOLDOWN
otp:rate:ip:{ip}                 → counter, TTL=60
otp:rate:email:{email}           → counter, TTL=3600
session:access_revoked:{jti}     → "1", TTL=15m   (only used after a forced logout)
```

We hash the code in Redis with bcrypt(cost=10). Yes, even with TTL=10m.
Defence in depth: a Redis dump should not give us OTPs.

## 4. Rate limits and brute force

Layered:

- Request OTP: 5/min/IP, 5/hour/email, plus a 60 s resend cooldown.
- Verify OTP: 5 attempts per code; 6th submit deletes the code.
- Login attempts (for any future password path): 10/min/IP.

All counters live in Redis with `INCR` + `EXPIRE` (idempotent on first set).

## 5. Sessions and rotation

- Access token: 15 min. Carried in `Authorization: Bearer ...`. The
  frontend keeps it in memory only; never `localStorage`.
- Refresh cookie: 30 d, `httpOnly; Secure; SameSite=Lax; Path=/api/v1/auth`.
- Rotation: every refresh issues a new token in the same family and
  revokes the old. Reuse of a revoked token revokes the family
  (cookie theft mitigation).

```
POST /auth/refresh
  cookie fy_refresh = <raw>
  → look up sha256(raw) in refresh_tokens
    - not found / expired → 401
    - revoked → revoke family + 401
  → issue new access JWT
  → issue new refresh token (same family_id)
  → mark old token revoked_at=now()
```

## 6. Stream tokens

Stream tokens are not JWTs. They are short-lived HMAC tags issued by
`internal/signer`:

```
v1.<base64url(payload)>.<base64url(hmac)>
payload = { sub: media_id, var: variant_id, uid?: user_id, exp: <unix> }
```

They cover both the master/media manifests and the segment proxy. The
upstream URL itself is signed separately as a "subtoken" and embedded
in the rewritten manifest. See [`STREAMING.md`](STREAMING.md) §1.

## 7. Middleware

```go
// middleware/auth.go
func RequireUser(next fiber.Handler) fiber.Handler {
    return func(c *fiber.Ctx) error {
        tok, err := extractBearer(c)
        if err != nil { return errors.Unauthenticated() }
        claims, err := jwt.Verify(tok)
        if err != nil { return errors.Unauthenticated() }
        // optional revocation check (skip for perf unless flag set)
        c.Locals("user_id", claims.Subject)
        return next(c)
    }
}
```

There is also `OptionalUser` for the ingest endpoint (anonymous OK).

## 8. SMTP

- Provider-agnostic; talks plain SMTP via `net/smtp` or `gomail`.
- Config: `SMTP_HOST`, `SMTP_PORT`, `SMTP_USER`, `SMTP_PASS`, `SMTP_FROM`,
  `SMTP_TLS=starttls|tls|none`.
- Templates live in `internal/auth/templates/otp.tmpl.html` (and `.txt`).
- Send happens off-thread via the `auth:email_otp` task so the API
  response is not held up by SMTP latency.

## 9. Frontend UX

- `/login` shows an `<EmailForm>`; on submit goes to OTP step.
- `<OtpInput>` is a 6-cell numeric input, mobile keyboard set to
  `inputmode="numeric" autocomplete="one-time-code"` so iOS can
  surface OS-suggested codes from Mail.
- Resend button is disabled with a countdown matching `resend_after_sec`.
- On verify success, we store the access token in a Pinia state field
  (memory-only) and route to `/`. The refresh cookie is set by the
  server and is invisible to JS — that's the point.

## 10. Threat model snapshot

| Threat                                | Mitigation                                  |
|---------------------------------------|---------------------------------------------|
| OTP brute force                       | rate limits + attempt counter + bcrypt hash |
| OTP harvesting via Redis snapshot     | bcrypt of code in Redis                     |
| Cookie theft + refresh                | rotation + family revocation on reuse       |
| XSS exfiltrating tokens               | access token in memory, refresh httpOnly    |
| CSRF on auth endpoints                | SameSite=Lax cookie, JSON-only POST         |
| Email enumeration via OTP request     | always 202 regardless of email existence    |
| SMTP relay abuse                      | server-side enqueue only, never client SMTP |
