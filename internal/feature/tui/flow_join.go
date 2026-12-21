package tui

import (
	"context"
	"errors"
	"io"
	"strings"

	tea "charm.land/bubbletea/v2"
	"charm.land/huh/v2"
)

func required(msg string) func(string) error {
	return func(v string) error {
		if strings.TrimSpace(v) == "" {
			return errors.New(msg)
		}
		return nil
	}
}

// newJoinFlow joins a session as a player (code or invite link) or rejoins as
// host (operator URL + host key). A joined host goes on to pick a module; a
// joined player sees the session's status.
func newJoinFlow(e env, snap Snapshot, toSummary func() screen) screen {
	toBack := func() (screen, tea.Cmd) { return toSummary(), nil }
	mode := "player"
	var code, name, url, hurl, hkey, kube string

	form := huh.NewForm(
		huh.NewGroup(huh.NewSelect[string]().Title("How do you want to join?").Options(
			huh.NewOption("As a player, with a join code or invite link", "player"),
			huh.NewOption("As the host again, with my host key", "host"),
		).Value(&mode)),
		huh.NewGroup(
			huh.NewInput().Title("Join code or invite link").Value(&code).Validate(required("enter the join code or invite link")),
			huh.NewInput().Title("Display name").Description("Empty uses your profile name").Value(&name),
			huh.NewInput().Title("Operator URL").Description("Empty uses the link, or a tunnel to your kubeconfig's cluster").Value(&url),
		).WithHideFunc(func() bool { return mode != "player" }),
		huh.NewGroup(
			huh.NewInput().Title("Operator URL").Value(&hurl).Validate(required("the operator URL is required to rejoin as host")),
			huh.NewInput().Title("Host key").EchoMode(huh.EchoModePassword).Value(&hkey).Validate(required("the host key is required")),
			huh.NewInput().Title("Kubeconfig of the cluster you host").Description("Optional").Value(&kube),
		).WithHideFunc(func() bool { return mode != "host" }),
	)
	return newFormScreen("Join a session", nil, form, func() (screen, tea.Cmd) {
		in := JoinInput{DisplayName: strings.TrimSpace(name)}
		if mode == "host" {
			in.OperatorURL, in.HostKey, in.Kubeconfig = strings.TrimSpace(hurl), strings.TrimSpace(hkey), strings.TrimSpace(kube)
		} else {
			in.Raw, in.OperatorURL = strings.TrimSpace(code), strings.TrimSpace(url)
		}
		return newProgress(e, "Joining the session…",
			func(ctx context.Context, out io.Writer) (any, error) { return e.b.Join(ctx, in, out) },
			func(res any, err error) (screen, tea.Cmd) {
				if err != nil {
					return newErrScreen("Could not join", err.Error(), "", func() (screen, tea.Cmd) {
						return newJoinFlow(e, snap, toSummary), nil
					}), nil
				}
				r := res.(JoinResult)
				if r.Host {
					return newRunFlow(e, snap, r.SessionID, toSummary), nil
				}
				return newPlayerView(e, snap, r.SessionID, toSummary), nil
			}), nil
	}, toBack)
}
