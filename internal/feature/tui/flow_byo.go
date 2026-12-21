package tui

import (
	"context"
	"errors"
	"fmt"
	"io"
	"strings"

	tea "charm.land/bubbletea/v2"
	"charm.land/huh/v2"
	"charm.land/lipgloss/v2"
)

// disposablePhrase is what the player types to acknowledge that a brought
// cluster is one they can throw away (FR-9, NFR-3). It is the same phrase the
// command line asks for.
const disposablePhrase = "disposable"

// newBYOFlow guides a brought cluster: choose it, see exactly what a deploy
// would touch, acknowledge it is disposable, answer the session and metrics
// questions, then deploy.
func newBYOFlow(e env, snap Snapshot, toSummary func() screen) screen {
	toBack := func() (screen, tea.Cmd) { return toSummary(), nil }
	return newBYOTargetForm(e, snap, toBack, func(t BYOTarget) (screen, tea.Cmd) {
		return newProgress(e, "Previewing what goose would touch…",
			func(ctx context.Context, _ io.Writer) (any, error) { return e.b.PreviewBYO(ctx, t) },
			func(res any, err error) (screen, tea.Cmd) {
				if err != nil {
					return newErrScreen("Could not preview the deploy", err.Error(), "Nothing was changed.", toBack), nil
				}
				return newBYOAck(t, res.(BYOPreview), toBack, func() (screen, tea.Cmd) {
					return newSessionForm(snap.Config, func(st SessionSettings) (screen, tea.Cmd) {
						return runDeployBYO(e, snap, t, st, toSummary), nil
					}, toBack), nil
				}), nil
			}), nil
	})
}

// kubeconfigChoices lists known kubeconfigs, the configured one first.
func kubeconfigChoices(e env, snap Snapshot) []string {
	var out []string
	seen := map[string]bool{}
	add := func(p string) {
		if p != "" && !seen[p] {
			seen[p] = true
			out = append(out, p)
		}
	}
	add(snap.Config.Kubeconfig)
	for _, p := range e.b.Kubeconfigs() {
		add(p)
	}
	return out
}

func newBYOTargetForm(e env, snap Snapshot, onBack func() (screen, tea.Cmd), onDone func(BYOTarget) (screen, tea.Cmd)) screen {
	cands := kubeconfigChoices(e, snap)
	choice, path, kctx := "", "", snap.Config.Context
	if len(cands) > 0 {
		choice = cands[0]
	}
	pathField := huh.NewInput().Title("Path to your kubeconfig").Value(&path).
		Validate(func(v string) error {
			if strings.TrimSpace(v) == "" {
				return errors.New("enter the path to a kubeconfig file")
			}
			return nil
		})
	var groups []*huh.Group
	if len(cands) > 0 {
		opts := make([]huh.Option[string], 0, len(cands)+1)
		for _, c := range cands {
			opts = append(opts, huh.NewOption(c, c))
		}
		opts = append(opts, huh.NewOption("Type a path…", ""))
		groups = append(groups,
			huh.NewGroup(huh.NewSelect[string]().Title("Which kubeconfig points at your cluster?").Options(opts...).Value(&choice)),
			huh.NewGroup(pathField).WithHideFunc(func() bool { return choice != "" }))
	} else {
		groups = append(groups, huh.NewGroup(pathField))
	}
	groups = append(groups, huh.NewGroup(
		huh.NewInput().Title("Context").Description("Empty uses the kubeconfig's current context").Value(&kctx)))
	return newFormScreen("Use my own cluster", nil, huh.NewForm(groups...), func() (screen, tea.Cmd) {
		k := choice
		if k == "" {
			k = strings.TrimSpace(path)
		}
		return onDone(BYOTarget{Kubeconfig: k, Context: strings.TrimSpace(kctx)})
	}, onBack)
}

// newBYOAck shows the dry run and requires the typed acknowledgement.
func newBYOAck(t BYOTarget, pv BYOPreview, onBack, onYes func() (screen, tea.Cmd)) screen {
	var typed string
	form := huh.NewForm(huh.NewGroup(
		huh.NewInput().Title("This cluster must be one you can throw away.").
			Description("Type " + disposablePhrase + " to continue.").Value(&typed).
			Validate(func(v string) error {
				if strings.TrimSpace(v) != disposablePhrase {
					return fmt.Errorf("type %s exactly to continue", disposablePhrase)
				}
				return nil
			}),
	))
	intro := func(w, h int) string {
		wrap := lipgloss.NewStyle().Width(w)
		keep := max(3, h-24)
		var b strings.Builder
		b.WriteString(stLabel.Render("Cluster") + t.Kubeconfig + "\n")
		b.WriteString(stMuted.Render("goose would touch:") + "\n")
		for i, r := range pv.Rows {
			if i == keep {
				b.WriteString(stMuted.Render(fmt.Sprintf("  … and %d more", len(pv.Rows)-keep)) + "\n")
				break
			}
			b.WriteString(fmt.Sprintf("  %-8s %s %s\n", r.Action, r.Kind, r.Name))
		}
		if pv.Boundary != "" {
			b.WriteString(wrap.Render(stLabel.Render("Boundary")+pv.Boundary) + "\n")
		}
		if pv.Reset != "" {
			b.WriteString(wrap.Render(stLabel.Render("Reset")+pv.Reset) + "\n")
		}
		return strings.TrimRight(b.String(), "\n")
	}
	return newFormScreen("What goose will touch", intro, form, onYes, onBack)
}

// runDeployBYO deploys into the brought cluster and shows the host key.
func runDeployBYO(e env, snap Snapshot, t BYOTarget, st SessionSettings, toSummary func() screen) screen {
	toBack := func() (screen, tea.Cmd) { return toSummary(), nil }
	return newProgress(e, "Deploying goose into your cluster…",
		func(ctx context.Context, out io.Writer) (any, error) { return e.b.DeployBYO(ctx, t, st, out) },
		func(res any, err error) (screen, tea.Cmd) {
			r := res.(CreateResult)
			if err != nil {
				note := "To retry from the command line:\n  goose operator deploy --byo --kubeconfig " + t.Kubeconfig
				if k := hostKeyNote(r.HostKey); k != "" {
					note = k + "\n\n" + note
				}
				return newErrScreen("The deploy did not finish", err.Error(), note, toBack), nil
			}
			return newHostKey(r, func() (screen, tea.Cmd) {
				return newRunFlow(e, snap, r.SessionID, toSummary), nil
			}), nil
		})
}
