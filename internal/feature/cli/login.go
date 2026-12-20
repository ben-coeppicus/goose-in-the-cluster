package cli

import (
	"context"
	"fmt"
	"os/exec"
	"runtime"
	"time"

	"github.com/spf13/cobra"

	"github.com/ben-coeppicus/goose-in-the-cluster/internal/feature/daemon"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/cliui"
)

// openURL opens a URL in the user's browser; tests replace it.
var openURL = openBrowser

func newSessionLoginCommand() *cobra.Command {
	var operatorURL string
	var noBrowser bool
	var timeout time.Duration
	cmd := &cobra.Command{
		Use:   "login",
		Short: "Sign in through the operator's OIDC provider (when configured)",
		Long: "Signs in with the identity provider the operator is configured with (optional, FR-83).\n" +
			"Your browser is opened to the provider; it returns to a one-shot listener on 127.0.0.1,\n" +
			"and the resulting token goes to the OS keychain just like a join token. Operators\n" +
			"without OIDC use local identity: join with `goose session join` instead.",
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			return withDeps(cmd, func(d *deps) error {
				return loginOIDC(cmd, d, operatorURL, noBrowser, timeout)
			})
		},
	}
	f := cmd.Flags()
	f.StringVar(&operatorURL, "operator-url", "", "operator base URL (default: tunnel to the cluster in your kubeconfig)")
	f.BoolVar(&noBrowser, "no-browser", false, "only print the login URL instead of opening a browser")
	f.DurationVar(&timeout, "timeout", 5*time.Minute, "how long to wait for the login to complete")
	return cmd
}

func loginOIDC(cmd *cobra.Command, d *deps, operatorURL string, noBrowser bool, timeout time.Duration) error {
	out := cmd.OutOrStdout()
	srv := daemon.NewServer(d.daemonDeps(cmd))
	l, err := srv.Sessions().StartOIDCLogin(cmd.Context(), operatorURL)
	if err != nil {
		return fmt.Errorf("start OIDC login: %w", err)
	}
	if noBrowser {
		cliui.KV(out, "Login URL", l.AuthorizationURL)
	} else if err := openURL(l.AuthorizationURL); err != nil {
		cliui.Warn(out, "Could not open a browser (%v). Open this URL to sign in:", err)
		cliui.KV(out, "Login URL", l.AuthorizationURL)
	} else {
		cliui.Muted(out, "Opened your browser; if nothing appeared, open: %s", l.AuthorizationURL)
	}
	ctx, cancel := context.WithTimeout(cmd.Context(), timeout)
	defer cancel()
	res, err := l.Wait(ctx)
	if err != nil {
		return fmt.Errorf("OIDC login: %w", err)
	}
	srv.Sessions().Stop() // the background daemon takes over the seat
	cliui.Success(out, "Signed in to session %s as %s (%s).", res.Session.SessionID, res.Session.DisplayName, res.Principal)
	warnIncompatible(cmd, res.Session.OperatorVersion)
	switch {
	case res.CredentialsError != "":
		cliui.Warn(out, "No cluster credentials yet: %s", res.CredentialsError)
	case res.Session.KubeconfigPath != "":
		cliui.KV(out, "Kubeconfig", res.Session.KubeconfigPath)
	}
	return startDaemon(cmd, d, true)
}

// openBrowser launches the platform's default URL handler.
func openBrowser(url string) error {
	var c *exec.Cmd
	switch runtime.GOOS {
	case "darwin":
		c = exec.Command("open", url)
	case "windows":
		c = exec.Command("rundll32", "url.dll,FileProtocolHandler", url)
	default:
		c = exec.Command("xdg-open", url)
	}
	if err := c.Start(); err != nil {
		return err
	}
	go func() { _ = c.Wait() }()
	return nil
}
