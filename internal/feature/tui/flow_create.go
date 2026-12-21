package tui

import (
	"context"
	"fmt"
	"io"
	"strconv"
	"strings"

	tea "charm.land/bubbletea/v2"
	"charm.land/huh/v2"
)

const providerHetzner = "hetzner"

func hasToken(s Snapshot, provider string) bool {
	for _, t := range s.Tokens {
		if t == provider {
			return true
		}
	}
	return false
}

// newCreateFlow guides a Hetzner cluster from token to host key: token (if
// none is stored), cluster choices, cost preview and an explicit confirm,
// session settings with the metrics choice, then provisioning.
func newCreateFlow(e env, snap Snapshot, toSummary func() screen) screen {
	toBack := func() (screen, tea.Cmd) { return toSummary(), nil }
	spec := newSpecForm(snap, toBack, func(cs ClusterSpec) (screen, tea.Cmd) {
		return newProgress(e, "Asking Hetzner for a plan…",
			func(ctx context.Context, _ io.Writer) (any, error) { return e.b.PreviewCluster(ctx, cs) },
			func(res any, err error) (screen, tea.Cmd) {
				if err != nil {
					return newErrScreen("Could not plan the cluster", err.Error(), "", toBack), nil
				}
				plan := res.(ClusterPlan)
				return newPlanScreen(cs, plan, toBack, func() (screen, tea.Cmd) {
					return newSessionForm(snap.Config, func(st SessionSettings) (screen, tea.Cmd) {
						return runCreate(e, snap, cs, plan, st, toSummary), nil
					}, toBack), nil
				}), nil
			}), nil
	})
	if hasToken(snap, providerHetzner) {
		return spec
	}
	return newTokenForm(e, toBack, func() (screen, tea.Cmd) { return spec, nil })
}

// newTokenForm asks for the provider API token (masked) and stores it.
func newTokenForm(e env, onBack func() (screen, tea.Cmd), next func() (screen, tea.Cmd)) screen {
	var token string
	var self *formScreen
	form := huh.NewForm(huh.NewGroup(
		huh.NewInput().Title("Hetzner API token").
			Description("Create a read/write token in the Hetzner Cloud console. It is stored in your OS keychain.").
			EchoMode(huh.EchoModePassword).Value(&token).
			Validate(func(v string) error {
				if strings.TrimSpace(v) == "" {
					return fmt.Errorf("a token is required")
				}
				return nil
			}),
	))
	self = newFormScreen("Hetzner token", nil, form, func() (screen, tea.Cmd) {
		tok := strings.TrimSpace(token)
		return newProgress(e, "Checking and storing your token…",
			func(ctx context.Context, _ io.Writer) (any, error) {
				return nil, e.b.StoreToken(ctx, providerHetzner, tok)
			},
			func(_ any, err error) (screen, tea.Cmd) {
				if err != nil {
					return newErrScreen("Token not stored", err.Error(), "", func() (screen, tea.Cmd) {
						return newTokenForm(e, onBack, next), nil
					}), nil
				}
				return next()
			}), nil
	}, onBack)
	return self
}

// newSpecForm asks the cluster choices, prefilled with the defaults.
func newSpecForm(snap Snapshot, onBack func() (screen, tea.Cmd), onDone func(ClusterSpec) (screen, tea.Cmd)) screen {
	region, size, hardening, nodes := "", "", "standard", "3"
	form := huh.NewForm(huh.NewGroup(
		huh.NewInput().Title("Region").Description("Hetzner location; empty uses the provider default").Value(&region),
		huh.NewInput().Title("Machine size").Description("Server type; empty uses the provider default").Value(&size),
	), huh.NewGroup(
		huh.NewSelect[string]().Title("Hardening").Options(
			huh.NewOptions("relaxed", "standard", "hardened")...).Value(&hardening),
		huh.NewInput().Title("Nodes").Description("Total nodes: 1 control plane + workers").Value(&nodes).
			Validate(func(v string) error {
				n, err := strconv.Atoi(strings.TrimSpace(v))
				if err != nil || n < 1 || n > 9 {
					return fmt.Errorf("enter a number from 1 to 9")
				}
				return nil
			}),
	))
	return newFormScreen("Create a cluster", nil, form, func() (screen, tea.Cmd) {
		n, _ := strconv.Atoi(strings.TrimSpace(nodes))
		return onDone(ClusterSpec{Provider: providerHetzner, Region: strings.TrimSpace(region),
			Size: strings.TrimSpace(size), Hardening: hardening, Nodes: n})
	}, onBack)
}

// newPlanScreen shows what provisioning would do and cost; the confirm
// defaults to No because it costs real money until destroyed.
func newPlanScreen(cs ClusterSpec, plan ClusterPlan, onBack, onYes func() (screen, tea.Cmd)) screen {
	var ok bool
	form := huh.NewForm(huh.NewGroup(
		huh.NewConfirm().Title("Provision this cluster?").
			Description("It costs real money until you destroy it.").
			Affirmative("Provision it").Negative("Not now").Value(&ok),
	))
	intro := func(w, h int) string {
		var b strings.Builder
		where := cs.Provider
		if cs.Region != "" {
			where += " / " + cs.Region
		}
		if cs.Size != "" {
			where += " / " + cs.Size
		}
		b.WriteString(trunc(stLabel.Render("Where")+where, w) + "\n")
		b.WriteString(stLabel.Render("Nodes") + strconv.Itoa(cs.Nodes) + ", " + cs.Hardening + "\n")
		b.WriteString(stLabel.Render("Cost") + plan.Cost + "\n")
		keep := max(2, h-20)
		for i, r := range plan.Rows {
			if i == keep {
				b.WriteString(stMuted.Render(fmt.Sprintf("  … and %d more", len(plan.Rows)-keep)) + "\n")
				break
			}
			b.WriteString(trunc(stMuted.Render("  "+r[0]+" ")+r[1], w) + "\n")
		}
		return strings.TrimRight(b.String(), "\n")
	}
	return newFormScreen("Cluster plan", intro, form, func() (screen, tea.Cmd) {
		if !ok {
			return onBack()
		}
		return onYes()
	}, onBack)
}

// runCreate provisions and deploys, then shows the host key; on failure it
// says what exists and how to continue or clean up.
func runCreate(e env, snap Snapshot, cs ClusterSpec, plan ClusterPlan, st SessionSettings, toSummary func() screen) screen {
	toBack := func() (screen, tea.Cmd) { return toSummary(), nil }
	return newProgress(e, "Creating your cluster and session…",
		func(ctx context.Context, out io.Writer) (any, error) {
			return runResult(e.b.CreateCluster(ctx, cs, plan, st, out))
		},
		func(res any, err error) (screen, tea.Cmd) {
			r := res.(CreateResult)
			if err != nil {
				failed := newErrScreen("Creating the cluster did not finish", err.Error(), createNote(r), toBack)
				if r.HostKey != "" { // the key exists and is shown once: it comes first
					return newHostKey("Save your host key", r, func() (screen, tea.Cmd) { return failed, nil }), nil
				}
				return failed, nil
			}
			return newHostKey("Session ready", r, func() (screen, tea.Cmd) {
				return newRunFlow(e, snap, r.SessionID, toSummary), nil
			}), nil
		})
}

// runResult adapts a (CreateResult, error) pair to the progress signature.
func runResult(r CreateResult, err error) (any, error) { return r, err }

// createNote tells the player what exists after a failed create and how to go
// on. Each command sits on its own line so it can be copied whole.
func createNote(r CreateResult) string {
	var parts []string
	if r.Kubeconfig != "" {
		parts = append(parts, "The cluster may already exist. To continue:\n  goose operator deploy --kubeconfig "+r.Kubeconfig)
	}
	if r.JobID != "" {
		parts = append(parts, "To remove it:\n  goose session destroy "+r.JobID)
	}
	return strings.Join(parts, "\n\n")
}
