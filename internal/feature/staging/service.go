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

	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/apimachinery/pkg/runtime/schema"
	"k8s.io/apimachinery/pkg/types"
	"sigs.k8s.io/controller-runtime/pkg/client"

	"github.com/ben-coeppicus/goose-in-the-cluster/internal/feature/cluster"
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

// Preview computes the dry-run changes and issues a single-use confirm token.
func (s *Service) Preview(ctx context.Context, req api.StagingPreviewRequest) (api.StagingPreview, error) {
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
	for _, mf := range m.Staging.Manifests {
		changes = append(changes, change(api.StagingChangeActionCreate, mf.Kind, mf.Name, mf.Namespace, "stage "+mf.Kind))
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
	if err := s.applyModule(ctx, m, namespaces); err != nil {
		_ = s.st.Q.UpdateStagingJob(ctx, storegen.UpdateStagingJobParams{
			State: "failed", Progress: 0, Error: strPtr(err.Error()),
			FinishedAt: ptrTime(time.Now()), ID: job.ID,
		})
		return api.StagingJob{}, apperr.Wrap(err)
	}

	_ = s.st.Q.UpdateStagingJob(ctx, storegen.UpdateStagingJobParams{
		State: "succeeded", Progress: 100, Error: nil, FinishedAt: ptrTime(time.Now()), ID: job.ID,
	})
	updated, _ := s.st.Q.GetStagingJob(ctx, job.ID)
	projected := projectJob(updated)
	_, _ = s.bus.Publish(ctx, events.Input{
		Type: "cluster.staging", Actor: "system",
		Payload: api.StagingPayload{Job: projected},
	})
	return projected, nil
}

// applyModule creates namespaces, manifests and role RBAC templates.
func (s *Service) applyModule(ctx context.Context, m module.Module, namespaces []string) error {
	for _, ns := range namespaces {
		if err := s.ensureNamespace(ctx, ns); err != nil {
			return err
		}
	}
	for _, mf := range m.Staging.Manifests {
		if err := s.applyManifest(ctx, mf); err != nil {
			return fmt.Errorf("stage %s/%s: %w", mf.Kind, mf.Name, err)
		}
	}
	for roleID, ref := range m.Staging.RBAC {
		if err := s.applyRBAC(ctx, roleID, ref, namespaces); err != nil {
			return fmt.Errorf("stage rbac for %s: %w", roleID, err)
		}
	}
	return nil
}

func (s *Service) ensureNamespace(ctx context.Context, ns string) error {
	obj := &corev1.Namespace{ObjectMeta: metav1.ObjectMeta{
		Name: ns, Labels: map[string]string{cluster.PlayAreaLabel: "true", cluster.ManagedByLabel: "game"},
	}}
	err := s.client.Create(ctx, obj)
	if errors.IsAlreadyExists(err) {
		return nil
	}
	return err
}

func (s *Service) applyManifest(ctx context.Context, mf module.Manifest) error {
	obj := &unstructured.Unstructured{Object: map[string]any{}}
	obj.SetAPIVersion(mf.APIVersion)
	obj.SetKind(mf.Kind)
	obj.SetName(mf.Name)
	if mf.Namespace != "" {
		obj.SetNamespace(mf.Namespace)
	}
	labels := map[string]string{cluster.ManagedByLabel: "game"}
	obj.SetLabels(labels)
	for k, v := range mf.Spec {
		obj.Object[k] = v
	}
	return s.apply(ctx, obj)
}

// apply stages an object idempotently: create when absent, update when present.
// Create-or-update works against both real clusters and the fake client (which
// does not support server-side apply of unstructured objects).
func (s *Service) apply(ctx context.Context, obj *unstructured.Unstructured) error {
	existing := &unstructured.Unstructured{}
	existing.SetGroupVersionKind(obj.GroupVersionKind())
	err := s.client.Get(ctx, client.ObjectKeyFromObject(obj), existing)
	if errors.IsNotFound(err) {
		return s.client.Create(ctx, obj)
	}
	if err != nil {
		return err
	}
	obj.SetResourceVersion(existing.GetResourceVersion())
	return s.client.Update(ctx, obj)
}

// GetJob returns a staging job's status.
func (s *Service) GetJob(ctx context.Context, id string) (api.StagingJob, error) {
	row, err := s.st.Q.GetStagingJob(ctx, id)
	if err != nil {
		return api.StagingJob{}, apperr.NotFound("job-not-found", "no such staging job")
	}
	return projectJob(row), nil
}

// Reset wipes the play area for a run (FR-13): delete play-area namespaces'
// game-managed content and restage. Here we delete the play namespaces.
func (s *Service) Reset(ctx context.Context, runID string) (api.ResetResult, error) {
	var nsList corev1.NamespaceList
	if err := s.client.List(ctx, &nsList, client.MatchingLabels{cluster.PlayAreaLabel: "true"}); err != nil {
		return api.ResetResult{}, apperr.Wrap(err)
	}
	for _, ns := range nsList.Items {
		obj := &corev1.Namespace{ObjectMeta: metav1.ObjectMeta{Name: ns.Name}}
		if err := s.client.Delete(ctx, obj); err != nil && !errors.IsNotFound(err) {
			return api.ResetResult{}, apperr.Wrap(err)
		}
	}
	res := api.ResetResult{State: api.Resetting}
	if runID != "" {
		res.RunId = &runID
	}
	return res, nil
}

// DeleteObject removes a single staged object (used by chaos/reset helpers).
func (s *Service) DeleteObject(ctx context.Context, gvk schema.GroupVersionKind, nn types.NamespacedName) error {
	obj := &unstructured.Unstructured{Object: map[string]any{}}
	obj.SetGroupVersionKind(gvk)
	obj.SetName(nn.Name)
	obj.SetNamespace(nn.Namespace)
	if err := s.client.Delete(ctx, obj); err != nil && !errors.IsNotFound(err) {
		return err
	}
	return nil
}

func change(action api.StagingChangeAction, kind, name, ns, desc string) api.StagingChange {
	c := api.StagingChange{Action: action, Description: desc}
	c.Resource.Kind = kind
	c.Resource.Name = name
	c.Resource.Namespace = ns
	return c
}

func projectJob(r storegen.StagingJob) api.StagingJob {
	j := api.StagingJob{
		Id: r.ID, ModuleSlug: r.ModuleSlug, State: api.StagingJobState(r.State),
		Progress: float32(r.Progress), Error: r.Error,
	}
	if r.StartedAt != "" {
		t := parseTime(r.StartedAt)
		j.StartedAt = &t
	}
	if r.FinishedAt != nil {
		t := parseTime(*r.FinishedAt)
		j.FinishedAt = &t
	}
	return j
}

func strPtr(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}

func ptrTime(t time.Time) *string {
	s := t.UTC().Format(time.RFC3339)
	return &s
}

func parseTime(s string) time.Time {
	t, err := time.Parse(time.RFC3339Nano, s)
	if err != nil {
		t, _ = time.Parse(time.RFC3339, s)
	}
	return t.UTC()
}
