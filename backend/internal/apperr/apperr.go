// Package apperr defines stable error codes and a Fiber-friendly carrier.
//
// Handlers should return apperr.Err(...) so middleware can translate to a
// JSON envelope: {"error": {"code": "...", "message": "...", "details": ...}}.
package apperr

import (
	"errors"
	"net/http"
)

// Code is a stable, machine-readable identifier for an error class.
type Code string

const (
	CodeUnauthenticated  Code = "unauthenticated"
	CodeForbidden        Code = "forbidden"
	CodeNotFound         Code = "not_found"
	CodeValidation       Code = "validation_error"
	CodeRateLimited      Code = "rate_limited"
	CodeExtractorFailed  Code = "extractor_failed"
	CodeQuotaExceeded    Code = "quota_exceeded"
	CodeStorageError     Code = "storage_error"
	CodeConflict         Code = "conflict"
	CodeInternal         Code = "internal"
	CodeNotImplemented   Code = "not_implemented"
)

// E is the carrier struct.
type E struct {
	Code    Code   `json:"code"`
	Message string `json:"message"`
	Details any    `json:"details,omitempty"`
	cause   error
}

func (e *E) Error() string {
	if e == nil {
		return "<nil apperr>"
	}
	if e.cause != nil {
		return string(e.Code) + ": " + e.Message + ": " + e.cause.Error()
	}
	return string(e.Code) + ": " + e.Message
}

func (e *E) Unwrap() error { return e.cause }

// New builds an error of the given code with a human message.
func New(code Code, msg string) *E { return &E{Code: code, Message: msg} }

// Wrap attaches a cause and returns an apperr.
func Wrap(code Code, msg string, cause error) *E {
	return &E{Code: code, Message: msg, cause: cause}
}

// As returns the *E if err is one (or wraps one), else nil.
func As(err error) *E {
	var e *E
	if errors.As(err, &e) {
		return e
	}
	return nil
}

// HTTPStatus maps a Code to an HTTP status code.
func HTTPStatus(code Code) int {
	switch code {
	case CodeUnauthenticated:
		return http.StatusUnauthorized
	case CodeForbidden:
		return http.StatusForbidden
	case CodeNotFound:
		return http.StatusNotFound
	case CodeValidation:
		return http.StatusBadRequest
	case CodeRateLimited:
		return http.StatusTooManyRequests
	case CodeExtractorFailed:
		return http.StatusBadGateway
	case CodeQuotaExceeded:
		return http.StatusPaymentRequired // 402; close enough
	case CodeStorageError:
		return http.StatusBadGateway
	case CodeConflict:
		return http.StatusConflict
	case CodeNotImplemented:
		return http.StatusNotImplemented
	default:
		return http.StatusInternalServerError
	}
}

// Common shortcuts.
func Unauthenticated(msg string) *E { return New(CodeUnauthenticated, fallback(msg, "unauthenticated")) }
func Forbidden(msg string) *E       { return New(CodeForbidden, fallback(msg, "forbidden")) }
func NotFound(msg string) *E        { return New(CodeNotFound, fallback(msg, "not found")) }
func Validation(msg string) *E      { return New(CodeValidation, fallback(msg, "invalid request")) }
func NotImplemented(msg string) *E  { return New(CodeNotImplemented, fallback(msg, "not implemented yet")) }
func Internal(cause error) *E       { return Wrap(CodeInternal, "internal error", cause) }

func fallback(s, def string) string {
	if s == "" {
		return def
	}
	return s
}
