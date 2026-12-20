// Package httpx holds the operator's shared HTTP conventions: the uniform
// error envelope, JSON binding/rendering, the authenticated principal carried
// in request context, cursor pagination, idempotency, ETag and language
// negotiation. Feature handlers stay thin by delegating here.
package httpx

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"strings"

	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/apperr"
	api "github.com/ben-coeppicus/goose-in-the-cluster/pkg/api"
)

// maxBodyBytes caps request bodies to keep the operator predictable (NFR-1).
const maxBodyBytes = 1 << 20 // 1 MiB

// Principal is the authenticated caller resolved by the auth middleware.
type Principal struct {
	Kind      api.Principal // player, host, view, instructor
	PlayerID  string        // set for player principals (and host-with-seat)
	RoleID    string        // the player's role, for role-visibility filtering
	TokenHash string        // sha256 of the presented token
}

// IsHost reports whether the principal may run host-only operations.
func (p Principal) IsHost() bool { return p.Kind == api.PrincipalHost }

// IsPlayer reports whether the principal has a player seat.
func (p Principal) IsPlayer() bool { return p.PlayerID != "" }

// CanView reports whether the principal is read-only (view or instructor).
func (p Principal) CanView() bool {
	return p.Kind == api.PrincipalView || p.Kind == api.PrincipalInstructor
}

type principalKey struct{}

// WithPrincipal returns a context carrying the authenticated principal.
func WithPrincipal(ctx context.Context, p Principal) context.Context {
	return context.WithValue(ctx, principalKey{}, p)
}

// GetPrincipal returns the principal, or a zero value when unauthenticated.
func GetPrincipal(ctx context.Context) Principal {
	p, _ := ctx.Value(principalKey{}).(Principal)
	return p
}

// BindJSON decodes the request body into v, enforcing a size limit and
// rejecting unknown fields so contract drift surfaces early.
func BindJSON(r *http.Request, v any) error {
	body := http.MaxBytesReader(nil, r.Body, maxBodyBytes)
	dec := json.NewDecoder(body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(v); err != nil {
		if errors.Is(err, io.EOF) {
			return apperr.BadRequest(apperr.CodeInvalidRequest, "request body is required")
		}
		return apperr.BadRequest(apperr.CodeInvalidRequest, "invalid JSON body: "+err.Error())
	}
	return nil
}

// WriteJSON renders v as JSON with the given status.
func WriteJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	if v == nil {
		return
	}
	_ = json.NewEncoder(w).Encode(v)
}

// WriteError renders an apperr.Error as the uniform error envelope.
func WriteError(w http.ResponseWriter, err error) {
	var known *apperr.Error
	if err != nil && !errors.As(err, &known) {
		// An unexpected error: the client gets a generic 500, the operator log
		// gets the real cause (otherwise a cluster failure is undiagnosable).
		slog.Error("unhandled error", "err", err.Error())
	}
	e, ok := apperr.Wrap(err).(*apperr.Error)
	if !ok || e == nil {
		e = apperr.Internal("an internal error occurred")
	}
	details := make([]struct {
		Field  *string `json:"field,omitempty"`
		Reason string  `json:"reason"`
	}, 0, len(e.Details))
	for _, d := range e.Details {
		f := d.Field
		details = append(details, struct {
			Field  *string `json:"field,omitempty"`
			Reason string  `json:"reason"`
		}{Field: &f, Reason: d.Reason})
	}
	resp := api.Error{Code: e.Code, Message: e.Message}
	if len(details) > 0 {
		resp.Details = &details
	}
	WriteJSON(w, e.Status, resp)
}

// Respond is the workhorse for handlers: on error it renders the error
// envelope, otherwise it renders v as JSON with status.
func Respond(w http.ResponseWriter, status int, v any, err error) {
	if err != nil {
		WriteError(w, err)
		return
	}
	WriteJSON(w, status, v)
}

// RequireHost writes 403 and returns false unless the principal is host.
func RequireHost(w http.ResponseWriter, r *http.Request) bool {
	if !GetPrincipal(r.Context()).IsHost() {
		WriteError(w, apperr.Forbidden("this operation requires the host principal"))
		return false
	}
	return true
}

// RequirePlayer writes 403 and returns false unless the principal has a seat.
func RequirePlayer(w http.ResponseWriter, r *http.Request) bool {
	if !GetPrincipal(r.Context()).IsPlayer() {
		WriteError(w, apperr.Forbidden("this operation requires a player seat"))
		return false
	}
	return true
}

// Language negotiates the best supported language from Accept-Language,
// falling back to English (NFR-2). Supported: en, de, fr, es, zh-Hant, zh-Hans.
func Language(r *http.Request) string {
	return NegotiateLanguage(r.Header.Get("Accept-Language"))
}

var supportedLanguages = []string{"en", "de", "fr", "es", "zh-Hant", "zh-Hans"}

// NegotiateLanguage picks the highest-q supported language from an
// Accept-Language header value, defaulting to "en".
func NegotiateLanguage(header string) string {
	if strings.TrimSpace(header) == "" {
		return "en"
	}
	type candidate struct {
		tag string
		q   float64
	}
	var cands []candidate
	for _, part := range strings.Split(header, ",") {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}
		tag := part
		q := 1.0
		if i := strings.Index(part, ";"); i >= 0 {
			tag = strings.TrimSpace(part[:i])
			for _, param := range strings.Split(part[i+1:], ";") {
				param = strings.TrimSpace(param)
				if strings.HasPrefix(param, "q=") {
					_, _ = fmt.Sscanf(param[2:], "%f", &q)
				}
			}
		}
		cands = append(cands, candidate{tag: strings.ToLower(tag), q: q})
	}
	// Highest q first; stable for ties (header order).
	for i := 0; i < len(cands); i++ {
		for j := i + 1; j < len(cands); j++ {
			if cands[j].q > cands[i].q {
				cands[i], cands[j] = cands[j], cands[i]
			}
		}
	}
	for _, c := range cands {
		if c.q <= 0 {
			continue
		}
		for _, s := range supportedLanguages {
			if c.tag == strings.ToLower(s) {
				return s
			}
		}
		// Primary-subtag fallback: "zh" matches zh-Hant before zh-Hans.
		primary := strings.Split(c.tag, "-")[0]
		for _, s := range supportedLanguages {
			if strings.ToLower(strings.Split(s, "-")[0]) == primary {
				return s
			}
		}
	}
	return "en"
}
