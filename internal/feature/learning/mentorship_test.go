package learning

import (
	"testing"

	api "github.com/ben-coeppicus/goose-in-the-cluster/pkg/api"
)

func TestMentorshipFormHandoff(t *testing.T) {
	svc, st, ctx := newSvc(t)
	fa := seedFlock(t, st, ctx, "A")
	fb := seedFlock(t, st, ctx, "B")
	mentor := seedPlayer(t, st, ctx, "Mentor", fa.ID)
	learner := seedPlayer(t, st, ctx, "Learner", fb.ID)

	m, err := svc.FormMentorship(ctx, mentor.ID, api.MentorshipRequest{LearnerId: learner.ID})
	if err != nil {
		t.Fatalf("form: %v", err)
	}
	if m.State != api.MentorshipStateActive || m.CrossFlock == nil || !*m.CrossFlock {
		t.Fatalf("mentorship: %+v", m)
	}

	// Distinctness and existence are enforced.
	if _, err := svc.FormMentorship(ctx, mentor.ID, api.MentorshipRequest{LearnerId: mentor.ID}); err == nil {
		t.Fatal("expected distinctness rejection")
	}
	if _, err := svc.FormMentorship(ctx, mentor.ID, api.MentorshipRequest{LearnerId: "nope"}); err == nil {
		t.Fatal("expected not-found learner")
	}

	// Visible to the mentor and to the host (all).
	mine, err := svc.ListMentorships(ctx, mentor.ID)
	if err != nil || len(mine) != 1 {
		t.Fatalf("list mine: %v %d", err, len(mine))
	}
	all, err := svc.ListMentorships(ctx, "")
	if err != nil || len(all) != 1 {
		t.Fatalf("list all: %v %d", err, len(all))
	}

	// A handoff is a verified mentoring act: counter + reputation.
	note := "Take the wheel"
	updated, err := svc.Handoff(ctx, m.Id, api.HandoffRequest{ObjectiveId: "o", Note: &note})
	if err != nil {
		t.Fatalf("handoff: %v", err)
	}
	if updated.Handoffs == nil || *updated.Handoffs != 1 {
		t.Fatalf("handoffs: %+v", updated.Handoffs)
	}
	mp, _ := st.Q.GetPlayer(ctx, mentor.ID)
	if mp.Reputation < 2 || mp.MentorSessions < 1 {
		t.Fatalf("mentor career not rewarded: %+v", mp)
	}
	lp, _ := st.Q.GetPlayer(ctx, learner.ID)
	if lp.LearnerSessions < 1 {
		t.Fatalf("learner career not rewarded: %+v", lp)
	}

	// Ending hides it from the active list and blocks further handoffs.
	if err := svc.EndMentorship(ctx, m.Id); err != nil {
		t.Fatalf("end: %v", err)
	}
	active, err := svc.ListMentorships(ctx, mentor.ID)
	if err != nil || len(active) != 0 {
		t.Fatalf("expected no active mentorships: %v %d", err, len(active))
	}
	if _, err := svc.Handoff(ctx, m.Id, api.HandoffRequest{ObjectiveId: "o"}); err == nil {
		t.Fatal("expected handoff rejection after end")
	}
}
