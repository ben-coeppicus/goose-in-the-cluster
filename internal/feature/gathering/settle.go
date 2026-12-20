package gathering

import (
	"context"

	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/apperr"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/store/storegen"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/timex"
	api "github.com/ben-coeppicus/goose-in-the-cluster/pkg/api"
)

// SettleResult reports what the debrief settlement did for one run.
type SettleResult struct {
	RunID          string
	HonksCalled    int  // honks by other flocks during the run
	HonksAnswered  int  // honks this flock answered
	IgnoredPenalty bool // the flock never answered although others called
}

// SettleDebrief applies the debrief teamwork settlement for a co-op run (rule
// 4): a flock that never answered a honk loses teamwork points. It is
// idempotent per run and a no-op outside the co-op frame.
func (s *Service) SettleDebrief(ctx context.Context, runID string) (SettleResult, error) {
	res := SettleResult{RunID: runID}
	run, err := s.st.Q.GetRun(ctx, runID)
	if err != nil {
		return res, apperr.NotFound("run-not-found", "no such run")
	}
	if run.Frame != string(api.FrameCoop) {
		return res, nil
	}
	honks, err := s.st.Q.ListHonks(ctx)
	if err != nil {
		return res, apperr.Wrap(err)
	}
	res.HonksCalled, res.HonksAnswered = countAid(honks, run)
	if !s.markOnce(ctx, "gathering:settled:"+runID) {
		return res, nil
	}
	if res.HonksCalled > 0 && res.HonksAnswered == 0 {
		res.IgnoredPenalty = true
		s.awardRun(ctx, runID, run.FlockID, -IgnoredHonkPenalty)
	}
	return res, nil
}

// countAid tallies, within the run's window, honks called by other flocks and
// the honks the run's flock answered.
func countAid(honks []storegen.Honk, run storegen.Run) (called, answered int) {
	started := timex.Parse(run.StartedAt)
	for _, h := range honks {
		if timex.Parse(h.At).Before(started) {
			continue
		}
		if h.FlockID != run.FlockID {
			called++
		}
		if h.AnsweredByFlockID != nil && *h.AnsweredByFlockID == run.FlockID {
			answered++
		}
	}
	return called, answered
}
