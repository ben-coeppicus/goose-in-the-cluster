package cli

import (
	"context"
	"fmt"

	"github.com/spf13/cobra"

	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/cliui"
	api "github.com/ben-coeppicus/goose-in-the-cluster/pkg/api"
)

func newHostRunCommand() *cobra.Command {
	cmd := &cobra.Command{Use: "run", Short: "Start, pause, resume, advance and reset runs"}

	start := &cobra.Command{Use: "start MODULE", Short: "Start a module run", Args: cobra.ExactArgs(1),
		RunE: hostRun(func(ctx context.Context, h *hostEnv, args []string) error {
			f := h.cmd.Flags()
			o := RunStartOptions{Module: args[0]}
			o.Flock, _ = f.GetString("flock")
			o.Campaign, _ = f.GetString("campaign")
			o.Chapter, _ = f.GetString("chapter")
			o.Scoring, _ = f.GetString("scoring")
			o.Skin, _ = f.GetString("skin")
			o.Hardening, _ = f.GetString("hardening")
			o.ChaosPacks, _ = f.GetStringSlice("chaos-pack")
			o.Solo, _ = f.GetBool("solo")
			body := runStartRequest(o)
			r, err := h.api.StartRunWithResponse(ctx, &api.StartRunParams{IdempotencyKey: idemKey()}, body)
			if err := chk(r, err); err != nil {
				return err
			}
			return h.emit(r.JSON201, func() {
				cliui.Success(h.out, "Run %s started (%s)", r.JSON201.Id, r.JSON201.ModuleTitle)
			})
		})}
	sf := start.Flags()
	sf.String("flock", "", "flock to run (default: everyone)")
	sf.String("campaign", "", "campaign slug")
	sf.String("chapter", "", "campaign chapter id")
	sf.String("scoring", "", "scoring variant slug")
	sf.String("skin", "", "skin slug")
	sf.String("hardening", "", "hardening level")
	sf.StringSlice("chaos-pack", nil, "chaos pack slug (repeatable)")
	sf.Bool("solo", false, "solo run")

	list := &cobra.Command{Use: "list", Short: "List runs", Args: cobra.NoArgs,
		RunE: hostRun(func(ctx context.Context, h *hostEnv, _ []string) error {
			r, err := h.api.ListRunsWithResponse(ctx, &api.ListRunsParams{})
			if err := chk(r, err); err != nil {
				return err
			}
			return h.emit(r.JSON200, func() {
				rows := [][]string{}
				for _, x := range r.JSON200.Items {
					rows = append(rows, []string{x.Id, x.ModuleSlug, string(x.Phase), fmtBool(deref(x.Paused)), fmt.Sprint(x.PlayerCount), fmtTime(x.StartedAt)})
				}
				cliui.Table(h.out, []string{"ID", "MODULE", "PHASE", "PAUSED", "PLAYERS", "STARTED"}, rows)
			})
		})}

	status := &cobra.Command{Use: "status", Short: "Show the run's phase, chaos, objectives and score", Args: cobra.NoArgs,
		RunE: hostRun(func(ctx context.Context, h *hostEnv, _ []string) error {
			id, err := h.runID(ctx)
			if err != nil {
				return err
			}
			r, err := h.api.GetRunWithResponse(ctx, id, &api.GetRunParams{})
			if err := chk(r, err); err != nil {
				return err
			}
			return h.emit(r.JSON200, func() {
				printRun(h.out, *r.JSON200)
				rows := [][]string{}
				for _, o := range r.JSON200.Objectives {
					rows = append(rows, []string{o.Id, o.Title, string(o.State), fmt.Sprintf("%.0f%%", o.Progress)})
				}
				cliui.Table(h.out, []string{"OBJECTIVE", "TITLE", "STATE", "PROGRESS"}, rows)
			})
		})}

	pause := runVerb("pause", "Pause the run", func(ctx context.Context, h *hostEnv, id string) (*api.Run, error) {
		r, err := h.api.PauseRunWithResponse(ctx, id)
		if err := chk(r, err); err != nil {
			return nil, err
		}
		return r.JSON200, nil
	})
	resume := runVerb("resume", "Resume a paused run", func(ctx context.Context, h *hostEnv, id string) (*api.Run, error) {
		r, err := h.api.ResumeRunWithResponse(ctx, id)
		if err := chk(r, err); err != nil {
			return nil, err
		}
		return r.JSON200, nil
	})

	advance := &cobra.Command{Use: "advance", Short: "Advance the story: skip the current beat or jump to a phase", Args: cobra.NoArgs,
		RunE: hostRun(func(ctx context.Context, h *hostEnv, _ []string) error {
			id, err := h.runID(ctx)
			if err != nil {
				return err
			}
			body := api.RunAdvanceRequest{}
			if v, _ := h.cmd.Flags().GetBool("skip-beat"); v {
				body.SkipBeat = &v
			}
			if v, _ := h.cmd.Flags().GetString("to"); v != "" {
				p := api.RunPhase(v)
				body.ToPhase = &p
			}
			r, err := h.api.AdvanceRunWithResponse(ctx, id, body)
			if err := chk(r, err); err != nil {
				return err
			}
			return h.emit(r.JSON200, func() { cliui.Success(h.out, "Run now in phase %s", r.JSON200.Phase) })
		})}
	advance.Flags().Bool("skip-beat", false, "skip the current story beat")
	advance.Flags().String("to", "", "target phase: staging, brief, adventure, reckoning, debrief, ended")

	reset := &cobra.Command{Use: "reset", Short: "Reset the run's play area to its clean state (confirm)", Args: cobra.NoArgs,
		RunE: hostRun(func(ctx context.Context, h *hostEnv, _ []string) error {
			id, err := h.runID(ctx)
			if err != nil {
				return err
			}
			if ok, err := h.confirm("Reset run " + id + "? Everything the flock built in the play area is wiped."); err != nil || !ok {
				return err
			}
			r, err := h.api.ResetRunWithResponse(ctx, id)
			if err := chk(r, err); err != nil {
				return err
			}
			return h.emit(r.JSON202, func() { cliui.Success(h.out, "Run reset %s", r.JSON202.State) })
		})}

	cmd.AddCommand(start, list, status, pause, resume, advance, reset)
	return cmd
}

// runVerb builds a no-argument run action that returns the updated run.
func runVerb(use, desc string, do func(context.Context, *hostEnv, string) (*api.Run, error)) *cobra.Command {
	return &cobra.Command{Use: use, Short: desc, Args: cobra.NoArgs,
		RunE: hostRun(func(ctx context.Context, h *hostEnv, _ []string) error {
			id, err := h.runID(ctx)
			if err != nil {
				return err
			}
			run, err := do(ctx, h, id)
			if err != nil {
				return err
			}
			return h.emit(run, func() {
				state := string(run.Phase)
				if deref(run.Paused) {
					state += " (paused)"
				}
				cliui.Success(h.out, "Run %s: %s", short(run.Id), state)
			})
		})}
}

// newHostClusterResetCommand is the cluster-wide reset (typed confirmation).
func newHostClusterResetCommand() *cobra.Command {
	return &cobra.Command{Use: "cluster-reset", Short: "Reset the whole play-area cluster (typed confirmation)", Args: cobra.NoArgs,
		RunE: hostRun(func(ctx context.Context, h *hostEnv, _ []string) error {
			if ok, err := h.confirmTyped("This wipes every player workload in the play area.", "reset cluster"); err != nil || !ok {
				return err
			}
			r, err := h.api.ResetClusterWithResponse(ctx)
			if err := chk(r, err); err != nil {
				return err
			}
			return h.emit(r.JSON202, func() { cliui.Success(h.out, "Cluster reset: %s", r.JSON202.State) })
		})}
}

// RunStartOptions are the choices behind `host run start`; the guided launcher
// fills the same struct from its forms. Empty values stay unset.
type RunStartOptions struct {
	Module, Flock, Campaign, Chapter, Scoring, Skin, Hardening string
	ChaosPacks                                                 []string
	Solo                                                       bool
}

// runStartRequest maps options onto the API request, leaving unset fields nil.
func runStartRequest(o RunStartOptions) api.RunStartRequest {
	body := api.RunStartRequest{ModuleSlug: o.Module}
	set := func(dst **string, v string) {
		if v != "" {
			*dst = &v
		}
	}
	set(&body.FlockId, o.Flock)
	set(&body.CampaignSlug, o.Campaign)
	set(&body.ChapterId, o.Chapter)
	set(&body.ScoringVariant, o.Scoring)
	set(&body.Skin, o.Skin)
	if o.Hardening != "" {
		hl := api.HardeningLevel(o.Hardening)
		body.Hardening = &hl
	}
	if len(o.ChaosPacks) > 0 {
		body.ChaosPacks = &o.ChaosPacks
	}
	if o.Solo {
		body.Solo = &o.Solo
	}
	return body
}
