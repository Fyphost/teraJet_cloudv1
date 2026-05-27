package auth

import (
	"errors"
	"fmt"
	"net/smtp"
	"strings"
)

// MailSender abstracts SMTP for testing.
type MailSender interface {
	SendOTPMail(toEmail, code, purpose string) error
}

// SMTPConfig is the subset of config the mailer needs.
type SMTPConfig struct {
	Host string
	Port int
	User string
	Pass string
	From string
	TLS  string // "none" | "starttls" | "tls"
}

// SMTPMailer is a thin net/smtp implementation. For production we recommend
// using a transactional provider (Postmark, SES, Resend) and swapping this
// out behind the MailSender interface — the API stays identical.
type SMTPMailer struct{ cfg SMTPConfig }

// NewSMTPMailer constructs the mailer.
func NewSMTPMailer(cfg SMTPConfig) *SMTPMailer { return &SMTPMailer{cfg: cfg} }

// SendOTPMail sends a plain-text OTP email. HTML can be added later via
// templates; see docs/AUTH.md §8.
func (m *SMTPMailer) SendOTPMail(toEmail, code, purpose string) error {
	if m.cfg.Host == "" {
		return errors.New("smtp: not configured")
	}
	subject := "Your Fyphost code"
	if purpose == string(OTPPurposeEmailChange) {
		subject = "Confirm your email change"
	}
	body := fmt.Sprintf(
		"Your Fyphost verification code is: %s\n\n"+
			"It expires in 10 minutes. If you didn't request this, you can ignore this email.\n",
		code)

	msg := buildMessage(m.cfg.From, toEmail, subject, body)
	addr := fmt.Sprintf("%s:%d", m.cfg.Host, m.cfg.Port)

	var auth smtp.Auth
	if m.cfg.User != "" {
		auth = smtp.PlainAuth("", m.cfg.User, m.cfg.Pass, m.cfg.Host)
	}

	// TODO(fyphost): support starttls/tls modes properly. For now we use
	// the stdlib SendMail which does STARTTLS opportunistically when the
	// server advertises it.
	return smtp.SendMail(addr, auth, fromAddress(m.cfg.From), []string{toEmail}, msg)
}

func buildMessage(from, to, subject, body string) []byte {
	var b strings.Builder
	fmt.Fprintf(&b, "From: %s\r\n", from)
	fmt.Fprintf(&b, "To: %s\r\n", to)
	fmt.Fprintf(&b, "Subject: %s\r\n", subject)
	b.WriteString("MIME-Version: 1.0\r\n")
	b.WriteString("Content-Type: text/plain; charset=UTF-8\r\n")
	b.WriteString("\r\n")
	b.WriteString(body)
	return []byte(b.String())
}

// fromAddress extracts the bare email from a "Name <addr@x>" string.
func fromAddress(from string) string {
	if i := strings.Index(from, "<"); i >= 0 {
		if j := strings.Index(from, ">"); j > i {
			return from[i+1 : j]
		}
	}
	return from
}
