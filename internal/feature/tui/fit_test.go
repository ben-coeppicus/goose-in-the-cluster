package tui

import (
	"context"
	"errors"
	"fmt"
	"io"
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
)

// minimum terminal: every screen must fit it (the player never sees a clipped
// input).
func fitHarness(t *testing.T, b Backend) *harness {
	t.Helper()
	h := newHarness(t, b)
	h.fit = true
	h.send(tea.WindowSizeMsg{Width: minWidth, Height: minHeight})
	return h
}

func busyBackend() *fakeBackend {
	failing := []Check{}
	for i := 0; i < 5; i++ {
		failing = append(failing, Check{Name: fmt.Sprintf("check-%d", i), Detail: strings.Repeat("something is wrong with this thing ", 3), Required: true})
	}
	return &fakeBackend{
		TokensF: func() []string { return []string{"hetzner"} },
		ConfigF: func() ConfigInfo {
			return ConfigInfo{File: "/Users/someone/.config/goose/with/a/very/long/path/config.yaml", DaemonAddr: "127.0.0.1:7878", MetricsEndpoint: "https://m.example"}
		},
		DoctorF: func(context.Context) ([]Check, bool) { return failing, true },
		SessionsF: func(context.Context) ([]SessionInfo, error) {
			return []SessionInfo{
				{ID: "a", Name: "my-night", Host: true, Reachable: true},
				{ID: "b", Name: "another-long-session-name", Reachable: true},
				{ID: "c", Name: "third", Reachable: false},
			}, nil
		},
		KubeconfigsF: []string{"/home/x/.kube/config", "/home/x/.kube/other"},
	}
}

func TestSummaryFitsTheMinimumTerminal(t *testing.T) {
	fitHarness(t, busyBackend())
}

func TestCreateFlowFitsTheMinimumTerminal(t *testing.T) {
	b := busyBackend()
	b.SessionsF = nil
	b.PreviewClusterF = func(context.Context, ClusterSpec) (ClusterPlan, error) {
		p := ClusterPlan{Cost: "€54.30/month", Token: "t"}
		for i := 0; i < 15; i++ {
			p.Rows = append(p.Rows, [2]string{"create", fmt.Sprintf("hcloud:server:node-%d", i)})
		}
		return p, nil
	}
	release := make(chan struct{})
	b.CreateClusterF = func(ctx context.Context, _ ClusterSpec, _ ClusterPlan, _ SessionSettings, out io.Writer) (CreateResult, error) {
		fmt.Fprintln(out, strings.Repeat("a very long progress line ", 12))
		<-release
		return CreateResult{SessionID: "s1", JoinCode: "JOIN-1234", HostKey: strings.Repeat("hk", 24), Kubeconfig: "/k", JobID: "j"}, nil
	}
	h := fitHarness(t, b)
	h.enter() // Create
	for i := 0; i < 4; i++ {
		h.enter()
	}
	h.typeText("y")
	answerSession(h)
	h.down() // yes
	h.enter()
	h.enter() // destination prefilled from config
	h.drain(100 * time.Millisecond)
	h.mustContain("Creating your cluster")
	close(release)
	h.drain(300 * time.Millisecond)
	h.mustContain("HOST KEY")
}

func TestRunPickerFitsTheMinimumTerminal(t *testing.T) {
	b := busyBackend()
	b.SessionsF = func(context.Context) ([]SessionInfo, error) {
		return []SessionInfo{{ID: "a", Name: "mine", Host: true, Reachable: true}}, nil
	}
	b.ModulesF = func(context.Context, string) ([]ModuleInfo, error) {
		var out []ModuleInfo
		for i := 0; i < 25; i++ {
			out = append(out, ModuleInfo{Slug: fmt.Sprintf("m%d", i), Title: fmt.Sprintf("A fairly long module title number %d", i), Company: "gagglecorp", Length: "medium", Difficulty: "hard", Locked: i%7 == 0})
		}
		return out, nil
	}
	h := fitHarness(t, b)
	h.enter()
	h.drain(300 * time.Millisecond)
	h.mustContain("Which module")
	h.enter()
	h.typeText("y") // advanced
	h.mustContain("Solo")
	h.typeText("n")
	for i := 0; i < 7; i++ {
		h.enter()
	}
}

func TestBYOFlowFitsTheMinimumTerminal(t *testing.T) {
	b := busyBackend()
	b.SessionsF = nil
	b.PreviewBYOF = func(context.Context, BYOTarget) (BYOPreview, error) { return manyRows(30), nil }
	h := fitHarness(t, b)
	h.down()
	h.enter()
	h.enter()
	h.enter()
	h.drain(100 * time.Millisecond)
	h.enter() // objects -> acknowledgement
	h.mustContain("Type disposable")
	h.typeText("disposable")
	h.enter()
	answerSession(h)
}

func TestJoinAndPlayerFitTheMinimumTerminal(t *testing.T) {
	b := busyBackend()
	b.SessionsF = nil
	h := fitHarness(t, b)
	h.down()
	h.down()
	h.enter()
	h.down() // host mode
	h.enter()
	h.typeText("https://operator.example.org:8443")
	h.enter()
	h.typeText("a-rather-long-host-key-value-to-mask")
	h.enter()
	h.enter()
	h.drain(200 * time.Millisecond)
}

func TestErrorScreensFitTheMinimumTerminal(t *testing.T) {
	b := busyBackend()
	b.SessionsF = nil
	b.PreviewClusterF = func(context.Context, ClusterSpec) (ClusterPlan, error) {
		return ClusterPlan{}, errors.New(strings.Repeat("the provider said no and then explained at length why ", 8))
	}
	h := fitHarness(t, b)
	h.enter()
	for i := 0; i < 4; i++ {
		h.enter()
	}
	h.drain(200 * time.Millisecond)
	h.mustContain("Could not plan")
}
