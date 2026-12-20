package deploy

import (
	"context"
	"fmt"

	appsv1 "k8s.io/api/apps/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	"sigs.k8s.io/controller-runtime/pkg/client"

	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/kube"
)

// Inspect reports whether the operator is deployed, its version and health.
func (s *Service) Inspect(ctx context.Context, t Target) (Status, error) {
	c, _, err := s.clients(t)
	if err != nil {
		return Status{}, err
	}
	return InspectClient(ctx, c)
}

// InspectClient reports operator status using an existing client.
func InspectClient(ctx context.Context, c client.Client) (Status, error) {
	var d appsv1.Deployment
	if err := c.Get(ctx, client.ObjectKey{Namespace: Namespace, Name: DeploymentName}, &d); err != nil {
		if apierrors.IsNotFound(err) {
			return Status{}, nil
		}
		return Status{}, err
	}
	st := Status{
		Deployed:      true,
		Version:       d.Labels["goose.dev/version"],
		ReadyReplicas: d.Status.ReadyReplicas,
		Replicas:      d.Status.Replicas,
		Healthy:       kube.DeploymentReady(&d) && d.Status.ReadyReplicas > 0,
		URL:           fmt.Sprintf("http://%s.%s.svc", ServiceName, Namespace),
	}
	if len(d.Spec.Template.Spec.Containers) > 0 {
		st.Image = d.Spec.Template.Spec.Containers[0].Image
	}
	return st, nil
}
