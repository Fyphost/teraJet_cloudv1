package handlers

import (
	"net/http"

	"github.com/Fyphost/fyphost/backend/internal/apperr"
	"github.com/gofiber/fiber/v2"
)

// relayHeaders are forwarded from upstream responses to the client.
// Specifically excluded: Set-Cookie, Server, Strict-Transport-Security,
// Connection, Transfer-Encoding (Fiber/fasthttp manages those).
var relayHeaders = []string{
	"Content-Type",
	"Content-Length",
	"Content-Range",
	"Accept-Ranges",
	"ETag",
	"Last-Modified",
	"Cache-Control",
}

// relay performs an upstream GET with Range pass-through and pipes the
// body to the Fiber response. Used by both the segment endpoint and the
// download-proxy endpoint.
//
// On any wiring failure (DNS, connect, dial) we return a 502 via apperr.
// Once we've started streaming bytes, errors abort the connection
// without sending another status.
func relay(c *fiber.Ctx, client *http.Client, upstreamURL string) error {
	req, err := http.NewRequestWithContext(c.Context(), http.MethodGet, upstreamURL, nil)
	if err != nil {
		return apperr.Wrap(apperr.CodeInternal, "build upstream request", err)
	}
	req.Header.Set("User-Agent", "Fyphost/1.0")
	if v := c.Get("Range"); v != "" {
		req.Header.Set("Range", v)
	}
	if v := c.Get("If-Range"); v != "" {
		req.Header.Set("If-Range", v)
	}
	if v := c.Get("If-Modified-Since"); v != "" {
		req.Header.Set("If-Modified-Since", v)
	}

	resp, err := client.Do(req)
	if err != nil {
		return apperr.Wrap(apperr.CodeExtractorFailed, "upstream fetch failed", err)
	}
	// Important: do NOT defer resp.Body.Close() here. fasthttp closes
	// the reader passed to SendStream after the body is serialised
	// (because http.Response.Body satisfies io.Closer).

	for _, k := range relayHeaders {
		if v := resp.Header.Get(k); v != "" {
			c.Set(k, v)
		}
	}
	c.Status(resp.StatusCode)

	// Pass content-length if known so fasthttp doesn't switch to chunked
	// encoding unnecessarily; -1 forces a streaming/chunked write.
	size := -1
	if resp.ContentLength > 0 {
		size = int(resp.ContentLength)
	}
	return c.SendStream(resp.Body, size)
}
