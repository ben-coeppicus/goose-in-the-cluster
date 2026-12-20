package cli

import (
	"errors"
	"time"

	"github.com/spf13/cobra"

	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/cliui"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/ptr"
	api "github.com/ben-coeppicus/goose-in-the-cluster/pkg/api"
)

func newSessionListCommand() *cobra.Command {
	return &cobra.Command{
		Use:   "list",
		Short: "List the sessions this machine knows about (GET /local/sessions)",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			items, err := localSessions(cmd)
			if errors.Is(err, errDaemonDown) {
				// Same data, read straight from the shared local store.
				err = withDeps(cmd, func(d *deps) error {
					rows, qerr := d.st.Q.ListLocalSessions(cmd.Context())
					for _, r := range rows {
						items = append(items, api.LocalSessionRef{
							SessionId: r.SessionID, OperatorUrl: r.OperatorUrl, Ended: r.Ended != 0,
							Name: ptr.OrNil(r.Name), LastSeenAt: parseStamp(r.LastSeenAt), JoinedAt: parseStamp(r.JoinedAt),
						})
					}
					return qerr
				})
			}
			if err != nil {
				return err
			}
			out := cmd.OutOrStdout()
			if len(items) == 0 {
				cliui.Muted(out, "No sessions yet. Create one with `goose session create` or join with `goose session join`.")
				return nil
			}
			rows := make([][]string, 0, len(items))
			for _, s := range items {
				state := "active"
				if s.Ended {
					state = "ended"
				}
				rows = append(rows, []string{s.SessionId, ptr.Deref(s.Name), state, s.OperatorUrl, s.LastSeenAt.Local().Format("2006-01-02 15:04")})
			}
			cliui.Table(out, []string{"SESSION", "NAME", "STATE", "OPERATOR", "LAST SEEN"}, rows)
			return nil
		},
	}
}

func parseStamp(s string) time.Time {
	t, err := time.Parse(time.RFC3339Nano, s)
	if err != nil {
		t, _ = time.Parse(time.RFC3339, s)
	}
	return t
}

func newSessionStatusCommand() *cobra.Command {
	return &cobra.Command{
		Use:   "status",
		Short: "Show the daemon's live connection and active session (GET /local/state)",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			out := cmd.OutOrStdout()
			st, err := localState(cmd)
			if err != nil {
				return err
			}
			cliui.Title(out, "goose session")
			cliui.KV(out, "Connection", string(st.Connection))
			cliui.KV(out, "goose version", st.GooseVersion)
			if st.SessionId == nil {
				cliui.Warn(out, "No active session. Join one with `goose session join`.")
				return nil
			}
			cliui.KV(out, "Session", *st.SessionId)
			cliui.KV(out, "Player", derefOrDash(st.PlayerId))
			cliui.KV(out, "Operator", derefOrDash(st.OperatorUrl))
			cliui.KV(out, "Operator version", derefOrDash(st.OperatorVersion))
			cliui.KV(out, "Join code", derefOrDash(st.SessionCode))
			warnIncompatible(cmd, ptr.Deref(st.OperatorVersion))
			return nil
		},
	}
}
