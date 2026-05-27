# Fyphost — Streaming

Two distinct streaming paths share one design philosophy: **never buffer
a whole file into memory; always pipe**.

## 1. Upstream HLS proxy

The extractor returns m3u8 manifests pointing at a CDN we do not control.
Browsers cannot use those URLs directly because:

- they may be host-locked,
- they may be short-lived,
- referrer/UA gating is common,
- we want to gate on Fyphost auth + rate limits.

So Fyphost stands in front:

```
client ──► /stream/:token/master.m3u8
              │
              ├── verify HMAC token via signer.Verify
              ├── load StreamSession from Redis (ttl 2h)
              ├── HTTP GET upstream master (with our UA)
              ├── parse line-by-line:
              │     - if line is a URI:
              │         - rewrite to /stream/:token/segment?u=<signed(URI)>
              │     - if line is `EXT-X-STREAM-INF`:
              │         - leave as-is
              │     - else passthrough
              └── write rewritten body
```

For media playlists (per-bitrate `.m3u8`), the same rewriter recursively
applies: each `EXTINF` segment URI becomes a signed `/segment?u=...`.

Segment endpoint:

```
GET /stream/:token/segment?u=<base64url>
  - verify token
  - decrypt+verify `u` (HMAC-signed upstream URL)
  - copy Range and If-Range from request
  - issue upstream GET with same headers
  - copy upstream status, Content-Range, Content-Length
  - io.Copy(resp.Body, w) with a 32 KiB buffer
```

Important properties:

- **Streaming**: no `io.ReadAll`. We create the upstream request, get an
  `*http.Response`, and copy the body straight to the Fiber response
  writer. Memory per concurrent stream is one buffer.
- **Range**: pure passthrough. The CDN does the work; we just relay
  status (200 vs 206), `Content-Range`, and the body.
- **Backpressure**: Fiber's `Response().BodyWriter()` is wired through
  Fasthttp's streaming response; slow clients backpressure into the
  upstream socket via the `io.Copy` loop, not via RAM.
- **Timeouts**: upstream client uses dialer timeout 5 s, response header
  timeout 10 s, but **no overall body timeout** (can't impose one on a
  movie). Idle copy timeout 30 s — if 30 s pass with no bytes, we abort.

### Token shape

```
v1.<base64url(payload)>.<base64url(hmac)>
payload = { sub: media_id, var: variant_id, uid?: user_id, exp: <unix> }
hmac    = HMAC-SHA256(SIGNER_SECRET, payload)
```

Cheap to verify, no Redis call needed for the token itself; Redis is
hit only to load the corresponding `StreamSession` (which holds the
upstream URL — never sent to the client).

## 2. Local file streaming (saved media)

For saved media, we use `http.ServeContent`:

```go
func StreamSaved(c *fiber.Ctx, sm *models.SavedMedia) error {
    f, err := storage.Open(sm.StoragePath)
    if err != nil { return err }
    defer f.Close()
    stat, _ := f.Stat()
    return adaptor.HTTPHandler(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        w.Header().Set("Accept-Ranges", "bytes")
        w.Header().Set("Cache-Control", "private, max-age=0")
        http.ServeContent(w, r, sm.Media.Name, stat.ModTime(), f.(io.ReadSeeker))
    }))(c)
}
```

`http.ServeContent` already implements:

- `Range: bytes=...` parsing (single + multi-range),
- 206 Partial Content responses,
- `If-Range`, `If-Match`, `If-Modified-Since`,
- `ETag` based on modtime + size.

For mp4 progressive download, this is the right primitive. For HLS we
*could* split saved files into segments later, but it's not needed at
launch — `<video>` plus `Range` works on every modern browser.

## 3. Why no full-file buffering anywhere

This is worth saying explicitly because it's the easiest mistake to make
in Fiber:

- **Never** call `c.Send(buf)` with a full body read into `buf`.
- **Never** call `io.ReadAll` on an upstream `*http.Response`.
- Use `c.SendStream(reader, sizeOrMinusOne)` or the adaptor for
  `http.ServeContent`. Both rely on Fasthttp's streaming response.

A 1080p movie in RAM × 100 concurrent users is 100+ GB. Don't do it.

## 4. Mobile streaming notes

- The HLS player on mobile uses native `<video>` on iOS Safari (which
  has built-in HLS) and `hls.js` on Android/Chrome.
- We pass `manifest_url` to the player; quality switching is delegated
  to the HLS engine via `levels[]`. We do not re-issue tokens per
  quality — one token covers the whole master + all variants.
- On poor networks we cap `hls.maxAutoLevel` based on
  `navigator.connection.effectiveType` (`'2g'`, `'3g'` → cap at 360p).
- Segment fetches use `keepalive` and `priority: 'high'` where supported.

## 5. Failure modes and observability

| Failure                 | Detection                              | Response                |
|-------------------------|----------------------------------------|-------------------------|
| Upstream 4xx            | `resp.StatusCode >= 400`               | log + 502 to client     |
| Upstream slow body      | 30 s no-bytes idle                     | abort copy, log         |
| Token expired           | signer.Verify fails                    | 401 with `unauthenticated` |
| Bad signed segment URL  | inner HMAC fails                       | 400                     |
| Local file missing      | `os.Open` returns NotExist             | mark saved=failed, 410  |

Metrics:

- `stream_bytes_total{kind=upstream|local}`
- `stream_duration_seconds{kind=...}`
- `stream_errors_total{cause=...}`
- `stream_token_verify_total{result=ok|expired|bad_sig}`

## 6. Forward path

- **Hot cache**: HLS segment cache to local NVMe with LRU eviction
  (`cache_entries` table). Segments deduped by sha1(upstream_url).
- **Edge offload**: Cloudflare in front of `/stream/...` with
  `Cache-Control: public, max-age=...` once we move to signed segment
  URLs that are stable per upstream URL.
- **Transcoding**: only if upstream qualities prove inadequate. Would
  require FFmpeg + a new task type. Out of scope for v1.
