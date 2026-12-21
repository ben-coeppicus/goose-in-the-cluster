package cli

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"reflect"
	"strings"

	"github.com/spf13/cobra"

	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/cliui"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/ids"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/opclient"
	api "github.com/ben-coeppicus/goose-in-the-cluster/pkg/api"
)

// hostClient resolves the operator client; tests swap it for an
// httptest-backed client.
var hostClient = clientFor

// hostEnv is what every host subcommand runs against: the operator API, the
// output streams and the global host flags.
type hostEnv struct {
	cmd  *cobra.Command
	api  *api.ClientWithResponses
	out  io.Writer
	json bool
	yes  bool
}

// hostRun wraps a subcommand body with client setup/cleanup and flag decoding.
func hostRun(body func(ctx context.Context, h *hostEnv, args []string) error) func(*cobra.Command, []string) error {
	return func(cmd *cobra.Command, args []string) error {
		format, _ := cmd.Flags().GetString("output")
		if format != "table" && format != "json" {
			return fmt.Errorf("unknown --output %q (use table or json)", format)
		}
		client, cleanup, err := hostClient(cmd)
		if err != nil {
			return err
		}
		if cleanup != nil {
			defer cleanup()
		}
		yes, _ := cmd.Flags().GetBool("yes")
		h := &hostEnv{cmd: cmd, api: client.API(), out: cmd.OutOrStdout(), json: format == "json", yes: yes}
		return body(cmd.Context(), h, args)
	}
}

// runID returns --run or the session's active run.
func (h *hostEnv) runID(ctx context.Context) (string, error) {
	if id, _ := h.cmd.Flags().GetString("run"); id != "" {
		return id, nil
	}
	r, err := h.api.GetSessionWithResponse(ctx, &api.GetSessionParams{})
	if err := chk(r, err); err != nil {
		return "", err
	}
	if r.JSON200 == nil || r.JSON200.ActiveRunId == nil || *r.JSON200.ActiveRunId == "" {
		return "", errors.New("no active run: start one with `goose host run start MODULE` or pass --run")
	}
	return *r.JSON200.ActiveRunId, nil
}

// emit prints v as JSON under -o json, otherwise runs the table renderer.
func (h *hostEnv) emit(v any, table func()) error {
	if h.json {
		return writeJSON(h.out, v)
	}
	table()
	return nil
}

// confirm asks a yes/no question unless --yes was given. ok=false means the
// user declined (the caller should stop without error).
func (h *hostEnv) confirm(question string) (bool, error) {
	if h.yes {
		return true, nil
	}
	ok, err := cliui.Confirm(h.cmd.InOrStdin(), h.out, question)
	if err == nil && !ok {
		cliui.Warn(h.out, "Aborted; nothing changed.")
	}
	return ok, err
}

// confirmTyped is the irreversible-action variant (type the phrase to proceed).
func (h *hostEnv) confirmTyped(question, phrase string) (bool, error) {
	if h.yes {
		return true, nil
	}
	ok, err := cliui.ConfirmTyped(h.cmd.InOrStdin(), h.out, question, phrase)
	if err == nil && !ok {
		cliui.Warn(h.out, "Aborted; nothing changed.")
	}
	return ok, err
}

// idemKey is a fresh Idempotency-Key for mutating POSTs.
func idemKey() *api.IdempotencyKey {
	k := ids.New()
	return &k
}

// chk converts a generated-client response into an error: transport failures
// and non-2xx statuses become operator errors translated by explain.
func chk(resp any, err error) error {
	if err != nil {
		return explain(err)
	}
	sc, ok := resp.(interface{ StatusCode() int })
	if !ok {
		return nil
	}
	status := sc.StatusCode()
	if status >= 200 && status < 300 {
		return nil
	}
	var body []byte
	if v := reflect.ValueOf(resp); v.Kind() == reflect.Pointer && !v.IsNil() {
		if f := v.Elem().FieldByName("Body"); f.IsValid() && f.Kind() == reflect.Slice {
			body, _ = f.Interface().([]byte)
		}
	}
	return explain(parseAPIError(status, body))
}

// parseAPIError maps the {code,message} envelope to an *opclient.Error.
func parseAPIError(status int, body []byte) *opclient.Error {
	e := &opclient.Error{Status: status, Code: fmt.Sprintf("http-%d", status), Message: http.StatusText(status)}
	if env, ok := decodeEnvelope(body); ok {
		e.Code, e.Message = env.Code, env.Message
	}
	return e
}

// explain turns an operator error into an actionable message.
func explain(err error) error {
	var oe *opclient.Error
	if !errors.As(err, &oe) {
		return fmt.Errorf("cannot reach the operator (%v): check `goose operator inspect` and your connection", err)
	}
	var hint string
	switch {
	case oe.Status == http.StatusUnauthorized:
		hint = "your session token expired or was revoked; run `goose session join` again"
	case oe.Status == http.StatusForbidden:
		hint = "this needs the host role; only the current host can do it (see `goose host transfer`)"
	case oe.Status == http.StatusNotFound:
		hint = "not found; check the id (use the matching list command)"
	case oe.Status == http.StatusConflict:
		hint = conflictHint(oe)
	case oe.Status == http.StatusTooManyRequests:
		hint = "rate limited; wait a moment and retry"
	case oe.Status >= 500:
		hint = "operator error; check `goose operator inspect`"
	}
	msg := fmt.Sprintf("%s (%s)", oe.Message, oe.Code)
	if hint != "" {
		msg += " — " + hint
	}
	return errors.New(msg)
}

// conflictHint refines 409s by operator error code / message.
func conflictHint(oe *opclient.Error) string {
	s := strings.ToLower(oe.Code + " " + oe.Message)
	switch {
	case strings.Contains(s, "consent"):
		return "metrics consent is unset; choose it with `goose metrics consent` before starting"
	case strings.Contains(s, "active"):
		return "another run is active; end or reset it first (`goose host run status`)"
	case strings.Contains(s, "paused"):
		return "the run is paused; `goose host run resume`"
	case strings.Contains(s, "reveal"):
		return "the reveal has already happened or is not available in this run"
	}
	return "the action conflicts with the current state; check `goose host run status`"
}

// requireArg is a small helper for flag presence checks.
func requireFlag(cmd *cobra.Command, names ...string) error {
	for _, n := range names {
		if !cmd.Flags().Changed(n) {
			return fmt.Errorf("--%s is required", n)
		}
	}
	return nil
}
