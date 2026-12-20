package cli

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/spf13/cobra"

	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/opclient"
)

// hostReq is one recorded operator request.
type hostReq struct {
	Method, Path string
	Body         map[string]any
	Header       http.Header
}

// hostFake is an httptest operator: routes "METHOD /path" to canned replies.
type hostFake struct {
	t      *testing.T
	routes map[string]func(w http.ResponseWriter)
	reqs   []hostReq
}

func jsonReply(status int, body string) func(http.ResponseWriter) {
	return func(w http.ResponseWriter) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(status)
		_, _ = io.WriteString(w, body)
	}
}

// newHostFake starts the fake and points hostClient at it for the test.
func newHostFake(t *testing.T, routes map[string]func(http.ResponseWriter)) *hostFake {
	t.Helper()
	f := &hostFake{t: t, routes: routes}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		req := hostReq{Method: r.Method, Path: strings.TrimPrefix(r.URL.Path, opclient.APIPrefix), Header: r.Header}
		raw, _ := io.ReadAll(r.Body)
		if len(raw) > 0 {
			_ = json.Unmarshal(raw, &req.Body)
		}
		f.reqs = append(f.reqs, req)
		h, ok := routes[r.Method+" "+req.Path]
		if !ok {
			w.WriteHeader(http.StatusTeapot)
			return
		}
		h(w)
	}))
	t.Cleanup(srv.Close)
	old := hostClient
	hostClient = func(*cobra.Command) (*opclient.Client, func(), error) {
		c, err := opclient.NewClient(srv.URL, opclient.StaticToken("tok"))
		return c, func() {}, err
	}
	t.Cleanup(func() { hostClient = old })
	return f
}

// find returns the first recorded request for "METHOD /path", or nil.
func (f *hostFake) find(key string) *hostReq {
	for i := range f.reqs {
		if f.reqs[i].Method+" "+f.reqs[i].Path == key {
			return &f.reqs[i]
		}
	}
	return nil
}

// runHost executes `goose host ARGS` with stdin and returns combined output.
func runHost(t *testing.T, stdin string, args ...string) (string, error) {
	t.Helper()
	cmd := newHostCommand()
	var out bytes.Buffer
	cmd.SetOut(&out)
	cmd.SetErr(&out)
	cmd.SetIn(strings.NewReader(stdin))
	cmd.SetArgs(args)
	err := cmd.Execute()
	return out.String(), err
}

const hostRunJSON = `{"id":"RUN1","moduleSlug":"m","moduleTitle":"Mod","phase":"adventure","paused":true,"playerCount":2,
"chaos":{"tier":2,"budgetRemaining":5,"directorMode":"adaptive"},"frame":"one-flock","objectives":[],"settings":{},
"scoreboard":{"flock":{"dimensions":[],"total":3},"players":[],"runId":"RUN1","updatedAt":"2026-01-01T00:00:00Z"},"startedAt":"2026-01-01T00:00:00Z"}`

const hostSessionJSON = `{"id":"S1","activeRunId":"RUN1"}`

func TestHostFlockCreateBody(t *testing.T) {
	f := newHostFake(t, map[string]func(http.ResponseWriter){
		"POST /flocks": jsonReply(201, `{"id":"F1","name":"Alpha","playerIds":["p1","p2"],"homeNamespaces":["a"],"createdAt":"2026-01-01T00:00:00Z"}`),
	})
	out, err := runHost(t, "", "flock", "create", "Alpha", "--player", "p1", "--player", "p2", "--namespace", "a")
	if err != nil {
		t.Fatal(err, out)
	}
	req := f.find("POST /flocks")
	if req.Body["name"] != "Alpha" || len(req.Body["playerIds"].([]any)) != 2 || req.Header.Get("Idempotency-Key") == "" {
		t.Fatalf("bad request %+v", req)
	}
	if !strings.Contains(out, "F1") {
		t.Fatalf("output %q", out)
	}
}

func TestHostFlockListJSON(t *testing.T) {
	newHostFake(t, map[string]func(http.ResponseWriter){
		"GET /flocks": jsonReply(200, `{"items":[{"id":"F1","name":"Alpha","playerIds":[],"homeNamespaces":[],"createdAt":"2026-01-01T00:00:00Z"}]}`),
	})
	out, err := runHost(t, "", "flock", "list", "-o", "json")
	if err != nil {
		t.Fatal(err)
	}
	var v struct{ Items []map[string]any }
	if err := json.Unmarshal([]byte(out), &v); err != nil || len(v.Items) != 1 {
		t.Fatalf("not json: %q %v", out, err)
	}
	if _, err := runHost(t, "", "flock", "list", "-o", "xml"); err == nil {
		t.Fatal("expected bad --output error")
	}
}

func TestHostFlockRemoveConfirm(t *testing.T) {
	f := newHostFake(t, map[string]func(http.ResponseWriter){
		"DELETE /flocks/F1/members/p1": jsonReply(200, `{"id":"F1","name":"Alpha","playerIds":[],"homeNamespaces":[],"createdAt":"2026-01-01T00:00:00Z"}`),
	})
	if out, err := runHost(t, "n\n", "flock", "remove", "F1", "p1"); err != nil || !strings.Contains(out, "Aborted") {
		t.Fatalf("decline: %v %q", err, out)
	}
	if len(f.reqs) != 0 {
		t.Fatalf("declined confirm sent %d requests", len(f.reqs))
	}
	if out, err := runHost(t, "y\n", "flock", "remove", "F1", "p1"); err != nil {
		t.Fatal(err, out)
	}
	if f.find("DELETE /flocks/F1/members/p1") == nil {
		t.Fatal("no delete sent")
	}
}

func TestHostRunPauseUsesActiveRun(t *testing.T) {
	f := newHostFake(t, map[string]func(http.ResponseWriter){
		"GET /session":          jsonReply(200, hostSessionJSON),
		"POST /runs/RUN1/pause": jsonReply(200, hostRunJSON),
	})
	if out, err := runHost(t, "", "run", "pause"); err != nil || !strings.Contains(out, "paused") {
		t.Fatalf("%v %q", err, out)
	}
	if f.find("GET /session") == nil {
		t.Fatal("did not resolve the active run")
	}
	f2 := newHostFake(t, map[string]func(http.ResponseWriter){"POST /runs/OTHER/resume": jsonReply(200, hostRunJSON)})
	if _, err := runHost(t, "", "run", "resume", "--run", "OTHER"); err != nil {
		t.Fatal(err)
	}
	if f2.find("GET /session") != nil {
		t.Fatal("--run should skip session lookup")
	}
}

func TestHostRunStartBody(t *testing.T) {
	f := newHostFake(t, map[string]func(http.ResponseWriter){"POST /runs": jsonReply(201, hostRunJSON)})
	if out, err := runHost(t, "", "run", "start", "night-outage", "--flock", "F1", "--chaos-pack", "a", "--solo"); err != nil {
		t.Fatal(err, out)
	}
	b := f.find("POST /runs").Body
	if b["moduleSlug"] != "night-outage" || b["flockId"] != "F1" || b["solo"] != true {
		t.Fatalf("body %v", b)
	}
}

func TestHostRunResetAndClusterResetConfirm(t *testing.T) {
	f := newHostFake(t, map[string]func(http.ResponseWriter){
		"POST /runs/RUN1/reset": jsonReply(202, `{"state":"resetting"}`),
		"POST /cluster/reset":   jsonReply(202, `{"state":"resetting"}`),
	})
	_, _ = runHost(t, "no\n", "run", "reset", "--run", "RUN1")
	_, _ = runHost(t, "yes please\n", "cluster-reset")
	if len(f.reqs) != 0 {
		t.Fatal("declined/mistyped confirmations must not call the operator")
	}
	if _, err := runHost(t, "", "run", "reset", "--run", "RUN1", "--yes"); err != nil {
		t.Fatal(err)
	}
	if _, err := runHost(t, "reset cluster\n", "cluster-reset"); err != nil {
		t.Fatal(err)
	}
	if f.find("POST /runs/RUN1/reset") == nil || f.find("POST /cluster/reset") == nil {
		t.Fatalf("resets not sent: %+v", f.reqs)
	}
}

func TestHostChaosTune(t *testing.T) {
	f := newHostFake(t, map[string]func(http.ResponseWriter){"POST /runs/RUN1/chaos": jsonReply(200, hostRunJSON)})
	if out, err := runHost(t, "", "chaos", "tune", "--run", "RUN1", "--tier", "3", "--budget", "0", "--director", "manual"); err != nil {
		t.Fatal(err, out)
	}
	b := f.find("POST /runs/RUN1/chaos").Body
	if b["tier"] != float64(3) || b["budgetRemaining"] != float64(0) || b["directorMode"] != "manual" {
		t.Fatalf("body %v", b)
	}
	if _, err := runHost(t, "", "chaos", "tune", "--run", "RUN1"); err == nil {
		t.Fatal("expected nothing-to-tune error")
	}
	if _, err := runHost(t, "", "chaos", "tune", "--run", "RUN1", "--director", "wild"); err == nil {
		t.Fatal("expected invalid director error")
	}
}

func TestHostChaosFire(t *testing.T) {
	f := newHostFake(t, map[string]func(http.ResponseWriter){
		"POST /runs/RUN1/chaos/incidents": jsonReply(202, `{"id":"A1","incidentId":"oom","layer":"workload","severity":"high","status":"active","title":"OOM","firedAt":"2026-01-01T00:00:00Z"}`),
	})
	if out, err := runHost(t, "", "chaos", "fire", "oom", "--run", "RUN1", "--target", "deployment/x", "-y"); err != nil {
		t.Fatal(err, out)
	}
	b := f.find("POST /runs/RUN1/chaos/incidents").Body
	if b["incidentId"] != "oom" || b["targetRef"] != "deployment/x" {
		t.Fatalf("body %v", b)
	}
}

func TestHostErrorMapping(t *testing.T) {
	cases := []struct {
		status int
		body   string
		want   string
	}{
		{403, `{"code":"forbidden","message":"host only"}`, "host role"},
		{401, `{"code":"unauthorized","message":"expired"}`, "join"},
		{409, `{"code":"consent-unset","message":"metrics consent unset"}`, "goose metrics consent"},
		{409, `{"code":"run-active","message":"another run is active"}`, "end or reset"},
		{404, `{"code":"not-found","message":"no run"}`, "not found"},
		{502, `bad gateway`, "operator inspect"},
	}
	for _, c := range cases {
		newHostFake(t, map[string]func(http.ResponseWriter){"POST /runs": jsonReply(c.status, c.body)})
		_, err := runHost(t, "", "run", "start", "m")
		if err == nil || !strings.Contains(err.Error(), c.want) {
			t.Fatalf("status %d: err %v, want %q", c.status, err, c.want)
		}
	}
}

func TestHostNoActiveRun(t *testing.T) {
	newHostFake(t, map[string]func(http.ResponseWriter){"GET /session": jsonReply(200, `{"id":"S1"}`)})
	if _, err := runHost(t, "", "run", "status"); err == nil || !strings.Contains(err.Error(), "no active run") {
		t.Fatalf("got %v", err)
	}
}

func TestHostScoreAdjustBody(t *testing.T) {
	sb := `{"flock":{"dimensions":[],"total":1},"players":[],"runId":"RUN1","updatedAt":"2026-01-01T00:00:00Z"}`
	f := newHostFake(t, map[string]func(http.ResponseWriter){"PATCH /runs/RUN1/scores/p1": jsonReply(200, sb)})
	_, err := runHost(t, "", "score", "adjust", "p1", "teamwork=+2", "speed=-1.5", "--reason", "dispute", "--run", "RUN1", "-y")
	if f.find("PATCH /runs/RUN1/scores/p1") == nil {
		t.Fatalf("request not sent (err %v, reqs %+v)", err, f.reqs)
	}
	b := f.reqs[0].Body
	adj := b["adjustments"].([]any)
	if err != nil || b["reason"] != "dispute" || len(adj) != 2 || adj[1].(map[string]any)["delta"] != -1.5 {
		t.Fatalf("err %v body %v", err, b)
	}
	if _, err := runHost(t, "", "score", "adjust", "p1", "karma=1", "--reason", "x", "--run", "RUN1", "-y"); err == nil {
		t.Fatal("expected bad dimension error")
	}
}

func TestHostSessionControls(t *testing.T) {
	f := newHostFake(t, map[string]func(http.ResponseWriter){
		"POST /session/host":             jsonReply(200, `{"token":"t","expiresAt":"2026-01-01T00:00:00Z","player":{}}`),
		"POST /session/join-code/rotate": jsonReply(200, `{"joinCode":"HONK-42","joinLink":"goose://join/HONK-42"}`),
		"POST /session/end":              jsonReply(202, `{"state":"ending","disposeCluster":true}`),
	})
	if out, err := runHost(t, "", "transfer", "p2", "-y"); err != nil {
		t.Fatal(err, out)
	}
	if f.find("POST /session/host").Body["playerId"] != "p2" {
		t.Fatal("bad transfer body")
	}
	if out, err := runHost(t, "y\n", "rotate-code"); err != nil || !strings.Contains(out, "HONK-42") {
		t.Fatalf("%v %q", err, out)
	}
	if _, err := runHost(t, "no\n", "end"); err != nil || f.find("POST /session/end") != nil {
		t.Fatal("end must need the typed phrase")
	}
	if out, err := runHost(t, "end session\n", "end"); err != nil || !strings.Contains(out, "disposed") {
		t.Fatalf("%v %q", err, out)
	}
}

func TestHostStoryCommands(t *testing.T) {
	f := newHostFake(t, map[string]func(http.ResponseWriter){
		"POST /runs/RUN1/beats":          jsonReply(201, `{"id":"B1","title":"Boom","body":"x","kind":"narration"}`),
		"POST /runs/RUN1/assist":         jsonReply(202, `{}`),
		"POST /runs/RUN1/mute":           jsonReply(204, ``),
		"DELETE /runs/RUN1/messages/M1":  jsonReply(204, ``),
		"DELETE /runs/RUN1/mute/p1":      jsonReply(204, ``),
		"POST /runs/RUN1/cliffhanger":    jsonReply(200, hostRunJSON),
		"POST /runs/RUN1/reveal":         jsonReply(200, `{"eligible":3,"votesCast":2,"revealed":true,"runId":"RUN1","tally":[]}`),
		"POST /runs/RUN1/trail/7/unmask": jsonReply(200, `{"correct":true,"entry":{"seq":7,"action":"a","attribution":"unmasked","time":"2026-01-01T00:00:00Z"}}`),
	})
	r := []string{"--run", "RUN1"}
	run := func(args ...string) {
		t.Helper()
		if out, err := runHost(t, "", append(args, append(r, "-y")...)...); err != nil {
			t.Fatalf("%v: %v %s", args, err, out)
		}
	}
	run("beat", "--title", "Boom", "--body", "x", "--speaker", "honkbert")
	run("assist", "--note", "look at logs", "--player", "p1")
	run("mute", "p1", "--minutes", "5")
	if out, err := runHost(t, "", "mute", "p1", "--run", "RUN1", "-y"); err != nil || !strings.Contains(out, "p1 muted") {
		t.Fatalf("mute must print the player id on 204: %v %q", err, out)
	}
	run("unmute", "p1")
	run("message", "delete", "M1")
	run("cliffhanger", "To be continued")
	run("reveal")
	run("unmask", "7", "p9", "--evidence", "log")
	for k, want := range map[string][2]string{
		"POST /runs/RUN1/beats":          {"speaker", "honkbert"},
		"POST /runs/RUN1/assist":         {"playerId", "p1"},
		"POST /runs/RUN1/cliffhanger":    {"text", "To be continued"},
		"POST /runs/RUN1/trail/7/unmask": {"suspectPlayerId", "p9"},
	} {
		if req := f.find(k); req == nil || req.Body[want[0]] != want[1] {
			t.Fatalf("%s: %+v", k, req)
		}
	}
	if f.find("POST /runs/RUN1/mute").Body["durationMinutes"] != float64(5) {
		t.Fatal("mute minutes missing")
	}
	if _, err := runHost(t, "", "beat", "--body", "x"); err == nil {
		t.Fatal("beat without --title must fail")
	}
	if f.find("DELETE /runs/RUN1/mute/p1") == nil {
		t.Fatal("unmute did not call the operator")
	}
}

func TestHostDashboardRenders(t *testing.T) {
	dash := `{"generatedAt":"2026-01-01T00:00:00Z","flocks":[{"id":"F1","name":"Alpha","playerIds":["p1"],"homeNamespaces":[],"createdAt":"2026-01-01T00:00:00Z"}],
"runs":[` + hostRunJSON + `],"session":{"id":"S1","phase":"playing","playerCount":2,"joinCode":"HONK-1"},
"pending":{"flags":1,"openHonks":2,"roleRequests":0,"metricsConsent":"unset"},"strugglingPlayerIds":["p1"]}`
	newHostFake(t, map[string]func(http.ResponseWriter){"GET /host/dashboard": jsonReply(200, dash)})
	out, err := runHost(t, "", "dashboard")
	if err != nil {
		t.Fatal(err, out)
	}
	for _, want := range []string{"Host dashboard", "HONK-1", "2 open honks", "Alpha", "struggling"} {
		if !strings.Contains(out, want) {
			t.Fatalf("dashboard missing %q:\n%s", want, out)
		}
	}
}

func TestHostFlockSeatsJoinsPlayers(t *testing.T) {
	newHostFake(t, map[string]func(http.ResponseWriter){
		"GET /flocks/F1": jsonReply(200, `{"id":"F1","name":"Alpha","playerIds":["p1"],"homeNamespaces":[],"createdAt":"2026-01-01T00:00:00Z"}`),
		"GET /players":   jsonReply(200, `{"items":[{"id":"p1","displayName":"Ana","role":"sre","connection":"online","seatHeld":true,"isHost":false},{"id":"p2","displayName":"Bo","connection":"online","seatHeld":false,"isHost":false}]}`),
	})
	out, err := runHost(t, "", "flock", "seat", "F1")
	if err != nil || !strings.Contains(out, "Ana") || strings.Contains(out, "Bo") {
		t.Fatalf("%v\n%s", err, out)
	}
}

func TestHostFlockRelease(t *testing.T) {
	f := newHostFake(t, map[string]func(http.ResponseWriter){"DELETE /players/p1/seat": jsonReply(204, ``)})
	if _, err := runHost(t, "n\n", "flock", "release", "p1"); err != nil || len(f.reqs) != 0 {
		t.Fatal("declined release must not call the operator")
	}
	if out, err := runHost(t, "", "flock", "release", "p1", "--yes"); err != nil {
		t.Fatal(err, out)
	}
}
