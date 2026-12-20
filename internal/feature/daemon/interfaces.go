package daemon

import (
	"context"

	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/opclient"
	api "github.com/ben-coeppicus/goose-in-the-cluster/pkg/api"
)

// OperatorDeployer deploys and inspects the goose-operator in a cluster
// (satisfied by the deploy feature; wired by the CLI).
type OperatorDeployer interface {
	Status(ctx context.Context) (api.OperatorStatus, error)
	Deploy(ctx context.Context, req api.OperatorDeployRequest) (api.OperatorDeployJob, error)
	Undeploy(ctx context.Context) error
}

// ReadinessChecker runs local readiness checks (goose doctor, FR-6/82).
type ReadinessChecker interface {
	Check(ctx context.Context) (api.ReadinessReport, error)
}

// Tunneler makes an operator reachable when it is only exposed inside the
// cluster: it returns a local operator URL and a stop func (port-forward).
type Tunneler interface {
	Tunnel(ctx context.Context) (operatorURL string, stop func(), err error)
}

// SessionInfo identifies the session a hook is acting on.
type SessionInfo struct {
	SessionID       string
	PlayerID        string
	OperatorURL     string
	DisplayName     string
	KubeconfigPath  string
	ProvisionJobID  string
	IsHost          bool
	OperatorVersion string
}

// CredentialFetcher obtains role-scoped cluster credentials after a join
// (generate key+CSR, call op.IssueCredentials, write a kubeconfig) and
// returns the kubeconfig path, which the daemon records.
type CredentialFetcher interface {
	FetchCredentials(ctx context.Context, op *opclient.Client, info SessionInfo) (kubeconfigPath string, err error)
}

// ClusterDisposer tears down the provisioned cluster when a session ends
// (FR-78). It must be idempotent; BYO clusters are left alone.
type ClusterDisposer interface {
	DisposeCluster(ctx context.Context, info SessionInfo) error
}
