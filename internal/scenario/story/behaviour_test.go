package story

import (
	"context"
	"strings"
	"testing"

	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/jsonx"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/store/storegen"
	api "github.com/ben-coeppicus/goose-in-the-cluster/pkg/api"
	pkgchaos "github.com/ben-coeppicus/goose-in-the-cluster/pkg/chaos"
	"github.com/ben-coeppicus/goose-in-the-cluster/pkg/module"
)

func timeBeat(id, kind string, on string) module.Beat {
	return module.Beat{ID: id, Title: id, Kind: kind, Body: id + " body", Speaker: "honkbert", Trigger: module.Trigger{On: on}}
}

func narration(t *testing.T, d *Director, runID string) []storegen.NarratorLine {
	t.Helper()
	rows, err := d.st.Q.ListNarratorLines(context.Background(), storegen.ListNarratorLinesParams{RunID: runID, Limit: 50})
	if err != nil {
		t.Fatalf("lines: %v", err)
	}
	return rows
}

func TestMisinformationSurfacedThenDebunked(t *testing.T) {
	m := module.Module{Slug: "m", Chaos: module.Chaos{Packs: []string{"mis"}}}
	d, st, run := fixture(t, m)
	d.WithPacks(packOf(
		pkgchaos.Incident{ID: "false-log", Effect: pkgchaos.Effect{Kind: "falseLog", Params: map[string]string{"name": "storefront", "message": "ERROR: image corrupted"}}},
		pkgchaos.Incident{ID: "goose-propaganda", Effect: pkgchaos.Effect{Kind: "falseLog", Params: map[string]string{"name": "media", "message": "stand down"}}},
	))
	ctx := context.Background()
	a1 := addAlert(t, st, run.ID, "false-log", pkgchaos.LayerMisinformation, false)
	addAlert(t, st, run.ID, "goose-propaganda", pkgchaos.LayerMisinformation, false)
	addAlert(t, st, run.ID, "scale-down", pkgchaos.LayerWorkload, false) // not misinformation

	for i := 0; i < 2; i++ { // second tick must not repeat
		if err := d.Tick(ctx, reload(t, st, run.ID), m); err != nil {
			t.Fatalf("tick: %v", err)
		}
	}
	got := narration(t, d, run.ID)
	var guide, goose int
	for _, l := range got {
		switch l.Speaker {
		case "honkbert":
			guide++
			// FR-65: the guide reports that a message circulates; it does not endorse it.
			if !strings.Contains(l.Text, "A message is circulating about storefront") {
				t.Errorf("guide must frame the false clue as a circulating message: %q", l.Text)
			}
		case "chaos-goose":
			goose++
			if l.Tone != "taunting" || !strings.Contains(l.Text, "stand down") {
				t.Errorf("propaganda is the goose's own taunting voice: %+v", l)
			}
		}
	}
	if guide != 1 || goose != 1 {
		t.Fatalf("each incident surfaces exactly once, guide=%d goose=%d: %+v", guide, goose, got)
	}

	// Containing the incident prompts a truthful correction, once.
	containAlert(t, st, a1.ID)
	for i := 0; i < 2; i++ {
		_ = d.Tick(ctx, reload(t, st, run.ID), m)
	}
	var debunks int
	for _, l := range narration(t, d, run.ID) {
		if strings.Contains(l.Text, "chaos goose's mischief") {
			debunks++
		}
	}
	if debunks != 1 {
		t.Fatalf("expected one debunk, got %d", debunks)
	}
}

func TestRoleOnlyClueStaysPrivate(t *testing.T) {
	m := module.Module{Slug: "m", Chaos: module.Chaos{Packs: []string{"mis"}}}
	d, st, run := fixture(t, m)
	d.WithPacks(packOf(pkgchaos.Incident{ID: "decoy", Effect: pkgchaos.Effect{Params: map[string]string{"name": "checkout", "message": "memory spike", "role": "observability"}}}))
	addAlert(t, st, run.ID, "decoy", pkgchaos.LayerMisinformation, false)
	if err := d.Tick(context.Background(), reload(t, st, run.ID), m); err != nil {
		t.Fatal(err)
	}
	if n := len(narration(t, d, run.ID)); n != 0 {
		t.Fatalf("role-scoped clue must not enter the public log, got %d lines", n)
	}
	ev := eventsOf(t, st, "story.narrator")
	if len(ev) != 1 || ev[0].Visibility != "role" || ev[0].RoleID == nil || *ev[0].RoleID != "observability" {
		t.Fatalf("expected one role-scoped event: %+v", ev)
	}
}

func TestWhispersDripWithStoryAndStayPrivate(t *testing.T) {
	m := module.Module{
		Slug:  "m",
		Beats: []module.Beat{timeBeat("b1", "scripted", "time"), timeBeat("b2", "scripted", "time")},
		Briefings: []module.Briefing{
			{RoleID: "observability", Whispers: []string{"first whisper", "second whisper", "third whisper"}},
			{RoleID: "security", Whispers: []string{"sec whisper"}},
		},
	}
	d, st, run := fixture(t, m)
	ctx := context.Background()
	_ = d.Tick(ctx, reload(t, st, run.ID), m) // reveals b1 -> one whisper per role
	cur := ParseCursor(reload(t, st, run.ID).StoryCursor)
	if len(cur.Whispers["observability"]) != 1 || len(cur.Whispers["security"]) != 1 {
		t.Fatalf("expected 1 whisper each after the first beat: %+v", cur.Whispers)
	}
	_ = d.Tick(ctx, reload(t, st, run.ID), m) // b2 -> second observability whisper
	_ = d.Tick(ctx, reload(t, st, run.ID), m) // nothing new
	cur = ParseCursor(reload(t, st, run.ID).StoryCursor)
	if len(cur.Whispers["observability"]) != 2 || len(cur.Whispers["security"]) != 1 {
		t.Fatalf("whispers must follow beats and never repeat: %+v", cur.Whispers)
	}
	for _, e := range eventsOf(t, st, "story.narrator") {
		if strings.Contains(string(e.Payload), "whisper") && e.Visibility != "role" {
			t.Fatalf("whisper leaked with visibility %q", e.Visibility)
		}
	}
	for _, l := range narration(t, d, run.ID) {
		if strings.Contains(l.Text, "whisper") {
			t.Fatalf("whisper persisted into the public log: %q", l.Text)
		}
	}
}

func TestPlayerWhisperIsPlayerScoped(t *testing.T) {
	d, st, run := fixture(t, module.Module{Slug: "m"})
	if err := d.WhisperPlayer(context.Background(), run.ID, "p1", "psst"); err != nil {
		t.Fatal(err)
	}
	ev := eventsOf(t, st, "story.narrator")
	if len(ev) != 1 || ev[0].Visibility != "player" || ev[0].PlayerID == nil || *ev[0].PlayerID != "p1" {
		t.Fatalf("whisper must be player-scoped: %+v", ev)
	}
}

func TestCounterplayDefeatShiftsToFinaleAndAftermath(t *testing.T) {
	m := module.Module{
		Slug: "m",
		Beats: []module.Beat{
			timeBeat("open", "scripted", "time"),
			timeBeat("storm", "chaos", "time"),
			{ID: "finale", Title: "finale", Kind: "scripted", Body: "the goose falls", Speaker: "honkbert", Trigger: module.Trigger{On: TriggerDefeat}},
			{ID: "after", Title: "after", Kind: "scripted", Body: "the fallout", Speaker: "honkbert", Trigger: module.Trigger{On: TriggerAftermath}},
		},
	}
	d, st, run := fixture(t, m)
	var defeatedWith string
	d.WithDefeater(func(ctx context.Context, runID, finaleID string) error {
		defeatedWith = finaleID
		return st.Q.SetRunChaos(ctx, storegen.SetRunChaosParams{Chaos: run.Chaos, DirectorState: jsonx.ToString(map[string]bool{"defeated": true}), ID: runID})
	})
	ctx := context.Background()
	_ = st.Q.SetRunNarratorMood(ctx, storegen.SetRunNarratorMoodParams{NarratorMood: "taunting", ID: run.ID})

	// Not enough counterplay yet: the goose stays undefeated and the finale is held back.
	for i := 0; i < 3; i++ {
		addAlert(t, st, run.ID, "i", pkgchaos.LayerWorkload, true)
	}
	_ = d.Tick(ctx, reload(t, st, run.ID), m)
	if defeatedWith != "" || ParseCursor(reload(t, st, run.ID).StoryCursor).Finale {
		t.Fatal("goose must not be defeated below the counterplay threshold")
	}
	revealed := func(id string) bool {
		b, _ := st.Q.GetBeat(ctx, id)
		return b.RevealedAt != nil
	}
	if revealed("finale") || revealed("after") {
		t.Fatal("closing-act beats must not fire before defeat")
	}

	addAlert(t, st, run.ID, "i", pkgchaos.LayerWorkload, true) // fourth contained, none active
	_ = d.Tick(ctx, reload(t, st, run.ID), m)                  // defeat + finale
	if defeatedWith != "finale" || !revealed("finale") {
		t.Fatalf("defeat should carry and reveal the finale beat (got %q)", defeatedWith)
	}
	r := reload(t, st, run.ID)
	if r.NarratorMood != "calm" || !ParseCursor(r.StoryCursor).Finale {
		t.Fatalf("narrative should settle into the finale: mood=%s", r.NarratorMood)
	}
	_ = d.Tick(ctx, reload(t, st, run.ID), m) // aftermath
	if !revealed("after") || !ParseCursor(reload(t, st, run.ID).StoryCursor).Aftermath {
		t.Fatal("aftermath beat should follow the finale")
	}
	if revealed("storm") {
		t.Fatal("chaos beats are skipped once the goose is beaten")
	}

	// The engine's stale tier must not drag the mood back up (FR-21).
	if err := d.SetMood(ctx, run.ID, api.NarratorMoodChaotic); err != nil {
		t.Fatal(err)
	}
	if reload(t, st, run.ID).NarratorMood != "calm" {
		t.Fatal("mood must stay calm after defeat")
	}
}

func TestDefeatWithoutAuthoredBeatsNarratesGenericFinale(t *testing.T) {
	m := module.Module{Slug: "m"}
	d, st, run := fixture(t, m)
	// The flag may be set externally (host/engine); the director just reacts.
	_ = st.Q.SetRunChaos(context.Background(), storegen.SetRunChaosParams{Chaos: run.Chaos, DirectorState: `{"defeated":true}`, ID: run.ID})
	for i := 0; i < 3; i++ {
		_ = d.Tick(context.Background(), reload(t, st, run.ID), m)
	}
	var finale, aftermath int
	for _, l := range narration(t, d, run.ID) {
		switch {
		case strings.Contains(l.Text, "cornered"):
			finale++
		case strings.HasPrefix(l.Text, "Aftermath"):
			aftermath++
		}
	}
	if finale != 1 || aftermath != 1 {
		t.Fatalf("generic finale/aftermath exactly once, got %d/%d", finale, aftermath)
	}
}

func TestCornered(t *testing.T) {
	ts := "t"
	c := storegen.ChaosAlert{ContainedAt: &ts}
	active := storegen.ChaosAlert{Status: "active"}
	if Cornered([]storegen.ChaosAlert{c, c, c}) {
		t.Error("three contained is not enough")
	}
	if !Cornered([]storegen.ChaosAlert{c, c, c, c}) {
		t.Error("four contained and none active corners the goose")
	}
	if Cornered([]storegen.ChaosAlert{c, c, c, c, active}) {
		t.Error("an active incident means the goose is still loose")
	}
}
