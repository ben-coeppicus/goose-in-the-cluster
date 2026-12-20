package cli

import (
	"path/filepath"
	"strings"
	"testing"

	api "github.com/ben-coeppicus/goose-in-the-cluster/pkg/api"
)

func TestOperatorCommandsNeedAnActiveSession(t *testing.T) {
	e := newEnv(t)
	for _, args := range [][]string{
		{"content", "list"}, {"content", "sources", "list"}, {"metrics", "status"}, {"metrics", "consent", "yes"},
	} {
		_, err := e.run("", args...)
		if err == nil || !strings.Contains(err.Error(), "no active session") {
			t.Errorf("%v: want no-session guidance, got %v", args, err)
		}
	}
}

func TestClientForUsesSessionToken(t *testing.T) {
	e := newEnv(t)
	op := newFakeOperator(t, map[string]any{"GET /metrics/status": api.MetricsStatus{Collector: "noop", Consent: "no"}})
	seedHostSession(t, e, op.URL, "", true)
	out, err := e.run("", "metrics", "status")
	if err != nil || !strings.Contains(out, "noop") {
		t.Fatalf("status: %v\n%s", err, out)
	}
	// --session picks a specific session; unknown ids are explained.
	if _, err := e.run("", "metrics", "status", "--session", "NOPE"); err == nil || !strings.Contains(err.Error(), "not found locally") {
		t.Fatalf("got %v", err)
	}
}

func TestMetricsConsent(t *testing.T) {
	e := newEnv(t)
	op := newFakeOperator(t, map[string]any{"PUT /metrics/consent": api.MetricsConsent{Choice: "yes"}})
	seedHostSession(t, e, op.URL, "", true)
	if _, err := e.run("", "metrics", "consent", "maybe"); err == nil || !strings.Contains(err.Error(), "exactly yes or no") {
		t.Fatalf("got %v", err)
	}
	if op.saw("PUT /metrics/consent") {
		t.Fatal("invalid answer must not reach the operator")
	}
	if out, err := e.run("", "metrics", "consent", "yes"); err != nil {
		t.Fatalf("consent: %v\n%s", err, out)
	}
	if !strings.Contains(op.bodies["PUT /metrics/consent"], `"choice":"yes"`) {
		t.Fatalf("body = %s", op.bodies["PUT /metrics/consent"])
	}
}

func TestMetricsCatalogAndOperatorErrors(t *testing.T) {
	e := newEnv(t)
	op := newFakeOperator(t, map[string]any{
		"GET /metrics/catalog": map[string]any{"points": []map[string]any{{"category": "gameplay", "name": "run.started", "description": "a run began"}}},
		"GET /metrics/status":  reply{403, map[string]any{"code": "forbidden", "message": "host only"}},
	})
	seedHostSession(t, e, op.URL, "", true)
	out, err := e.run("", "metrics", "catalog")
	if err != nil || !strings.Contains(out, "run.started") {
		t.Fatalf("catalog: %v\n%s", err, out)
	}
	_, err = e.run("", "metrics", "status")
	if err == nil || !strings.Contains(err.Error(), "host only") {
		t.Fatalf("operator error should surface: %v", err)
	}
}

func TestContentSources(t *testing.T) {
	e := newEnv(t)
	op := newFakeOperator(t, map[string]any{
		"GET /content/sources":            api.ContentSourceList{Items: []api.ContentSource{{Id: "SRC1", RepoUrl: "https://git/x", Kind: api.Community, State: "ready", ModuleCount: 3}}},
		"POST /content/sources":           reply{201, api.ContentSource{Id: "SRC2", RepoUrl: "https://git/y"}},
		"DELETE /content/sources/SRC1":    reply{204, nil},
		"POST /content/sources/SRC1/sync": reply{202, api.ContentSource{Id: "SRC1"}},
	})
	seedHostSession(t, e, op.URL, "", true)
	out, err := e.run("", "content", "sources", "list")
	if err != nil || !strings.Contains(out, "SRC1") || !strings.Contains(out, "https://git/x") {
		t.Fatalf("list: %v\n%s", err, out)
	}
	if out, err = e.run("", "content", "sources", "add", "https://git/y", "--ref", "v1"); err != nil || !strings.Contains(out, "SRC2") {
		t.Fatalf("add: %v\n%s", err, out)
	}
	if b := op.bodies["POST /content/sources"]; !strings.Contains(b, "https://git/y") || !strings.Contains(b, `"ref":"v1"`) {
		t.Fatalf("add body = %s", b)
	}
	if out, err = e.run("n\n", "content", "sources", "remove", "SRC1"); err != nil || op.saw("DELETE /content/sources/SRC1") {
		t.Fatalf("declined remove went through: %v\n%s", err, out)
	}
	if _, err = e.run("y\n", "content", "sources", "remove", "SRC1"); err != nil || !op.saw("DELETE /content/sources/SRC1") {
		t.Fatalf("remove: %v", err)
	}
	if _, err = e.run("", "content", "sources", "sync", "SRC1"); err != nil || !op.saw("POST /content/sources/SRC1/sync") {
		t.Fatalf("sync: %v", err)
	}
}

func TestContentListFromOperator(t *testing.T) {
	e := newEnv(t)
	op := newFakeOperator(t, map[string]any{
		"GET /modules": api.ModuleList{Items: []api.ModuleSummary{{Slug: "the-night-outage", Title: "The Night Outage", CompanySlug: "acme", LengthBand: "short", Difficulty: "easy", Unlocked: true}}},
	})
	seedHostSession(t, e, op.URL, "", true)
	out, err := e.run("", "content", "list")
	if err != nil || !strings.Contains(out, "the-night-outage") {
		t.Fatalf("list: %v\n%s", err, out)
	}
}

func TestContentValidateAndLocalListUseTheLoader(t *testing.T) {
	e := newEnv(t)
	empty := t.TempDir()
	out, err := e.run("", "content", "validate", empty)
	if err == nil && !strings.Contains(out, "valid") {
		t.Fatalf("validate output:\n%s", out)
	}
	if err != nil && !strings.Contains(err.Error(), "invalid") && !strings.Contains(err.Error(), "content") {
		t.Fatalf("unexpected validate error: %v", err)
	}
	if _, err := e.run("", "content", "validate", filepath.Join(empty, "missing")); err == nil || !strings.Contains(err.Error(), "readable directory") {
		t.Fatalf("got %v", err)
	}
	if _, err := e.run("", "content", "validate"); err == nil {
		t.Fatal("PATH is required")
	}
	if out, err = e.run("", "content", "list", "--path", empty); err != nil {
		t.Logf("empty dir list: %v\n%s", err, out)
	}
}
