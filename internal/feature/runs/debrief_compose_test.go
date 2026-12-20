package runs

import (
	"strings"
	"testing"

	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/store/storegen"
)

func obj(id, mode, state string, progress float64, evidence string) storegen.Objective {
	return storegen.Objective{ID: id, Title: id, Verification: mode, State: state, Progress: progress, Evidence: evidence, Concepts: "[]"}
}

func TestEndingReflectsWhatMonitoringVerified(t *testing.T) {
	for _, tc := range []struct {
		name     string
		objs     []storegen.Objective
		defeated bool
		want     ending
	}{
		{"all verified", []storegen.Objective{obj("a", "monitoring", "verified", 100, "[]"), obj("b", "hybrid", "verified", 100, "[]")}, false, endingFullWin},
		{"declarations do not block a full win", []storegen.Objective{obj("a", "monitoring", "verified", 100, "[]"), obj("d", "declaration", "missed", 0, "[]")}, false, endingFullWin},
		{"some verified", []storegen.Objective{obj("a", "monitoring", "verified", 100, "[]"), obj("b", "monitoring", "missed", 0, "[]")}, false, endingPartial},
		{"progress only", []storegen.Objective{obj("a", "monitoring", "partial", 40, "[]")}, false, endingPartial},
		{"nothing landed", []storegen.Objective{obj("a", "monitoring", "missed", 0, "[]")}, false, endingRough},
		{"defeating the goose is progress", []storegen.Objective{obj("a", "monitoring", "missed", 0, "[]")}, true, endingPartial},
		{"declarations alone never win", []storegen.Objective{obj("d", "declaration", "verified", 100, "[]")}, false, endingRough},
	} {
		if got := endingFor(tc.objs, tc.defeated); got != tc.want {
			t.Errorf("%s: got %s want %s", tc.name, got, tc.want)
		}
	}
}

func TestSummaryIsHonestAndNeverHardFails(t *testing.T) {
	in := debriefInput{Objectives: []storegen.Objective{obj("a", "monitoring", "verified", 100, "[]"), obj("b", "monitoring", "missed", 0, "[]")}}
	s := summaryText(in)
	if !strings.Contains(s, "verified 1 of 2") || !strings.Contains(s, "partial ending") {
		t.Errorf("summary: %s", s)
	}
	in.Defeated = true
	if !strings.Contains(summaryText(in), "finale") {
		t.Error("goose defeat must shift the story to its finale")
	}
	rough := summaryText(debriefInput{Objectives: []storegen.Objective{obj("a", "monitoring", "missed", 0, "[]")}})
	if strings.Contains(strings.ToLower(rough), "fail") || strings.Contains(strings.ToLower(rough), "game over") {
		t.Errorf("no hard fail wording: %s", rough)
	}
}

func TestSlippedSectionNamesGaps(t *testing.T) {
	objs := []storegen.Objective{
		obj("ok", "monitoring", "verified", 100, `["fine"]`),
		obj("audit", "hybrid", "partial", 80, `["slipped: namespace x does not enforce pod-security \"baseline\""]`),
		obj("decl", "declaration", "missed", 0, "[]"),
	}
	sec := slippedSection(objs)
	if sec == nil {
		t.Fatal("expected a slipped section")
	}
	for _, want := range []string{"audit (80%)", "pod-security", "decl (0%)", "no monitored evidence"} {
		if !strings.Contains(sec.Body, want) {
			t.Errorf("slipped body missing %q: %s", want, sec.Body)
		}
	}
	if strings.Contains(sec.Body, "ok") && strings.Contains(sec.Body, "- ok") {
		t.Error("verified objective listed as slipped")
	}
	if slippedSection(objs[:1]) != nil {
		t.Error("nothing slipped => no section")
	}
}

func TestGooseAndTrailSections(t *testing.T) {
	contained := "2026-01-01T00:00:00Z"
	alerts := []storegen.ChaosAlert{{Layer: "workload", ContainedAt: &contained}, {Layer: "security"}, {Layer: "workload"}}
	sec := gooseSection(alerts, true)
	if sec == nil || !strings.Contains(sec.Body, "3 time(s)") || !strings.Contains(sec.Body, "2 workload") || !strings.Contains(sec.Body, "contained 1") || !strings.Contains(sec.Body, "defeated") {
		t.Fatalf("goose section: %+v", sec)
	}
	if gooseSection(nil, false) != nil || trailSection(0) != nil || trailSection(3) == nil {
		t.Error("empty sections must be omitted")
	}
}

func TestScoreChase(t *testing.T) {
	if !strings.Contains(scoreChaseSection(70, 70, true).Body, "new personal best") {
		t.Error("expected new best wording")
	}
	if !strings.Contains(scoreChaseSection(50, 80, false).Body, "chase it") {
		t.Error("expected chase wording")
	}
}

func TestTrailEntryFor(t *testing.T) {
	ev := storegen.Event{Type: "chaos.incident", Payload: `{"title":"Scale to zero","targetRef":"ns/Deployment/web"}`}
	action, res, ok := trailEntryFor(ev)
	if !ok || action != "The goose struck: Scale to zero" || res != "ns/Deployment/web" {
		t.Errorf("got %q %q %v", action, res, ok)
	}
	if _, _, ok := trailEntryFor(storegen.Event{Type: "cluster.vitals", Payload: "{}"}); ok {
		t.Error("telemetry must stay off the trail")
	}
	a, r, _ := trailEntryFor(storegen.Event{Type: "objective.verified", Payload: `{"objectiveId":"rotate"}`})
	if a != "Objective verified by monitoring: rotate" || r != "objective/rotate" {
		t.Errorf("got %q %q", a, r)
	}
}
