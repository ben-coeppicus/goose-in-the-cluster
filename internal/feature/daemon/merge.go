package daemon

import (
	"context"
	"slices"

	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/opclient"
	api "github.com/ben-coeppicus/goose-in-the-cluster/pkg/api"
)

// mergeSession fetches the player's progression from the operator
// (GET /players/me/career) and merges it into the local profile (FR-84).
func (s *Sessions) mergeSession(ctx context.Context, c *opclient.Client) error {
	if c == nil || s.d.Store == nil {
		return nil
	}
	prog, err := c.Progression(ctx)
	if err != nil {
		return err
	}
	_, err = s.mutateProfile(ctx, func(p *api.LocalProfile) { mergeProgression(p, prog) })
	return err
}

// mergeProgression folds a session's progression into p. It is idempotent so
// the periodic merge can repeat safely: career keeps the higher point total
// (unlocks are unioned), badges are unioned by id, and personal bests keep the
// higher score per module.
func mergeProgression(p *api.LocalProfile, in api.ProgressionExport) {
	if in.Career.Points >= p.Career.Points {
		unlocks := p.Career.Unlocks
		p.Career = in.Career
		p.Career.Unlocks = unlocks
	}
	for _, u := range in.Career.Unlocks {
		if !slices.Contains(p.Career.Unlocks, u) {
			p.Career.Unlocks = append(p.Career.Unlocks, u)
		}
	}
	for _, b := range in.Badges {
		if !slices.ContainsFunc(p.Badges, func(x api.BadgeAward) bool { return x.BadgeId == b.BadgeId }) {
			p.Badges = append(p.Badges, b)
		}
	}
	for _, pb := range in.PersonalBests {
		i := slices.IndexFunc(p.PersonalBests, func(x api.PersonalBest) bool { return x.ModuleSlug == pb.ModuleSlug })
		switch {
		case i < 0:
			p.PersonalBests = append(p.PersonalBests, pb)
		case pb.Score > p.PersonalBests[i].Score:
			p.PersonalBests[i] = pb
		}
	}
}

// applyPatch applies a PUT/PATCH /local/profile body to p.
func applyPatch(p *api.LocalProfile, patch api.LocalProfilePatch) {
	if patch.DisplayName != nil {
		p.DisplayName = patch.DisplayName
	}
	if patch.Language != nil {
		p.Language = patch.Language
	}
	if patch.MergeProgression != nil {
		mergeProgression(p, *patch.MergeProgression)
	}
	if patch.MergeCampaignState != nil {
		var cs []api.CampaignStateExport
		if p.CampaignStates != nil {
			cs = *p.CampaignStates
		}
		// One continuity entry per campaign: the newest export replaces older.
		slug := patch.MergeCampaignState.State.CampaignSlug
		cs = slices.DeleteFunc(cs, func(x api.CampaignStateExport) bool { return x.State.CampaignSlug == slug })
		cs = append(cs, *patch.MergeCampaignState)
		p.CampaignStates = &[]api.CampaignStateExport{}
		*p.CampaignStates = tail(cs, maxCampaignStates)
	}
	if patch.MergeRunSnapshot != nil {
		var rs []api.RunSnapshot
		if p.RunSnapshots != nil {
			rs = *p.RunSnapshots
		}
		id := patch.MergeRunSnapshot.Run.Id
		rs = slices.DeleteFunc(rs, func(x api.RunSnapshot) bool { return x.Run.Id == id })
		rs = append(rs, *patch.MergeRunSnapshot)
		out := tail(rs, maxRunSnapshots)
		p.RunSnapshots = &out
	}
}

func tail[T any](s []T, n int) []T {
	if len(s) > n {
		return s[len(s)-n:]
	}
	return s
}
