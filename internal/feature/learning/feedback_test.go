package learning

import (
	"testing"

	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/apperr"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/ids"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/store/storegen"
	api "github.com/ben-coeppicus/goose-in-the-cluster/pkg/api"
)

func TestFeedback(t *testing.T) {
	svc, st, ctx := newSvc(t)
	f := seedFlock(t, st, ctx, "F")
	run := seedRun(t, st, ctx, f.ID)
	rating := 5
	fb, err := svc.GiveFeedback(ctx, run.ID, "instructor-1", api.FeedbackRequest{Text: "Great run!", Rating: &rating})
	if err != nil {
		t.Fatalf("give feedback: %v", err)
	}
	if fb.Text != "Great run!" || fb.Rating == nil || *fb.Rating != 5 {
		t.Fatalf("feedback: %+v", fb)
	}
	if _, err := svc.GiveFeedback(ctx, run.ID, "instructor-1", api.FeedbackRequest{Text: ""}); err == nil {
		t.Fatal("expected empty-text rejection")
	}
	if _, err := svc.GiveFeedback(ctx, "nope", "instructor-1", api.FeedbackRequest{Text: "x"}); err == nil {
		t.Fatal("expected not-found run")
	}
	list, err := svc.ListFeedback(ctx, run.ID)
	if err != nil || len(list) != 1 {
		t.Fatalf("list feedback: %v %d", err, len(list))
	}
}

func TestSecretProgressAndSabotageReport(t *testing.T) {
	svc, st, ctx := newSvc(t)
	f := seedFlock(t, st, ctx, "F")
	run := seedRun(t, st, ctx, f.ID)
	saboteur := seedPlayer(t, st, ctx, "Sly", f.ID)
	other := seedPlayer(t, st, ctx, "Innocent", f.ID)

	obj, err := st.Q.CreateObjective(ctx, storegen.CreateObjectiveParams{
		ID: ids.New(), RunID: run.ID, Title: "Secret sabotage", Description: "Quietly break it",
		Verb: "investigate", Verification: "declaration", State: "pending", Progress: 0, Weight: 1,
		Scope: "flock", AssigneePlayerID: &saboteur.ID, AssignedRoleIds: "[]", Concepts: "[]",
		Secret: 1, CheckSpec: "{}",
	})
	if err != nil {
		t.Fatalf("objective: %v", err)
	}

	// The saboteur claims progress with evidence.
	so, err := svc.ClaimSecretProgress(ctx, saboteur.ID, obj.ID, api.SecretProgressRequest{Evidence: []string{"e1", "e2"}})
	if err != nil {
		t.Fatalf("claim: %v", err)
	}
	if so.Progress != 50 {
		t.Fatalf("progress: %v", so.Progress)
	}
	// A second claim caps at 100.
	so2, err := svc.ClaimSecretProgress(ctx, saboteur.ID, obj.ID, api.SecretProgressRequest{Evidence: []string{"e3", "e4"}})
	if err != nil || so2.Progress != 100 {
		t.Fatalf("second claim: %v %+v", err, so2)
	}
	// Nobody else may claim it.
	_, err = svc.ClaimSecretProgress(ctx, other.ID, obj.ID, api.SecretProgressRequest{Evidence: []string{"x"}})
	if e, ok := err.(*apperr.Error); !ok || e.Code != apperr.CodeNotSaboteur {
		t.Fatalf("expected not-saboteur, got %v", err)
	}

	// The report tallies the saboteur's damage.
	rep, err := svc.SabotageReport(ctx, run.ID)
	if err != nil {
		t.Fatalf("report: %v", err)
	}
	if rep.SaboteurId != saboteur.ID || rep.DamageCaused != 100 {
		t.Fatalf("report: %+v", rep)
	}
	if rep.SecretObjectivesCompleted == nil || *rep.SecretObjectivesCompleted != 1 {
		t.Fatalf("completed: %+v", rep.SecretObjectivesCompleted)
	}

	// A run with no secret objectives reports zeros.
	clean := seedRun(t, st, ctx, f.ID)
	zero, err := svc.SabotageReport(ctx, clean.ID)
	if err != nil || zero.SaboteurId != "" || zero.DamageCaused != 0 {
		t.Fatalf("clean report: %v %+v", err, zero)
	}
}
