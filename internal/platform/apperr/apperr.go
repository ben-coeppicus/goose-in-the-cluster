// Package apperr defines the operator's domain errors. Services return these;
// the HTTP layer renders them as the uniform {code, message, details?} envelope
// on every non-2xx response (api.md conventions).
package apperr

import "log/slog"

import "fmt"

// FieldDetail is a field-level validation detail.
type FieldDetail struct {
	Field  string
	Reason string
}

// Error carries an HTTP status, a stable machine-readable code and a message.
type Error struct {
	Status  int
	Code    string
	Message string
	Details []FieldDetail
}

func (e *Error) Error() string { return fmt.Sprintf("%s: %s", e.Code, e.Message) }

// New builds an Error.
func New(status int, code, message string) *Error {
	return &Error{Status: status, Code: code, Message: message}
}

// WithDetails attaches field-level details and returns the error for chaining.
func (e *Error) WithDetails(details ...FieldDetail) *Error {
	e.Details = append(e.Details, details...)
	return e
}

// Common constructors. Codes are stable machine-readable identifiers.
func BadRequest(code, msg string) *Error    { return New(400, code, msg) }
func Unauthorized(msg string) *Error        { return New(401, "unauthorized", msg) }
func Forbidden(msg string) *Error           { return New(403, "forbidden", msg) }
func NotFound(code, msg string) *Error      { return New(404, code, msg) }
func Conflict(code, msg string) *Error      { return New(409, code, msg) }
func Unprocessable(code, msg string) *Error { return New(422, code, msg) }
func Internal(msg string) *Error            { return New(500, "internal", msg) }

// Wrap turns an unexpected error into a 500 without leaking internals. It
// returns the error interface (untyped nil for nil input) so callers never
// accidentally return a typed-nil *Error as a non-nil error.
func Wrap(err error) error {
	if err == nil {
		return nil
	}
	if e, ok := err.(*Error); ok {
		return e
	}
	// The client gets a generic 500; the operator log gets the real cause,
	// otherwise a cluster-side failure is undiagnosable.
	slog.Error("unhandled error", "err", err.Error())
	return Internal("an internal error occurred")
}

// Standard codes used across the operator.
const (
	CodeInvalidRequest   = "invalid-request"
	CodeNotFound         = "not-found"
	CodeForbidden        = "forbidden"
	CodeUnauthorized     = "unauthorized"
	CodeSeatTaken        = "seat-taken"
	CodeConsentRequired  = "consent-required"
	CodeRunActive        = "run-active"
	CodeNoActiveRun      = "no-active-run"
	CodeConflict         = "conflict"
	CodeGone             = "gone"
	CodeRateLimited      = "rate-limited"
	CodeNotConfigured    = "not-configured"
	CodeNotAvailable     = "not-available"
	CodeValidation       = "validation-failed"
	CodeConfirmRequired  = "confirmation-required"
	CodeAlreadyAnswered  = "already-answered"
	CodeSameFlock        = "same-flock"
	CodeAbilityExhausted = "ability-exhausted"
	CodeNotSaboteur      = "not-saboteur"
)
