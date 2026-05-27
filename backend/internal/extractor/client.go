// Package extractor wraps the existing TeraBox extractor worker. The
// worker is treated as an opaque, already-deployed service: we POST a
// URL and get back a normalised JSON response.
package extractor

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

// Response mirrors the upstream worker's JSON contract. Unknown fields
// are preserved in Raw so the caller can persist a verbatim copy.
type Response struct {
	Name      string            `json:"name"`
	Size      string            `json:"size"`
	Thumbnail string            `json:"thumbnail"`
	Stream    string            `json:"stream"`
	Quality   string            `json:"quality"`
	Streams   map[string]string `json:"streams"`
	Download  string            `json:"download"`

	Raw json.RawMessage `json:"-"`
}

// Client is a thin HTTP wrapper.
type Client struct {
	baseURL    string
	httpClient *http.Client
}

// New returns a configured client. Pass the timeout from config.
func New(baseURL string, timeout time.Duration) *Client {
	return &Client{
		baseURL: baseURL,
		httpClient: &http.Client{
			Timeout: timeout,
			// TODO(fyphost): wrap Transport with a guarded dialer that
			// blocks RFC1918 / link-local destinations to defeat SSRF
			// (see docs/SECURITY.md §12).
		},
	}
}

// Resolve calls the extractor for the given URL.
func (c *Client) Resolve(ctx context.Context, sourceURL string) (*Response, error) {
	body, _ := json.Marshal(map[string]string{"url": sourceURL})

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL,
		bytes.NewReader(body))
	if err != nil {
		return nil, fmt.Errorf("extractor: new request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("User-Agent", "Fyphost/1.0 (+https://fyphost.local)")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("extractor: do: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 400 {
		// Read a bounded snippet for the error message.
		snippet, _ := io.ReadAll(io.LimitReader(resp.Body, 1024))
		return nil, fmt.Errorf("extractor: upstream %d: %s", resp.StatusCode, string(snippet))
	}

	raw, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20)) // 1 MiB cap
	if err != nil {
		return nil, fmt.Errorf("extractor: read body: %w", err)
	}
	var out Response
	if err := json.Unmarshal(raw, &out); err != nil {
		return nil, fmt.Errorf("extractor: decode: %w", err)
	}
	out.Raw = json.RawMessage(raw)
	if out.Stream == "" && len(out.Streams) == 0 {
		return nil, fmt.Errorf("extractor: response missing stream URLs")
	}
	return &out, nil
}
