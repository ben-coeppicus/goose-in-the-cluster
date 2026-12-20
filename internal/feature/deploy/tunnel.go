package deploy

import (
	"context"
	"fmt"

	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/kube"
)

// Tunnel port-forwards the operator service to 127.0.0.1 and returns its
// local URL (FR-86) with a stop function. The tunnel also ends with ctx.
func (s *Service) Tunnel(ctx context.Context, t Target) (string, func(), error) {
	_, cfg, err := s.clients(t)
	if err != nil {
		return "", nil, err
	}
	port, stop, err := kube.PortForward(ctx, cfg, Namespace, "service/"+ServiceName, OperatorPort)
	if err != nil {
		return "", nil, fmt.Errorf("tunnel to operator: %w", err)
	}
	return fmt.Sprintf("http://127.0.0.1:%d", port), stop, nil
}
