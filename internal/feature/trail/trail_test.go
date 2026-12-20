package trail

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/ben-coeppicus/goose-in-the-cluster/internal/feature/gathering"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/feature/scoring"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/store"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/store/storegen"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/testutil"
	api "github.com/ben-coeppicus/goose-in-the-cluster/pkg/api"
)

type fixture struct {
	tr             *Trail
	g              *gathering.Service
	st             *store.Store
	ctx            context.Context
	flockA, flockB storegen.Flock
	alice, bob     storegen.Player
	runA, runB     storegen.Run
}

func newFixture(t *testing.T, frame string) *fixture {
	t.Helper()
	st := testutil.NewStore(t)
	testutil.SeedSession(t, st, "JOINCODE", "hostkey")
	bus := testutil.NewBus(st)
	sc := scoring.New(st, bus)
	g := gathering.New(st, bus, gathering.WithScorer(sc))
	f := &fixture{st: st, g: g, ctx: context.Background(), tr: New(st, bus, sc, g)}
	f.flockA = testutil.SeedFlock(t, st, "A", "ns-a")
	f.flockB = testutil.SeedFlock(t, st, "B", "ns-b")
	f.alice = testutil.SeedPlayer(t, st, "alice", "sre", f.flockA.ID)
	f.bob = testutil.SeedPlayer(t, st, "bob", "dev", f.flockB.ID)
	f.runA = testutil.SeedRun(t, st, f.flockA.ID, frame, "adventure", f.alice)
	f.runB = testutil.SeedRun(t, st, f.flockB.ID, frame, "adventure", f.bob)
	return f
}

func (f *fixture) raw(t *testing.T, run storegen.Run, p storegen.Player, dim api.ScoringDimension) float64 {
	return testutil.Raw(t, f.st, run.ID, p.ID, string(dim))
}

func TestRecordClassification(t *testing.T) {
	tests := []struct {
		name       string
		frame      string
		honk       bool
		action     func(f *fixture) Action
		wantCross  bool
		wantAttr   string
		wantFlag   bool
		wantAid    bool
		wantStyle  float64
		flagKind   api.FlagKind
		wantNoRows bool
	}{
		{name: "own territory is never cross-flock", frame: "coop",
			action: func(f *fixture) Action {
				return Action{PlayerID: f.alice.ID, Verb: "scaled", Namespace: "ns-a", Kind: "deployments", Name: "web"}
			},
			wantAttr: "visible"},
		{name: "coop help with an open honk is mutual aid", frame: "coop", honk: true,
			action: func(f *fixture) Action {
				return Action{PlayerID: f.alice.ID, Verb: "patched", Namespace: "ns-b", Kind: "deployments", Name: "web"}
			},
			wantCross: true, wantAttr: "visible", wantAid: true},
		{name: "coop unsolicited edit is flagged as meddling", frame: "coop",
			action: func(f *fixture) Action {
				return Action{PlayerID: f.alice.ID, Verb: "patched", Namespace: "ns-b", Kind: "deployments", Name: "web"}
			},
			wantCross: true, wantAttr: "visible", wantFlag: true, flagKind: api.FlagKindMeddling},
		{name: "coop destructive act is flagged as interference even on a honk", frame: "coop", honk: true,
			action: func(f *fixture) Action {
				return Action{PlayerID: f.alice.ID, Verb: "deleted", Namespace: "ns-b", Kind: "services", Name: "db", Destructive: true}
			},
			wantCross: true, wantAttr: "visible", wantFlag: true, flagKind: api.FlagKindInterference},
		{name: "race interference is hidden, scored and on the paper trail", frame: "race",
			action: func(f *fixture) Action {
				return Action{PlayerID: f.alice.ID, Verb: "deleted", Namespace: "ns-b", Kind: "pods", Name: "api", Destructive: true}
			},
			wantCross: true, wantAttr: "hidden", wantFlag: true, flagKind: api.FlagKindInterference, wantStyle: InterferenceStyle},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			f := newFixture(t, tc.frame)
			if tc.honk {
				if _, err := f.g.CallHonk(f.ctx, f.flockB.ID, api.HonkRequest{}); err != nil {
					t.Fatal(err)
				}
			}
			rec, ok, err := f.tr.Record(f.ctx, tc.action(f))
			if err != nil || !ok {
				t.Fatalf("record: ok=%v err=%v", ok, err)
			}
			if rec.CrossFlock != tc.wantCross || rec.Entry.Attribution != tc.wantAttr {
				t.Fatalf("cross=%v attr=%s", rec.CrossFlock, rec.Entry.Attribution)
			}
			flags, _ := f.g.ListFlags(f.ctx)
			if (len(flags) > 0) != tc.wantFlag || rec.Flagged != tc.wantFlag {
				t.Fatalf("flags=%d flagged=%v want %v", len(flags), rec.Flagged, tc.wantFlag)
			}
			if tc.wantFlag && (flags[0].Kind != tc.flagKind || flags[0].TrailSeq == nil || *flags[0].TrailSeq != int(rec.Entry.Seq)) {
				t.Fatalf("flag = %+v, want kind %s linked to trail seq %d", flags[0], tc.flagKind, rec.Entry.Seq)
			}
			if got := f.raw(t, f.runA, f.alice, api.ScoringDimensionTeamwork) > 0; got != tc.wantAid {
				t.Fatalf("mutual aid scored = %v, want %v", got, tc.wantAid)
			}
			if got := f.raw(t, f.runA, f.alice, api.ScoringDimensionStyle); got != tc.wantStyle {
				t.Fatalf("style = %v, want %v", got, tc.wantStyle)
			}
		})
	}
}

func TestRecordSkipsPlayersOutsideARun(t *testing.T) {
	f := newFixture(t, "coop")
	loner := testutil.SeedPlayer(t, f.st, "loner", "sre", "")
	if _, ok, err := f.tr.Record(f.ctx, Action{PlayerID: loner.ID, Verb: "deleted", Namespace: "ns-a"}); ok || err != nil {
		t.Fatalf("ok=%v err=%v", ok, err)
	}
}

func TestSequencePerRun(t *testing.T) {
	f := newFixture(t, "coop")
	for want := int64(1); want <= 3; want++ {
		rec, _, _ := f.tr.Record(f.ctx, Action{PlayerID: f.alice.ID, Verb: "patched", Namespace: "ns-a"})
		if rec.Entry.Seq != want {
			t.Fatalf("seq = %d, want %d", rec.Entry.Seq, want)
		}
	}
}

func TestUnmaskInvestigation(t *testing.T) {
	f := newFixture(t, "race")
	rec, _, _ := f.tr.Record(f.ctx, Action{PlayerID: f.alice.ID, Verb: "deleted", Namespace: "ns-b", Kind: "pods", Name: "api", Destructive: true})
	seq := int(rec.Entry.Seq)
	carol := testutil.SeedPlayer(t, f.st, "carol", "obs", f.flockB.ID)
	_ = f.st.Q.AddRunPlayer(f.ctx, storegen.AddRunPlayerParams{RunID: f.runB.ID, PlayerID: carol.ID, Role: "obs"})

	// The live view hides the actor.
	if v := View(rec.Entry, false); v.ActorPlayerId != nil {
		t.Fatal("hidden entries must not leak the actor")
	}
	// A wrong guess costs the investigator; guesses are capped.
	_ = f.tr.scorer.RecordDelta(f.ctx, f.runB.ID, f.bob.ID, api.ScoringDimensionLearning, 10)
	res, err := f.tr.Unmask(f.ctx, f.runA.ID, seq, f.bob.ID, api.UnmaskRequest{SuspectPlayerId: carol.ID})
	if err != nil || res.Correct || res.Entry.ActorPlayerId != nil {
		t.Fatalf("wrong guess: %+v err=%v", res, err)
	}
	if got := f.raw(t, f.runB, f.bob, api.ScoringDimensionLearning); got != 10-WrongGuessCost {
		t.Fatalf("learning after wrong guess = %v", got)
	}
	if _, err := f.tr.Unmask(f.ctx, f.runA.ID, seq, f.bob.ID, api.UnmaskRequest{SuspectPlayerId: f.bob.ID}); err != nil {
		t.Fatal(err)
	}
	if _, err := f.tr.Unmask(f.ctx, f.runA.ID, seq, f.bob.ID, api.UnmaskRequest{SuspectPlayerId: carol.ID}); err == nil {
		t.Fatal("third guess should be refused")
	}

	// A fresh investigator who guesses right is rewarded and the actor loses stealth.
	res, err = f.tr.Unmask(f.ctx, f.runA.ID, seq, carol.ID, api.UnmaskRequest{SuspectPlayerId: f.alice.ID})
	if err != nil || !res.Correct || res.Entry.Attribution != api.Unmasked || res.Entry.ActorPlayerId == nil {
		t.Fatalf("correct guess: %+v err=%v", res, err)
	}
	if res.PointsAwarded == nil || *res.PointsAwarded != float32(UnmaskReward) {
		t.Fatalf("points = %v", res.PointsAwarded)
	}
	if got := f.raw(t, f.runB, carol, api.ScoringDimensionLearning); got != UnmaskReward {
		t.Fatalf("investigator learning = %v", got)
	}
	if got := f.raw(t, f.runA, f.alice, api.ScoringDimensionStyle); got != InterferenceStyle-UnmaskedStealthLoss {
		t.Fatalf("exposed actor style = %v", got)
	}
	// Once unmasked the entry is public; nothing more to deduce or score.
	again, err := f.tr.Unmask(f.ctx, f.runA.ID, seq, carol.ID, api.UnmaskRequest{SuspectPlayerId: f.alice.ID})
	if err != nil || !again.Correct || again.PointsAwarded != nil {
		t.Fatalf("re-unmask: %+v err=%v", again, err)
	}
	if _, err := f.tr.Unmask(f.ctx, f.runA.ID, 99, carol.ID, api.UnmaskRequest{SuspectPlayerId: f.alice.ID}); err == nil {
		t.Fatal("unknown entry should 404")
	}
}

func TestIngestAuditRecords(t *testing.T) {
	f := newFixture(t, "coop")
	cases := []struct {
		name string
		rec  AuditRecord
		want bool
	}{
		{"player write is recorded", AuditRecord{User: UserPrefix + f.alice.ID, Verb: "patch", Namespace: "ns-a", Resource: "deployments", Name: "web"}, true},
		{"reads are not actions", AuditRecord{User: UserPrefix + f.alice.ID, Verb: "get", Namespace: "ns-a"}, false},
		{"operator identities are ignored", AuditRecord{User: "system:serviceaccount:goose:operator", Verb: "create", Namespace: "ns-a"}, false},
	}
	for _, tc := range cases {
		if _, ok, err := f.tr.Ingest(f.ctx, tc.rec); ok != tc.want || err != nil {
			t.Errorf("%s: ok=%v err=%v", tc.name, ok, err)
		}
	}
	rec, _, _ := f.tr.Ingest(f.ctx, AuditRecord{User: UserPrefix + f.alice.ID, Verb: "delete", Namespace: "ns-b", Resource: "services", Name: "db"})
	if !rec.CrossFlock || !rec.Flagged {
		t.Fatalf("destructive cross-flock delete should be flagged: %+v", rec)
	}
}

func TestAuditHandler(t *testing.T) {
	f := newFixture(t, "coop")
	h := f.tr.AuditHandler("s3cret")
	body := `{"items":[
	  {"stage":"ResponseComplete","verb":"delete","user":{"username":"` + UserPrefix + f.alice.ID + `"},"objectRef":{"resource":"services","namespace":"ns-b","name":"db"}},
	  {"stage":"RequestReceived","verb":"delete","user":{"username":"` + UserPrefix + f.alice.ID + `"},"objectRef":{"resource":"pods","namespace":"ns-a","name":"p"}},
	  {"stage":"ResponseComplete","verb":"get","user":{"username":"` + UserPrefix + f.alice.ID + `"},"objectRef":{"resource":"pods","namespace":"ns-a","name":"p"}}]}`
	do := func(token, method string) int {
		req := httptest.NewRequest(method, AuditPath, strings.NewReader(body))
		if token != "" {
			req.Header.Set("Authorization", "Bearer "+token)
		}
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		return rec.Code
	}
	if do("wrong", http.MethodPost) != http.StatusUnauthorized || do("", http.MethodPost) != http.StatusUnauthorized {
		t.Fatal("a bad or missing token must be refused")
	}
	if do("s3cret", http.MethodGet) != http.StatusMethodNotAllowed {
		t.Fatal("only POST")
	}
	if do("s3cret", http.MethodPost) != http.StatusOK {
		t.Fatal("valid batch refused")
	}
	entries, _ := f.st.Q.ListTrailEntries(f.ctx, storegen.ListTrailEntriesParams{RunID: f.runA.ID, Limit: 10})
	if len(entries) != 1 || entries[0].CrossFlock != 1 {
		t.Fatalf("exactly the completed write should be recorded as cross-flock: %+v", entries)
	}
	if flags, _ := f.g.ListFlags(f.ctx); len(flags) != 1 {
		t.Fatalf("destructive cross-flock delete should be flagged, got %d", len(flags))
	}
}
