package staging

import (
	"context"

	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/timex"

	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/apimachinery/pkg/runtime/schema"
	"k8s.io/apimachinery/pkg/types"
	"sigs.k8s.io/controller-runtime/pkg/client"

	"github.com/ben-coeppicus/goose-in-the-cluster/internal/feature/cluster"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/apperr"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/store/storegen"
	api "github.com/ben-coeppicus/goose-in-the-cluster/pkg/api"
)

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
		t := timex.Parse(r.StartedAt)
		j.StartedAt = &t
	}
	if r.FinishedAt != nil {
		t := timex.Parse(*r.FinishedAt)
		j.FinishedAt = &t
	}
	return j
}
