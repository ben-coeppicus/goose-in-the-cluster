package cluster

import (
	"context"
	"time"

	appsv1 "k8s.io/api/apps/v1"
	corev1 "k8s.io/api/core/v1"
	"sigs.k8s.io/controller-runtime/pkg/client"

	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/apperr"
	api "github.com/ben-coeppicus/goose-in-the-cluster/pkg/api"
)

// Inventory lists resources inside the play area with attribution.
func (s *Service) Inventory(ctx context.Context) ([]api.InventoryItem, error) {
	namespaces, err := s.PlayNamespaces(ctx)
	if err != nil {
		return nil, apperr.Wrap(err)
	}
	out := []api.InventoryItem{}
	for _, ns := range namespaces {
		var pods corev1.PodList
		if err := s.client.List(ctx, &pods, client.InNamespace(ns)); err == nil {
			for _, p := range pods.Items {
				out = append(out, inventoryItem(ns, "Pod", p.Name, p.CreationTimestamp.Time, p.Labels))
			}
		}
		var deps appsv1.DeploymentList
		if err := s.client.List(ctx, &deps, client.InNamespace(ns)); err == nil {
			for _, d := range deps.Items {
				out = append(out, inventoryItem(ns, "Deployment", d.Name, d.CreationTimestamp.Time, d.Labels))
			}
		}
		var svcs corev1.ServiceList
		if err := s.client.List(ctx, &svcs, client.InNamespace(ns)); err == nil {
			for _, svc := range svcs.Items {
				out = append(out, inventoryItem(ns, "Service", svc.Name, svc.CreationTimestamp.Time, svc.Labels))
			}
		}
	}
	return out, nil
}

func inventoryItem(ns, kind, name string, created time.Time, labels map[string]string) api.InventoryItem {
	managed := api.InventoryItemManagedByUnknown
	switch labels[ManagedByLabel] {
	case "game":
		managed = api.InventoryItemManagedByGame
	case "player":
		managed = api.InventoryItemManagedByPlayer
	}
	item := api.InventoryItem{
		Namespace: ns, Kind: kind, Name: name, CreatedAt: created.UTC(), ManagedBy: managed,
	}
	if len(labels) > 0 {
		item.Labels = &labels
	}
	return item
}
