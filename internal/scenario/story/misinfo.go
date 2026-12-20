package story

import (
	"context"
	"fmt"
	"strings"

	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/store/storegen"
	api "github.com/ben-coeppicus/goose-in-the-cluster/pkg/api"
	pkgchaos "github.com/ben-coeppicus/goose-in-the-cluster/pkg/chaos"
	"github.com/ben-coeppicus/goose-in-the-cluster/pkg/module"
)

// PackResolver resolves a chaos pack by slug (content.Service.InternalChaosPack).
type PackResolver func(ctx context.Context, slug string) (pkgchaos.Pack, error)

// WithPacks lets the director read the misinformation incidents the goose fires,
// so the false clue carries its authored message (FR-19).
func (d *Director) WithPacks(p PackResolver) *Director { d.packs = p; return d }

// Styles of misinformation (FR-19). The incident's effect param "style"
// selects one; otherwise it is inferred from the incident id.
const (
	StyleClue       = "clue"       // a plausible but false lead
	StyleHerring    = "herring"    // a decoy pulling eyes away from the cause
	StylePropaganda = "propaganda" // the goose speaking in its own voice
)

// misinfoStyle classifies an incident into a presentation style.
func misinfoStyle(in pkgchaos.Incident) string {
	if s := in.Effect.Params["style"]; s != "" {
		return s
	}
	id := strings.ToLower(in.ID)
	switch {
	case strings.Contains(id, "propaganda"):
		return StylePropaganda
	case strings.Contains(id, "herring"), strings.Contains(id, "decoy"):
		return StyleHerring
	default:
		return StyleClue
	}
}

// misinfoLine builds the narrator line for a surfaced incident. Fairness
// (FR-65): the guide only ever reports that a message is circulating — a true
// statement even when the message itself lies. Propaganda is voiced by the
// chaos goose, whose lines are expected to be unreliable.
func misinfoLine(in pkgchaos.Incident, mood api.NarratorMood) (speaker, text, tone string) {
	msg := in.Effect.Params["message"]
	if msg == "" {
		msg = in.Summary
	}
	subject := in.Effect.Params["name"]
	if subject == "" {
		subject = "the cluster"
	}
	if misinfoStyle(in) == StylePropaganda {
		return "chaos-goose", fmt.Sprintf("Honkifer's bulletin: \u201c%s\u201d", msg), "taunting"
	}
	return "honkbert", fmt.Sprintf("A message is circulating about %s: \u201c%s\u201d", subject, msg), toneFor(mood)
}

// findIncident looks an incident up across the module's chaos packs.
func (d *Director) findIncident(ctx context.Context, m module.Module, id string) (pkgchaos.Incident, bool) {
	if d.packs == nil {
		return pkgchaos.Incident{}, false
	}
	for _, slug := range m.Chaos.Packs {
		pack, err := d.packs(ctx, slug)
		if err != nil {
			continue
		}
		for _, in := range pack.Incidents {
			if in.ID == id {
				return in, true
			}
		}
	}
	return pkgchaos.Incident{}, false
}

// surfaceMisinformation narrates each new misinformation alert once, scoping a
// role-only clue (effect param "role") to that role's private channel, and
// debunks it truthfully once players contain the incident. Reading critically
// is the skill being taught.
func (d *Director) surfaceMisinformation(ctx context.Context, run *runView, m module.Module) error {
	alerts, err := d.st.Q.ListChaosAlerts(ctx, run.row.ID)
	if err != nil {
		return err
	}
	mood := api.NarratorMood(run.row.NarratorMood)
	dir := DirectnessFor(mood, m.DifficultyKnobs.InformationScarcity)
	for i := len(alerts) - 1; i >= 0; i-- { // oldest first
		a := alerts[i]
		if a.Layer != pkgchaos.LayerMisinformation {
			continue
		}
		in, ok := d.findIncident(ctx, m, a.IncidentID)
		if !ok {
			in = pkgchaos.Incident{ID: a.IncidentID, Summary: a.Title}
		}
		switch {
		case !has(run.cursor.Surfaced, a.ID):
			speaker, text, tone := misinfoLine(in, mood)
			if speaker == "honkbert" {
				text = Voice(text, dir, a.ID)
			}
			to := audience{RoleID: in.Effect.Params["role"]}
			if _, err := d.narrate(ctx, run.row.ID, speaker, text, tone, to, true); err != nil {
				return err
			}
			run.cursor.Surfaced = append(run.cursor.Surfaced, a.ID)
			run.dirty = true
		case a.ContainedAt != nil && !has(run.cursor.Debunked, a.ID):
			if err := d.debunk(ctx, run, a, in); err != nil {
				return err
			}
		}
	}
	return nil
}

// debunk has the guide correct a contained misinformation incident.
func (d *Director) debunk(ctx context.Context, run *runView, a storegen.ChaosAlert, in pkgchaos.Incident) error {
	subject := in.Effect.Params["name"]
	if subject == "" {
		subject = "the cluster"
	}
	text := fmt.Sprintf("The message about %s was the chaos goose's mischief, and it is now contained. Check claims against the cluster, not the confidence of whoever made them.", subject)
	to := audience{RoleID: in.Effect.Params["role"]}
	if _, err := d.narrate(ctx, run.row.ID, "honkbert", text, "warm", to, true); err != nil {
		return err
	}
	run.cursor.Debunked = append(run.cursor.Debunked, a.ID)
	run.dirty = true
	return nil
}
