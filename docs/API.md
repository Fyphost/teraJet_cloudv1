# Fyphost — HTTP API

Base path: `/api/v1`. All authenticated endpoints accept either:

- a refresh-token cookie (`fy_refresh`, httpOnly, SameSite=Lax) **plus** an
  access token in `Authorization: Bearer <jwt>`, or
- the access token alone (for first-class API clients).

Requests/responses are JSON unless noted (streaming endpoints return
`application/vnd.apple.mpegurl`, `video/mp4`, `image/jpeg`).

Errors:

```json
{ "error": { "code": "rate_limited", "message": "Too many requests", "details": null } }
```

## Auth

### `POST /auth/otp/request`
Begin OTP flow.

```jsonc
// request
{ "email": "user@example.com", "purpose": "login" }
// 202
{ "ok": true, "resend_after_sec": 60 }
```

Rate-limited: 5/min per IP, 5/hour per email. SMTP send happens
asynchronously via the `auth:email_otp` task.

### `POST /auth/otp/verify`
Exchange a code for a session.

```jsonc
{ "email": "user@example.com", "code": "482910", "purpose": "login" }
// 200
{ "user": { "id": "...", "email": "..." }, "access_token": "<jwt>", "expires_in": 900 }
// + sets fy_refresh cookie (30d, httpOnly, Secure, SameSite=Lax)
```

### `POST /auth/refresh`
Rotate refresh token. Reads cookie, returns new access token, sets new
cookie. Family revocation on reuse.

### `POST /auth/logout`
Revokes refresh token family. 204.

### `GET /auth/me`
Returns current user. 401 if missing.

## Ingest

### `POST /ingest`
Resolve a TeraBox URL into a media descriptor.

```jsonc
// request
{ "url": "https://1024terabox.com/s/12FPuusJ2NoTaUFd8mU-P3Q" }

// 200
{
  "media": {
    "id": "01HVZ...",
    "name": "video.mp4",
    "size_bytes": 6533939,
    "size_human": "6.23 MB",
    "mime": "video/mp4",
    "thumbnail_url": "https://api.fyphost/api/v1/thumbnails/01HVZ.jpg",
    "default_quality": "720p"
  },
  "qualities": [
    { "quality": "360p", "kind": "hls", "stream_token": "<sig>" },
    { "quality": "480p", "kind": "hls", "stream_token": "<sig>" },
    { "quality": "720p", "kind": "hls", "stream_token": "<sig>" }
  ],
  "download_token": "<sig>"
}
```

Auth: optional. Anonymous users can analyse but not save.
Rate-limited: 30/min per IP, 120/min per user.

### `GET /ingest/download/:token`
Streams the upstream MP4 through Fyphost as `Content-Disposition: attachment`.
Range-aware. Token TTL: 15 minutes.

## Streaming (upstream relay)

### `GET /stream/:token/master.m3u8`
Returns rewritten HLS master manifest.

### `GET /stream/:token/segment`
`?u=<signed-segment-url>` — proxies a single TS segment with HTTP range
pass-through.

Both endpoints verify the HMAC token. Tokens are bound to (media_id,
variant_id, optionally user_id) and a TTL (default 2h, refreshable).

## Library

All endpoints below require auth.

### `POST /library/save`
Queue a save job for a chosen quality.

```jsonc
// request
{ "media_id": "01HVZ...", "quality": "720p" }
// 202
{ "saved": { "id": "01HW0...", "state": "pending", "media_id": "01HVZ...", "quality": "720p" } }
```

If a `saved_media` row already exists for this triple in `ready` state,
returns 200 with the existing row instead of enqueuing.

### `GET /library`
Paginated list of the user's saved media.

```
GET /library?page=1&page_size=24&q=demo&quality=720p&state=ready
```

```jsonc
{
  "items": [
    {
      "id": "01HW0...",
      "media": { "id": "01HVZ...", "name": "video.mp4", "size_bytes": 6533939 },
      "quality": "720p",
      "state": "ready",
      "thumbnail_url": "/api/v1/thumbnails/01HVZ.jpg",
      "completed_at": "2026-05-24T10:11:12Z"
    }
  ],
  "page": 1,
  "page_size": 24,
  "total": 137
}
```

### `GET /library/:id`
Single saved-media row, including progress for in-flight saves.

### `DELETE /library/:id`
Removes the saved row and the file. 204.

## Saved media playback

### `GET /media/:id/stream`
Range-aware stream of the local file. Auth required, ownership checked.
Browser/HLS clients can simply `<video src="...">` this.

### `GET /media/:id/download`
Same file, with `Content-Disposition: attachment`. Range-aware.

## Thumbnails

### `GET /thumbnails/:media_id.jpg`
Serves a locally stored thumbnail. ETag + long max-age. If no local
thumbnail exists yet, returns 302 to a placeholder.

## Search

### `GET /search?q=foo`
Searches across the user's library on `media.name`. Returns the same
shape as `/library`.

## Conventions

- Pagination: `page` is 1-indexed, `page_size` capped at 100.
- Time fields: RFC 3339, UTC.
- IDs: ULIDs rendered as Crockford base32. Underlying column is UUID.
- Stable error codes: `unauthenticated`, `forbidden`, `not_found`,
  `validation_error`, `rate_limited`, `extractor_failed`, `quota_exceeded`,
  `storage_error`, `internal`.

## Versioning

- URL prefix `/api/v1`. Breaking changes go to `/api/v2` only when needed.
- Additive changes (new optional fields) do not require a version bump.
