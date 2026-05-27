package handlers

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/Fyphost/fyphost/backend/internal/app"
	"github.com/Fyphost/fyphost/backend/internal/queue"
	"github.com/hibiken/asynq"
)

// AuthEmailOTP delivers an OTP via SMTP. Errors trigger Asynq retries.
func AuthEmailOTP(d *app.Deps) asynq.HandlerFunc {
	return func(ctx context.Context, t *asynq.Task) error {
		var p queue.EmailOTPPayload
		if err := json.Unmarshal(t.Payload(), &p); err != nil {
			return fmt.Errorf("auth:email_otp: bad payload: %w", err)
		}
		if d.Mailer == nil {
			d.Logger.Warn().Msg("auth:email_otp: mailer not configured")
			return nil
		}
		if err := d.Mailer.SendOTPMail(p.Email, p.Code, p.Purpose); err != nil {
			return fmt.Errorf("auth:email_otp: send: %w", err)
		}
		return nil
	}
}
