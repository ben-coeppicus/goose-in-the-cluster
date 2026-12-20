package gathering

import (
	"context"
	"sort"
	"strings"

	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/apperr"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/store/storegen"
	api "github.com/ben-coeppicus/goose-in-the-cluster/pkg/api"
)

// FateGroup is one shared-fate objective across the live co-op runs: it needs
// the whole cluster, so it pays off only when every flock's copy is verified.
type FateGroup struct {
	Title    string
	RunIDs   []string
	Verified int
}

// Complete reports whether every flock's copy is verified (and at least two
// flocks share the fate; a lone flock has no one to lift).
func (g FateGroup) Complete() bool { return len(g.RunIDs) >= 2 && g.Verified == len(g.RunIDs) }

// SharedFate groups session-scope objectives (rule 3) across live co-op runs.
func (s *Service) SharedFate(ctx context.Context) ([]FateGroup, error) {
	runs, err := s.st.Q.ListLiveRuns(ctx)
	if err != nil {
		return nil, apperr.Wrap(err)
	}
	groups := map[string]*FateGroup{}
	for _, run := range runs {
		if run.Frame != string(api.FrameCoop) {
			continue
		}
		objectives, oerr := s.st.Q.ListObjectivesByRun(ctx, run.ID)
		if oerr != nil {
			return nil, apperr.Wrap(oerr)
		}
		for _, o := range sessionScoped(objectives) {
			g := groups[o.Title]
			if g == nil {
				g = &FateGroup{Title: o.Title}
				groups[o.Title] = g
			}
			g.RunIDs = append(g.RunIDs, run.ID)
			if o.State == string(api.ObjectiveStateVerified) {
				g.Verified++
			}
		}
	}
	out := make([]FateGroup, 0, len(groups))
	for _, g := range groups {
		sort.Strings(g.RunIDs)
		out = append(out, *g)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Title < out[j].Title })
	return out, nil
}

func sessionScoped(objectives []storegen.Objective) []storegen.Objective {
	var out []storegen.Objective
	for _, o := range objectives {
		if o.Scope == string(api.ObjectiveScopeSession) && o.Secret == 0 {
			out = append(out, o)
		}
	}
	return out
}

// SettleSharedFate pays SharedFatePoints to every flock once a shared-fate
// objective is verified across the whole cluster, and returns the groups it
// paid. Flocks that finish early get nothing until the others catch up, which
// is what makes them lift each other.
func (s *Service) SettleSharedFate(ctx context.Context) ([]FateGroup, error) {
	groups, err := s.SharedFate(ctx)
	if err != nil {
		return nil, err
	}
	var paid []FateGroup
	for _, g := range groups {
		if !g.Complete() || !s.markOnce(ctx, "gathering:fate:"+g.Title+":"+strings.Join(g.RunIDs, ",")) {
			continue
		}
		for _, runID := range g.RunIDs {
			if run, rerr := s.st.Q.GetRun(ctx, runID); rerr == nil {
				s.awardRun(ctx, runID, run.FlockID, SharedFatePoints)
			}
		}
		paid = append(paid, g)
	}
	return paid, nil
}
