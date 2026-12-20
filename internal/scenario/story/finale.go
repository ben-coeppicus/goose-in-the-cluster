package story

import (
	"context"
	"fmt"

	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/jsonx"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/store/storegen"
	api "github.com/ben-coeppicus/goose-in-the-cluster/pkg/api"
	"github.com/ben-coeppicus/goose-in-the-cluster/pkg/module"
)

// Trigger kinds for the story's closing act (FR-21). Beats with these triggers
// are held out of the normal spine and fire only after the goose is defeated.
const (
	TriggerDefeat    = "defeat"    // the finale, fired when the goose is beaten
	TriggerAftermath = "aftermath" // the consequences, fired after the finale
)

// defeatContained is how many contained incidents, with none left active,
// corner the goose for good (counterplay, FR-21).
const defeatContained = 4

// Defeater marks the goose defeated (chaos.Engine.Defeat), persisting the flag
// and emitting goose.defeated.
type Defeater func(ctx context.Context, runID, finaleBeatID string) error

// WithDefeater wires the chaos engine's defeat so counterplay can end the goose.
func (d *Director) WithDefeater(f Defeater) *Director { d.defeat = f; return d }

// Cornered reports whether player counterplay has beaten the goose: enough
// incidents contained and nothing left burning.
func Cornered(alerts []storegen.ChaosAlert) bool {
	contained := 0
	for _, a := range alerts {
		if a.ContainedAt != nil {
			contained++
		} else if a.Status == "active" {
			return false
		}
	}
	return contained >= defeatContained
}

// gooseDefeated reads the chaos engine's defeated flag from director state.
func gooseDefeated(run storegen.Run) bool {
	var ds struct {
		Defeated bool `json:"defeated"`
	}
	_ = jsonx.Unmarshal(run.DirectorState, &ds)
	return ds.Defeated
}

func adaptive(run storegen.Run) bool {
	var cs api.ChaosState
	return jsonx.Unmarshal(run.Chaos, &cs) == nil && cs.DirectorMode == api.ChaosStateDirectorModeAdaptive
}

func beatWith(m module.Module, on string) []module.Beat {
	var out []module.Beat
	for _, b := range m.Beats {
		if b.Trigger.On == on {
			out = append(out, b)
		}
	}
	return out
}

// advanceClosingAct detects defeat (by counterplay or an externally-set flag)
// and drives the finale then the aftermath. It reports whether the story is in
// its closing act, in which case chaos beats and misinformation stop.
func (d *Director) advanceClosingAct(ctx context.Context, run *runView, m module.Module) (bool, error) {
	if !run.cursor.Finale {
		if !gooseDefeated(run.row) {
			if d.defeat == nil || !adaptive(run.row) {
				return false, nil
			}
			alerts, err := d.st.Q.ListChaosAlerts(ctx, run.row.ID)
			if err != nil || !Cornered(alerts) {
				return false, err
			}
			finaleID := ""
			if fb := beatWith(m, TriggerDefeat); len(fb) > 0 {
				finaleID = fb[0].ID
			}
			if err := d.defeat(ctx, run.row.ID, finaleID); err != nil {
				return false, err
			}
		}
		return true, d.playFinale(ctx, run, m)
	}
	if !run.cursor.Aftermath {
		return true, d.playAftermath(ctx, run, m)
	}
	return true, nil
}

// playFinale shifts the narrative: the mood settles, the module's finale beat
// (or a generic one) is revealed.
func (d *Director) playFinale(ctx context.Context, run *runView, m module.Module) error {
	run.cursor.Finale = true
	if err := d.saveCursor(ctx, run.row.ID, run.cursor); err != nil {
		return err
	}
	if err := d.SetMood(ctx, run.row.ID, api.NarratorMoodCalm); err != nil {
		return err
	}
	run.row.NarratorMood = string(api.NarratorMoodCalm)
	if fb := beatWith(m, TriggerDefeat); len(fb) > 0 {
		return d.revealIfPending(ctx, run.row.ID, fb[0])
	}
	_, err := d.Narrate(ctx, run.row.ID, "honkbert", "The chaos goose has been cornered and the mischief stops here. Take a breath. The story is not over: there is cleaning up to do.", "warm")
	return err
}

// playAftermath narrates the consequences, one beat per tick; with no
// authored aftermath it summarizes the counterplay from real state.
func (d *Director) playAftermath(ctx context.Context, run *runView, m module.Module) error {
	authored := beatWith(m, TriggerAftermath)
	var pending []storegen.Beat
	pendingBeats := map[string]module.Beat{}
	for _, b := range authored {
		if row, err := d.beatByRef(ctx, run.row.ID, b.ID); err == nil && row.RevealedAt == nil {
			pending = append(pending, row)
			pendingBeats[row.ID] = b
		}
	}
	if len(pending) > 0 {
		if err := d.RevealBeat(ctx, run.row.ID, pending[0].ID, pendingBeats[pending[0].ID]); err != nil {
			return err
		}
		if len(pending) > 1 {
			return nil
		}
	}
	run.cursor.Aftermath = true
	if err := d.saveCursor(ctx, run.row.ID, run.cursor); err != nil {
		return err
	}
	if len(authored) > 0 {
		return nil
	}
	alerts, _ := d.st.Q.ListChaosAlerts(ctx, run.row.ID)
	contained := 0
	for _, a := range alerts {
		if a.ContainedAt != nil {
			contained++
		}
	}
	_, err := d.Narrate(ctx, run.row.ID, "honkbert", fmt.Sprintf(
		"Aftermath: %d incident(s) were contained on the way to this victory. Verify what is left, write down what you learned, and head to the debrief.", contained), "warm")
	return err
}

// revealIfPending reveals a beat unless it already was.
func (d *Director) revealIfPending(ctx context.Context, runID string, b module.Beat) error {
	row, err := d.beatByRef(ctx, runID, b.ID)
	if err == nil && row.RevealedAt != nil {
		return nil
	}
	id := b.ID
	if err == nil {
		id = row.ID
	}
	return d.RevealBeat(ctx, runID, id, b)
}

// beatByRef finds a run's beat by its authored id.
func (d *Director) beatByRef(ctx context.Context, runID, ref string) (storegen.Beat, error) {
	return d.st.Q.GetBeatByRef(ctx, storegen.GetBeatByRefParams{RunID: runID, Ref: ref, ID: ref})
}
