package daemon

import (
	"context"
	"testing"

	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/keychain"
	api "github.com/ben-coeppicus/goose-in-the-cluster/pkg/api"
)

func (e *env) state(t *testing.T) api.LocalState {
	var st api.LocalState
	e.get(t, "/api/v1/local/state", &st)
	return st
}

func TestStateOfflineWithoutSession(t *testing.T) {
	e := newEnv(t)
	if st := e.state(t); st.Connection != api.Offline || st.SessionId != nil || st.GooseVersion != "test" {
		t.Fatalf("state: %+v", st)
	}
}

func TestJoinStoresTokenRecordsSessionAndGoesLive(t *testing.T) {
	e := newEnv(t)
	res := e.join(t)
	if res.Session.SessionID != testSession || res.Session.PlayerID != testPlayer || res.Session.KubeconfigPath != "/tmp/kube.yaml" {
		t.Fatalf("join result: %+v", res.Session)
	}
	if tok, err := e.kc.Get(tokenKey(testSession)); err != nil || tok != "tok-1" {
		t.Fatalf("token in keychain: %q %v", tok, err)
	}
	row, err := e.st.Q.GetLocalSession(context.Background(), testSession)
	if err != nil || row.Ended != 0 || row.KubeconfigPath != "/tmp/kube.yaml" || row.ProvisionJobID != "job-1" || row.PlayerID != testPlayer {
		t.Fatalf("local session: %+v %v", row, err)
	}
	eventually(t, "connected", func() bool { return e.state(t).Connection == api.Connected })
	st := e.state(t)
	if *st.SessionId != testSession || *st.PlayerId != testPlayer || *st.OperatorVersion != "9.9.9" {
		t.Fatalf("state: %+v", st)
	}
	var list api.LocalSessionList
	e.get(t, "/api/v1/local/sessions", &list)
	if len(list.Items) != 1 || list.Items[0].Ended {
		t.Fatalf("sessions: %+v", list)
	}
}

func TestJoinBadCodeMapsOperatorError(t *testing.T) {
	e := newEnv(t)
	_, err := e.srv.Sessions().Join(context.Background(), JoinRequest{OperatorURL: e.op.URL, JoinCode: "nope"})
	if err == nil || err.Error() != "not-found: bad code" {
		t.Fatalf("err: %v", err)
	}
	if _, ok := e.srv.Sessions().Active(); ok {
		t.Fatal("must not attach on failed join")
	}
}

func TestSessionEndedEventEndsAndCleansUp(t *testing.T) {
	e := newEnv(t)
	e.join(t)
	eventually(t, "connected", func() bool { return e.state(t).Connection == api.Connected })
	e.op.events <- "id: 01A\nevent: session.ended\ndata: {\"payload\":{\"type\":\"session.ended\",\"reason\":\"host\"}}\n\n"

	eventually(t, "disposer", func() bool { return e.disp.count() == 1 })
	eventually(t, "detached", func() bool { return e.state(t).Connection == api.Offline })
	row, _ := e.st.Q.GetLocalSession(context.Background(), testSession)
	if row.Ended != 1 {
		t.Fatalf("session not marked ended: %+v", row)
	}
	if _, err := e.kc.Get(tokenKey(testSession)); err != keychain.ErrNotFound {
		t.Fatalf("token must be removed on end, got %v", err)
	}
	if e.disp.calls[0].ProvisionJobID != "job-1" {
		t.Fatalf("disposer info: %+v", e.disp.calls[0])
	}
	// Progression survived teardown in the local profile.
	var p api.LocalProfile
	e.get(t, "/api/v1/local/profile", &p)
	if p.Career.Points != 40 || len(p.Badges) != 1 || len(p.PersonalBests) != 1 {
		t.Fatalf("profile after end: %+v", p)
	}
}

func TestAutoRejoinAfterRestartResumesLastEvent(t *testing.T) {
	e := newEnv(t)
	e.join(t)
	eventually(t, "connected", func() bool { return e.state(t).Connection == api.Connected })
	e.op.events <- "id: 01B\nevent: story.beat\ndata: {}\n\n"
	eventually(t, "last event stored", func() bool {
		r, err := e.st.Q.GetLocalSession(context.Background(), testSession)
		return err == nil && r.LastEventID == "01B"
	})
	e.srv.sessions.Stop() // daemon goes away; seat is held (ended=0)

	e.srv = e.newServer(t)
	e.srv.sessions.Start(context.Background())
	eventually(t, "rejoined", func() bool { return e.state(t).Connection == api.Connected })
	if tok, _ := e.kc.Get(tokenKey(testSession)); tok != "tok-2" {
		t.Fatalf("token should be refreshed on rejoin, got %q", tok)
	}
	eventually(t, "resume header", func() bool {
		r := e.op.resumes()
		return len(r) >= 2 && r[len(r)-1] == "01B"
	})
	if e.disp.count() != 0 {
		t.Fatal("restart must not dispose the cluster")
	}
}

func TestRejoinWithRevokedTokenEndsSessionLocally(t *testing.T) {
	e := newEnv(t)
	e.join(t)
	e.srv.sessions.Stop()
	_ = e.kc.Set(tokenKey(testSession), "garbage")
	e.srv = e.newServer(t)
	e.srv.sessions.Resume(context.Background())
	if _, ok := e.srv.Sessions().Active(); ok {
		t.Fatal("must not attach with a rejected token")
	}
	row, _ := e.st.Q.GetLocalSession(context.Background(), testSession)
	if row.Ended != 1 {
		t.Fatal("session should be marked ended")
	}
}

func TestRefreshTokenUpdatesKeychain(t *testing.T) {
	e := newEnv(t)
	e.join(t)
	if _, err := e.srv.Sessions().RefreshToken(context.Background()); err != nil {
		t.Fatal(err)
	}
	if tok, _ := e.kc.Get(tokenKey(testSession)); tok != "tok-2" {
		t.Fatalf("token: %q", tok)
	}
}
