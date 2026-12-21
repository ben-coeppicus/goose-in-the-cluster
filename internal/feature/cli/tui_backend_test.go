package cli

import (
	"bytes"
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/spf13/cobra"

	"github.com/ben-coeppicus/goose-in-the-cluster/internal/feature/deploy"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/feature/doctor"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/feature/provision/engine"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/feature/tui"
	api "github.com/ben-coeppicus/goose-in-the-cluster/pkg/api"
)

// newTestBackend returns a backend on the root command, flags merged as cobra
// does before a command runs.
func newTestBackend(t *testing.T) *tuiBackend {
	t.Helper()
	root := NewRootCommand()
	if err := root.ParseFlags(nil); err != nil {
		t.Fatal(err)
	}
	root.SetContext(context.Background())
	return newTUIBackend(root)
}

func hetznerSpec() tui.ClusterSpec {
	return tui.ClusterSpec{Provider: "hetzner", Hardening: "standard", Nodes: 3}
}

func TestBackendCreateRejectsMissingMetricsChoice(t *testing.T) {
	e := newEnv(t)
	b := newTestBackend(t)
	_, err := b.CreateCluster(context.Background(), hetznerSpec(), tui.ClusterPlan{Token: "tok"},
		tui.SessionSettings{Name: "n", Language: "en", RulesMode: "coop"}, &bytes.Buffer{})
	if err == nil || !strings.Contains(err.Error(), "FR-52") {
		t.Fatalf("a create without a metrics answer must fail with FR-52, got %v", err)
	}
	if e.prov.provision != 0 {
		t.Fatal("provisioning started without a metrics answer")
	}
}

func TestBackendCreateUsesConfirmationTokenFromPlan(t *testing.T) {
	e := newEnv(t)
	op := newFakeOperator(t, hostSessionRoutes())
	e.op.tunnelURL = op.URL
	e.prov.job.Id = "job1"
	b := newTestBackend(t)
	var out bytes.Buffer
	res, err := b.CreateCluster(context.Background(), hetznerSpec(), tui.ClusterPlan{Token: "plan-token"},
		tui.SessionSettings{Name: "Table", Language: "en", RulesMode: "race", MetricsChosen: true}, &out)
	if err != nil {
		t.Fatalf("create: %v\n%s", err, out.String())
	}
	if e.prov.previews != 0 || e.prov.provision != 1 {
		t.Fatalf("previews=%d provisions=%d: the plan the player confirmed must be used, not re-previewed", e.prov.previews, e.prov.provision)
	}
	if res.HostKey != "HOST-KEY-123" || res.JoinCode != "GOOSE-1234" || res.SessionID != "SESSION1" ||
		res.JobID != "job1" || res.Kubeconfig != "/tmp/kc.yaml" {
		t.Fatalf("result = %+v", res)
	}
	if strings.Contains(out.String(), "HOST-KEY-123") {
		t.Fatalf("the host key must not be written to the progress log:\n%s", out.String())
	}
	if d := e.op.deploys[0]; d.SessionName != "Table" || d.RulesMode != "race" || d.MetricsChoice == nil || *d.MetricsChoice {
		t.Fatalf("deploy options = %+v", d)
	}
}

func TestBackendCreateKeepsHostKeyWhenRegistrationFails(t *testing.T) {
	e := newEnv(t)
	op := newFakeOperator(t, map[string]any{}) // host login 404s after the deploy succeeded
	e.op.tunnelURL = op.URL
	e.prov.job.Id = "job1"
	b := newTestBackend(t)
	res, err := b.CreateCluster(context.Background(), hetznerSpec(), tui.ClusterPlan{Token: "t"},
		tui.SessionSettings{Name: "n", Language: "en", RulesMode: "coop", MetricsChosen: true}, &bytes.Buffer{})
	if err == nil {
		t.Fatal("expected the registration to fail")
	}
	if res.HostKey != "HOST-KEY-123" || res.JobID != "job1" || res.Kubeconfig != "/tmp/kc.yaml" {
		t.Fatalf("a failed create must still return the one-time host key and what exists: %+v", res)
	}
}

func TestBackendDeployBYOSetsAcknowledgement(t *testing.T) {
	e := newEnv(t)
	op := newFakeOperator(t, hostSessionRoutes())
	e.op.tunnelURL = op.URL
	b := newTestBackend(t)
	res, err := b.DeployBYO(context.Background(), tui.BYOTarget{Kubeconfig: "/k", Context: "kind", Acknowledgement: "disposable"},
		tui.SessionSettings{Name: "n", Language: "en", RulesMode: "coop", MetricsChosen: true}, &bytes.Buffer{})
	if err != nil {
		t.Fatal(err)
	}
	if len(e.op.deploys) != 2 || !e.op.deploys[0].DryRun || e.op.deploys[1].DryRun || !e.op.deploys[1].AcknowledgeDisposable {
		t.Fatalf("want a dry run then an acknowledged deploy, got %+v", e.op.deploys)
	}
	if tg := e.op.targets[1]; !tg.BYO || tg.Kubeconfig != "/k" || tg.Context != "kind" {
		t.Fatalf("target = %+v", tg)
	}
	if res.HostKey != "HOST-KEY-123" || res.SessionID != "SESSION1" {
		t.Fatalf("result = %+v", res)
	}
}

func TestBackendDeployBYORejectsMissingMetricsChoice(t *testing.T) {
	e := newEnv(t)
	b := newTestBackend(t)
	if _, err := b.DeployBYO(context.Background(), tui.BYOTarget{Kubeconfig: "/k", Acknowledgement: "disposable"}, tui.SessionSettings{Name: "n", Language: "en", RulesMode: "coop"}, &bytes.Buffer{}); err == nil || !strings.Contains(err.Error(), "FR-52") {
		t.Fatalf("got %v", err)
	}
	if len(e.op.deploys) != 0 {
		t.Fatal("nothing may be deployed without a metrics answer")
	}
}

func TestBackendPreviewBYOMapsBoundaryAndReset(t *testing.T) {
	e := newEnv(t)
	b := newTestBackend(t)
	pv, err := b.PreviewBYO(context.Background(), tui.BYOTarget{Kubeconfig: "/k"})
	if err != nil {
		t.Fatal(err)
	}
	if len(pv.Rows) != 1 || pv.Rows[0].Kind != "Namespace" || pv.Boundary == "" || pv.Reset == "" {
		t.Fatalf("preview = %+v", pv)
	}
	if len(e.op.deploys) != 1 || !e.op.deploys[0].DryRun {
		t.Fatalf("a preview must be a dry run: %+v", e.op.deploys)
	}
}

func TestBackendJoinParsesInviteLink(t *testing.T) {
	e := newEnv(t)
	name := "Table"
	op := newFakeOperator(t, map[string]any{
		"POST /auth/join": api.TokenResponse{Token: "player-token", Principal: api.PrincipalPlayer, Player: &api.Player{Id: "PLAYER1", DisplayName: "Ada"}},
		"GET /session":    api.Session{Id: "SESSION1", OperatorVersion: "dev", Settings: api.SessionSettings{Name: &name}},
	})
	b := newTestBackend(t)
	res, err := b.Join(context.Background(), tui.JoinInput{Raw: op.URL + "/join/GOOSE-1234", DisplayName: "Ada"}, &bytes.Buffer{})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(op.bodies["POST /auth/join"], "GOOSE-1234") {
		t.Fatalf("join body = %s", op.bodies["POST /auth/join"])
	}
	if res.SessionID != "SESSION1" || res.Host || res.Role != "player" {
		t.Fatalf("result = %+v", res)
	}
	if len(e.ctl.ensured) != 1 {
		t.Fatalf("daemon not started: %v", e.ctl.ensured)
	}
}

func TestBackendJoinAsHostWithKey(t *testing.T) {
	newEnv(t)
	op := newFakeOperator(t, hostSessionRoutes())
	b := newTestBackend(t)
	res, err := b.Join(context.Background(), tui.JoinInput{OperatorURL: op.URL, HostKey: "KEY"}, &bytes.Buffer{})
	if err != nil || !res.Host || res.SessionID != "SESSION1" {
		t.Fatalf("res=%+v err=%v", res, err)
	}
}

func TestBackendSessionsMarksHostAndReachability(t *testing.T) {
	e := newEnv(t)
	op := newFakeOperator(t, hostSessionRoutes())
	if _, err := newTestBackend(t).Join(context.Background(), tui.JoinInput{OperatorURL: op.URL, HostKey: "KEY"}, &bytes.Buffer{}); err != nil {
		t.Fatal(err)
	}
	_ = e
	items, err := newTestBackend(t).Sessions(context.Background())
	if err != nil || len(items) != 1 {
		t.Fatalf("items=%+v err=%v", items, err)
	}
	if !items[0].Host || items[0].Ended || !items[0].Reachable || items[0].ID != "SESSION1" {
		t.Fatalf("session = %+v", items[0])
	}
	op.Close()
	items, _ = newTestBackend(t).Sessions(context.Background())
	if items[0].Reachable {
		t.Fatal("a dead operator must show as unreachable")
	}
}

func TestBackendStartRunBuildsRequest(t *testing.T) {
	newEnv(t)
	routes := hostSessionRoutes()
	routes["POST /runs"] = reply{201, api.Run{Id: "RUN1", ModuleTitle: "First Day"}}
	op := newFakeOperator(t, routes)
	b := newTestBackend(t)
	if _, err := b.Join(context.Background(), tui.JoinInput{OperatorURL: op.URL, HostKey: "KEY"}, &bytes.Buffer{}); err != nil {
		t.Fatal(err)
	}
	res, err := b.StartRun(context.Background(), "SESSION1", tui.RunOptions{Module: "first-day-on-the-job", Solo: true, Skin: "night", ChaosPacks: []string{"workload-mischief"}})
	if err != nil || res.RunID != "RUN1" || res.Title != "First Day" {
		t.Fatalf("res=%+v err=%v", res, err)
	}
	body := op.bodies["POST /runs"]
	for _, want := range []string{`"moduleSlug":"first-day-on-the-job"`, `"solo":true`, `"skin":"night"`, `workload-mischief`} {
		if !strings.Contains(body, want) {
			t.Fatalf("request body %s lacks %s", body, want)
		}
	}
}

func TestBackendBrokenConfigReturnsErrNotPanic(t *testing.T) {
	t.Setenv("GOOSE_LOG_LEVEL", "shouting")
	newEnv(t)
	b := newTestBackend(t)
	if c := b.Config(); c.Err == nil {
		t.Fatalf("a broken config must be reported, got %+v", c)
	}
}

func TestBackendConfigCarriesDefaults(t *testing.T) {
	newEnv(t)
	c := newTestBackend(t).Config()
	if c.Err != nil || c.DaemonAddr == "" || c.SessionDefaults.RulesMode == "" {
		t.Fatalf("config = %+v", c)
	}
}

func TestBackendModulesEmbedded(t *testing.T) {
	newEnv(t)
	mods, err := newTestBackend(t).Modules(context.Background(), "")
	if err != nil || len(mods) < 5 {
		t.Fatalf("mods=%d err=%v", len(mods), err)
	}
	found := false
	for _, m := range mods {
		if m.Slug == "first-day-on-the-job" && m.Title != "" && m.Difficulty != "" && !m.Locked {
			found = true
		}
	}
	if !found {
		t.Fatalf("first-day-on-the-job missing or incomplete: %+v", mods)
	}
}

func TestBackendStoreToken(t *testing.T) {
	e := newEnv(t)
	old := validateProviderToken
	t.Cleanup(func() { validateProviderToken = old })
	b := newTestBackend(t)
	validateProviderToken = func(context.Context, engine.Provider, string) (bool, error) { return true, engine.ErrTokenRejected }
	if err := b.StoreToken(context.Background(), "hetzner", "bad"); err == nil || !errors.Is(err, engine.ErrTokenRejected) {
		t.Fatalf("got %v", err)
	}
	if got := b.ProviderTokens(); len(got) != 0 {
		t.Fatalf("a rejected token must not be stored: %v", got)
	}
	validateProviderToken = func(context.Context, engine.Provider, string) (bool, error) { return true, nil }
	if err := b.StoreToken(context.Background(), "hetzner", "good"); err != nil {
		t.Fatal(err)
	}
	if got := b.ProviderTokens(); len(got) != 1 || got[0] != "hetzner" {
		t.Fatalf("tokens = %v", got)
	}
	_ = e
}

func TestBackendSessionStatusForHost(t *testing.T) {
	newEnv(t)
	routes := hostSessionRoutes()
	routes["GET /players/me"] = api.PlayerPrivate{Id: "P1", DisplayName: "Ada", IsHost: true}
	op := newFakeOperator(t, routes)
	b := newTestBackend(t)
	if _, err := b.Join(context.Background(), tui.JoinInput{OperatorURL: op.URL, HostKey: "KEY"}, &bytes.Buffer{}); err != nil {
		t.Fatal(err)
	}
	st, err := b.SessionStatus(context.Background(), "SESSION1")
	if err != nil || st.Role != "host" {
		t.Fatalf("st=%+v err=%v", st, err)
	}
}

func TestBackendProvisioningKeepsOneDepsFromPreviewToCreate(t *testing.T) {
	e := newEnv(t)
	op := newFakeOperator(t, hostSessionRoutes())
	e.op.tunnelURL = op.URL
	e.prov.job.Id = "job1"
	old, calls := newDeps, 0
	newDeps = func(cmd *cobra.Command) (*deps, error) { calls++; return old(cmd) }
	b := newTestBackend(t)
	t.Cleanup(b.Close)
	plan, err := b.PreviewCluster(context.Background(), hetznerSpec())
	if err != nil {
		t.Fatal(err)
	}
	if _, err := b.CreateCluster(context.Background(), hetznerSpec(), plan,
		tui.SessionSettings{Name: "n", Language: "en", RulesMode: "coop", MetricsChosen: true}, &bytes.Buffer{}); err != nil {
		t.Fatal(err)
	}
	if calls != 1 {
		t.Fatalf("newDeps ran %d times: the confirmation token lives in the provisioning service that issued it, so preview and create must share one", calls)
	}
}

func TestBackendDeployBYORequiresTheTypedAcknowledgement(t *testing.T) {
	e := newEnv(t)
	b := newTestBackend(t)
	st := tui.SessionSettings{Name: "n", Language: "en", RulesMode: "coop", MetricsChosen: true}
	for _, ack := range []string{"", "yes", "Disposable "} {
		if _, err := b.DeployBYO(context.Background(), tui.BYOTarget{Kubeconfig: "/k", Acknowledgement: ack}, st, &bytes.Buffer{}); err == nil {
			t.Fatalf("acknowledgement %q must be refused", ack)
		}
	}
	if len(e.op.deploys) != 0 {
		t.Fatalf("nothing may be deployed without the typed phrase: %+v", e.op.deploys)
	}
}

func TestBackendDoctorSkipsAnUnconfiguredDefaultKubeconfig(t *testing.T) {
	newEnv(t)
	kc := filepath.Join(t.TempDir(), "kubeconfig")
	if err := os.WriteFile(kc, []byte("apiVersion: v1\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("KUBECONFIG", kc)
	old := runDoctor
	runDoctor = func(context.Context, deploy.Target) doctor.Report {
		t.Fatal("doctor must not probe a cluster goose was not pointed at")
		return doctor.Report{}
	}
	t.Cleanup(func() { runDoctor = old })
	if checks, ran := newTestBackend(t).Doctor(context.Background()); ran || checks != nil {
		t.Fatalf("ran=%v checks=%v", ran, checks)
	}
}

func TestBrokenConfigDoesNotBlockBareGoose(t *testing.T) {
	newEnv(t)
	dir := os.Getenv("XDG_CONFIG_HOME")
	if err := os.MkdirAll(filepath.Join(dir, "goose"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "goose", "config.yaml"), []byte("log: [unclosed\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	stubLaunch(t, false)
	if out, err := runRoot(t); err != nil || !strings.Contains(out, "Usage:") {
		t.Fatalf("a pipe with a broken config must still get help (err=%v):\n%s", err, out)
	}
	n := stubLaunch(t, true)
	if _, err := runRoot(t); err != nil || *n != 1 {
		t.Fatalf("a terminal with a broken config must still open the launcher: err=%v launches=%d", err, *n)
	}
	if _, err := runRoot(t, "version"); err == nil {
		t.Fatal("other commands keep refusing a broken config")
	}
}

func TestBackendRefusesToProvisionARealClusterFromADevBuild(t *testing.T) {
	e := newEnv(t)
	isDevBuild = func() bool { return true } // the operator image would be :dev, which is never published
	b := newTestBackend(t)
	_, err := b.PreviewCluster(context.Background(), hetznerSpec())
	if err == nil || !strings.Contains(err.Error(), "dev build") || !strings.Contains(err.Error(), "--version") {
		t.Fatalf("a dev build must say why and how to continue, got: %v", err)
	}
	if e.prov.previews != 0 || e.prov.provision != 0 {
		t.Fatal("nothing may be previewed or created: the cluster would cost money and its operator could never start")
	}
}

func TestIsReleaseVersionMatchesOnlyPublishedImageTags(t *testing.T) {
	for v, want := range map[string]bool{
		"0.0.1": true, "1.2.3": true, "1.2.3-rc.1": true,
		"dev": false, "": false,
		"v0.0.1":             false, // images are published without the v
		"v0.0.1-31-g6da3b35": false, // git describe between tags
		"0.0.1-31-g6da3b35":  false,
		"0.0.1-dirty":        false,
		"6da3b35":            false,
	} {
		if got := isReleaseVersion(v); got != want {
			t.Errorf("isReleaseVersion(%q) = %v, want %v", v, got, want)
		}
	}
}
