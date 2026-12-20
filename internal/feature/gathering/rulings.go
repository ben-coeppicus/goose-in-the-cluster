package gathering

import (
	"context"
	"time"

	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/apperr"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/ids"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/jsonx"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/store/storegen"
	api "github.com/ben-coeppicus/goose-in-the-cluster/pkg/api"
)

// storedRuling is the persisted host adjudication of one flag.
type storedRuling struct {
	Ruling string `json:"ruling"`
	Note   string `json:"note,omitempty"`
}

func rulingKey(flagID string) string { return "gathering:ruling:" + flagID }

// flagView projects a flag row together with its host ruling, if any.
func (s *Service) flagView(ctx context.Context, r storegen.Flag) api.Flag {
	f := projectFlag(r)
	if kv, err := s.st.Q.GetKV(ctx, rulingKey(r.ID)); err == nil {
		var sr storedRuling
		if jsonx.Unmarshal(kv.Value, &sr) == nil && sr.Ruling != "" {
			ruling := api.FlagRuling(sr.Ruling)
			f.Ruling = &ruling
			if sr.Note != "" {
				f.RulingNote = &sr.Note
			}
		}
	}
	return f
}

// AdjudicateFlag records the host's ruling on a flag (rule 6). An accident —
// the cascading side effect of an honest fix — is never penalized. Grief
// draws a teamwork penalty; once a flock accrues GriefEscalationThreshold
// grief rulings the session shifts toward race rules. A flag is ruled once.
func (s *Service) AdjudicateFlag(ctx context.Context, flagID string, req api.FlagRulingRequest) (api.Flag, error) {
	row, err := s.st.Q.GetFlag(ctx, flagID)
	if err != nil {
		return api.Flag{}, apperr.NotFound("flag-not-found", "no such flag")
	}
	ruling := api.FlagRuling(req.Ruling)
	if ruling != api.FlagRulingAccident && ruling != api.FlagRulingGrief {
		return api.Flag{}, apperr.BadRequest(apperr.CodeInvalidRequest, "ruling must be accident or grief")
	}
	if s.flagView(ctx, row).Ruling != nil {
		return api.Flag{}, apperr.Conflict(apperr.CodeConflict, "flag already ruled")
	}
	note := ""
	if req.Note != nil {
		note = *req.Note
	}
	if err := s.st.Q.SetKV(ctx, storegen.SetKVParams{
		Key: rulingKey(flagID), Value: jsonx.ToString(storedRuling{Ruling: string(ruling), Note: note}),
		UpdatedAt: time.Now().UTC().Format(time.RFC3339),
	}); err != nil {
		return api.Flag{}, apperr.Wrap(err)
	}
	if ruling == api.FlagRulingGrief && row.FlockID != nil {
		if err := s.applyGrief(ctx, row, note); err != nil {
			return api.Flag{}, err
		}
	}
	return s.flagView(ctx, row), nil
}

// applyGrief penalizes the flock for a grief ruling and escalates repeat
// offenders to race rules.
func (s *Service) applyGrief(ctx context.Context, flag storegen.Flag, note string) error {
	flockID := *flag.FlockID
	reason := "grief ruling"
	if note != "" {
		reason += ": " + note
	}
	if _, err := s.st.Q.CreatePenalty(ctx, storegen.CreatePenaltyParams{
		ID: ids.New(), FlockID: flockID, PlayerID: flag.PlayerID, Reason: reason,
		Points: GriefPenaltyPoints, At: time.Now().UTC().Format(time.RFC3339),
	}); err != nil {
		return apperr.Wrap(err)
	}
	s.awardFlock(ctx, flockID, -GriefPenaltyPoints)
	if s.griefCount(ctx, flockID) >= GriefEscalationThreshold {
		return s.shiftToRace(ctx, flockID)
	}
	return nil
}

// griefCount counts the flock's flags that the host ruled as grief.
func (s *Service) griefCount(ctx context.Context, flockID string) int {
	flags, err := s.st.Q.ListFlagsByFlock(ctx, &flockID)
	if err != nil {
		return 0
	}
	n := 0
	for _, f := range flags {
		if r := s.flagView(ctx, f).Ruling; r != nil && *r == api.FlagRulingGrief {
			n++
		}
	}
	return n
}

// shiftToRace flips the session to race rules once (modes.md rule 6) and
// announces it as a flag event so the stage can react.
func (s *Service) shiftToRace(ctx context.Context, flockID string) error {
	sess, err := s.st.Q.GetSession(ctx)
	if err != nil || sess.RulesMode == string(api.RulesModeRace) {
		return nil
	}
	if _, err := s.st.Q.UpdateSessionSettings(ctx, storegen.UpdateSessionSettingsParams{
		Name: sess.Name, Language: sess.Language, AllowSpectators: sess.AllowSpectators,
		RulesMode: string(api.RulesModeRace), ID: sess.ID,
	}); err != nil {
		return apperr.Wrap(err)
	}
	_, _ = s.RaiseFlag(ctx, api.FlagKindInterference, flockID, "", 0,
		"repeated grief: session shifts to race rules")
	return nil
}
