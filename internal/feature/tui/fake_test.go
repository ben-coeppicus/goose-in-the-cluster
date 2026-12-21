package tui

import (
	"context"
	"io"
	"sync"
)

// fakeBackend is a configurable Backend; unset func fields return zero values.
type fakeBackend struct {
	mu    sync.Mutex
	calls []string

	ConfigF   func() ConfigInfo
	DoctorF   func(context.Context) ([]Check, bool)
	TokensF   func() []string
	SessionsF func(context.Context) ([]SessionInfo, error)
	DaemonF   func(context.Context) bool
	ModulesF  func(context.Context, string) ([]ModuleInfo, error)

	StoreTokenF     func(context.Context, string, string) error
	PreviewClusterF func(context.Context, ClusterSpec) (ClusterPlan, error)
	CreateClusterF  func(context.Context, ClusterSpec, ClusterPlan, SessionSettings, io.Writer) (CreateResult, error)
	PreviewBYOF     func(context.Context, BYOTarget) (BYOPreview, error)
	DeployBYOF      func(context.Context, BYOTarget, SessionSettings, io.Writer) (CreateResult, error)
	JoinF           func(context.Context, JoinInput, io.Writer) (JoinResult, error)
	StartRunF       func(context.Context, string, RunOptions) (RunResult, error)
	StatusF         func(context.Context, string) (PlayerStatus, error)
	KubeconfigsF    []string
}

func (f *fakeBackend) rec(name string) {
	f.mu.Lock()
	f.calls = append(f.calls, name)
	f.mu.Unlock()
}

// called reports how many times the named method ran.
func (f *fakeBackend) called(name string) int {
	f.mu.Lock()
	defer f.mu.Unlock()
	n := 0
	for _, c := range f.calls {
		if c == name {
			n++
		}
	}
	return n
}

func (f *fakeBackend) Config() ConfigInfo {
	if f.ConfigF != nil {
		return f.ConfigF()
	}
	return ConfigInfo{}
}

func (f *fakeBackend) Doctor(ctx context.Context) ([]Check, bool) {
	if f.DoctorF != nil {
		return f.DoctorF(ctx)
	}
	return nil, false
}

func (f *fakeBackend) ProviderTokens() []string {
	if f.TokensF != nil {
		return f.TokensF()
	}
	return nil
}

func (f *fakeBackend) Sessions(ctx context.Context) ([]SessionInfo, error) {
	if f.SessionsF != nil {
		return f.SessionsF(ctx)
	}
	return nil, nil
}

func (f *fakeBackend) DaemonUp(ctx context.Context) bool {
	if f.DaemonF != nil {
		return f.DaemonF(ctx)
	}
	return false
}

func (f *fakeBackend) Modules(ctx context.Context, id string) ([]ModuleInfo, error) {
	f.rec("Modules")
	if f.ModulesF != nil {
		return f.ModulesF(ctx, id)
	}
	return nil, nil
}

func (f *fakeBackend) StoreToken(ctx context.Context, p, t string) error {
	f.rec("StoreToken")
	if f.StoreTokenF != nil {
		return f.StoreTokenF(ctx, p, t)
	}
	return nil
}

func (f *fakeBackend) PreviewCluster(ctx context.Context, s ClusterSpec) (ClusterPlan, error) {
	f.rec("PreviewCluster")
	if f.PreviewClusterF != nil {
		return f.PreviewClusterF(ctx, s)
	}
	return ClusterPlan{Cost: "€10/month", Token: "tok"}, nil
}

func (f *fakeBackend) CreateCluster(ctx context.Context, s ClusterSpec, p ClusterPlan, st SessionSettings, out io.Writer) (CreateResult, error) {
	f.rec("CreateCluster")
	if f.CreateClusterF != nil {
		return f.CreateClusterF(ctx, s, p, st, out)
	}
	return CreateResult{SessionID: "s1", JoinCode: "JOIN", HostKey: "hk-1", Kubeconfig: "/k"}, nil
}

func (f *fakeBackend) PreviewBYO(ctx context.Context, t BYOTarget) (BYOPreview, error) {
	f.rec("PreviewBYO")
	if f.PreviewBYOF != nil {
		return f.PreviewBYOF(ctx, t)
	}
	return BYOPreview{
		Rows:     []PreviewRow{{Action: "create", Kind: "Namespace", Name: "goose-system"}},
		Boundary: "namespaces labelled goose.dev/play-area", Reset: "full reset deletes the play area",
	}, nil
}

func (f *fakeBackend) DeployBYO(ctx context.Context, t BYOTarget, st SessionSettings, out io.Writer) (CreateResult, error) {
	f.rec("DeployBYO")
	if f.DeployBYOF != nil {
		return f.DeployBYOF(ctx, t, st, out)
	}
	return CreateResult{SessionID: "s1", JoinCode: "JOIN", HostKey: "hk-1", Kubeconfig: t.Kubeconfig}, nil
}

func (f *fakeBackend) Join(ctx context.Context, j JoinInput, out io.Writer) (JoinResult, error) {
	f.rec("Join")
	if f.JoinF != nil {
		return f.JoinF(ctx, j, out)
	}
	return JoinResult{SessionID: "s1", Role: "player"}, nil
}

func (f *fakeBackend) StartRun(ctx context.Context, id string, o RunOptions) (RunResult, error) {
	f.rec("StartRun")
	if f.StartRunF != nil {
		return f.StartRunF(ctx, id, o)
	}
	return RunResult{RunID: "r1", Title: o.Module}, nil
}

func (f *fakeBackend) SessionStatus(ctx context.Context, id string) (PlayerStatus, error) {
	f.rec("SessionStatus")
	if f.StatusF != nil {
		return f.StatusF(ctx, id)
	}
	return PlayerStatus{Session: id, Role: "sre", Phase: "briefing"}, nil
}

func (f *fakeBackend) Kubeconfigs() []string { return f.KubeconfigsF }
