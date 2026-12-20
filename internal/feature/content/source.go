package content

import (
	"context"
	"os"
	"time"

	"github.com/go-git/go-git/v5"
	"github.com/go-git/go-git/v5/plumbing"

	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/apperr"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/ids"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/store/storegen"
	api "github.com/ben-coeppicus/goose-in-the-cluster/pkg/api"
	pkgcontent "github.com/ben-coeppicus/goose-in-the-cluster/pkg/content"
)

// Sources lists the content sources.
func (s *Service) Sources(ctx context.Context) ([]api.ContentSource, error) {
	rows, err := s.st.Q.ListContentSources(ctx)
	if err != nil {
		return nil, apperr.Wrap(err)
	}
	out := make([]api.ContentSource, 0, len(rows))
	for _, r := range rows {
		out = append(out, projectSource(r))
	}
	return out, nil
}

// AddSource registers a community content repository (host).
func (s *Service) AddSource(ctx context.Context, repoURL, ref string) (api.ContentSource, error) {
	if repoURL == "" {
		return api.ContentSource{}, apperr.BadRequest(apperr.CodeInvalidRequest, "repoUrl is required")
	}
	row, err := s.st.Q.CreateContentSource(ctx, storegen.CreateContentSourceParams{
		ID: ids.New(), RepoUrl: repoURL, Ref: strPtr(ref), Kind: "community", State: "syncing",
	})
	if err != nil {
		return api.ContentSource{}, apperr.Wrap(err)
	}
	// Sync asynchronously-ish; a failure is recorded on the source, not fatal.
	if serr := s.syncRepo(ctx, row.ID, repoURL, ref); serr != nil {
		_ = s.st.Q.UpdateContentSourceState(ctx, storegen.UpdateContentSourceStateParams{
			State: "error", LastSyncAt: ptrTime(time.Now()), ModuleCount: 0,
			Error: strPtr(serr.Error()), ID: row.ID,
		})
	}
	updated, _ := s.st.Q.GetContentSource(ctx, row.ID)
	return projectSource(updated), nil
}

// RemoveSource removes a content source and its cached content (host).
func (s *Service) RemoveSource(ctx context.Context, id string) error {
	if id == OfficialSourceID {
		return apperr.Forbidden("the official content source cannot be removed")
	}
	if _, err := s.st.Q.GetContentSource(ctx, id); err != nil {
		return apperr.NotFound("source-not-found", "no such content source")
	}
	return apperr.Wrap(s.st.Tx(ctx, func(q *storegen.Queries) error {
		for _, del := range []func(context.Context, string) error{
			q.DeleteModulesBySource, q.DeleteCompaniesBySource, q.DeleteRolesBySource,
			q.DeleteBadgesBySource, q.DeleteChaosPacksBySource, q.DeleteScoringVariantsBySource,
			q.DeleteSkinsBySource, q.DeleteCampaignsBySource,
		} {
			if err := del(ctx, id); err != nil {
				return err
			}
		}
		return q.DeleteContentSource(ctx, id)
	}))
}

// SyncSource re-syncs a content source (host).
func (s *Service) SyncSource(ctx context.Context, id string) (api.ContentSource, error) {
	row, err := s.st.Q.GetContentSource(ctx, id)
	if err != nil {
		return api.ContentSource{}, apperr.NotFound("source-not-found", "no such content source")
	}
	if id == OfficialSourceID {
		if s.official == nil {
			return api.ContentSource{}, apperr.Internal("official content filesystem not registered")
		}
		if err := s.LoadOfficial(ctx, s.official); err != nil {
			return api.ContentSource{}, err
		}
	} else {
		if serr := s.syncRepo(ctx, id, row.RepoUrl, deref(row.Ref)); serr != nil {
			_ = s.st.Q.UpdateContentSourceState(ctx, storegen.UpdateContentSourceStateParams{
				State: "error", LastSyncAt: ptrTime(time.Now()), ModuleCount: row.ModuleCount,
				Error: strPtr(serr.Error()), ID: id,
			})
		}
	}
	updated, _ := s.st.Q.GetContentSource(ctx, id)
	return projectSource(updated), nil
}

// syncRepo clones a community repo and loads its content.
func (s *Service) syncRepo(ctx context.Context, id, repoURL, ref string) error {
	dir, err := os.MkdirTemp("", "goose-content-")
	if err != nil {
		return err
	}
	defer func() { _ = os.RemoveAll(dir) }()
	opts := &git.CloneOptions{URL: repoURL, Depth: 1}
	if ref != "" {
		opts.ReferenceName = plumbing.NewBranchReferenceName(ref)
		opts.SingleBranch = true
	}
	if _, err := git.PlainCloneContext(ctx, dir, false, opts); err != nil {
		return err
	}
	b, err := pkgcontent.LoadFS(os.DirFS(dir), ".")
	if err != nil {
		return err
	}
	if err := s.LoadBundle(ctx, id, b); err != nil {
		return err
	}
	return s.st.Q.UpdateContentSourceState(ctx, storegen.UpdateContentSourceStateParams{
		State: "synced", LastSyncAt: ptrTime(time.Now()), ModuleCount: int64(len(b.Modules)),
		Error: nil, ID: id,
	})
}

// ValidateContent validates a repository without registering it (FR-99).
func (s *Service) ValidateContent(ctx context.Context, repoURL, ref string) (api.ValidationReport, error) {
	dir, err := os.MkdirTemp("", "goose-validate-")
	if err != nil {
		return api.ValidationReport{}, apperr.Wrap(err)
	}
	defer func() { _ = os.RemoveAll(dir) }()
	opts := &git.CloneOptions{URL: repoURL, Depth: 1}
	if ref != "" {
		opts.ReferenceName = plumbing.NewBranchReferenceName(ref)
		opts.SingleBranch = true
	}
	if _, err := git.PlainCloneContext(ctx, dir, false, opts); err != nil {
		return api.ValidationReport{}, apperr.BadRequest(apperr.CodeValidation, "clone failed: "+err.Error())
	}
	b, err := pkgcontent.LoadFS(os.DirFS(dir), ".")
	if err != nil {
		return api.ValidationReport{}, apperr.BadRequest(apperr.CodeValidation, err.Error())
	}
	rep := pkgcontent.Validate(b)
	report := api.ValidationReport{
		Valid: rep.Valid, Errors: toIssues(rep.Errors), Warnings: toIssues(rep.Warnings),
	}
	report.Found.Modules = intPtr(len(b.Modules))
	report.Found.ChaosPacks = intPtr(len(b.ChaosPacks))
	report.Found.Roles = intPtr(len(b.Roles))
	report.Found.Skins = intPtr(len(b.Skins))
	report.Found.ScoringVariants = intPtr(len(b.ScoringVariants))
	return report, nil
}

func projectSource(r storegen.ContentSource) api.ContentSource {
	cs := api.ContentSource{
		Id: r.ID, RepoUrl: r.RepoUrl, Kind: api.ContentSourceKind(r.Kind),
		State: api.ContentSourceState(r.State), ModuleCount: int(r.ModuleCount),
		Ref: r.Ref, Error: r.Error,
	}
	if r.LastSyncAt != nil {
		t := parseTime(*r.LastSyncAt)
		cs.LastSyncAt = &t
	}
	return cs
}

func toIssues(in []pkgcontent.Issue) []api.ValidationIssue {
	out := make([]api.ValidationIssue, 0, len(in))
	for _, i := range in {
		out = append(out, api.ValidationIssue{Path: i.Path, Message: i.Message, Rule: strPtr(i.Rule)})
	}
	return out
}

func deref(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}

func parseTime(s string) time.Time {
	t, err := time.Parse(time.RFC3339Nano, s)
	if err != nil {
		t, _ = time.Parse(time.RFC3339, s)
	}
	return t.UTC()
}
