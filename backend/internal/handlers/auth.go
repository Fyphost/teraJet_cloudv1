package handlers

import (
	"strings"

	"github.com/Fyphost/fyphost/backend/internal/app"
	"github.com/Fyphost/fyphost/backend/internal/apperr"
	"github.com/Fyphost/fyphost/backend/internal/auth"
	"github.com/Fyphost/fyphost/backend/internal/queue"
	"github.com/gofiber/fiber/v2"
)

// AuthHandlers groups auth-related Fiber handlers.
type AuthHandlers struct {
	Deps     *app.Deps
	Enqueuer *queue.Enqueuer
}

// NewAuth constructs the handlers.
func NewAuth(d *app.Deps, e *queue.Enqueuer) *AuthHandlers {
	return &AuthHandlers{Deps: d, Enqueuer: e}
}

// --- /auth/otp/request ---

type otpRequestBody struct {
	Email   string `json:"email"`
	Purpose string `json:"purpose"`
}

// RequestOTP issues an OTP and enqueues an SMTP send.
//
// Always returns 202 regardless of email existence to avoid enumeration.
func (h *AuthHandlers) RequestOTP(c *fiber.Ctx) error {
	var body otpRequestBody
	if err := c.BodyParser(&body); err != nil {
		return apperr.Validation("invalid json body")
	}
	email := strings.ToLower(strings.TrimSpace(body.Email))
	if email == "" || !strings.Contains(email, "@") {
		return apperr.Validation("invalid email")
	}
	purpose := auth.OTPPurposeLogin
	if body.Purpose == string(auth.OTPPurposeEmailChange) {
		purpose = auth.OTPPurposeEmailChange
	}

	code, err := h.Deps.OTP.Issue(c.Context(), email, purpose, c.IP(), c.Get("User-Agent"))
	if err != nil {
		// Cooldown is the only error we surface; everything else is internal.
		if err == auth.ErrOTPCooldown {
			// Still return 202 to keep the contract identical, but with a
			// shorter resend hint to gently signal the client to slow down.
			return c.Status(fiber.StatusAccepted).JSON(fiber.Map{
				"ok":               true,
				"resend_after_sec": int(h.Deps.Config.OTPResendCooldown.Seconds()),
			})
		}
		return apperr.Internal(err)
	}

	// Enqueue the SMTP send asynchronously.
	if err := h.Enqueuer.EmailOTP(c.Context(), queue.EmailOTPPayload{
		Email:   email,
		Code:    code,
		Purpose: string(purpose),
		IP:      c.IP(),
	}); err != nil {
		// Log but don't fail the user-visible flow; the OTP is in Redis.
		h.Deps.Logger.Error().Err(err).Msg("auth.RequestOTP: enqueue failed")
	}

	return c.Status(fiber.StatusAccepted).JSON(fiber.Map{
		"ok":               true,
		"resend_after_sec": int(h.Deps.Config.OTPResendCooldown.Seconds()),
	})
}

// --- /auth/otp/verify ---

type otpVerifyBody struct {
	Email   string `json:"email"`
	Code    string `json:"code"`
	Purpose string `json:"purpose"`
}

// VerifyOTP exchanges an email+code for an access token and refresh cookie.
//
// TODO(fyphost):
//   1. After OTP verifies, upsert the user row (UpsertOnVerify).
//   2. Issue access JWT.
//   3. Generate refresh token, persist hash, set fy_refresh cookie.
//   4. Return user envelope.
func (h *AuthHandlers) VerifyOTP(c *fiber.Ctx) error {
	var body otpVerifyBody
	if err := c.BodyParser(&body); err != nil {
		return apperr.Validation("invalid json body")
	}
	email := strings.ToLower(strings.TrimSpace(body.Email))
	purpose := auth.OTPPurposeLogin
	if body.Purpose == string(auth.OTPPurposeEmailChange) {
		purpose = auth.OTPPurposeEmailChange
	}
	if err := h.Deps.OTP.Verify(c.Context(), email, purpose, body.Code); err != nil {
		switch err {
		case auth.ErrOTPInvalid, auth.ErrOTPExpired, auth.ErrOTPTooManyAttempts:
			return apperr.Unauthenticated(err.Error())
		default:
			return apperr.Internal(err)
		}
	}

	// TODO(fyphost): user upsert + token issue.
	return apperr.NotImplemented("auth: session issuance not implemented in scaffold")
}

// Refresh rotates the refresh token and issues a new access token.
//
// TODO(fyphost): implement per docs/AUTH.md §5.
func (h *AuthHandlers) Refresh(c *fiber.Ctx) error {
	return apperr.NotImplemented("")
}

// Logout revokes the refresh family.
//
// TODO(fyphost): implement.
func (h *AuthHandlers) Logout(c *fiber.Ctx) error {
	c.ClearCookie("fy_refresh")
	return c.SendStatus(fiber.StatusNoContent)
}

// Me returns the current user.
//
// TODO(fyphost): load from repo.Users.FindByID using middleware.UserID.
func (h *AuthHandlers) Me(c *fiber.Ctx) error {
	return apperr.NotImplemented("")
}
