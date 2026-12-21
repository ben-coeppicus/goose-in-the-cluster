package cli

import (
	"errors"
	"fmt"
	"net/url"
	"strings"

	"github.com/spf13/cobra"

	"github.com/ben-coeppicus/goose-in-the-cluster/internal/feature/daemon"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/cliui"
)

func newSessionJoinCommand() *cobra.Command {
	var operatorURL, name, hostKey, kubeconfig string
	var foreground bool
	cmd := &cobra.Command{
		Use:   "join [JOIN_CODE | LINK]",
		Short: "Join a session as a player, or as host with --host-key",
		Long: "Join a session with its join code or invite link. The token goes to the OS keychain,\n" +
			"your role-scoped cluster credentials (if a role is assigned) to a kubeconfig, and the\n" +
			"background daemon is started so goose-player is available on localhost.\n\n" +
			"Hosts of a brought cluster rejoin with --host-key (printed once by `goose operator deploy`).",
		Args: cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			arg := ""
			if len(args) == 1 {
				arg = args[0]
			}
			code, link := parseJoinTarget(arg)
			if operatorURL == "" {
				operatorURL = link
			}
			if hostKey == "" && code == "" {
				return errors.New("a join code or invite link is required (or --host-key to join as host)")
			}
			return withDeps(cmd, func(d *deps) error {
				if hostKey != "" {
					_, err := joinAsHost(cmd, d, operatorURL, hostKey, kubeconfig)
					return err
				}
				_, err := joinAsPlayer(cmd, d, daemon.JoinRequest{OperatorURL: operatorURL, JoinCode: code, DisplayName: name}, foreground)
				return err
			})
		},
	}
	f := cmd.Flags()
	f.StringVar(&operatorURL, "operator-url", "", "operator base URL (default: tunnel to the cluster in your kubeconfig)")
	f.StringVar(&name, "name", "", "display name (default: your profile name)")
	f.StringVar(&hostKey, "host-key", "", "join as host with the host key")
	f.StringVar(&kubeconfig, "kubeconfig", "", "with --host-key: kubeconfig of the cluster you host")
	f.BoolVar(&foreground, "foreground", false, "serve the daemon in this process instead of in the background")
	return cmd
}

// parseJoinTarget accepts a bare join code or an invite link such as
// https://host:port/join/CODE or https://host:port/?code=CODE, returning the
// code and the operator base URL (empty for a bare code).
func parseJoinTarget(arg string) (code, operatorURL string) {
	if !strings.Contains(arg, "://") {
		return arg, ""
	}
	u, err := url.Parse(arg)
	if err != nil || u.Host == "" {
		return arg, ""
	}
	operatorURL = u.Scheme + "://" + u.Host
	if c := u.Query().Get("code"); c != "" {
		return c, operatorURL
	}
	if p := strings.Trim(u.Path, "/"); p != "" {
		parts := strings.Split(p, "/")
		return parts[len(parts)-1], operatorURL
	}
	return "", operatorURL
}

// joinAsPlayer joins in-process (writing keychain + local store, which the
// daemon shares on disk), then makes sure a daemon is serving the session.
func joinAsPlayer(cmd *cobra.Command, d *deps, req daemon.JoinRequest, foreground bool) (daemon.JoinResult, error) {
	out := cmd.OutOrStdout()
	srv := daemon.NewServer(d.daemonDeps(cmd))
	res, err := srv.Sessions().Join(cmd.Context(), req)
	if err != nil {
		return res, fmt.Errorf("join session: %w", err)
	}
	if !foreground {
		srv.Sessions().Stop() // the background daemon takes over the seat
	}
	cliui.Success(out, "Joined session %s as %s (%s).", res.Session.SessionID, res.Session.DisplayName, res.Principal)
	warnIncompatible(cmd, res.Session.OperatorVersion)
	switch {
	case res.CredentialsError != "":
		cliui.Warn(out, "No cluster credentials yet: %s", res.CredentialsError)
	case res.Session.KubeconfigPath != "":
		cliui.KV(out, "Kubeconfig", res.Session.KubeconfigPath)
	}
	if foreground {
		addr, err := daemonAddr(cmd)
		if err != nil {
			return res, err
		}
		return res, runDaemon(cmd, d, addr)
	}
	return res, startDaemon(cmd, d, true)
}

// joinAsHost authenticates with the host key and starts the daemon.
func joinAsHost(cmd *cobra.Command, d *deps, operatorURL, hostKey, kubeconfig string) (hostJoin, error) {
	if operatorURL == "" {
		return hostJoin{}, errors.New("--operator-url is required with --host-key")
	}
	hj, err := registerHost(cmd.Context(), d.local, operatorURL, hostKey, kubeconfig, "")
	if err != nil {
		return hj, err
	}
	out := cmd.OutOrStdout()
	cliui.Success(out, "Joined session %s as host.", hj.Session.Id)
	cliui.KV(out, "Join code", derefOrDash(hj.Session.JoinCode))
	warnIncompatible(cmd, hj.Session.OperatorVersion)
	return hj, startDaemon(cmd, d, true)
}

func derefOrDash(s *string) string {
	if s == nil || *s == "" {
		return "-"
	}
	return *s
}
