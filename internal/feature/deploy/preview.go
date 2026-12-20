package deploy

import (
	"context"

	"sigs.k8s.io/controller-runtime/pkg/client"

	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/kube"
)

const boundaryText = "goose only creates and changes the objects listed here: the goose-system " +
	"namespace (operator, service account, cluster-admin binding) plus play-area " +
	"namespaces labelled " + PlayAreaLabel + "=true, created later by the game. " +
	"Nothing outside goose-system and the labelled play area is touched; game " +
	"workloads, chaos and player actions are confined to the play area (FR-10)."

const resetText = "A full reset deletes every play-area namespace and everything in it, " +
	"then recreates the starting world; goose-system stays. Undeploy removes the " +
	"operator and its namespace and, only when asked, the play area; a brought " +
	"cluster itself keeps running and is never deleted by goose (FR-13)."

// preview computes the exact objects a deploy would create or change by
// server-side dry-run apply, with the boundary and reset descriptions.
func (s *Service) preview(ctx context.Context, c client.Client, manifest []byte) (Preview, error) {
	objs, err := kube.ApplyYAML(ctx, c, manifest, kube.ApplyOptions{DryRun: true})
	return Preview{Objects: objs, Boundary: boundaryText, Reset: resetText}, err
}
