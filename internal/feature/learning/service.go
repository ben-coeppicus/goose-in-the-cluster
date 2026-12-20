// Package learning owns role abilities (FR-68), mentorships (FR-73), quizzes and
// instructor feedback (FR-51), and the saboteur's secret-objective progress and
// sabotage report (FR-27). Monitoring stays the scoring authority (FR-31): a
// claim or a quiz answer is evidence, never a hard pass/fail (FR-34).
package learning

import (
	"context"
	"fmt"
	"time"

	"github.com/ben-coeppicus/goose-in-the-cluster/internal/feature/content"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/apperr"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/events"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/ids"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/jsonx"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/store"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/store/storegen"
	api "github.com/ben-coeppicus/goose-in-the-cluster/pkg/api"
	"github.com/ben-coeppicus/goose-in-the-cluster/pkg/module"
)

// Service owns abilities, mentorships, quizzes, feedback and sabotage.
type Service struct {
	st      *store.Store
	bus     *events.Bus
	content *content.Service
}

// New builds the learning service.
func New(st *store.Store, bus *events.Bus, contentSvc *content.Service) *Service {
	return &Service{st: st, bus: bus, content: contentSvc}
}

// ListAbilities returns the role-granted abilities and uses left (FR-68).
func (s *Service) ListAbilities(ctx context.Context, playerID string) ([]api.AbilityGrant, error) {
	rows, err := s.st.Q.ListAbilityGrants(ctx, playerID)
	if err != nil {
		return nil, apperr.Wrap(err)
	}
	out := make([]api.AbilityGrant, 0, len(rows))
	for _, r := range rows {
		g := api.AbilityGrant{
			AbilityId: r.AbilityID, Kind: api.AbilityGrantKind(r.Kind), Name: r.Name,
			Description: strPtr(r.Description),
		}
		if r.UsesLeft != nil {
			u := int(*r.UsesLeft)
			g.UsesLeft = &u
		}
		out = append(out, g)
	}
	return out, nil
}

// ActivateAbility consumes a use and returns the typed result for the ability's
// kind (FR-68). Usage is public evidence; the result itself stays private.
func (s *Service) ActivateAbility(ctx context.Context, playerID, abilityID string) (api.AbilityResult, error) {
	grant, err := s.st.Q.GetAbilityGrant(ctx, storegen.GetAbilityGrantParams{PlayerID: playerID, AbilityID: abilityID})
	if err != nil {
		return api.AbilityResult{}, apperr.NotFound("ability-not-found", "no such ability grant")
	}
	if grant.UsesLeft != nil && *grant.UsesLeft <= 0 {
		return api.AbilityResult{}, apperr.Conflict(apperr.CodeAbilityExhausted, "this ability has no uses left")
	}
	if err := s.st.Q.ConsumeAbilityUse(ctx, storegen.ConsumeAbilityUseParams{PlayerID: playerID, AbilityID: abilityID}); err != nil {
		return api.AbilityResult{}, apperr.Wrap(err)
	}
	now := time.Now().UTC()
	res := api.AbilityResult{AbilityId: abilityID, Kind: api.AbilityResultKind(grant.Kind), At: now}
	switch grant.Kind {
	case string(api.AbilityResultKindReport):
		title, body := grant.Name, grant.Description
		if body == "" {
			body = "Read-only forensics for " + grant.Name + "."
		}
		res.Report = &struct {
			Body  *string         `json:"body,omitempty"`
			Data  *map[string]any `json:"data,omitempty"`
			Title *string         `json:"title,omitempty"`
		}{Title: &title, Body: &body}
	case string(api.AbilityResultKindFavor):
		line := api.NarratorLine{
			Id: ids.New(), Speaker: api.NarratorLineSpeakerHonkbert, Tone: api.NarratorToneWarm,
			At: now, Text: fmt.Sprintf("Honkbert leans in and pulls a record: %s. Consider it done.", grant.Name),
		}
		res.Line = &line
	case string(api.AbilityResultKindIntervention):
		effect := "chaos-frozen"
		res.Effect = &effect
	case string(api.AbilityResultKindShortcut):
		title := grant.Name
		steps := []string{grant.Description}
		res.Helper = &struct {
			Commands *[]string `json:"commands,omitempty"`
			Steps    *[]string `json:"steps,omitempty"`
			Title    *string   `json:"title,omitempty"`
		}{Title: &title, Steps: &steps}
	}
	_, _ = s.bus.Publish(ctx, events.Input{
		Type: "ability.activated", Actor: playerID, Visibility: "public",
		Payload: api.AbilityActivatedPayload{
			AbilityId: abilityID, Kind: api.AbilityActivatedPayloadKind(grant.Kind),
			PlayerId: playerID, Type: api.AbilityActivatedPayloadTypeAbilityActivated,
		},
	})
	return res, nil
}

// FormMentorship pairs a mentor with a learner (FR-73). Both must exist and be
// distinct; cross-flock mentoring counts double at gatherings.
func (s *Service) FormMentorship(ctx context.Context, mentorID string, req api.MentorshipRequest) (api.Mentorship, error) {
	if mentorID == "" || req.LearnerId == "" {
		return api.Mentorship{}, apperr.BadRequest(apperr.CodeValidation, "mentor and learner are required")
	}
	if mentorID == req.LearnerId {
		return api.Mentorship{}, apperr.BadRequest(apperr.CodeValidation, "mentor and learner must be distinct")
	}
	mentor, err := s.st.Q.GetPlayer(ctx, mentorID)
	if err != nil {
		return api.Mentorship{}, apperr.NotFound("player-not-found", "no such mentor")
	}
	learner, err := s.st.Q.GetPlayer(ctx, req.LearnerId)
	if err != nil {
		return api.Mentorship{}, apperr.NotFound("player-not-found", "no such learner")
	}
	cross := deref(mentor.FlockID) != deref(learner.FlockID)
	row, err := s.st.Q.CreateMentorship(ctx, storegen.CreateMentorshipParams{
		ID: ids.New(), MentorID: mentorID, LearnerID: req.LearnerId,
		ObjectiveID: req.ObjectiveId, CrossFlock: boolInt(cross),
		At: time.Now().UTC().Format(time.RFC3339),
	})
	if err != nil {
		return api.Mentorship{}, apperr.Wrap(err)
	}
	_, _ = s.bus.Publish(ctx, events.Input{
		Type: "mentorship.formed", Actor: mentorID,
		Payload: map[string]any{
			"mentorshipId": row.ID, "mentorId": mentorID, "learnerId": req.LearnerId, "crossFlock": cross,
		},
	})
	return projectMentorship(row), nil
}

// ListMentorships returns active mentorships visible to the player, or all of
// them for the host (playerID empty).
func (s *Service) ListMentorships(ctx context.Context, playerID string) ([]api.Mentorship, error) {
	var rows []storegen.Mentorship
	var err error
	if playerID == "" {
		rows, err = s.st.Q.ListMentorships(ctx)
	} else {
		rows, err = s.st.Q.ListMentorshipsByPlayer(ctx, storegen.ListMentorshipsByPlayerParams{MentorID: playerID, LearnerID: playerID})
	}
	if err != nil {
		return nil, apperr.Wrap(err)
	}
	out := make([]api.Mentorship, 0, len(rows))
	for _, r := range rows {
		if r.State != string(api.MentorshipStateActive) {
			continue
		}
		out = append(out, projectMentorship(r))
	}
	return out, nil
}

// Handoff records a verified mentoring act: a task handed to the learner. It
// awards teamwork/reputation to both geese (best-effort) and returns the update.
func (s *Service) Handoff(ctx context.Context, mentorshipID string, req api.HandoffRequest) (api.Mentorship, error) {
	row, err := s.st.Q.GetMentorship(ctx, mentorshipID)
	if err != nil {
		return api.Mentorship{}, apperr.NotFound("mentorship-not-found", "no such mentorship")
	}
	if row.State == string(api.MentorshipStateEnded) {
		return api.Mentorship{}, apperr.Conflict(apperr.CodeConflict, "this mentorship has ended")
	}
	if req.ObjectiveId == "" {
		return api.Mentorship{}, apperr.BadRequest(apperr.CodeValidation, "objectiveId is required")
	}
	if err := s.st.Q.IncrementHandoffs(ctx, mentorshipID); err != nil {
		return api.Mentorship{}, apperr.Wrap(err)
	}
	if _, err := s.st.Q.CreateHandoff(ctx, storegen.CreateHandoffParams{
		ID: ids.New(), MentorshipID: mentorshipID, ObjectiveID: req.ObjectiveId,
		Note: deref(req.Note), At: time.Now().UTC().Format(time.RFC3339),
	}); err != nil {
		return api.Mentorship{}, apperr.Wrap(err)
	}
	cross := row.CrossFlock != 0
	rep := int64(1)
	if cross {
		rep = 2
	}
	s.bumpCareer(ctx, row.MentorID, rep, 1, 0, 5)
	s.bumpCareer(ctx, row.LearnerID, 0, 0, 1, 2)
	updated, err := s.st.Q.GetMentorship(ctx, mentorshipID)
	if err != nil {
		return api.Mentorship{}, apperr.Wrap(err)
	}
	_, _ = s.bus.Publish(ctx, events.Input{
		Type: "mentorship.handoff", Actor: row.MentorID,
		Payload: map[string]any{
			"mentorshipId": mentorshipID, "objectiveId": req.ObjectiveId, "crossFlock": cross,
		},
	})
	return projectMentorship(updated), nil
}

// EndMentorship closes a mentorship.
func (s *Service) EndMentorship(ctx context.Context, mentorshipID string) error {
	if _, err := s.st.Q.GetMentorship(ctx, mentorshipID); err != nil {
		return apperr.NotFound("mentorship-not-found", "no such mentorship")
	}
	return apperr.Wrap(s.st.Q.EndMentorship(ctx, mentorshipID))
}

// Quiz returns the module's comprehension check for a phase (FR-51), without
// the correct answers — those are only used for scoring.
func (s *Service) Quiz(ctx context.Context, runID string, phase api.QuizPhase) (api.Quiz, error) {
	q, err := s.moduleQuiz(ctx, runID, phase)
	if err != nil {
		return api.Quiz{}, err
	}
	items := make([]api.QuizItem, 0, len(q.Questions))
	for _, qu := range q.Questions {
		item := api.QuizItem{
			Id: qu.ID, Question: qu.Question,
			Options: []struct {
				Id    string `json:"id"`
				Label string `json:"label"`
			}{},
		}
		for _, o := range qu.Options {
			item.Options = append(item.Options, struct {
				Id    string `json:"id"`
				Label string `json:"label"`
			}{Id: o.ID, Label: o.Label})
		}
		items = append(items, item)
	}
	return api.Quiz{RunId: runID, Phase: phase, Questions: items}, nil
}

// SubmitQuiz scores answers against the module quiz, records them as learning
// evidence and advances badge progress for the concepts demonstrated (FR-51).
func (s *Service) SubmitQuiz(ctx context.Context, runID, playerID string, req api.QuizAnswersRequest) (api.QuizResult, error) {
	if _, err := s.st.Q.GetPlayer(ctx, playerID); err != nil {
		return api.QuizResult{}, apperr.NotFound("player-not-found", "no such player")
	}
	q, err := s.moduleQuiz(ctx, runID, req.Phase)
	if err != nil {
		return api.QuizResult{}, err
	}
	correctOption := map[string]string{}
	concept := map[string]string{}
	for _, qu := range q.Questions {
		correctOption[qu.ID] = qu.CorrectOptionID
		concept[qu.ID] = qu.Concept
	}
	correct := 0
	concepts := []string{}
	seen := map[string]bool{}
	for _, a := range req.Answers {
		if want, ok := correctOption[a.QuestionId]; ok && a.OptionId == want {
			correct++
			if c := concept[a.QuestionId]; c != "" && !seen[c] {
				seen[c] = true
				concepts = append(concepts, c)
			}
		}
	}
	total := len(q.Questions)
	score := float32(0)
	if total > 0 {
		score = float32(correct) / float32(total) * 100
	}
	now := time.Now().UTC().Format(time.RFC3339)
	if _, err := s.st.Q.UpsertQuizAnswers(ctx, storegen.UpsertQuizAnswersParams{
		ID: ids.New(), RunID: runID, PlayerID: playerID, Phase: string(req.Phase),
		Answers: jsonx.ToString(req.Answers), Score: float64(score),
		Correct: int64(correct), Total: int64(total), At: now,
	}); err != nil {
		return api.QuizResult{}, apperr.Wrap(err)
	}
	s.awardConceptBadges(ctx, runID, playerID, concepts)
	_, _ = s.bus.Publish(ctx, events.Input{
		Type: "quiz.completed", RunID: runID, Actor: playerID,
		Payload: map[string]any{"phase": req.Phase, "score": score, "correct": correct, "total": total},
	})
	res := api.QuizResult{Phase: req.Phase, Score: score, Correct: correct, Total: total}
	if len(concepts) > 0 {
		res.BadgeProgress = &concepts
	}
	return res, nil
}

// GiveFeedback records instructor/host feedback for a run (FR-51).
func (s *Service) GiveFeedback(ctx context.Context, runID, authorID string, req api.FeedbackRequest) (api.Feedback, error) {
	if _, err := s.st.Q.GetRun(ctx, runID); err != nil {
		return api.Feedback{}, apperr.NotFound("run-not-found", "no such run")
	}
	if req.Text == "" {
		return api.Feedback{}, apperr.BadRequest(apperr.CodeValidation, "feedback text is required")
	}
	var rating *int64
	if req.Rating != nil {
		r := int64(*req.Rating)
		rating = &r
	}
	row, err := s.st.Q.CreateFeedback(ctx, storegen.CreateFeedbackParams{
		ID: ids.New(), RunID: runID, AuthorID: authorID, PlayerID: req.PlayerId,
		FlockID: req.FlockId, Text: req.Text, Rating: rating,
		At: time.Now().UTC().Format(time.RFC3339),
	})
	if err != nil {
		return api.Feedback{}, apperr.Wrap(err)
	}
	_, _ = s.bus.Publish(ctx, events.Input{
		Type: "feedback.given", RunID: runID, Actor: authorID,
		Payload: map[string]any{"feedbackId": row.ID, "playerId": deref(req.PlayerId)},
	})
	return projectFeedback(row), nil
}

// ListFeedback returns the feedback recorded for a run.
func (s *Service) ListFeedback(ctx context.Context, runID string) ([]api.Feedback, error) {
	if _, err := s.st.Q.GetRun(ctx, runID); err != nil {
		return nil, apperr.NotFound("run-not-found", "no such run")
	}
	rows, err := s.st.Q.ListFeedback(ctx, runID)
	if err != nil {
		return nil, apperr.Wrap(err)
	}
	out := make([]api.Feedback, 0, len(rows))
	for _, r := range rows {
		out = append(out, projectFeedback(r))
	}
	return out, nil
}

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

// moduleQuiz resolves the run's module quiz for a phase.
func (s *Service) moduleQuiz(ctx context.Context, runID string, phase api.QuizPhase) (module.Quiz, error) {
	run, err := s.st.Q.GetRun(ctx, runID)
	if err != nil {
		return module.Quiz{}, apperr.NotFound("run-not-found", "no such run")
	}
	m, err := s.content.InternalModule(ctx, run.ModuleSlug)
	if err != nil {
		return module.Quiz{}, err
	}
	for _, q := range m.Quizzes {
		if q.Phase == string(phase) {
			return q, nil
		}
	}
	return module.Quiz{}, apperr.NotFound("quiz-not-found", "no quiz for this phase")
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
