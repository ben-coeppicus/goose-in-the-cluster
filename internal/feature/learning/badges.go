package learning

import (
	"context"
	"time"

	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/apperr"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/jsonx"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/store/storegen"
	api "github.com/ben-coeppicus/goose-in-the-cluster/pkg/api"
)

// badgeByConcept indexes the catalog by the concept each badge certifies.
func (s *Service) badgeByConcept(ctx context.Context) map[string]api.Badge {
	out := map[string]api.Badge{}
	badges, err := s.content.Badges(ctx)
	if err != nil {
		return out
	}
	for _, b := range badges {
		out[b.Concept] = b
	}
	return out
}

// awardConceptBadges grants mastery badges for concepts demonstrated by quiz
// answers (best-effort). Evidence records the quiz so the award is auditable.
func (s *Service) awardConceptBadges(ctx context.Context, runID, playerID string, concepts []string) {
	byConcept := s.badgeByConcept(ctx)
	for _, c := range concepts {
		if b, ok := byConcept[c]; ok {
			s.award(ctx, runID, playerID, b.Id, []string{"quiz:" + c})
		}
	}
}

// AwardVerifiedPlayBadges grants badges for concepts the flock verifiably
// demonstrated in play (FR-51): every monitored-verified, non-secret objective
// that is flock-wide or assigned to the player contributes its concepts. The
// evidence cites the objective ids. Idempotent; returns awards attempted.
func (s *Service) AwardVerifiedPlayBadges(ctx context.Context, runID string) (int, error) {
	if _, err := s.st.Q.GetRun(ctx, runID); err != nil {
		return 0, apperr.NotFound("run-not-found", "no such run")
	}
	players, err := s.st.Q.ListRunPlayers(ctx, runID)
	if err != nil {
		return 0, apperr.Wrap(err)
	}
	objectives, err := s.st.Q.ListObjectivesByRun(ctx, runID)
	if err != nil {
		return 0, apperr.Wrap(err)
	}
	byConcept := s.badgeByConcept(ctx)
	n := 0
	for _, rp := range players {
		for badgeID, evidence := range verifiedConcepts(objectives, rp.PlayerID, byConcept) {
			s.award(ctx, runID, rp.PlayerID, badgeID, evidence)
			n++
		}
	}
	return n, nil
}

// verifiedConcepts maps badge id -> objective evidence for one player.
func verifiedConcepts(objs []storegen.Objective, playerID string, byConcept map[string]api.Badge) map[string][]string {
	out := map[string][]string{}
	for _, o := range objs {
		if o.State != string(api.ObjectiveStateVerified) || o.Secret != 0 {
			continue
		}
		if o.AssigneePlayerID != nil && *o.AssigneePlayerID != playerID {
			continue
		}
		for _, c := range jsonx.Strings(o.Concepts) {
			if b, ok := byConcept[c]; ok {
				out[b.Id] = append(out[b.Id], "objective:"+o.ID)
			}
		}
	}
	return out
}

func (s *Service) award(ctx context.Context, runID, playerID, badgeID string, evidence []string) {
	_ = s.st.Q.AwardBadge(ctx, storegen.AwardBadgeParams{
		PlayerID: playerID, BadgeID: badgeID, AwardedAt: time.Now().UTC().Format(time.RFC3339),
		RunID: &runID, Evidence: jsonx.ToString(evidence),
	})
}
