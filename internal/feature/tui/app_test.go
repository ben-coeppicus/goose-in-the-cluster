package tui

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
)

func TestNextStepsNoSession(t *testing.T) {
	got := nextSteps(Snapshot{})
	want := []StepKind{StepCreate, StepBYO, StepJoin, StepQuit}
	if len(got) != len(want) {
		t.Fatalf("got %+v", got)
	}
	for i, k := range want {
		if got[i].Kind != k {
			t.Fatalf("step %d = %v, want %v", i, got[i].Kind, k)
		}
	}
}

func TestNextStepsWithHostSession(t *testing.T) {
	got := nextSteps(Snapshot{Sessions: []SessionInfo{
		{ID: "p", Name: "player-one"},
		{ID: "h", Name: "my-night", Host: true},
	}})
	if got[0].Kind != StepContinue || got[0].SessionID != "h" {
		t.Fatalf("a host session must come first, got %+v", got)
	}
	if got[1].Kind != StepContinue || got[1].SessionID != "p" {
		t.Fatalf("player session second, got %+v", got)
	}
	if got[0].Label == "" || got[0].Label == got[1].Label {
		t.Fatalf("labels must name the session: %+v", got[:2])
	}
}

func TestNextStepsEndedSessionsNotOffered(t *testing.T) {
	for _, s := range nextSteps(Snapshot{Sessions: []SessionInfo{{ID: "x", Name: "old", Ended: true}}}) {
		if s.Kind == StepContinue {
			t.Fatalf("ended session offered: %+v", s)
		}
	}
}

func TestDiscoverMsgMovesToSummary(t *testing.T) {
	h := newHarness(t, &fakeBackend{
		ModulesF: func(context.Context, string) ([]ModuleInfo, error) { return []ModuleInfo{{Slug: "a", Title: "A"}}, nil },
	})
	h.mustContain("Create a new cluster")
	h.mustContain("1 module")
}

func TestSummaryShowsBlockingFailWithFix(t *testing.T) {
	h := newHarness(t, &fakeBackend{
		DoctorF: func(context.Context) ([]Check, bool) {
			return []Check{{Name: "kubeconfig", Detail: "no kubeconfig at /nope", Required: true}}, true
		},
	})
	h.mustContain("no kubeconfig at /nope")
}

func TestBrokenConfigSummaryOffersGooseConfig(t *testing.T) {
	h := newHarness(t, &fakeBackend{ConfigF: func() ConfigInfo { return ConfigInfo{Err: errors.New("yaml: line 3")} }})
	h.mustContain("yaml: line 3")
	h.mustContain("goose config")
	h.mustContain("Create a new cluster") // still usable
}

func TestTooSmallTerminalShowsNotice(t *testing.T) {
	h := newHarness(t, &fakeBackend{})
	h.send(tea.WindowSizeMsg{Width: 40, Height: 10})
	h.mustContain("terminal too small")
	h.send(tea.WindowSizeMsg{Width: 100, Height: 30})
	h.mustNotContain("terminal too small")
}

func TestResizeZeroNoPanic(t *testing.T) {
	h := newHarness(t, &fakeBackend{})
	h.send(tea.WindowSizeMsg{Width: 0, Height: 0})
	_ = h.view()
	h.send(tea.WindowSizeMsg{Width: 1, Height: 1})
	_ = h.view()
}

func TestQuitStepQuits(t *testing.T) {
	h := newHarness(t, &fakeBackend{})
	h.esc() // Esc on the summary quits
	if !h.quit {
		t.Fatal("Esc on the summary must quit")
	}
}

func TestCtrlCQuits(t *testing.T) {
	h := newHarness(t, &fakeBackend{})
	h.send(tea.KeyPressMsg(tea.Key{Code: 'c', Mod: tea.ModCtrl}))
	if !h.quit {
		t.Fatal("ctrl+c must quit when idle")
	}
}

func TestSummaryFitsAShortTerminal(t *testing.T) {
	h := newHarness(t, &fakeBackend{
		ConfigF: func() ConfigInfo { return ConfigInfo{File: "/c.yaml"} },
		DoctorF: func(context.Context) ([]Check, bool) {
			return []Check{{Name: "operator", Detail: "not deployed"}, {Name: "kubeconfig", Detail: "missing", Required: true}}, true
		},
		SessionsF: func(context.Context) ([]SessionInfo, error) {
			return []SessionInfo{{ID: "a", Name: "one", Host: true, Reachable: true}, {ID: "b", Name: "two", Reachable: true}}, nil
		},
		ModulesF: func(context.Context, string) ([]ModuleInfo, error) { return []ModuleInfo{{Slug: "a"}}, nil },
	})
	h.send(tea.WindowSizeMsg{Width: 100, Height: 24})
	if lines := strings.Count(h.view(), "\n") + 1; lines > 24 {
		t.Fatalf("view is %d lines in a 24-line terminal:\n%s", lines, h.view())
	}
	h.mustContain("missing") // problems stay visible when compact
	h.mustContain("Quit")
}

func TestSummaryShowsDoctorTimeoutNotMissingCluster(t *testing.T) {
	old := probeTimeout
	probeTimeout = 100 * time.Millisecond
	t.Cleanup(func() { probeTimeout = old })
	release := make(chan struct{})
	t.Cleanup(func() { close(release) })
	h := newHarness(t, &fakeBackend{DoctorF: func(context.Context) ([]Check, bool) { <-release; return nil, true }})
	h.drain(400 * time.Millisecond)
	h.mustContain("did not answer")
	h.mustNotContain("no cluster configured yet")
}
