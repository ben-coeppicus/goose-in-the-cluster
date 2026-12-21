package main

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"
	"testing"

	"sigs.k8s.io/controller-runtime/pkg/client/fake"

	"github.com/ben-coeppicus/goose-in-the-cluster/internal/testutil/opwire"
)

// newTestClient wires a fake-cluster operator (join code TESTJOIN, host key
// testhost); the tool itself only speaks HTTP, so this exercises its real path.
func newTestClient(t *testing.T) *Client {
	t.Helper()
	k8s := fake.NewClientBuilder().WithScheme(opwire.Scheme()).Build()
	o := opwire.New(t, k8s)
	return &Client{Base: o.Server.URL, HostKey: "testhost", HTTP: http.DefaultClient}
}

type dashboard struct {
	Run *struct {
		Phase string `json:"phase"`
	} `json:"run"`
	Geese  []json.RawMessage `json:"geese"`
	Alerts []json.RawMessage `json:"alerts"`
}

func stage(t *testing.T, c *Client) dashboard {
	t.Helper()
	ctx := context.Background()
	tok, err := Token(ctx, c)
	if err != nil {
		t.Fatalf("token: %v", err)
	}
	var d dashboard
	if status, err := c.do(ctx, "GET", "/stage/dashboard", tok, nil, &d); err != nil || status != 200 {
		t.Fatalf("dashboard -> %d %v", status, err)
	}
	return d
}

func seed(t *testing.T, c *Client, s Scenario) {
	t.Helper()
	if err := Seed(context.Background(), c, s); err != nil {
		t.Fatalf("seed %s: %v", s, err)
	}
}

func TestSeedScenarios(t *testing.T) {
	tests := []struct {
		name  Scenario
		check func(t *testing.T, d dashboard)
	}{
		{Lobby, func(t *testing.T, d dashboard) {
			if d.Run != nil || len(d.Geese) != 3 {
				t.Fatalf("lobby: run=%v geese=%d", d.Run, len(d.Geese))
			}
		}},
		{MidRun, func(t *testing.T, d dashboard) {
			if d.Run == nil || len(d.Geese) < 6 {
				t.Fatalf("mid-run: run=%v geese=%d", d.Run, len(d.Geese))
			}
		}},
		{Incident, func(t *testing.T, d dashboard) {
			if len(d.Alerts) < 1 {
				t.Fatalf("incident: no alerts")
			}
		}},
		{Gathering, func(t *testing.T, d dashboard) {
			if len(d.Geese) < 30 {
				t.Fatalf("gathering: geese=%d", len(d.Geese))
			}
		}},
		{Debrief, func(t *testing.T, d dashboard) {
			if d.Run == nil || d.Run.Phase != "debrief" {
				t.Fatalf("debrief: run=%+v", d.Run)
			}
		}},
	}
	for _, tc := range tests {
		t.Run(string(tc.name), func(t *testing.T) {
			c := newTestClient(t)
			seed(t, c, tc.name)
			tc.check(t, stage(t, c))
		})
	}
}

func TestSeedRefusesADirtyOperator(t *testing.T) {
	c := newTestClient(t)
	seed(t, c, MidRun)
	err := Seed(context.Background(), c, Incident)
	if err == nil || !strings.Contains(err.Error(), "task dev:scenario") {
		t.Fatalf("err = %v, want a pointer to task dev:scenario", err)
	}
	if d := stage(t, c); d.Run == nil || len(d.Geese) != 6 {
		t.Fatalf("a refused seed must change nothing: run=%v geese=%d", d.Run, len(d.Geese))
	}
}

func TestUnknownScenarioListsValidNames(t *testing.T) {
	err := Seed(context.Background(), newTestClient(t), Scenario("nope"))
	if err == nil || !strings.Contains(err.Error(), "lobby") || !strings.Contains(err.Error(), "debrief") {
		t.Fatalf("err = %v", err)
	}
}

func TestTokenIsViewPrincipal(t *testing.T) {
	c := newTestClient(t)
	ctx := context.Background()
	tok, err := Token(ctx, c)
	if err != nil || tok == "" {
		t.Fatalf("token: %q %v", tok, err)
	}
	if status, _ := c.do(ctx, "GET", "/stage/dashboard", tok, nil, nil); status != 200 {
		t.Fatalf("view token on dashboard -> %d", status)
	}
	if status, _ := c.do(ctx, "POST", "/flocks", tok, map[string]any{"name": "x"}, nil); status != 401 && status != 403 {
		t.Fatalf("view token on a host endpoint -> %d, want 401/403", status)
	}
}

func TestSessionCode(t *testing.T) {
	code, err := SessionCode(context.Background(), newTestClient(t))
	if err != nil || code != "TESTJOIN" {
		t.Fatalf("code = %q %v", code, err)
	}
}
