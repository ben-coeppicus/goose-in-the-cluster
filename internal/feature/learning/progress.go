package learning

import (
	"context"
	"time"

	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/apperr"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/events"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/jsonx"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/store/storegen"
	api "github.com/ben-coeppicus/goose-in-the-cluster/pkg/api"
)

// ClaimSecretProgress lets the saboteur claim progress on their secret objective
// with evidence (FR-27). Monitoring still verifies; a declaration alone never
// earns points (FR-31).
func (s *Service) ClaimSecretProgress(ctx context.Context, playerID, objectiveID string, req api.SecretProgressRequest) (api.SecretObjective, error) {
	o, err := s.st.Q.GetObjective(ctx, objectiveID)
	if err != nil {
		return api.SecretObjective{}, apperr.NotFound("objective-not-found", "no such objective")
	}
	if o.Secret == 0 || o.AssigneePlayerID == nil || *o.AssigneePlayerID != playerID {
		return api.SecretObjective{}, apperr.New(403, apperr.CodeNotSaboteur, "not your secret objective")
	}
	delta := float64(len(req.Evidence)) * 25
	if delta == 0 {
		delta = 10
	}
	progress := o.Progress + delta
	if progress > 100 {
		progress = 100
	}
	if err := s.st.Q.SetObjectiveProgress(ctx, storegen.SetObjectiveProgressParams{Progress: progress, ID: objectiveID}); err != nil {
		return api.SecretObjective{}, apperr.Wrap(err)
	}
	_, _ = s.bus.Publish(ctx, events.Input{
		Type: "secret.progress", RunID: o.RunID, Actor: playerID, Visibility: "player", PlayerID: playerID,
		Payload: map[string]any{"objectiveId": objectiveID, "progress": progress, "evidence": req.Evidence},
	})
	return api.SecretObjective{
		Id: o.ID, Title: o.Title, Description: o.Description,
		Progress: float32(progress), Revealed: o.State == string(api.ObjectiveStateVerified),
	}, nil
}

// SabotageReport tallies damage vs evidence vs suspicion (FR-27). Best-effort
// from the secret objectives and the action trail; zeros when there is no
// saboteur.
func (s *Service) SabotageReport(ctx context.Context, runID string) (api.SabotageReport, error) {
	if _, err := s.st.Q.GetRun(ctx, runID); err != nil {
		return api.SabotageReport{}, apperr.NotFound("run-not-found", "no such run")
	}
	report := api.SabotageReport{RunId: runID}
	objectives, err := s.st.Q.ListObjectivesByRun(ctx, runID)
	if err != nil {
		return api.SabotageReport{}, apperr.Wrap(err)
	}
	var secrets []storegen.Objective
	for _, o := range objectives {
		if o.Secret != 0 {
			secrets = append(secrets, o)
		}
	}
	if len(secrets) == 0 {
		return report, nil
	}
	saboteur := ""
	for _, o := range secrets {
		if o.AssigneePlayerID != nil {
			saboteur = *o.AssigneePlayerID
			break
		}
	}
	if saboteur == "" {
		return report, nil
	}
	report.SaboteurId = saboteur
	completed, damage, revealed := 0, 0.0, false
	for _, o := range secrets {
		damage += o.Progress
		if o.State == string(api.ObjectiveStateVerified) || o.Progress >= 100 {
			completed++
		}
		if o.State == string(api.ObjectiveStateVerified) {
			revealed = true
		}
	}
	report.DamageCaused = clamp100(float32(damage / float64(len(secrets))))
	report.SecretObjectivesCompleted = &completed
	report.Revealed = revealed
	trail, _ := s.st.Q.ListTrailEntries(ctx, storegen.ListTrailEntriesParams{RunID: runID, Limit: 1000, Offset: 0})
	evidence, suspicion := 0, 0
	for _, t := range trail {
		if t.ActorPlayerID != nil && *t.ActorPlayerID == saboteur {
			if t.Attribution == "unmasked" {
				evidence++
			} else {
				suspicion++
			}
		}
	}
	if votes, verr := s.st.Q.ListVotes(ctx, runID); verr == nil {
		for _, v := range votes {
			if v.AccusedID == saboteur {
				suspicion++
			}
		}
	}
	report.EvidenceGathered = clamp100(float32(evidence * 10))
	report.SuspicionRaised = clamp100(float32(suspicion * 10))
	return report, nil
}

// awardConceptBadges grants mastery badges for concepts demonstrated (best-effort).
func (s *Service) awardConceptBadges(ctx context.Context, runID, playerID string, concepts []string) {
	if len(concepts) == 0 {
		return
	}
	badges, err := s.content.Badges(ctx)
	if err != nil {
		return
	}
	byConcept := map[string]api.Badge{}
	for _, b := range badges {
		byConcept[b.Concept] = b
	}
	now := time.Now().UTC().Format(time.RFC3339)
	for _, c := range concepts {
		b, ok := byConcept[c]
		if !ok {
			continue
		}
		_ = s.st.Q.AwardBadge(ctx, storegen.AwardBadgeParams{
			PlayerID: playerID, BadgeID: b.Id, AwardedAt: now, RunID: &runID,
			Evidence: jsonx.ToString([]string{"quiz:" + c}),
		})
	}
}

// bumpCareer adjusts a player's career counters (best-effort mentoring reward).
func (s *Service) bumpCareer(ctx context.Context, playerID string, rep, mentor, learner, points int64) {
	p, err := s.st.Q.GetPlayer(ctx, playerID)
	if err != nil {
		return
	}
	_ = s.st.Q.SetPlayerCareer(ctx, storegen.SetPlayerCareerParams{
		CareerPoints: p.CareerPoints + points, GooseRank: p.GooseRank,
		Reputation: p.Reputation + rep, MentorSessions: p.MentorSessions + mentor,
		LearnerSessions: p.LearnerSessions + learner, Unlocks: p.Unlocks, ID: playerID,
	})
}
