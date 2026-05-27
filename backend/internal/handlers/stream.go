package handlers

import (
	"github.com/Fyphost/fyphost/backend/internal/app"
	"github.com/Fyphost/fyphost/backend/internal/apperr"
	"github.com/gofiber/fiber/v2"
)

// StreamHandlers groups /stream/:token/* and /media/:id/(stream|download).
type StreamHandlers struct{ Deps *app.Deps }

// NewStream constructs the handlers.
func NewStream(d *app.Deps) *StreamHandlers { return &StreamHandlers{Deps: d} }

// MasterManifest verifies the token, fetches the upstream master m3u8,
// and rewrites segment URIs to /stream/:token/segment?u=...
//
// TODO(fyphost): wire signer.Verify(PurposeStream), streaming.SegmentRewriter,
// then bound HMAC-sign each upstream segment URL with PurposeStreamSegment.
func (h *StreamHandlers) MasterManifest(c *fiber.Ctx) error {
	return apperr.NotImplemented("stream:master")
}

// Segment relays a single TS segment with HTTP range pass-through.
//
// TODO(fyphost): verify outer + inner tokens, then streaming.Proxy.Relay.
func (h *StreamHandlers) Segment(c *fiber.Ctx) error {
	return apperr.NotImplemented("stream:segment")
}

// SavedStream serves a locally stored saved-media file with range support.
//
// TODO(fyphost): load saved_media, ownership check, then http.ServeContent
// via fiber's adaptor.
func (h *StreamHandlers) SavedStream(c *fiber.Ctx) error {
	return apperr.NotImplemented("media:stream")
}

// SavedDownload is identical to SavedStream but with attachment disposition.
//
// TODO(fyphost): same as SavedStream + Content-Disposition: attachment.
func (h *StreamHandlers) SavedDownload(c *fiber.Ctx) error {
	return apperr.NotImplemented("media:download")
}

// Thumbnail serves a locally stored thumbnail (long max-age).
//
// TODO(fyphost): storage.Open("thumb/<media_id>.jpg") + ServeContent.
func (h *StreamHandlers) Thumbnail(c *fiber.Ctx) error {
	return apperr.NotImplemented("thumbnail:get")
}
