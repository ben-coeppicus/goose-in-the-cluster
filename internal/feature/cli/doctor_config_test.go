package cli

import (
	"context"
	"strings"
	"testing"

	"github.com/ben-coeppicus/goose-in-the-cluster/internal/feature/deploy"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/feature/doctor"
)

func stubDoctor(t *testing.T, checks ...doctor.Check) {
	t.Helper()
	old := runDoctor
	runDoctor = func(context.Context, deploy.Target) doctor.Report { return doctor.Report{Checks: checks} }
	t.Cleanup(func() { runDoctor = old })
}

func TestDoctorFailsOnBlockingCheck(t *testing.T) {
	e := newEnv(t)
	stubDoctor(t,
		doctor.Check{Name: "kubeconfig", Passed: true, Required: true, Detail: "ok"},
		doctor.Check{Name: "cluster-reachable", Passed: false, Required: true, Detail: "connection refused"},
		doctor.Check{Name: "tool-present", Passed: false, Detail: "kubectl missing"},
	)
	out, err := e.run("", "doctor")
	if err == nil || !strings.Contains(err.Error(), "1 blocking check") {
		t.Fatalf("want blocking failure, got %v\n%s", err, out)
	}
	for _, want := range []string{"FAIL", "warn", "pass", "connection refused", "daemon-reachable"} {
		if !strings.Contains(out, want) {
			t.Errorf("output missing %q:\n%s", want, out)
		}
	}
}

func TestDoctorPassesWithWarnings(t *testing.T) {
	e := newEnv(t)
	stubDoctor(t, doctor.Check{Name: "kubeconfig", Passed: true, Required: true})
	out, err := e.run("", "doctor")
	if err != nil {
		t.Fatalf("daemon down is only a warning: %v\n%s", err, out)
	}
	if !strings.Contains(out, "warning") {
		t.Fatalf("expected a warning summary:\n%s", out)
	}
}

func TestDoctorDaemonReachable(t *testing.T) {
	e := newEnv(t)
	fakeDaemonAddr(t, nil)
	stubDoctor(t, doctor.Check{Name: "kubeconfig", Passed: true, Required: true})
	out, err := e.run("", "doctor")
	if err != nil || !strings.Contains(out, "All checks passed") {
		t.Fatalf("doctor: %v\n%s", err, out)
	}
}

func TestConfigSetGetUnset(t *testing.T) {
	e := newEnv(t)
	if _, err := e.run("", "config", "set", "daemon.addr", "127.0.0.1:9999"); err != nil {
		t.Fatal(err)
	}
	t.Setenv("GOOSE_DAEMON_ADDR", "") // file value must be visible once env is cleared
	out, _ := e.run("", "config", "get", "daemon.addr")
	if strings.TrimSpace(out) != "127.0.0.1:9999" {
		t.Fatalf("get after set = %q", out)
	}
	if _, err := e.run("", "config", "unset", "daemon.addr"); err != nil {
		t.Fatal(err)
	}
	out, _ = e.run("", "config", "get", "daemon.addr")
	if strings.TrimSpace(out) != "127.0.0.1:7777" {
		t.Fatalf("get after unset = %q (want default)", out)
	}
	if _, err := e.run("", "config", "unset", "no.such"); err == nil {
		t.Fatal("unknown key should be rejected")
	}
}

func TestConfigUnsetCamelCaseKeyAndIdempotent(t *testing.T) {
	e := newEnv(t)
	if _, err := e.run("", "config", "unset", "session.rulesMode"); err != nil {
		t.Fatalf("unset with no file: %v", err)
	}
	if _, err := e.run("", "config", "set", "session.rulesMode", "race"); err != nil {
		t.Fatal(err)
	}
	if _, err := e.run("", "config", "unset", "session.rulesMode"); err != nil {
		t.Fatal(err)
	}
	if out, _ := e.run("", "config", "get", "session.rulesMode"); strings.TrimSpace(out) != "coop" {
		t.Fatalf("rulesMode = %q", out)
	}
}

func TestRootCommandTree(t *testing.T) {
	root := NewRootCommand()
	want := map[string][]string{
		"session":  {"create", "join", "end", "list", "status", "destroy"},
		"operator": {"deploy", "inspect", "undeploy"},
		"content":  {"list", "validate", "sources"},
		"metrics":  {"status", "consent", "catalog"},
		"config":   {"get", "set", "unset", "list", "path", "set-token"},
		"daemon":   {"status", "stop"},
	}
	for group, subs := range want {
		g, _, err := root.Find([]string{group})
		if err != nil || g.Name() != group {
			t.Fatalf("missing group %q", group)
		}
		for _, s := range subs {
			if c, _, err := g.Find([]string{s}); err != nil || c.Name() != s {
				t.Errorf("missing %s %s", group, s)
			}
		}
	}
	for _, name := range []string{"doctor", "version", "host"} {
		if c, _, _ := root.Find([]string{name}); c.Name() != name {
			t.Errorf("missing %q", name)
		}
	}
}
