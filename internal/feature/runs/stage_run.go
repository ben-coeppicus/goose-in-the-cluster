package runs

import (
	"context"

	"github.com/ben-coeppicus/goose-in-the-cluster/internal/feature/staging"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/store/storegen"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/scenario/story"
	api "github.com/ben-coeppicus/goose-in-the-cluster/pkg/api"
	"github.com/ben-coeppicus/goose-in-the-cluster/pkg/module"
)

// foldedRefs returns the authored ids of the run's objectives that solo
// auto-scaling folded away (born verified, FR-25).
func (s *Service) foldedRefs(ctx context.Context, runID string) map[string]bool {
	rows, err := s.st.Q.ListObjectivesByRun(ctx, runID)
	if err != nil {
		return nil
	}
	return foldedSet(rows)
}

func foldedSet(rows []storegen.Objective) map[string]bool {
	out := map[string]bool{}
	for _, o := range rows {
		if !story.IsFolded(o) {
			continue
		}
		ref := o.Ref
		if ref == "" {
			ref = o.ID
		}
		out[ref] = true
	}
	return out
}

// stageForRun previews and applies the module's staging for one run, leaving
// out the broken-state setup that exists only for folded objectives. A failed
// preview is not fatal (nothing to stage); a failed apply is returned.
func (s *Service) stageForRun(ctx context.Context, runID string, m module.Module, scars *[]api.Slug) error {
	opt := staging.Options{Folded: s.foldedRefs(ctx, runID)}
	req := api.StagingPreviewRequest{ModuleSlug: m.Slug}
	req.ScarIds = scars
	preview, err := s.staging.PreviewFor(ctx, req, opt)
	if err != nil {
		return nil
	}
	_, err = s.staging.ApplyFor(ctx, api.StagingApplyRequest{ModuleSlug: m.Slug, ConfirmationToken: preview.ConfirmationToken}, opt)
	return err
}
