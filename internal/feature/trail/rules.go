package trail

import (
	"context"
	"strings"

	"github.com/ben-coeppicus/goose-in-the-cluster/internal/feature/gathering"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/store/storegen"
	api "github.com/ben-coeppicus/goose-in-the-cluster/pkg/api"
)

// applyFrameRules classifies a cross-flock action by the run's frame.
//
// Co-op gathering (modes.md rule 2/5): entering another flock's territory to
// help — its flock honked or the goose broke that namespace — is scored mutual
// aid; anything else is meddling (or interference when destructive) and is
// flagged for the host to rule accident vs grief.
//
// Race: interference is legal; it is scored as a strategic move and flagged
// for the paper trail, while the actor stays hidden until unmasked.
func (t *Trail) applyFrameRules(ctx context.Context, run storegen.Run, a Action, rec *Recorded) {
	switch api.Frame(run.Frame) {
	case api.FrameCoop:
		if t.isHelping(ctx, rec.OwnerFlock, a) {
			if t.gathering != nil {
				rec.Aid, _ = t.gathering.RecordAid(ctx, gathering.AidFix, a.PlayerID, rec.OwnerFlock)
			}
			return
		}
		kind := api.FlagKindMeddling
		if a.Destructive {
			kind = api.FlagKindInterference
		}
		t.flag(ctx, kind, run, a, rec, "cross-flock "+a.Verb+" in "+a.ResourceRef()+" without a call for aid")
	case api.FrameRace:
		t.add(ctx, run.ID, a.PlayerID, api.ScoringDimensionStyle, InterferenceStyle)
		t.flag(ctx, api.FlagKindInterference, run, a, rec, "race interference: "+a.Verb+" "+a.ResourceRef())
	}
}

func (t *Trail) flag(ctx context.Context, kind api.FlagKind, run storegen.Run, a Action, rec *Recorded, detail string) {
	if t.gathering == nil {
		return
	}
	if _, err := t.gathering.RaiseFlag(ctx, kind, run.FlockID, a.PlayerID, rec.Entry.Seq, detail); err == nil {
		rec.Flagged = true
	}
}

// isHelping reports whether the owner flock is in need of the action: it has
// an open honk, or an active chaos alert targets the namespace.
func (t *Trail) isHelping(ctx context.Context, ownerFlockID string, a Action) bool {
	if a.Destructive {
		return false
	}
	if open, err := t.st.Q.ListOpenHonks(ctx); err == nil {
		for _, h := range open {
			if h.FlockID == ownerFlockID {
				return true
			}
		}
	}
	owner, err := t.st.Q.GetFlock(ctx, ownerFlockID)
	if err != nil || owner.ActiveRunID == nil {
		return false
	}
	alerts, err := t.st.Q.ListActiveAlerts(ctx)
	if err != nil {
		return false
	}
	for _, al := range alerts {
		if al.RunID == *owner.ActiveRunID && al.TargetRef != nil && strings.HasPrefix(*al.TargetRef, a.Namespace+"/") {
			return true
		}
	}
	return false
}
