package handlers

import (
	"github.com/Fyphost/fyphost/backend/internal/app"
	"github.com/Fyphost/fyphost/backend/internal/apperr"
	"github.com/Fyphost/fyphost/backend/internal/queue"
	"github.com/gofiber/fiber/v2"
)

// LibraryHandlers groups /library and /media/:id endpoints.
type LibraryHandlers struct {
	Deps     *app.Deps
	Enqueuer *queue.Enqueuer
}

// NewLibrary constructs the handlers.
func NewLibrary(d *app.Deps, e *queue.Enqueuer) *LibraryHandlers {
	return &LibraryHandlers{Deps: d, Enqueuer: e}
}

// SaveBody is the request body for POST /library/save.
type SaveBody struct {
	MediaID string `json:"media_id"`
	Quality string `json:"quality"`
}

// Save queues a save job for the chosen quality.
//
// TODO(fyphost):
//   1. validate body
//   2. resolve variant (media_id, quality) → variant_id
//   3. INSERT INTO saved_media (state=pending) — UNIQUE handles dedupe
//   4. Enqueuer.MediaSave
//   5. 202 with the saved row
func (h *LibraryHandlers) Save(c *fiber.Ctx) error {
	return apperr.NotImplemented("library:save")
}

// List returns the user's library, paginated.
//
// TODO(fyphost): SavedMediaRepo.ListPage with filters from query string.
func (h *LibraryHandlers) List(c *fiber.Ctx) error {
	return apperr.NotImplemented("library:list")
}

// Get returns a single saved-media row.
//
// TODO(fyphost): SavedMediaRepo.FindByID, ownership check.
func (h *LibraryHandlers) Get(c *fiber.Ctx) error {
	return apperr.NotImplemented("library:get")
}

// Delete removes a saved-media row + file.
//
// TODO(fyphost): repo.Delete + storage.Delete + decrement users.used_bytes.
func (h *LibraryHandlers) Delete(c *fiber.Ctx) error {
	return apperr.NotImplemented("library:delete")
}
