package tui

import (
	"context"
	"errors"
	"io"
	"testing"
	"time"
)

// toJoin opens the join flow from a summary with no sessions.
func toJoin(h *harness) {
	h.t.Helper()
	h.down()
	h.down()
	h.enter()
	h.mustContain("How do you want to join?")
}

// joinRecorder returns a backend recording the JoinInput it receives.
func joinRecorder() (*fakeBackend, *JoinInput) {
	got := &JoinInput{}
	b := &fakeBackend{}
	b.JoinF = func(_ context.Context, j JoinInput, _ io.Writer) (JoinResult, error) {
		*got = j
		return JoinResult{SessionID: "s1", Role: "sre"}, nil
	}
	return b, got
}

func TestJoinAcceptsBareCodeAndTrimsSpaces(t *testing.T) {
	b, got := joinRecorder()
	h := newHarness(t, b)
	toJoin(h)
	h.enter() // as a player
	h.typeText("  ABC123  ")
	h.enter()
	h.enter() // display name
	h.enter() // operator URL
	h.drain(300 * time.Millisecond)
	if got.Raw != "ABC123" || got.HostKey != "" {
		t.Fatalf("join input = %+v", *got)
	}
}

func TestJoinAcceptsInviteLink(t *testing.T) {
	b, got := joinRecorder()
	h := newHarness(t, b)
	toJoin(h)
	h.enter()
	h.typeText(" https://op.example:8443/join/XYZ ")
	h.enter()
	h.enter()
	h.enter()
	h.drain(300 * time.Millisecond)
	if got.Raw != "https://op.example:8443/join/XYZ" {
		t.Fatalf("the link is passed through for the CLI parser, got %q", got.Raw)
	}
}

func TestJoinEmptyInputRejected(t *testing.T) {
	b, _ := joinRecorder()
	h := newHarness(t, b)
	toJoin(h)
	h.enter()
	h.enter() // empty code
	h.mustContain("join code")
	if b.called("Join") != 0 {
		t.Fatal("join ran with no code")
	}
}

func TestJoinAsHostRequiresURLAndKey(t *testing.T) {
	b, got := joinRecorder()
	h := newHarness(t, b)
	toJoin(h)
	h.down() // rejoin as host
	h.enter()
	h.enter() // empty operator URL
	h.mustContain("operator URL")
	h.typeText("https://op.example")
	h.enter()
	h.enter() // empty host key
	h.mustContain("host key")
	h.typeText("hk-secret")
	h.mustNotContain("hk-secret") // masked
	h.enter()
	h.enter() // kubeconfig: optional
	h.drain(300 * time.Millisecond)
	if got.OperatorURL != "https://op.example" || got.HostKey != "hk-secret" {
		t.Fatalf("join input = %+v", *got)
	}
}

func TestJoinErrorShownNotFatal(t *testing.T) {
	b := &fakeBackend{JoinF: func(context.Context, JoinInput, io.Writer) (JoinResult, error) {
		return JoinResult{}, errors.New("no such session")
	}}
	h := newHarness(t, b)
	toJoin(h)
	h.enter()
	h.typeText("NOPE")
	h.enter()
	h.enter()
	h.enter()
	h.drain(300 * time.Millisecond)
	h.mustContain("no such session")
	h.enter()
	h.mustContain("How do you want to join?") // form reopened
}

func TestJoinedHostGoesToModulePicker(t *testing.T) {
	b := &fakeBackend{JoinF: func(context.Context, JoinInput, io.Writer) (JoinResult, error) {
		return JoinResult{SessionID: "s1", Role: "host", Host: true}, nil
	}, ModulesF: func(context.Context, string) ([]ModuleInfo, error) { return twoModules, nil }}
	h := newHarness(t, b)
	toJoin(h)
	h.enter()
	h.typeText("CODE")
	h.enter()
	h.enter()
	h.enter()
	h.drain(500 * time.Millisecond)
	h.mustContain("Which module")
}

func TestJoinedPlayerSeesStatus(t *testing.T) {
	b, _ := joinRecorder()
	h := newHarness(t, b)
	toJoin(h)
	h.enter()
	h.typeText("CODE")
	h.enter()
	h.enter()
	h.enter()
	h.drain(400 * time.Millisecond)
	h.mustContain("Your role")
}

func playerSnapshotBackend(status PlayerStatus) *fakeBackend {
	return &fakeBackend{
		ConfigF: func() ConfigInfo { return ConfigInfo{DaemonAddr: "127.0.0.1:7878"} },
		SessionsF: func(context.Context) ([]SessionInfo, error) {
			return []SessionInfo{{ID: "s1", Name: "night", Reachable: true}}, nil
		},
		StatusF: func(context.Context, string) (PlayerStatus, error) { return status, nil },
	}
}

func TestPlayerViewShowsRoleAndGoosePlayerPointer(t *testing.T) {
	h := newHarness(t, playerSnapshotBackend(PlayerStatus{Session: "night", Role: "sre", Phase: "briefing", Player: "Ada"}))
	h.mustContain(`Continue "night" (player)`)
	h.enter()
	h.drain(300 * time.Millisecond)
	h.mustContain("sre")
	h.mustContain("briefing")
	h.mustContain("goose-player")
	h.mustContain("http://127.0.0.1:7878")
}

func TestEndedSessionPlayerView(t *testing.T) {
	h := newHarness(t, playerSnapshotBackend(PlayerStatus{Session: "night", Ended: true}))
	h.enter()
	h.drain(300 * time.Millisecond)
	h.mustContain("has ended")
}

func TestPlayerViewErrorShown(t *testing.T) {
	b := playerSnapshotBackend(PlayerStatus{})
	b.StatusF = func(context.Context, string) (PlayerStatus, error) {
		return PlayerStatus{}, errors.New("operator unreachable")
	}
	h := newHarness(t, b)
	h.enter()
	h.drain(300 * time.Millisecond)
	h.mustContain("operator unreachable")
}

func TestContinueHostSessionOpensModulePicker(t *testing.T) {
	b := &fakeBackend{SessionsF: func(context.Context) ([]SessionInfo, error) {
		return []SessionInfo{{ID: "s1", Name: "mine", Host: true, Reachable: true}}, nil
	}, ModulesF: func(context.Context, string) ([]ModuleInfo, error) { return twoModules, nil }}
	h := newHarness(t, b)
	h.enter()
	h.drain(300 * time.Millisecond)
	h.mustContain("Which module")
}
