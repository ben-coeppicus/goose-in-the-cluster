package runs

import (
	"context"
	"fmt"
	"time"

	"github.com/ben-coeppicus/goose-in-the-cluster/internal/feature/trail"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/apperr"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/events"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/jsonx"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/store/storegen"
	api "github.com/ben-coeppicus/goose-in-the-cluster/pkg/api"
	"github.com/ben-coeppicus/goose-in-the-cluster/pkg/module"
)

func endgameKey(runID string) string { return "endgame:" + runID }

// ResolveEndgame resolves a hidden-saboteur run once (FR-27): mixes the
// module's accusation vote, objective race and timed reveal into an outcome,
// scores it, reveals the saboteur and narrates the truth. It is idempotent;
// the stored outcome is returned on every later call. Runs without a saboteur
// resolve to a zero outcome.
func (s *Service) ResolveEndgame(ctx context.Context, runID string) (Outcome, string, error) {
	run, err := s.st.Q.GetRun(ctx, runID)
	if err != nil {
		return Outcome{}, "", apperr.NotFound("run-not-found", "no such run")
	}
	saboteur := kvValue(s, ctx, trail.SaboteurKey(runID))
	if saboteur == "" {
		return Outcome{}, "", nil
	}
	if stored := kvValue(s, ctx, endgameKey(runID)); stored != "" {
		var o Outcome
		_ = jsonx.Unmarshal(stored, &o)
		return o, saboteur, nil
	}
	in, err := s.endgameInputs(ctx, run, saboteur)
	if err != nil {
		return Outcome{}, "", err
	}
	out := Resolve(in)
	if err := s.st.Q.SetKV(ctx, storegen.SetKVParams{
		Key: endgameKey(runID), Value: jsonx.ToString(out), UpdatedAt: time.Now().UTC().Format(time.RFC3339),
	}); err != nil {
		return Outcome{}, "", apperr.Wrap(err)
	}
	s.scoreEndgame(ctx, runID, saboteur, in, out)
	s.revealSecrets(ctx, runID, saboteur, out)
	s.narrateEndgame(ctx, runID, saboteur, out)
	return out, saboteur, nil
}

// endgameInputs gathers the public evidence and monitored progress.
func (s *Service) endgameInputs(ctx context.Context, run storegen.Run, saboteur string) (Inputs, error) {
	in := Inputs{Saboteur: saboteur, Votes: map[string]int{}, Mechanisms: s.endgameMechanisms(ctx, run)}
	players, err := s.st.Q.ListRunPlayers(ctx, run.ID)
	if err != nil {
		return in, apperr.Wrap(err)
	}
	in.Eligible = len(players)
	votes, err := s.st.Q.ListVotes(ctx, run.ID)
	if err != nil {
		return in, apperr.Wrap(err)
	}
	for _, v := range votes {
		in.Votes[v.AccusedID]++
	}
	secrets, err := s.st.Q.ListSecretObjectivesByPlayer(ctx, storegen.ListSecretObjectivesByPlayerParams{
		RunID: run.ID, AssigneePlayerID: &saboteur,
	})
	if err != nil {
		return in, apperr.Wrap(err)
	}
	progress := 0.0
	for _, o := range secrets {
		progress += o.Progress
		if isUnaccused(o) {
			continue // a consequence of the outcome, not a race objective
		}
		in.SecretTotal++
		if o.Progress >= 100 {
			in.SecretDone++
		}
	}
	if len(secrets) > 0 {
		in.Damage = progress / float64(len(secrets))
	}
	entries, _ := s.st.Q.ListTrailEntries(ctx, storegen.ListTrailEntriesParams{RunID: run.ID, Limit: 10000})
	unmasked := 0
	for _, e := range entries {
		if e.Attribution == string(api.Unmasked) && e.ActorPlayerID != nil && *e.ActorPlayerID == saboteur {
			unmasked++
		}
	}
	in.Evidence = min(100, float64(unmasked)*10)
	in.Suspicion = min(100, float64(in.Votes[saboteur])*10)
	return in, nil
}

func isUnaccused(o storegen.Objective) bool {
	var c module.Check
	_ = jsonx.Unmarshal(o.CheckSpec, &c)
	return c.Kind == "unaccused"
}

// endgameMechanisms reads the module's declared endgame mix.
func (s *Service) endgameMechanisms(ctx context.Context, run storegen.Run) []string {
	if m, err := s.content.InternalModule(ctx, run.ModuleSlug); err == nil {
		return m.Endgame
	}
	return nil
}

// scoreEndgame applies the outcome to the six dimensions.
func (s *Service) scoreEndgame(ctx context.Context, runID, saboteur string, in Inputs, out Outcome) {
	delta := func(player string, dim api.ScoringDimension, d float64) {
		_ = s.scoring.RecordDelta(ctx, runID, player, dim, d)
	}
	votes, _ := s.st.Q.ListVotes(ctx, runID)
	for _, v := range votes {
		switch {
		case v.AccusedID == saboteur:
			delta(v.VoterID, api.ScoringDimensionLearning, rightAccusation)
		default:
			delta(v.VoterID, api.ScoringDimensionLearning, -wrongAccusation)
		}
	}
	if out.Winner == "flock" {
		players, _ := s.st.Q.ListRunPlayers(ctx, runID)
		for _, p := range players {
			if p.PlayerID != saboteur {
				delta(p.PlayerID, api.ScoringDimensionTeamwork, flockWinTeamwork)
			}
		}
	} else {
		delta(saboteur, api.ScoringDimensionStyle, saboteurWinStyle)
	}
	if out.RaceWon {
		delta(saboteur, api.ScoringDimensionSpeed, raceSpeedPerObj*float64(in.SecretDone))
	}
	if out.RevealScore != 0 {
		delta(saboteur, api.ScoringDimensionStyle, out.RevealScore)
	}
}

// revealSecrets unmasks the secret objectives to the table with their true
// final state; the unaccused objective completes only if the saboteur was not named.
func (s *Service) revealSecrets(ctx context.Context, runID, saboteur string, out Outcome) {
	secrets, err := s.st.Q.ListSecretObjectivesByPlayer(ctx, storegen.ListSecretObjectivesByPlayerParams{
		RunID: runID, AssigneePlayerID: &saboteur,
	})
	if err != nil {
		return
	}
	now := time.Now().UTC().Format(time.RFC3339)
	for _, o := range secrets {
		done := o.Progress >= 100 || (isUnaccused(o) && !out.Caught)
		state, progress := string(api.ObjectiveStateMissed), o.Progress
		var verifiedAt *string
		if done {
			state, progress, verifiedAt = string(api.ObjectiveStateVerified), 100, &now
		}
		_ = s.st.Q.UpdateObjectiveState(ctx, storegen.UpdateObjectiveStateParams{
			State: state, Progress: progress, VerifiedAt: verifiedAt, Evidence: o.Evidence, ID: o.ID,
		})
		if done {
			_, _ = s.bus.Publish(ctx, events.Input{
				Type: "objective.verified", RunID: runID, Actor: "system",
				Payload: api.ObjectiveVerifiedPayload{ObjectiveId: o.ID, Evidence: jsonx.Strings(o.Evidence)},
			})
		}
	}
}

// narrateEndgame tells the table what really happened — never anything false.
func (s *Service) narrateEndgame(ctx context.Context, runID, saboteur string, out Outcome) {
	name := saboteur
	if p, err := s.st.Q.GetPlayer(ctx, saboteur); err == nil {
		name = p.DisplayName
	}
	text := fmt.Sprintf("The hidden goose is revealed: %s. ", name)
	switch {
	case out.Caught:
		text += "The flock read the evidence and named them. The flock wins."
	case out.Accused != "":
		text += "The flock named the wrong goose. The saboteur wins this one."
	case out.RaceWon:
		text += "They finished their secret objectives before anyone named them. The saboteur wins."
	case out.Winner == "saboteur":
		text += "Nobody named them in time. The saboteur wins."
	default:
		text += "The flock held the line and the sabotage fell short. The flock wins."
	}
	_, _ = s.story.Narrate(ctx, runID, "honkbert", text, "dry")
}
