package opclient

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"

	api "github.com/ben-coeppicus/goose-in-the-cluster/pkg/api"
)

// Error is an operator API error: the HTTP status plus the uniform
// {code, message, details?} envelope.
type Error struct {
	Status  int
	Code    string
	Message string
	Details []api.Error
}

func (e *Error) Error() string {
	return fmt.Sprintf("operator %d %s: %s", e.Status, e.Code, e.Message)
}

// errorFromBody maps a non-2xx response to *Error, tolerating non-envelope
// bodies (proxies, tunnels).
func errorFromBody(status int, body []byte) *Error {
	var env api.Error
	if err := json.Unmarshal(body, &env); err != nil || env.Code == "" {
		msg := http.StatusText(status)
		if len(body) > 0 && len(body) < 256 {
			msg = string(body)
		}
		return &Error{Status: status, Code: "http-" + fmt.Sprint(status), Message: msg}
	}
	return &Error{Status: status, Code: env.Code, Message: env.Message}
}

// check returns nil for 2xx, otherwise the mapped *Error.
func check(status int, body []byte) error {
	if status >= 200 && status < 300 {
		return nil
	}
	return errorFromBody(status, body)
}

// StatusOf returns the HTTP status carried by err, or 0.
func StatusOf(err error) int {
	var e *Error
	if errors.As(err, &e) {
		return e.Status
	}
	return 0
}

// IsUnauthorized reports a 401 from the operator (expired/revoked token).
func IsUnauthorized(err error) bool { return StatusOf(err) == http.StatusUnauthorized }

// IsNotFound reports a 404 from the operator.
func IsNotFound(err error) bool { return StatusOf(err) == http.StatusNotFound }

// IsTransport reports a failure to reach the operator at all (no API error).
func IsTransport(err error) bool {
	var e *Error
	return err != nil && !errors.As(err, &e)
}
