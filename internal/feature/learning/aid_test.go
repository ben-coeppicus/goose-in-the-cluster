package learning

import (
	"context"
	"testing"

	"github.com/ben-coeppicus/goose-in-the-cluster/internal/feature/gathering"
	api "github.com/ben-coeppicus/goose-in-the-cluster/pkg/api"
)

type aidCall struct {
	kind          gathering.AidKind
	actor, target string
}

type fakeAid struct{ calls []aidCall }

func (f *fakeAid) RecordAid(_ context.Context, k gathering.AidKind, actor, target string) (float64, error) {
	f.calls = append(f.calls, aidCall{k, actor, target})
	return 6, nil
}

func TestCrossFlockHandoffRecordsMentoringAid(t *testing.T) {
	svc, st, ctx := newSvc(t)
	aid := &fakeAid{}
	svc.WithAid(aid)
	fa, fb := seedFlock(t, st, ctx, "A"), seedFlock(t, st, ctx, "B")
	mentor, learner := seedPlayer(t, st, ctx, "M", fa.ID), seedPlayer(t, st, ctx, "L", fb.ID)
	same := seedPlayer(t, st, ctx, "S", fa.ID)

	cross, _ := svc.FormMentorship(ctx, mentor.ID, api.MentorshipRequest{LearnerId: learner.ID})
	if _, err := svc.Handoff(ctx, cross.Id, api.HandoffRequest{ObjectiveId: "o"}); err != nil {
		t.Fatal(err)
	}
	if len(aid.calls) != 1 || aid.calls[0] != (aidCall{gathering.AidMentoring, mentor.ID, fb.ID}) {
		t.Fatalf("cross-flock handoff should score toward the learner's flock: %+v", aid.calls)
	}
	local, _ := svc.FormMentorship(ctx, mentor.ID, api.MentorshipRequest{LearnerId: same.ID})
	if _, err := svc.Handoff(ctx, local.Id, api.HandoffRequest{ObjectiveId: "o"}); err != nil {
		t.Fatal(err)
	}
	if len(aid.calls) != 1 {
		t.Fatalf("same-flock mentoring earns no gathering aid: %+v", aid.calls)
	}
}
