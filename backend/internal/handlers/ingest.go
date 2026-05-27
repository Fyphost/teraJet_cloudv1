package handlers

import (
	"strings"

	"github.com/Fyphost/fyphost/backend/internal/app"
	"github.com/Fyphost/fyphost/backend/internal/apperr"
	"github.com/gofiber/fiber/v2"
)

// IngestHandlers groups /ingest endpoints.
type IngestHandlers struct{ Deps *app.Deps }

// NewIngest constructs the handlers.
func NewIngest(d *app.Deps) *IngestHandlers { return &IngestHandlers{Deps: d} }

type ingestBody struct {
	URL string `json:"url"`
}

// Resolve takes a TeraBox URL and returns a normalised media descriptor.
//
// Skeleton flow (docs/ARCHITECTURE.md §4.1):
//   1. validate URL
//   2. dedupe via media.source_url_hash (Repos.Media.FindByURLHash)
//   3. if miss: extractor.Resolve, persist Media + variants
//   4. issue stream tokens per variant + a download token
//   5. return MediaDescriptor
func (h *IngestHandlers) Resolve(c *fiber.Ctx) error {
	var body ingestBody
	if err := c.BodyParser(&body); err != nil {
		return apperr.Validation("invalid json body")
	}
	body.URL = strings.TrimSpace(body.URL)
	if body.URL == "" || !strings.HasPrefix(body.URL, "https://") {
		return apperr.Validation("url must be https://...")
	}

	// Optional: smoke-test the extractor early so the skeleton is useful
	// to demo. Once the repo wiring lands, this becomes a proper service
	// call that persists + signs tokens.
	resp, err := h.Deps.Extractor.Resolve(c.Context(), body.URL)
	if err != nil {
		return apperr.Wrap(apperr.CodeExtractorFailed, "extractor failed", err)
	}

	return c.JSON(fiber.Map{
		"ok": true,
		"raw": fiber.Map{
			"name":      resp.Name,
			"size":      resp.Size,
			"thumbnail": resp.Thumbnail,
			"quality":   resp.Quality,
			"streams":   resp.Streams,
			"download":  resp.Download != "",
		},
		// TODO(fyphost): replace `raw` with the full MediaDescriptor
		// (signed stream tokens, persisted media id, etc).
	})
}

// DownloadProxy streams an upstream MP4 through Fyphost as an attachment.
//
// TODO(fyphost): verify signed download token, then proxy via streaming.Proxy.
func (h *IngestHandlers) DownloadProxy(c *fiber.Ctx) error {
	return apperr.NotImplemented("ingest download proxy")
}
