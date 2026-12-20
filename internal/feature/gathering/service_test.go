package gathering

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/apperr"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/ids"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/jsonx"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/store"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/store/storegen"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/testutil"
	api "github.com/ben-coeppicus/goose-in-the-cluster/pkg/api"
)

func newSvc(t *testing.T) (*Service, *store.Store, context.Context) {
	t.Helper()
	st := testutil.NewStore(t)
	testutil.SeedSession(t, st, "JOINCODE", "hostkey")
	return New(st, testutil.NewBus(st)), st, context.Background()
}

func newFlock(t *testing.T, st *store.Store, name string) string {
	t.Helper()
	id := ids.New()
	if _, err := st.Q.CreateFlock(context.Background(), storegen.CreateFlockParams{
		ID: id, Name: name, HomeNamespaces: jsonx.ToString([]string{"goose-" + id[:8]}),
		CreatedAt: time.Now().UTC().Format(time.RFC3339),
	}); err != nil {
		t.Fatalf("create flock %s: %v", name, err)
	}
	return id
}

func wantCode(t *testing.T, err error, code string) {
	t.Helper()
	if err == nil {
		t.Fatalf("expected error %q, got nil", code)
	}
	var ae *apperr.Error
	if !errors.As(err, &ae) {
		t.Fatalf("expected *apperr.Error, got %T: %v", err, err)
	}
	if ae.Code != code {
		t.Fatalf("expected code %q, got %q (%v)", code, ae.Code, err)
	}
}

func eventCount(t *testing.T, st *store.Store, eventType string) int {
	t.Helper()
	rows, err := st.Q.ListEventsByType(context.Background(), storegen.ListEventsByTypeParams{
		Type: eventType, Limit: 100,
	})
	if err != nil {
		t.Fatalf("list events %s: %v", eventType, err)
	}
	return len(rows)
}

func TestCallAndAnswerHonk(t *testing.T) {
	s, st, ctx := newSvc(t)
	caller := newFlock(t, st, "callers")
	answerer := newFlock(t, st, "answerers")

	msg := "stuck on the ingress objective"
	obj := "obj-ingress"
	h, err := s.CallHonk(ctx, caller, api.HonkRequest{Message: &msg, ObjectiveId: &obj})
	if err != nil {
		t.Fatalf("call honk: %v", err)
	}
	if h.Status != api.HonkStatusOpen || h.FlockId != caller {
		t.Fatalf("bad fresh honk: %+v", h)
	}
	if h.Message == nil || *h.Message != msg || h.ObjectiveId == nil || *h.ObjectiveId != obj {
		t.Fatalf("honk lost message/objective: %+v", h)
	}
	if h.AnsweredByFlockId != nil {
		t.Fatalf("fresh honk should have no answerer: %+v", h)
	}
	if got := eventCount(t, st, "honk.called"); got != 1 {
		t.Fatalf("expected 1 honk.called event, got %d", got)
	}

	// Session-wide listing and the open filter both surface it.
	all, err := s.ListHonks(ctx, nil)
	if err != nil || len(all) != 1 {
		t.Fatalf("list honks: %v len=%d", err, len(all))
	}
	open := api.HonkStatusOpen
	opens, err := s.ListHonks(ctx, &open)
	if err != nil || len(opens) != 1 {
		t.Fatalf("list open honks: %v len=%d", err, len(opens))
	}

	answered, err := s.AnswerHonk(ctx, h.Id, api.HonkAnswerRequest{FlockId: answerer})
	if err != nil {
		t.Fatalf("answer honk: %v", err)
	}
	if answered.Status != api.HonkStatusAnswered {
		t.Fatalf("expected answered status, got %s", answered.Status)
	}
	if answered.AnsweredByFlockId == nil || *answered.AnsweredByFlockId != answerer {
		t.Fatalf("bad answerer: %+v", answered.AnsweredByFlockId)
	}
	if got := eventCount(t, st, "honk.answered"); got != 1 {
		t.Fatalf("expected 1 honk.answered event, got %d", got)
	}

	// The answered honk drops out of the open filter but stays in the full list.
	opens, err = s.ListHonks(ctx, &open)
	if err != nil || len(opens) != 0 {
		t.Fatalf("open filter after answer: %v len=%d", err, len(opens))
	}
	ansStatus := api.HonkStatusAnswered
	answeredOnly, err := s.ListHonks(ctx, &ansStatus)
	if err != nil || len(answeredOnly) != 1 {
		t.Fatalf("answered filter: %v len=%d", err, len(answeredOnly))
	}
}

func TestAnswerSameFlockRejected(t *testing.T) {
	s, st, ctx := newSvc(t)
	caller := newFlock(t, st, "callers")
	h, err := s.CallHonk(ctx, caller, api.HonkRequest{})
	if err != nil {
		t.Fatalf("call honk: %v", err)
	}
	_, err = s.AnswerHonk(ctx, h.Id, api.HonkAnswerRequest{FlockId: caller})
	wantCode(t, err, apperr.CodeSameFlock)
}

func TestAnswerDoubleRejected(t *testing.T) {
	s, st, ctx := newSvc(t)
	caller := newFlock(t, st, "callers")
	answerer := newFlock(t, st, "answerers")
	h, err := s.CallHonk(ctx, caller, api.HonkRequest{})
	if err != nil {
		t.Fatalf("call honk: %v", err)
	}
	if _, err := s.AnswerHonk(ctx, h.Id, api.HonkAnswerRequest{FlockId: answerer}); err != nil {
		t.Fatalf("first answer: %v", err)
	}
	_, err = s.AnswerHonk(ctx, h.Id, api.HonkAnswerRequest{FlockId: answerer})
	wantCode(t, err, apperr.CodeAlreadyAnswered)
}

func TestAnswerUnknownHonkAndFlock(t *testing.T) {
	s, st, ctx := newSvc(t)
	caller := newFlock(t, st, "callers")
	h, err := s.CallHonk(ctx, caller, api.HonkRequest{})
	if err != nil {
		t.Fatalf("call honk: %v", err)
	}
	_, err = s.AnswerHonk(ctx, ids.New(), api.HonkAnswerRequest{FlockId: caller})
	wantCode(t, err, "honk-not-found")
	_, err = s.AnswerHonk(ctx, h.Id, api.HonkAnswerRequest{FlockId: ids.New()})
	wantCode(t, err, "flock-not-found")
}

func TestRaiseFlagAndList(t *testing.T) {
	s, st, ctx := newSvc(t)
	flock := newFlock(t, st, "meddlers")
	f, err := s.RaiseFlag(ctx, api.FlagKindInterference, flock, "", 7, "deleted another flock's configmap")
	if err != nil {
		t.Fatalf("raise flag: %v", err)
	}
	if f.Kind != api.FlagKindInterference || f.FlockId == nil || *f.FlockId != flock {
		t.Fatalf("bad flag: %+v", f)
	}
	if f.TrailSeq == nil || *f.TrailSeq != 7 {
		t.Fatalf("flag lost trail seq: %+v", f.TrailSeq)
	}
	if f.Detail == nil || *f.Detail == "" {
		t.Fatalf("flag lost detail: %+v", f)
	}
	if got := eventCount(t, st, "flag.raised"); got != 1 {
		t.Fatalf("expected 1 flag.raised event, got %d", got)
	}
	flags, err := s.ListFlags(ctx)
	if err != nil || len(flags) != 1 {
		t.Fatalf("list flags: %v len=%d", err, len(flags))
	}
}

func TestPenalizeFlock(t *testing.T) {
	s, st, ctx := newSvc(t)
	flock := newFlock(t, st, "griefers")
	p, err := s.PenalizeFlock(ctx, flock, api.PenaltyRequest{
		Reason: "repeated deliberate interference", Points: 5,
	})
	if err != nil {
		t.Fatalf("penalize: %v", err)
	}
	if p.FlockId != flock || p.Points != 5 || p.Reason == "" {
		t.Fatalf("bad penalty: %+v", p)
	}
	if p.PlayerId != nil {
		t.Fatalf("whole-flock penalty should have no playerId: %+v", p.PlayerId)
	}
	if got := eventCount(t, st, "flag.raised"); got != 1 {
		t.Fatalf("expected 1 flag.raised event for the penalty, got %d", got)
	}

	all, err := s.ListPenalties(ctx, "")
	if err != nil || len(all) != 1 {
		t.Fatalf("list penalties: %v len=%d", err, len(all))
	}
	byFlock, err := s.ListPenalties(ctx, flock)
	if err != nil || len(byFlock) != 1 {
		t.Fatalf("list penalties by flock: %v len=%d", err, len(byFlock))
	}

	// Validation: reason and positive points are required.
	_, err = s.PenalizeFlock(ctx, flock, api.PenaltyRequest{Points: 5})
	wantCode(t, err, apperr.CodeInvalidRequest)
	_, err = s.PenalizeFlock(ctx, flock, api.PenaltyRequest{Reason: "x", Points: 0})
	wantCode(t, err, apperr.CodeInvalidRequest)
}
