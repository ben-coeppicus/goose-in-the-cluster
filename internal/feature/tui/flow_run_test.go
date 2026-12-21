package tui

import (
	"context"
	"errors"
	"reflect"
	"testing"
	"time"
)

func hostBackend(mods ...ModuleInfo) *fakeBackend {
	return &fakeBackend{
		ConfigF: func() ConfigInfo { return ConfigInfo{DaemonAddr: "127.0.0.1:7878"} },
		SessionsF: func(context.Context) ([]SessionInfo, error) {
			return []SessionInfo{{ID: "s1", Name: "mine", Host: true, Reachable: true}}, nil
		},
		ModulesF: func(context.Context, string) ([]ModuleInfo, error) { return mods, nil },
	}
}

var twoModules = []ModuleInfo{
	{Slug: "locked-one", Title: "The Audit", Company: "gagglecorp", Length: "long", Difficulty: "hard", Locked: true},
	{Slug: "first-day", Title: "First Day on the Job", Company: "featherworks", Length: "short", Difficulty: "easy"},
	{Slug: "fleet-fever", Title: "Fleet Fever", Company: "honkart", Length: "medium", Difficulty: "medium"},
}

// toPicker continues the hosted session and waits for the module list.
func toPicker(h *harness) {
	h.t.Helper()
	h.enter() // Continue "mine" (host)
	h.drain(300 * time.Millisecond)
	h.mustContain("Which module")
}

func TestPickerListsModulesWithTitleAndDifficulty(t *testing.T) {
	h := newHarness(t, hostBackend(twoModules...))
	toPicker(h)
	h.mustContain("First Day on the Job")
	h.mustContain("easy")
	h.mustContain("Fleet Fever")
}

func TestLockedModulesDisabled(t *testing.T) {
	b := hostBackend(twoModules...)
	h := newHarness(t, b)
	toPicker(h)
	h.mustContain("Locked until you finish earlier modules: The Audit")
	h.enter() // first selectable module
	h.enter() // no advanced options
	h.enter() // start
	h.drain(300 * time.Millisecond)
	if b.called("StartRun") != 1 {
		t.Fatalf("StartRun called %d times", b.called("StartRun"))
	}
}

func TestEmptyModulesShowsSourcesHint(t *testing.T) {
	h := newHarness(t, hostBackend())
	h.enter()
	h.drain(300 * time.Millisecond)
	h.mustContain("goose content sources add")
}

func TestModulesFallBackToDiscoveredOnes(t *testing.T) {
	b := hostBackend()
	calls := 0
	b.ModulesF = func(_ context.Context, id string) ([]ModuleInfo, error) {
		calls++
		if id == "" {
			return twoModules[1:], nil // embedded, found by discovery
		}
		return nil, errors.New("operator down") // the session's list fails
	}
	h := newHarness(t, b)
	toPicker(h)
	h.mustContain("Fleet Fever")
}

func TestAdvancedDefaultsToCLIDefaults(t *testing.T) {
	var got RunOptions
	b := hostBackend(twoModules...)
	b.StartRunF = func(_ context.Context, id string, o RunOptions) (RunResult, error) {
		if id != "s1" {
			t.Errorf("session id = %q", id)
		}
		got = o
		return RunResult{RunID: "r1", Title: "First Day on the Job"}, nil
	}
	h := newHarness(t, b)
	toPicker(h)
	h.enter() // first-day
	h.enter() // advanced: no
	h.enter() // start
	h.drain(300 * time.Millisecond)
	if !reflect.DeepEqual(got, RunOptions{Module: "first-day"}) {
		t.Fatalf("options = %+v, want only the module", got)
	}
}

func TestSoloToggleSetsSolo(t *testing.T) {
	var got RunOptions
	b := hostBackend(twoModules...)
	b.StartRunF = func(_ context.Context, _ string, o RunOptions) (RunResult, error) {
		got = o
		return RunResult{RunID: "r1"}, nil
	}
	h := newHarness(t, b)
	toPicker(h)
	h.enter()       // module
	h.typeText("y") // advanced: yes (y advances)
	h.mustContain("Solo")
	h.typeText("y") // solo yes
	h.typeText("night")
	h.enter() // skin
	for i := 0; i < 6; i++ {
		h.enter() // scoring, hardening, chaos packs, campaign, chapter, flock
	}
	h.enter() // start
	h.drain(300 * time.Millisecond)
	if !got.Solo || got.Skin != "night" || got.Module != "first-day" {
		t.Fatalf("options = %+v", got)
	}
}

func TestStartRunErrorShown(t *testing.T) {
	b := hostBackend(twoModules...)
	b.StartRunF = func(context.Context, string, RunOptions) (RunResult, error) {
		return RunResult{}, errors.New("a run is already active")
	}
	h := newHarness(t, b)
	toPicker(h)
	h.enter()
	h.enter()
	h.enter()
	h.drain(300 * time.Millisecond)
	h.mustContain("a run is already active")
}

func TestSuccessShowsRunIDAndNextCommands(t *testing.T) {
	b := hostBackend(twoModules...)
	b.StartRunF = func(context.Context, string, RunOptions) (RunResult, error) {
		return RunResult{RunID: "run-42", Title: "First Day on the Job"}, nil
	}
	h := newHarness(t, b)
	toPicker(h)
	h.enter()
	h.enter()
	h.enter()
	h.drain(300 * time.Millisecond)
	h.mustContain("run-42")
	h.mustContain("goose host run status")
	h.mustContain("http://127.0.0.1:7878")
	h.enter()
	if !h.quit {
		t.Fatal("enter on the success screen quits the launcher")
	}
}
