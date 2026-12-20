// Package deploy installs, inspects and removes the goose-operator inside the
// play cluster, whether provisioned by goose or brought by the owner (FR-8/81).
// Brought clusters get mandatory safety rails (NFR-3, FR-9/10/11/13): an
// explicit disposable-cluster acknowledgement, a server-side dry-run preview
// of every object touched, and a stated play-area boundary and reset contract.
package deploy

import (
	"errors"

	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/kube"
)

// Fixed names of the deployed operator.
const (
	Namespace      = "goose-system"
	DeploymentName = "goose-operator"
	ServiceName    = "goose-operator"
	// OperatorPort is the container port serving API + web.
	OperatorPort = 8080
	// DefaultRepository is the published operator image repository.
	DefaultRepository = "ghcr.io/ben-coeppicus/goose-operator"
	// PlayAreaLabel marks play-area namespaces (mirrors cluster.PlayAreaLabel).
	PlayAreaLabel = "goose.dev/play-area"
)

// Target selects the cluster to act on. Doctor and the daemon reuse it.
type Target struct {
	// Kubeconfig is the kubeconfig path ("" = standard loading rules).
	Kubeconfig string `json:"kubeconfig,omitempty"`
	// Context is the kubeconfig context ("" = current).
	Context string `json:"context,omitempty"`
	// BYO marks a bring-your-own cluster: safety rails are mandatory.
	BYO bool `json:"byo,omitempty"`
}

// Options configure a Deploy.
type Options struct {
	// Version is the operator version / image tag (default "dev").
	Version string
	// Image overrides the full image reference (default repo:Version).
	Image string
	// MetricsChoice is the FR-52 forced choice. nil = unanswered: Deploy
	// refuses. There is deliberately no default.
	MetricsChoice *bool
	// MetricsDestination is the pluggable collector endpoint (needed for yes).
	MetricsDestination string

	SessionName     string
	Language        string
	RulesMode       string
	AllowSpectators bool
	// HostKey optionally pins the host key; empty reuses the deployed one or
	// generates a fresh key (returned once in Result.HostKey).
	HostKey string

	// AcknowledgeDisposable confirms a brought cluster is disposable (FR-9).
	// Required for BYO targets unless DryRun.
	AcknowledgeDisposable bool
	// DryRun previews what would change and applies nothing (FR-11).
	DryRun bool
	// RolloutTimeout bounds the wait for the operator (default 3m).
	RolloutTimeout string
}

// Preview is what a deploy will touch, shown before anything is applied.
type Preview struct {
	Objects []kube.Object `json:"objects"`
	// Boundary describes the isolated play area (FR-10).
	Boundary string `json:"boundary"`
	// Reset describes full-reset behaviour (FR-13).
	Reset string `json:"reset"`
}

// Result is the outcome of Deploy.
type Result struct {
	Preview Preview `json:"preview"`
	// Applied is false for dry runs.
	Applied bool `json:"applied"`
	// HostKey is set only when freshly generated or supplied; surface it
	// securely and never log it.
	HostKey string `json:"hostKey,omitempty"`
	Status  Status `json:"status"`
}

// Status describes a deployed operator.
type Status struct {
	Deployed      bool   `json:"deployed"`
	Version       string `json:"version,omitempty"`
	Image         string `json:"image,omitempty"`
	ReadyReplicas int32  `json:"readyReplicas"`
	Replicas      int32  `json:"replicas"`
	Healthy       bool   `json:"healthy"`
	// URL is the cluster-internal operator URL; use Tunnel for a local one.
	URL string `json:"url,omitempty"`
}

// UndeployOptions tune Undeploy.
type UndeployOptions struct {
	// RemovePlayArea also deletes play-area labelled namespaces. Only when asked.
	RemovePlayArea bool
}

// Refusals.
var (
	// ErrMetricsChoice: the FR-52 metrics yes/no was not made.
	ErrMetricsChoice = errors.New("metrics choice required: answer yes or no explicitly (FR-52); there is no default")
	// ErrMetricsDestination: metrics enabled without a destination.
	ErrMetricsDestination = errors.New("metrics enabled but no destination endpoint configured")
	// ErrNotDisposable: BYO without the disposable-cluster acknowledgement.
	ErrNotDisposable = errors.New("refusing to touch a brought cluster: confirm it is disposable (FR-9, NFR-3)")
)
