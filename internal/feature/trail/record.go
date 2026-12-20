package trail

import (
	"context"
	"strings"
	"time"

	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/apperr"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/dbx"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/jsonx"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/store/storegen"
	api "github.com/ben-coeppicus/goose-in-the-cluster/pkg/api"
)

// Action is one player act on the cluster, as observed by monitoring.
type Action struct {
	PlayerID    string
	Verb        string // e.g. scaled, deleted, rotated
	Namespace   string
	Kind        string
	Name        string
	Destructive bool // deletes and other loss-causing acts
}

// ResourceRef renders namespace/kind/name for the trail.
func (a Action) ResourceRef() string {
	return strings.Trim(a.Namespace+"/"+a.Kind+"/"+a.Name, "/")
}

// Recorded is the outcome of Record.
type Recorded struct {
	Entry      storegen.TrailEntry
	CrossFlock bool
	OwnerFlock string
	Aid        float64 // mutual-aid teamwork awarded
	Flagged    bool    // raised an interference/meddling flag
}

// Record attributes an action to the player's active run and applies the
// frame's rules. Players outside a live run are not recorded (ok=false).
func (t *Trail) Record(ctx context.Context, a Action) (rec Recorded, ok bool, err error) {
	pl, err := t.st.Q.GetPlayer(ctx, a.PlayerID)
	if err != nil || pl.FlockID == nil {
		return rec, false, nil
	}
	flock, err := t.st.Q.GetFlock(ctx, *pl.FlockID)
	if err != nil || flock.ActiveRunID == nil {
		return rec, false, nil
	}
	run, err := t.st.Q.GetRun(ctx, *flock.ActiveRunID)
	if err != nil {
		return rec, false, nil
	}
	rec.OwnerFlock = t.territoryOwner(ctx, a.Namespace)
	rec.CrossFlock = rec.OwnerFlock != "" && rec.OwnerFlock != flock.ID

	seq, err := t.st.Q.NextTrailSeq(ctx, run.ID)
	if err != nil {
		return rec, false, apperr.Wrap(err)
	}
	attribution := api.Visible
	if run.Frame == string(api.FrameRace) {
		attribution = api.Hidden // not labeled live; players unmask it
	}
	flockID := flock.ID
	ref := a.ResourceRef()
	rec.Entry, err = t.st.Q.CreateTrailEntry(ctx, storegen.CreateTrailEntryParams{
		RunID: run.ID, Seq: seq, Time: time.Now().UTC().Format(time.RFC3339),
		ActorPlayerID: &a.PlayerID, ActorFlockID: &flockID, Action: a.Verb + " " + ref,
		ResourceRef: ref, Attribution: string(attribution), CrossFlock: dbx.BoolInt[int64](rec.CrossFlock),
	})
	if err != nil {
		return rec, false, apperr.Wrap(err)
	}
	if run.Frame == string(api.FrameSaboteur) {
		t.bumpSaboteur(ctx, run.ID, a)
	}
	if rec.CrossFlock {
		t.applyFrameRules(ctx, run, a, &rec)
	}
	return rec, true, nil
}

// territoryOwner returns the flock whose home territory holds the namespace.
func (t *Trail) territoryOwner(ctx context.Context, namespace string) string {
	if namespace == "" {
		return ""
	}
	flocks, err := t.st.Q.ListFlocks(ctx)
	if err != nil {
		return ""
	}
	for _, f := range flocks {
		for _, ns := range jsonx.Strings(f.HomeNamespaces) {
			if ns == namespace {
				return f.ID
			}
		}
	}
	return ""
}
