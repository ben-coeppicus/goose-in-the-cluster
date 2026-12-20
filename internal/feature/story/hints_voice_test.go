package story

import (
	"strings"
	"testing"

	"github.com/ben-coeppicus/goose-in-the-cluster/internal/feature/content"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/jsonx"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/store/storegen"
	api "github.com/ben-coeppicus/goose-in-the-cluster/pkg/api"
	"github.com/ben-coeppicus/goose-in-the-cluster/pkg/module"
)

// TestHintDirectnessScalesWithMoodButStaysTrue covers FR-59/65: the same
// authored hint is plain when calm and oblique (never altered) under pressure.
func TestHintDirectnessScalesWithMoodButStaysTrue(t *testing.T) {
	s, st, ctx := newSvc(t)
	s.WithContent(content.New(st))
	flock := seedFlock(t, st)
	m := module.Module{
		Slug: "voice-module", Title: "Voice",
		DifficultyKnobs: module.DifficultyKnobs{InformationScarcity: 50},
		Objectives: []module.Objective{{
			ID: "o", Title: "Fix", Verb: "fix", Verification: "monitoring",
			Hints: []string{"Look at the CronJob. It runs nightly.", "Second. More detail.", "Third. Everything."},
		}},
	}
	if _, err := st.Q.CreateContentSource(ctx, storegen.CreateContentSourceParams{ID: "t", RepoUrl: "https://example.test/r", Kind: "community", State: "synced"}); err != nil {
		t.Fatal(err)
	}
	if err := st.Q.UpsertModule(ctx, storegen.UpsertModuleParams{
		Slug: "voice-module", SourceID: "t", Title: "Voice", CompanySlug: "co", LengthBand: "short", Doc: jsonx.ToString(m), UpdatedAt: now(),
	}); err != nil {
		t.Fatal(err)
	}
	obj := "o"
	ask := func(mood api.NarratorMood, level int) string {
		runID := seedRun(t, st, flock, "voice-module")
		if err := st.Q.SetRunNarratorMood(ctx, storegen.SetRunNarratorMoodParams{NarratorMood: string(mood), ID: runID}); err != nil {
			t.Fatal(err)
		}
		p := seedPlayer(t, st, flock, "P", "intern")
		joinRun(t, st, runID, p, "intern")
		h, err := s.RequestHint(ctx, runID, p, api.HintRequest{ObjectiveId: &obj, Level: &level})
		if err != nil {
			t.Fatal(err)
		}
		return h.Text
	}
	if got := ask(api.NarratorMoodCalm, 1); got != "Look at the CronJob. It runs nightly." {
		t.Errorf("calm hint is the authored text, got %q", got)
	}
	taunt := ask(api.NarratorMoodTaunting, 1)
	if !strings.Contains(taunt, "Look at the CronJob.") || strings.Contains(taunt, "nightly") {
		t.Errorf("taunting level-1 hint is oblique but true: %q", taunt)
	}
	if got := ask(api.NarratorMoodTaunting, 3); !strings.Contains(got, "Third. Everything.") {
		t.Errorf("level 3 stays complete even at peak chaos: %q", got)
	}
}
