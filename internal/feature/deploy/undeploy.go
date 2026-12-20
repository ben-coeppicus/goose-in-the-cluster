package deploy

import (
	"context"
	"fmt"

	corev1 "k8s.io/api/core/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	"sigs.k8s.io/controller-runtime/pkg/client"

	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/kube"
)

// Undeploy removes the operator (workloads, RBAC, secret, namespace). A
// brought cluster keeps running. Play-area namespaces are deleted only when
// opts.RemovePlayArea is set. It returns every object deleted.
func (s *Service) Undeploy(ctx context.Context, t Target, opts UndeployOptions) ([]kube.Object, error) {
	c, _, err := s.clients(t)
	if err != nil {
		return nil, err
	}
	manifest, err := render(Options{}.data(t, "-"))
	if err != nil {
		return nil, err
	}
	removed, err := kube.DeleteYAML(ctx, c, manifest)
	if err != nil || !opts.RemovePlayArea {
		return removed, err
	}
	var nsList corev1.NamespaceList
	if err := c.List(ctx, &nsList, client.MatchingLabels{PlayAreaLabel: "true"}); err != nil {
		return removed, err
	}
	for i := range nsList.Items {
		ns := &nsList.Items[i]
		if err := c.Delete(ctx, ns); err != nil && !apierrors.IsNotFound(err) {
			return removed, fmt.Errorf("delete play-area namespace %s: %w", ns.Name, err)
		}
		removed = append(removed, kube.Object{APIVersion: "v1", Kind: "Namespace", Name: ns.Name, Action: kube.ActionDelete})
	}
	return removed, nil
}
