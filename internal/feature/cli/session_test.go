package cli

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/localstore/localgen"
	api "github.com/ben-coeppicus/goose-in-the-cluster/pkg/api"
)

func hostSessionRoutes() map[string]any {
	code := "GOOSE-1234"
	name := "Table"
	return map[string]any{
		"POST /auth/host": api.TokenResponse{Token: "host-token", Principal: api.PrincipalHost},
		"GET /session": api.Session{
			Id: "SESSION1", JoinCode: &code, OperatorVersion: "dev",
			Settings: api.SessionSettings{Name: &name},
		},
	}
}

func TestSessionCreateFullFlow(t *testing.T) {
	e := newEnv(t)
	op := newFakeOperator(t, hostSessionRoutes())
	e.op.tunnelURL = op.URL
	e.prov.job.Id = "job1"

	out, err := e.run("", "session", "create", "--yes", "--metrics", "no", "--name", "Table", "--rules-mode", "race", "--allow-spectators=false")
	if err != nil {
		t.Fatalf("create: %v\n%s", err, out)
	}
	if e.prov.provision != 1 || len(e.op.deploys) != 1 {
		t.Fatalf("provision=%d deploys=%d", e.prov.provision, len(e.op.deploys))
	}
	d := e.op.deploys[0]
	if d.SessionName != "Table" || d.RulesMode != "race" || d.AllowSpectators || d.MetricsChoice == nil || *d.MetricsChoice {
		t.Fatalf("deploy options = %+v", d)
	}
	if e.op.targets[0].Kubeconfig != "/tmp/kc.yaml" || e.op.targets[0].BYO {
		t.Fatalf("target = %+v", e.op.targets[0])
	}
	if strings.Count(out, "HOST-KEY-123") != 1 || !strings.Contains(out, "GOOSE-1234") {
		t.Fatalf("output should show host key once and the join code:\n%s", out)
	}
	if tok, _ := e.kc.Get(sessionTokenKey("SESSION1")); tok != "host-token" {
		t.Fatalf("host token not in keychain: %q", tok)
	}
	if k, _ := e.kc.Get(hostKeyKey("SESSION1")); k != "HOST-KEY-123" {
		t.Fatalf("host key not in keychain: %q", k)
	}
	e.withLocal(func(l *local) {
		row, err := l.st.Q.GetLocalSession(context.Background(), "SESSION1")
		if err != nil || row.IsHost != 1 || row.ProvisionJobID != "job1" || row.KubeconfigPath != "/tmp/kc.yaml" || row.OperatorUrl != op.URL {
			t.Fatalf("row = %+v, %v", row, err)
		}
	})
	if len(e.ctl.ensured) != 1 || !e.ctl.ensured[0] {
		t.Fatalf("daemon should be (re)started once: %v", e.ctl.ensured)
	}
}

func TestSessionCreateAsksMetricsBeforeProvisioning(t *testing.T) {
	e := newEnv(t)
	out, err := e.run("", "session", "create", "--yes")
	if err == nil || !strings.Contains(err.Error(), "metrics choice required") {
		t.Fatalf("want forced choice error, got %v\n%s", err, out)
	}
	if e.prov.previews != 0 || e.prov.provision != 0 {
		t.Fatal("nothing may be provisioned before the metrics choice is made")
	}
}

func TestSessionCreateDeclineProvisioning(t *testing.T) {
	e := newEnv(t)
	out, err := e.run("n\n", "session", "create", "--metrics", "no")
	if err == nil || !strings.Contains(err.Error(), "aborted") {
		t.Fatalf("want abort, got %v\n%s", err, out)
	}
	if e.prov.provision != 0 {
		t.Fatal("declined confirmation must not provision")
	}
	if !strings.Contains(out, "€10") {
		t.Fatalf("cost estimate should be shown:\n%s", out)
	}
}

func TestSessionCreateNoDeployStopsAfterProvisioning(t *testing.T) {
	e := newEnv(t)
	out, err := e.run("", "session", "create", "--yes", "--no-deploy")
	if err != nil || e.prov.provision != 1 || len(e.op.deploys) != 0 {
		t.Fatalf("err=%v provision=%d deploys=%d\n%s", err, e.prov.provision, len(e.op.deploys), out)
	}
	if !strings.Contains(out, "goose operator deploy --kubeconfig /tmp/kc.yaml") {
		t.Fatalf("next step missing:\n%s", out)
	}
}

func TestSessionCreateFailureAfterProvisionExplainsRecovery(t *testing.T) {
	e := newEnv(t)
	e.prov.job.Id = "job9"
	e.op.tunnelURL = "http://127.0.0.1:1" // operator unreachable: host login fails
	_, err := e.run("", "session", "create", "--yes", "--metrics", "no")
	if err == nil || !strings.Contains(err.Error(), "goose session destroy job9") {
		t.Fatalf("error should say how to recover, got %v", err)
	}
}

func seedHostSession(t *testing.T, e *env, operatorURL, jobID string, host bool) {
	t.Helper()
	e.withLocal(func(l *local) {
		ctx := context.Background()
		ts := time.Now().UTC().Format(time.RFC3339Nano)
		if _, err := l.st.Q.UpsertLocalSession(ctx, localgen.UpsertLocalSessionParams{
			SessionID: "SESSION1", Name: "Table", OperatorUrl: operatorURL, JoinedAt: ts, LastSeenAt: ts,
		}); err != nil {
			t.Fatal(err)
		}
		isHost := int64(0)
		if host {
			isHost = 1
		}
		if err := l.st.Q.SetLocalSessionRuntime(ctx, localgen.SetLocalSessionRuntimeParams{
			ProvisionJobID: jobID, IsHost: isHost, LastSeenAt: ts, SessionID: "SESSION1",
		}); err != nil {
			t.Fatal(err)
		}
		_ = l.kc.Set(sessionTokenKey("SESSION1"), "tok")
	})
}

func TestSessionEndDisposesProvisionedClusterAfterConfirmation(t *testing.T) {
	e := newEnv(t)
	op := newFakeOperator(t, map[string]any{
		"POST /session/end": reply{202, api.SessionEndResult{DisposeCluster: true, State: "ended"}},
	})
	seedHostSession(t, e, op.URL, "job1", true)

	// Confirm the end, decline the disposal.
	out, err := e.run("y\nn\n", "session", "end")
	if err != nil {
		t.Fatalf("end: %v\n%s", err, out)
	}
	if !op.saw("POST /session/end") || len(e.prov.destroyed) != 0 {
		t.Fatalf("saw=%v destroyed=%v", op.requests, e.prov.destroyed)
	}
	if !strings.Contains(out, "goose session destroy job1") || e.ctl.stops != 1 {
		t.Fatalf("should tell how to destroy later and stop the daemon:\n%s", out)
	}
	e.withLocal(func(l *local) {
		row, _ := l.st.Q.GetLocalSession(context.Background(), "SESSION1")
		if row.Ended != 1 {
			t.Fatal("local session should be marked ended")
		}
	})
}

func TestSessionEndYesDestroysCluster(t *testing.T) {
	e := newEnv(t)
	op := newFakeOperator(t, map[string]any{
		"POST /session/end": reply{202, api.SessionEndResult{DisposeCluster: true}},
	})
	seedHostSession(t, e, op.URL, "job1", true)
	if out, err := e.run("", "session", "end", "--yes"); err != nil {
		t.Fatalf("end: %v\n%s", err, out)
	}
	if len(e.prov.destroyed) != 1 || e.prov.destroyed[0] != "job1" {
		t.Fatalf("destroyed = %v", e.prov.destroyed)
	}
}

func TestSessionEndBYOLeavesClusterAlone(t *testing.T) {
	e := newEnv(t)
	op := newFakeOperator(t, map[string]any{"POST /session/end": reply{202, api.SessionEndResult{}}})
	seedHostSession(t, e, op.URL, "", true)
	out, err := e.run("", "session", "end", "--yes")
	if err != nil || len(e.prov.destroyed) != 0 || !strings.Contains(out, "left running") {
		t.Fatalf("BYO end: %v destroyed=%v\n%s", err, e.prov.destroyed, out)
	}
}

func TestSessionEndDeclinedAndNonHost(t *testing.T) {
	e := newEnv(t)
	op := newFakeOperator(t, map[string]any{})
	seedHostSession(t, e, op.URL, "", true)
	if out, err := e.run("n\n", "session", "end"); err != nil || op.saw("POST /session/end") || !strings.Contains(out, "Aborted") {
		t.Fatalf("declined end must do nothing: %v\n%s", err, out)
	}
	seedHostSession(t, e, op.URL, "", false)
	if _, err := e.run("", "session", "end", "--yes"); err == nil || !strings.Contains(err.Error(), "only the host") {
		t.Fatalf("want host-only error, got %v", err)
	}
}

func TestSessionDestroyConfirms(t *testing.T) {
	e := newEnv(t)
	if out, err := e.run("n\n", "session", "destroy", "job1"); err != nil || len(e.prov.destroyed) != 0 {
		t.Fatalf("declined: %v %v\n%s", err, e.prov.destroyed, out)
	}
	if _, err := e.run("y\n", "session", "destroy", "job1"); err != nil || len(e.prov.destroyed) != 1 {
		t.Fatalf("confirmed: %v %v", err, e.prov.destroyed)
	}
	if _, err := e.run("", "session", "destroy", "job2", "--yes"); err != nil || len(e.prov.destroyed) != 2 {
		t.Fatalf("--yes: %v %v", err, e.prov.destroyed)
	}
}

func TestSessionListFallsBackToLocalStore(t *testing.T) {
	e := newEnv(t)
	seedHostSession(t, e, "http://op.example", "", true)
	out, err := e.run("", "session", "list")
	if err != nil || !strings.Contains(out, "SESSION1") || !strings.Contains(out, "active") {
		t.Fatalf("list: %v\n%s", err, out)
	}
}

func TestSessionListAndStatusViaDaemon(t *testing.T) {
	e := newEnv(t)
	sid, op := "SESSION9", "http://op.example"
	fakeDaemonAddr(t, map[string]any{
		"/api/v1/local/sessions": api.LocalSessionList{Items: []api.LocalSessionRef{{SessionId: sid, OperatorUrl: op}}},
		"/api/v1/local/state": api.LocalState{
			Connection: api.Connected, GooseVersion: "dev", SessionId: &sid, OperatorUrl: &op,
		},
	})
	out, err := e.run("", "session", "list")
	if err != nil || !strings.Contains(out, sid) {
		t.Fatalf("list: %v\n%s", err, out)
	}
	if out, err = e.run("", "session", "status"); err != nil || !strings.Contains(out, sid) || !strings.Contains(out, "connected") {
		t.Fatalf("status: %v\n%s", err, out)
	}
}

func TestSessionStatusWithoutDaemonIsActionable(t *testing.T) {
	e := newEnv(t)
	_, err := e.run("", "session", "status")
	if err == nil || !strings.Contains(err.Error(), "daemon is not running") {
		t.Fatalf("got %v", err)
	}
}

func TestSessionJoinRequiresCodeOrHostKey(t *testing.T) {
	e := newEnv(t)
	if _, err := e.run("", "session", "join"); err == nil || !strings.Contains(err.Error(), "join code") {
		t.Fatalf("got %v", err)
	}
	if _, err := e.run("", "session", "join", "--host-key", "K"); err == nil || !strings.Contains(err.Error(), "--operator-url") {
		t.Fatalf("got %v", err)
	}
}

func TestSessionJoinAsHostWithKey(t *testing.T) {
	e := newEnv(t)
	op := newFakeOperator(t, hostSessionRoutes())
	out, err := e.run("", "session", "join", "--host-key", "KEY", "--operator-url", op.URL)
	if err != nil || !strings.Contains(out, "GOOSE-1234") {
		t.Fatalf("join: %v\n%s", err, out)
	}
	if len(e.ctl.ensured) != 1 {
		t.Fatalf("daemon not started: %v", e.ctl.ensured)
	}
	if _, err := e.run("", "session", "join", "--host-key", "KEY", "--operator-url", "http://127.0.0.1:1"); err == nil {
		t.Fatal("unreachable operator should fail")
	}
}

func TestSessionJoinAsPlayerRecordsSessionAndStartsDaemon(t *testing.T) {
	e := newEnv(t)
	name := "Table"
	op := newFakeOperator(t, map[string]any{
		"POST /auth/join": api.TokenResponse{Token: "player-token", Principal: api.PrincipalPlayer, Player: &api.Player{Id: "PLAYER1", DisplayName: "Ada"}},
		"GET /session":    api.Session{Id: "SESSION1", OperatorVersion: "dev", Settings: api.SessionSettings{Name: &name}},
	})
	out, err := e.run("", "session", "join", "GOOSE-1234", "--operator-url", op.URL, "--name", "Ada")
	if err != nil {
		t.Fatalf("join: %v\n%s", err, out)
	}
	if tok, _ := e.kc.Get(sessionTokenKey("SESSION1")); tok != "player-token" {
		t.Fatalf("token = %q", tok)
	}
	if !strings.Contains(op.bodies["POST /auth/join"], "GOOSE-1234") {
		t.Fatalf("join body = %s", op.bodies["POST /auth/join"])
	}
	if len(e.ctl.ensured) != 1 || !e.ctl.ensured[0] {
		t.Fatalf("daemon should be restarted to resume the new session: %v", e.ctl.ensured)
	}
	e.withLocal(func(l *local) {
		row, err := l.st.Q.GetLocalSession(context.Background(), "SESSION1")
		if err != nil || row.PlayerID != "PLAYER1" || row.IsHost != 0 {
			t.Fatalf("row = %+v, %v", row, err)
		}
	})
	// No role yet, so credentials are deferred with a warning, not a failure.
	if !strings.Contains(out, "No cluster credentials yet") {
		t.Fatalf("expected credentials warning:\n%s", out)
	}
}

func TestParseJoinTarget(t *testing.T) {
	for _, c := range []struct{ in, code, url string }{
		{"ABC-123", "ABC-123", ""},
		{"https://op.example:8443/join/ABC-123", "ABC-123", "https://op.example:8443"},
		{"http://127.0.0.1:9000/?code=XYZ", "XYZ", "http://127.0.0.1:9000"},
		{"", "", ""},
	} {
		code, url := parseJoinTarget(c.in)
		if code != c.code || url != c.url {
			t.Errorf("parseJoinTarget(%q) = %q, %q; want %q, %q", c.in, code, url, c.code, c.url)
		}
	}
}
