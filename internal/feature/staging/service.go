// Package staging stages modules into the isolated play area (FR-10/11/13):
// a dry-run preview issues a confirm token, apply echoes it to deploy manifests
// and role RBAC templates, and reset wipes the slate. Everything stays inside
// play-area namespaces; the service account is cluster-admin (FR-87) but the
// play area is a boundary of behavior.
package staging

import (
	"context"
	"fmt"
	"time"

	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/timex"

	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/ptr"

	"sigs.k8s.io/controller-runtime/pkg/client"

	"github.com/ben-coeppicus/goose-in-the-cluster/internal/feature/content"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/apperr"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/events"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/ids"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/jsonx"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/store"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/store/storegen"
	api "github.com/ben-coeppicus/goose-in-the-cluster/pkg/api"
)

// Service stages and resets the play area.
type Service struct {
	client  client.Client
	st      *store.Store
	bus     *events.Bus
	content *content.Service
}

// New builds the staging service.
func New(c client.Client, st *store.Store, bus *events.Bus, contentSvc *content.Service) *Service {
	return &Service{client: c, st: st, bus: bus, content: contentSvc}
}

// Options tunes staging for one run. Folded holds the authored ids of
// objectives that solo auto-scaling folded away (FR-25): manifests that exist
// only for them are not staged.
type Options struct {
	Folded map[string]bool
}

// Preview computes the dry-run changes and issues a single-use confirm token.
func (s *Service) Preview(ctx context.Context, req api.StagingPreviewRequest) (api.StagingPreview, error) {
	return s.PreviewFor(ctx, req, Options{})
}

// PreviewFor is Preview scoped to a run's folded objectives.
func (s *Service) PreviewFor(ctx context.Context, req api.StagingPreviewRequest, opt Options) (api.StagingPreview, error) {
	m, err := s.content.InternalModule(ctx, req.ModuleSlug)
	if err != nil {
		return api.StagingPreview{}, err
	}
	namespaces := m.Staging.Namespaces
	if len(namespaces) == 0 {
		namespaces = []string{"goose-" + req.ModuleSlug}
	}
	changes := []api.StagingChange{}
	for _, ns := range namespaces {
		changes = append(changes, change(api.StagingChangeActionCreate, "Namespace", ns, "", "create play-area namespace"))
	}
	for _, mf := range m.Staging.LiveManifests(opt.Folded) {
		changes = append(changes, change(api.StagingChangeActionCreate, mf.Kind, mf.Name, mf.Namespace, "stage "+mf.Kind))
	}
	for _, rc := range m.Staging.RoleClues {
		changes = append(changes, change(api.StagingChangeActionCreate, "Secret", rc.ID, rc.Namespace, "stage a clue only the "+rc.Role+" role can read"))
	}
	warnings := []string{}
	if req.ScarIds != nil && len(*req.ScarIds) > 0 {
		warnings = append(warnings, fmt.Sprintf("restaging %d narrative scar(s)", len(*req.ScarIds)))
	}

	token := ids.New()
	if _, err := s.st.Q.CreateStagingToken(ctx, storegen.CreateStagingTokenParams{
		Token: token, ModuleSlug: req.ModuleSlug, ScarIds: jsonx.ToString(req.ScarIds),
		Changes: jsonx.ToString(changes), Namespaces: jsonx.ToString(namespaces),
		Warnings: jsonx.ToString(warnings), CreatedAt: time.Now().UTC().Format(time.RFC3339),
	}); err != nil {
		return api.StagingPreview{}, apperr.Wrap(err)
	}
	return api.StagingPreview{
		ModuleSlug: req.ModuleSlug, Namespaces: namespaces, Changes: changes,
		ConfirmationToken: token, Warnings: warnings,
	}, nil
}

// Apply echoes the confirm token and stages the module (FR-11).
func (s *Service) Apply(ctx context.Context, req api.StagingApplyRequest) (api.StagingJob, error) {
	return s.ApplyFor(ctx, req, Options{})
}

// ApplyFor is Apply scoped to a run's folded objectives.
func (s *Service) ApplyFor(ctx context.Context, req api.StagingApplyRequest, opt Options) (api.StagingJob, error) {
	tok, err := s.st.Q.GetStagingToken(ctx, req.ConfirmationToken)
	if err != nil || tok.ModuleSlug != req.ModuleSlug {
		return api.StagingJob{}, apperr.BadRequest(apperr.CodeConfirmRequired, "a matching preview confirmation token is required")
	}
	if tok.Consumed != 0 {
		return api.StagingJob{}, apperr.Conflict(apperr.CodeConflict, "confirmation token already used")
	}
	if err := s.st.Q.ConsumeStagingToken(ctx, req.ConfirmationToken); err != nil {
		return api.StagingJob{}, apperr.Wrap(err)
	}
	m, err := s.content.InternalModule(ctx, req.ModuleSlug)
	if err != nil {
		return api.StagingJob{}, err
	}

	job, err := s.st.Q.CreateStagingJob(ctx, storegen.CreateStagingJobParams{
		ID: ids.New(), ModuleSlug: req.ModuleSlug, State: "running", Progress: 0,
		StartedAt: time.Now().UTC().Format(time.RFC3339),
	})
	if err != nil {
		return api.StagingJob{}, apperr.Wrap(err)
	}

	namespaces := jsonx.Strings(tok.Namespaces)
	if err := s.applyModule(ctx, m, namespaces, opt); err != nil {
		_ = s.st.Q.UpdateStagingJob(ctx, storegen.UpdateStagingJobParams{
			State: "failed", Progress: 0, Error: ptr.OrNil(err.Error()),
			FinishedAt: timex.Ptr(time.Now()), ID: job.ID,
		})
		return api.StagingJob{}, apperr.Wrap(err)
	}

	_ = s.st.Q.UpdateStagingJob(ctx, storegen.UpdateStagingJobParams{
		State: "succeeded", Progress: 100, Error: nil, FinishedAt: timex.Ptr(time.Now()), ID: job.ID,
	})
	updated, _ := s.st.Q.GetStagingJob(ctx, job.ID)
	projected := projectJob(updated)
	_, _ = s.bus.Publish(ctx, events.Input{
		Type: "cluster.staging", Actor: "system",
		Payload: api.StagingPayload{Job: projected},
	})
	return projected, nil
}
