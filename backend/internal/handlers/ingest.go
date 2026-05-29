package handlers

import (
	"errors"
	"net/url"

	"github.com/Fyphost/fyphost/backend/internal/app"
	"github.com/Fyphost/fyphost/backend/internal/apperr"
	"github.com/Fyphost/fyphost/backend/internal/middleware"
	"github.com/Fyphost/fyphost/backend/internal/services/ingest"
	"github.com/Fyphost/fyphost/backend/internal/signer"
	"github.com/Fyphost/fyphost/backend/internal/streaming"
	"github.com/gofiber/fiber/v2"
)

// IngestHandlers groups /ingest endpoints.
type IngestHandlers struct{ Deps *app.Deps }

// NewIngest constructs the handlers.
func NewIngest(d *app.Deps) *IngestHandlers { return &IngestHandlers{Deps: d} }

type ingestBody struct {
	URL string `json:"url"`
}

// Resolve handles POST /ingest. See docs/API.md.
func (h *IngestHandlers) Resolve(c *fiber.Ctx) error {
	var body ingestBody
	if err := c.BodyParser(&body); err != nil {
		return apperr.Validation("invalid json body")
	}

	srcURL, err := ingest.ValidateURL(body.URL)
	if err != nil {
		return err // already an apperr
	}

	// Optional user. middleware.OptionalUser populates user_id when
	// a valid Bearer is present; otherwise it's uuid.Nil.
	uid, _ := middleware.UserID(c)

	desc, err := h.Deps.IngestService.Resolve(c.Context(), srcURL, uid)
	if err != nil {
		// Service returns apperr-wrapped errors; pass through.
		if e := apperr.As(err); e != nil {
			return e
		}
		return apperr.Wrap(apperr.CodeInternal, "ingest failed", err)
	}
	return c.Status(fiber.StatusOK).JSON(desc)
}

// DownloadProxy handles GET /ingest/download/:token. Streams the upstream
// MP4 through Fyphost as `Content-Disposition: attachment`. Range-aware.
func (h *IngestHandlers) DownloadProxy(c *fiber.Ctx) error {
	token := c.Params("token")
	if _, err := h.Deps.Signer.Verify(token, signer.PurposeDownloadProxy); err != nil {
		return apperr.Unauthenticated("invalid download token")
	}

	sess, err := h.Deps.StreamSessions.Get(c.Context(), token)
	if err != nil {
		if errors.Is(err, streaming.ErrSessionNotFound) {
			return apperr.Unauthenticated("download link expired")
		}
		return apperr.Internal(err)
	}

	// Pretty filename: prefer the upstream-provided Name; fall back to a
	// generic "fyphost-download.mp4" if missing.
	name := sess.Filename
	if name == "" {
		name = "fyphost-download.mp4"
	}
	disp := `attachment; filename*=UTF-8''` + url.PathEscape(name)
	c.Set("Content-Disposition", disp)

	return relay(c, h.Deps.HTTP, sess.UpstreamURL)
}
