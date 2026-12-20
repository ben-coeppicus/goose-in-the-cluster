// Package story is the story director: the scripted spine of beats, the
// adaptive narrator (FR-59), and player-choice branching. Four drivers blend
// (FR-18): scripted beats here, clockwork chaos and the reactive goose in the
// chaos engine, player choice via declarations. The narrator never lies (FR-65).
package story

import (
	"context"
	"time"

	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/timex"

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
	st     *store.Store
	bus    *events.Bus
	packs  PackResolver
	defeat Defeater
}

// New builds the story director.
func New(st *store.Store, bus *events.Bus) *Director { return &Director{st: st, bus: bus} }

// InitBeats materializes the module's scripted spine into beat rows.
func (d *Director) InitBeats(ctx context.Context, runID string, m module.Module) error {
	for i, b := range m.Beats {
		id := b.ID
		if _, err := d.st.Q.GetBeat(ctx, id); err == nil {
			// Another run of this module already owns the plain id: scope it.
			id = b.ID + "~" + runID[max(0, len(runID)-8):]
		}
		if _, err := d.st.Q.CreateBeat(ctx, storegen.CreateBeatParams{
			ID: id, RunID: runID, Ord: int64(i), Title: b.Title, Kind: b.Kind,
			Body: b.Body, Choices: jsonx.ToString(b.Choices),
		}); err != nil {
			return apperr.Wrap(err)
		}
		if err := d.st.Q.SetBeatRef(ctx, storegen.SetBeatRefParams{Ref: b.ID, ID: id}); err != nil {
			return apperr.Wrap(err)
		}
	}
	return nil
}

// beatRef is a beat row's authored (module) id.
func beatRef(b storegen.Beat) string {
	if b.Ref != "" {
		return b.Ref
	}
	return b.ID
}

// runView is a run row paired with its decoded story cursor for one tick.
type runView struct {
	row    storegen.Run
	cursor Cursor
	dirty  bool
}

// Tick drives the story for one run: the closing act once the goose is
// beaten (FR-21), misinformation surfacing (FR-19), the scripted spine, and
// role whispers (FR-69).
func (d *Director) Tick(ctx context.Context, run storegen.Run, m module.Module) error {
	if run.Paused != 0 {
		return nil
	}
	v := &runView{row: run, cursor: ParseCursor(run.StoryCursor)}
	closing, err := d.advanceClosingAct(ctx, v, m)
	if err != nil {
		return err
	}
	if !closing {
		if err := d.surfaceMisinformation(ctx, v, m); err != nil {
			return err
		}
	}
	if err := d.advanceSpine(ctx, v, m, closing); err != nil {
		return err
	}
	if v.dirty {
		return d.saveCursor(ctx, run.ID, v.cursor)
	}
	return nil
}

// advanceSpine reveals the next scripted beat whose trigger is met, one per
// tick, then releases any whispers the story has unlocked. Closing-act beats
// are held out of the spine; once the goose is defeated its chaos beats are
// skipped, since the mischief they narrate no longer happens.
func (d *Director) advanceSpine(ctx context.Context, v *runView, m module.Module, closing bool) error {
	beats, err := d.st.Q.ListBeatsByRun(ctx, v.row.ID)
	if err != nil {
		return apperr.Wrap(err)
	}
	byID := map[string]module.Beat{}
	for _, b := range m.Beats {
		byID[b.ID] = b
	}
	elapsed := int(time.Now().UTC().Sub(timex.Parse(v.row.StartedAt)).Minutes())
	revealed, fired := 0, false
	for i, row := range beats {
		if row.RevealedAt != nil {
			revealed++
			continue
		}
		mb, ok := byID[beatRef(row)]
		if !ok || fired || isClosingAct(mb) || (closing && mb.Kind == "chaos") {
			continue
		}
		if !d.triggerMet(ctx, v.row, mb.Trigger, elapsed, float64(i+1)/float64(len(beats))) {
			fired = true // hold the spine at the first beat not yet ready
			continue
		}
		if err := d.RevealBeat(ctx, v.row.ID, row.ID, mb); err != nil {
			return err
		}
		revealed++
		fired = true
	}
	return d.releaseWhispers(ctx, v, m, revealed)
}

func isClosingAct(b module.Beat) bool {
	return b.Trigger.On == TriggerDefeat || b.Trigger.On == TriggerAftermath
}

// triggerMet reports whether a beat's trigger holds. position is the beat's
// place in the spine (0..1); it gates triggers on solo-folded objectives.
func (d *Director) triggerMet(ctx context.Context, run storegen.Run, t module.Trigger, elapsed int, position float64) bool {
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
		// Objective ids are run-scoped; the beat names the authored id (ref).
		o, err := d.st.Q.GetObjectiveByRef(ctx, storegen.GetObjectiveByRefParams{RunID: run.ID, Ref: t.ObjectiveID, ID: t.ObjectiveID})
		if err != nil || o.State != string(api.ObjectiveStateVerified) {
			return false
		}
		if IsFolded(o) {
			return d.liveProgressReached(ctx, run.ID, position)
		}
		return true
	case "time":
		return elapsed >= t.AfterMinutes
	default:
		return false
	}
}

// RevealBeat reveals a beat, sets it current, narrates, and emits story.beat.
func (d *Director) RevealBeat(ctx context.Context, runID, beatID string, mb module.Beat) error {
	now := time.Now().UTC()
	if err := d.st.Q.RevealBeat(ctx, storegen.RevealBeatParams{RevealedAt: timex.Ptr(now), ID: beatID}); err != nil {
		return apperr.Wrap(err)
	}
	mood := d.currentMood(ctx, runID)
	if err := d.st.Q.SetRunCurrentBeat(ctx, storegen.SetRunCurrentBeatParams{
		CurrentBeatID: &beatID, NarratorMood: string(mood), ID: runID,
	}); err != nil {
		return apperr.Wrap(err)
	}
	speaker, text := speakerOf(mb.Speaker), mb.Body
	if speaker == "honkbert" {
		// The guide's voice sharpens with chaos (FR-59); the beat text itself
		// is untouched, only an atmospheric aside is appended (FR-65).
		text = Voice(text, DirectnessFor(mood, 0), beatID)
	}
	line, err := d.Narrate(ctx, runID, speaker, text, toneFor(mood))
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

// Narrate records a public narrator line and emits story.narrator.
func (d *Director) Narrate(ctx context.Context, runID, speaker, text, tone string) (api.NarratorLine, error) {
	return d.narrate(ctx, runID, speaker, text, tone, audience{}, true)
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
