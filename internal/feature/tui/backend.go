package tui

import (
	"context"
	"io"
)

// ConfigInfo describes the loaded configuration. Err is set when the config
// file is broken; the launcher still opens and offers `goose config`.
type ConfigInfo struct {
	File       string
	Err        error
	DaemonAddr string
	Kubeconfig string
	Context    string
	// MetricsEndpoint is the configured metrics collector, if any; it makes a
	// destination optional when the player answers yes to metrics.
	MetricsEndpoint string
	// SessionDefaults are the session.* config values the forms start from.
	SessionDefaults SessionSettings
}

// Check is one readiness check (doctor).
type Check struct {
	Name, Detail     string
	Passed, Required bool
}

// SessionInfo is a session this machine knows about.
type SessionInfo struct {
	ID, Name, OperatorURL string
	Host, Ended           bool
	Reachable             bool
}

// ModuleInfo is a playable module.
type ModuleInfo struct {
	Slug, Title, Company, Length, Difficulty string
	Locked                                   bool
}

// Snapshot is everything discovery found. Probes maps a probe name to why it
// failed or timed out; a probe that worked has no entry.
type Snapshot struct {
	Config    ConfigInfo
	Checks    []Check
	ChecksRan bool
	Tokens    []string // providers with a stored API token
	Sessions  []SessionInfo
	DaemonUp  bool
	Modules   []ModuleInfo
	Probes    map[string]error
}

// ClusterSpec describes a cluster to provision.
type ClusterSpec struct {
	Provider, Region, Size, Hardening string
	Nodes                             int
}

// ClusterPlan is the provider's preview of a ClusterSpec. Token is the
// confirmation token that CreateCluster must be given back.
type ClusterPlan struct {
	Cost  string
	Rows  [][2]string // action, resource
	Token string
}

// SessionSettings are the session choices made at create time. MetricsChosen
// must be true: the metrics answer has no default (FR-52).
type SessionSettings struct {
	Name, Language, RulesMode string
	AllowSpectators           bool
	MetricsChosen, Metrics    bool
	MetricsDestination        string
}

// CreateResult is a created or deployed session. HostKey is shown once.
type CreateResult struct {
	SessionID, JoinCode, HostKey, Kubeconfig string
	// JobID is the provisioning job. On a failed create the backend still
	// returns what exists (JobID, Kubeconfig) so the player can continue or clean up.
	JobID string
}

// BYOTarget is a brought cluster.
type BYOTarget struct {
	Kubeconfig, Context string
	// Acknowledgement is what the player typed to confirm the cluster is one
	// they can throw away. DeployBYO refuses anything but the exact phrase, so
	// the safeguard holds even if a caller skips the form (FR-9).
	Acknowledgement string
}

// PreviewRow is one object a deploy would touch.
type PreviewRow struct{ Action, Kind, Namespace, Name string }

// BYOPreview is the dry run shown before a brought cluster is touched
// (FR-10/11/13): the objects, the play-area boundary and the reset contract.
type BYOPreview struct {
	Rows            []PreviewRow
	Boundary, Reset string
}

// JoinInput is what the join form collected. Raw is a join code or invite link
// exactly as typed; HostKey (with OperatorURL) rejoins as host.
type JoinInput struct {
	Raw, OperatorURL, DisplayName, HostKey, Kubeconfig string
}

// JoinResult describes a joined session.
type JoinResult struct {
	SessionID, Role, Note string
	Host                  bool
}

// RunOptions are the choices for starting a run. Empty values stay unset.
type RunOptions struct {
	Module                                             string
	Solo                                               bool
	Skin, Scoring, Hardening, Campaign, Chapter, Flock string
	ChaosPacks                                         []string
}

// RunResult is a started run.
type RunResult struct{ RunID, Title string }

// PlayerStatus is the player's view of a session.
type PlayerStatus struct {
	Session, Role, Phase, Player string
	Ended                        bool
}

// Backend is everything the launcher needs from the world. internal/feature/cli
// implements it; tests use fakes. Read methods feed Discover; the rest are the
// actions the flows perform after the player has answered every question.
type Backend interface {
	Config() ConfigInfo
	// Doctor returns the readiness checks, or (nil, false) when no cluster is
	// configured so there is nothing to check yet.
	Doctor(ctx context.Context) ([]Check, bool)
	ProviderTokens() []string
	Sessions(ctx context.Context) ([]SessionInfo, error)
	DaemonUp(ctx context.Context) bool
	// Modules lists modules; sessionID "" means the embedded content.
	Modules(ctx context.Context, sessionID string) ([]ModuleInfo, error)
	Kubeconfigs() []string

	StoreToken(ctx context.Context, provider, token string) error
	PreviewCluster(ctx context.Context, s ClusterSpec) (ClusterPlan, error)
	CreateCluster(ctx context.Context, s ClusterSpec, plan ClusterPlan, st SessionSettings, out io.Writer) (CreateResult, error)
	PreviewBYO(ctx context.Context, t BYOTarget) (BYOPreview, error)
	DeployBYO(ctx context.Context, t BYOTarget, st SessionSettings, out io.Writer) (CreateResult, error)
	Join(ctx context.Context, j JoinInput, out io.Writer) (JoinResult, error)
	StartRun(ctx context.Context, sessionID string, o RunOptions) (RunResult, error)
	SessionStatus(ctx context.Context, sessionID string) (PlayerStatus, error)
}
