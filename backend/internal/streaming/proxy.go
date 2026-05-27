package streaming

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"time"
)

// Proxy is a range-aware reverse proxy for HLS segments and direct MP4
// downloads. It never buffers the response body; it copies stream-to-
// stream so memory per concurrent request is one buffer.
type Proxy struct {
	Client *http.Client
}

// NewProxy returns a proxy with sensible defaults.
func NewProxy() *Proxy {
	return &Proxy{
		Client: &http.Client{
			Timeout: 0, // overall timeout off; we rely on idle copy timeout
			Transport: &http.Transport{
				ResponseHeaderTimeout: 10 * time.Second,
				IdleConnTimeout:       30 * time.Second,
				MaxIdleConns:          100,
				MaxIdleConnsPerHost:   16,
			},
		},
	}
}

// Relay forwards the inbound request to upstreamURL, copying Range and
// If-Range headers, and streams the response body back to w.
//
// Returns the bytes copied, the upstream status code, and any error.
func (p *Proxy) Relay(
	ctx context.Context,
	upstreamURL string,
	inHeaders http.Header,
	w io.Writer,
	setHeader func(key, value string),
	setStatus func(code int),
) (int64, int, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, upstreamURL, nil)
	if err != nil {
		return 0, 0, fmt.Errorf("streaming: new request: %w", err)
	}
	for _, h := range []string{"Range", "If-Range", "If-Modified-Since"} {
		if v := inHeaders.Get(h); v != "" {
			req.Header.Set(h, v)
		}
	}
	req.Header.Set("User-Agent", "Fyphost/1.0")

	resp, err := p.Client.Do(req)
	if err != nil {
		return 0, 0, fmt.Errorf("streaming: do: %w", err)
	}
	defer resp.Body.Close()

	for _, h := range []string{
		"Content-Type", "Content-Length", "Content-Range",
		"Accept-Ranges", "ETag", "Last-Modified", "Cache-Control",
	} {
		if v := resp.Header.Get(h); v != "" {
			setHeader(h, v)
		}
	}
	setStatus(resp.StatusCode)
	if resp.StatusCode >= 400 {
		return 0, resp.StatusCode, errors.New("streaming: upstream error")
	}

	n, err := copyStream(ctx, w, resp.Body)
	return n, resp.StatusCode, err
}

// copyStream is io.Copy with a context-cancel check and a fixed-size
// buffer. We cap a single read+write at 64 KiB which is friendly to most
// client buffers and keeps memory predictable.
func copyStream(ctx context.Context, dst io.Writer, src io.Reader) (int64, error) {
	buf := make([]byte, 64<<10)
	var total int64
	for {
		select {
		case <-ctx.Done():
			return total, ctx.Err()
		default:
		}
		nr, er := src.Read(buf)
		if nr > 0 {
			nw, ew := dst.Write(buf[:nr])
			total += int64(nw)
			if ew != nil {
				return total, ew
			}
		}
		if er != nil {
			if errors.Is(er, io.EOF) {
				return total, nil
			}
			return total, er
		}
	}
}
