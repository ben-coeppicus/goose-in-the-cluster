// Package story is the story director: the scripted spine of beats, the
// adaptive narrator (FR-59), and player-choice branching. Four drivers blend
// (FR-18): scripted beats here, clockwork chaos and the reactive goose in the
// chaos engine, player choice via declarations. The narrator never lies (FR-65).
package story

import (
	"context"
	"time"

	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/apperr"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/events"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/ids"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/jsonx"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/store"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/store/storegen"
	api "github.com/ben-coeppicus/goose-in-the-cluster/pkg/api"
	"github.com/ben-coeppicus/goose-in-the-cluster/pkg/module"
)

// Director drives beats and narration for live runs.
type Director struct {
	st  *store.Store
	bus *events.Bus
}

// New builds the story director.
func New(st *store.Store, bus *events.Bus) *Director { return &Director{st: st, bus: bus} }

// InitBeats materializes the module's scripted spine into beat rows.
func (d *Director) InitBeats(ctx context.Context, runID string, m module.Module) error {
	for i, b := range m.Beats {
		if _, err := d.st.Q.CreateBeat(ctx, storegen.CreateBeatParams{
			ID: b.ID, RunID: runID, Ord: int64(i), Title: b.Title, Kind: b.Kind,
			Body: b.Body, Choices: jsonx.ToString(b.Choices),
		}); err != nil {
			return apperr.Wrap(err)
		}
	}
	return nil
}

// Tick fires scripted beats whose triggers are met (phase/objective/time).
func (d *Director) Tick(ctx context.Context, run storegen.Run, m module.Module) error {
	if run.Paused != 0 {
		return nil
	}
	beats, err := d.st.Q.ListBeatsByRun(ctx, run.ID)
	if err != nil {
		return apperr.Wrap(err)
	}
	byID := map[string]module.Beat{}
	for _, b := range m.Beats {
		byID[b.ID] = b
	}
	started := parseTime(run.StartedAt)
	elapsed := int(time.Now().UTC().Sub(started).Minutes())
	// Reveal the scripted spine in order, one beat per tick, so narration
	// unfolds. A beat gated on an objective/time waits until its trigger met.
	for _, row := range beats {
		if row.RevealedAt != nil {
			continue
		}
		mb, ok := byID[row.ID]
		if !ok {
			continue
		}
		if d.triggerMet(ctx, run, mb.Trigger, elapsed) {
			return d.RevealBeat(ctx, run.ID, row.ID, mb)
		}
		// The next unrevealed beat is not ready yet; hold the spine here.
		return nil
	}
	return nil
}

func (d *Director) triggerMet(ctx context.Context, run storegen.Run, t module.Trigger, elapsed int) bool {
	switch t.On {
	case "phase":
		// Narrative act names (open/act1/triage/…) label the spine; the beat
		// fires while the run is actively playing through its arc.
		switch api.RunPhase(run.Phase) {
		case api.RunPhaseBrief, api.RunPhaseAdventure, api.RunPhaseReckoning:
			return true
		}
		return run.Phase == t.Phase
	case "objective":
		if t.ObjectiveID == "" {
			return false
		}
		o, err := d.st.Q.GetObjective(ctx, t.ObjectiveID)
		return err == nil && o.State == string(api.ObjectiveStateVerified)
	case "time":
		return elapsed >= t.AfterMinutes
	default:
		return false
	}
}

// RevealBeat reveals a beat, sets it current, narrates, and emits story.beat.
func (d *Director) RevealBeat(ctx context.Context, runID, beatID string, mb module.Beat) error {
	now := time.Now().UTC()
	if err := d.st.Q.RevealBeat(ctx, storegen.RevealBeatParams{RevealedAt: ptrTime(now), ID: beatID}); err != nil {
		return apperr.Wrap(err)
	}
	mood := d.currentMood(ctx, runID)
	if err := d.st.Q.SetRunCurrentBeat(ctx, storegen.SetRunCurrentBeatParams{
		CurrentBeatID: &beatID, NarratorMood: string(mood), ID: runID,
	}); err != nil {
		return apperr.Wrap(err)
	}
	line, err := d.Narrate(ctx, runID, speakerOf(mb.Speaker), mb.Body, toneForMood(mood))
	if err != nil {
		return err
	}
	beat := d.projectBeat(ctx, beatID)
	_, _ = d.bus.Publish(ctx, events.Input{
		Type: "story.beat", RunID: runID, Actor: "system",
		Payload: api.StoryBeatPayload{Beat: beat, Narration: line},
	})
	return nil
}

// Narrate records a narrator line and emits story.narrator.
func (d *Director) Narrate(ctx context.Context, runID, speaker, text, tone string) (api.NarratorLine, error) {
	now := time.Now().UTC()
	line := api.NarratorLine{
		Id: ids.New(), Speaker: api.NarratorLineSpeaker(speaker), Text: text,
		Tone: api.NarratorTone(tone), At: now,
	}
	if _, err := d.st.Q.CreateNarratorLine(ctx, storegen.CreateNarratorLineParams{
		ID: line.Id, RunID: runID, Speaker: speaker, Text: text, Tone: tone,
		At: now.Format(time.RFC3339),
	}); err != nil {
		return api.NarratorLine{}, apperr.Wrap(err)
	}
	_, _ = d.bus.Publish(ctx, events.Input{
		Type: "story.narrator", RunID: runID, Actor: "system",
		Payload: api.NarratorPayload{Line: line},
	})
	return line, nil
}

// InjectBeat improvises a narrator beat (host plays the goose, FR-47).
func (d *Director) InjectBeat(ctx context.Context, runID string, req api.ManualBeatRequest) error {
	id := ids.New()
	if _, err := d.st.Q.CreateBeat(ctx, storegen.CreateBeatParams{
		ID: id, RunID: runID, Ord: 999, Title: req.Title, Kind: "reactive",
		Body: req.Body, Choices: "[]",
	}); err != nil {
		return apperr.Wrap(err)
	}
	speaker := "honkbert"
	if req.Speaker != nil {
		speaker = string(*req.Speaker)
	}
	mb := module.Beat{ID: id, Title: req.Title, Body: req.Body, Speaker: speaker}
	return d.RevealBeat(ctx, runID, id, mb)
}

// SetMood updates the narrator mood (driven by chaos tier, FR-59).
func (d *Director) SetMood(ctx context.Context, runID string, mood api.NarratorMood) error {
	return apperr.Wrap(d.st.Q.SetRunNarratorMood(ctx, storegen.SetRunNarratorMoodParams{
		NarratorMood: string(mood), ID: runID,
	}))
}

func (d *Director) currentMood(ctx context.Context, runID string) api.NarratorMood {
	run, err := d.st.Q.GetRun(ctx, runID)
	if err != nil {
		return api.NarratorMoodCalm
	}
	return api.NarratorMood(run.NarratorMood)
}

func (d *Director) projectBeat(ctx context.Context, beatID string) api.Beat {
	row, err := d.st.Q.GetBeat(ctx, beatID)
	if err != nil {
		return api.Beat{Id: beatID}
	}
	b := api.Beat{Id: row.ID, Title: row.Title, Kind: api.BeatKind(row.Kind), Body: row.Body}
	if row.RevealedAt != nil {
		t := parseTime(*row.RevealedAt)
		b.RevealedAt = &t
	}
	var choices []module.Choice
	if jsonx.Unmarshal(row.Choices, &choices) == nil && len(choices) > 0 {
		apiChoices := make([]api.Choice, 0, len(choices))
		for _, c := range choices {
			ac := api.Choice{Id: c.ID, Prompt: c.Prompt}
			for _, o := range c.Options {
				ac.Options = append(ac.Options, struct {
					Description *string `json:"description,omitempty"`
					Id          string  `json:"id"`
					Label       string  `json:"label"`
				}{Id: o.ID, Label: o.Label, Description: strPtr(o.Description)})
			}
			apiChoices = append(apiChoices, ac)
		}
		b.Choices = &apiChoices
	}
	return b
}

// MoodForTier maps escalation tier to narrator mood (FR-59).
func MoodForTier(tier int) api.NarratorMood {
	switch {
	case tier <= 1:
		return api.NarratorMoodCalm
	case tier == 2:
		return api.NarratorMoodWry
	case tier == 3:
		return api.NarratorMoodCryptic
	case tier == 4:
		return api.NarratorMoodTaunting
	default:
		return api.NarratorMoodChaotic
	}
}

func toneForMood(m api.NarratorMood) string {
	switch m {
	case api.NarratorMoodCalm:
		return "warm"
	case api.NarratorMoodWry:
		return "dry"
	case api.NarratorMoodCryptic:
		return "cryptic"
	default:
		return "taunting"
	}
}

func speakerOf(s string) string {
	if s == "" {
		return "honkbert"
	}
	return s
}

func strPtr(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}

func ptrTime(t time.Time) *string {
	s := t.UTC().Format(time.RFC3339)
	return &s
}

func parseTime(s string) time.Time {
	t, err := time.Parse(time.RFC3339Nano, s)
	if err != nil {
		t, _ = time.Parse(time.RFC3339, s)
	}
	return t.UTC()
}
