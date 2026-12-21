package tui

import (
	"context"
	"errors"
	"testing"
	"time"
)

func TestDiscoverCollectsEverything(t *testing.T) {
	b := &fakeBackend{
		ConfigF: func() ConfigInfo { return ConfigInfo{File: "/c.yaml", Kubeconfig: "/k"} },
		DoctorF: func(context.Context) ([]Check, bool) { return []Check{{Name: "kubeconfig", Passed: true}}, true },
		TokensF: func() []string { return []string{"hetzner"} },
		SessionsF: func(context.Context) ([]SessionInfo, error) {
			return []SessionInfo{{ID: "s1", Name: "one", Host: true, Reachable: true}}, nil
		},
		DaemonF: func(context.Context) bool { return true },
		ModulesF: func(_ context.Context, id string) ([]ModuleInfo, error) {
			if id == "" {
				return []ModuleInfo{{Slug: "a", Title: "A"}, {Slug: "b", Title: "B"}}, nil
			}
			return []ModuleInfo{{Slug: "b", Title: "B (operator)"}}, nil
		},
	}
	s := Discover(context.Background(), b)
	if s.Config.File != "/c.yaml" || !s.ChecksRan || len(s.Checks) != 1 || len(s.Tokens) != 1 ||
		len(s.Sessions) != 1 || !s.DaemonUp {
		t.Fatalf("incomplete snapshot: %+v", s)
	}
	if len(s.Modules) != 2 || s.Modules[1].Title != "B (operator)" {
		t.Fatalf("operator modules must override embedded ones by slug, got %+v", s.Modules)
	}
	if len(s.Probes) != 0 {
		t.Fatalf("no probe should have failed: %v", s.Probes)
	}
}

func TestDiscoverBoundsSlowProbe(t *testing.T) {
	old := probeTimeout
	probeTimeout = 200 * time.Millisecond
	t.Cleanup(func() { probeTimeout = old })
	b := &fakeBackend{SessionsF: func(ctx context.Context) ([]SessionInfo, error) {
		<-ctx.Done()
		return nil, ctx.Err()
	}}
	start := time.Now()
	s := Discover(context.Background(), b)
	if time.Since(start) > time.Second {
		t.Fatalf("Discover took %v", time.Since(start))
	}
	if s.Probes["sessions"] == nil {
		t.Fatalf("slow sessions probe must be recorded: %v", s.Probes)
	}
}

func TestDiscoverBoundsProbeThatIgnoresContext(t *testing.T) {
	old := probeTimeout
	probeTimeout = 100 * time.Millisecond
	t.Cleanup(func() { probeTimeout = old })
	release := make(chan struct{})
	t.Cleanup(func() { close(release) })
	b := &fakeBackend{DoctorF: func(context.Context) ([]Check, bool) { <-release; return nil, true }}
	start := time.Now()
	s := Discover(context.Background(), b)
	if time.Since(start) > time.Second || s.Probes["doctor"] == nil {
		t.Fatalf("a probe ignoring ctx must still be bounded: %v %v", time.Since(start), s.Probes)
	}
}

func TestDiscoverBrokenConfigStillRuns(t *testing.T) {
	b := &fakeBackend{
		ConfigF:  func() ConfigInfo { return ConfigInfo{Err: errors.New("yaml: bad")} },
		ModulesF: func(context.Context, string) ([]ModuleInfo, error) { return []ModuleInfo{{Slug: "a"}}, nil },
	}
	s := Discover(context.Background(), b)
	if s.Probes["config"] == nil || len(s.Modules) != 1 {
		t.Fatalf("broken config must be recorded and discovery continue: %+v", s)
	}
}

func TestDiscoverSkipsDoctorWithoutCluster(t *testing.T) {
	s := Discover(context.Background(), &fakeBackend{})
	if s.ChecksRan {
		t.Fatal("doctor reported as run when the backend skipped it")
	}
}
