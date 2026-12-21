package tui

import (
	"context"
	"errors"
	"io"
	"testing"
	"time"
)

func withToken() *fakeBackend {
	return &fakeBackend{TokensF: func() []string { return []string{"hetzner"} }}
}

// toPlan opens the create flow and answers the cluster form with its defaults.
func toPlan(h *harness) {
	h.t.Helper()
	h.enter() // "Create a new cluster" is first without sessions
	for i := 0; i < 4; i++ {
		h.enter() // region, size, hardening, nodes
	}
}

// toSessionForm confirms the plan.
func toSessionForm(h *harness) {
	h.t.Helper()
	toPlan(h)
	h.mustContain("€10/month")
	h.typeText("y") // y accepts and advances
}

func TestCreateCannotSkipCostPreview(t *testing.T) {
	b := withToken()
	h := newHarness(t, b)
	toPlan(h)
	if b.called("PreviewCluster") != 1 || b.called("CreateCluster") != 0 {
		t.Fatalf("preview=%d create=%d", b.called("PreviewCluster"), b.called("CreateCluster"))
	}
	h.mustContain("€10/month")
	h.enter() // the confirm defaults to No
	if b.called("CreateCluster") != 0 {
		t.Fatal("declining the plan must not provision")
	}
	h.mustContain("Where to next?")
}

func TestCreateConfirmedReachesSessionForm(t *testing.T) {
	b := withToken()
	h := newHarness(t, b)
	toSessionForm(h)
	h.mustContain("Session name")
	if b.called("CreateCluster") != 0 {
		t.Fatal("nothing may be provisioned before the metrics answer")
	}
}

// answerSession passes the session settings group with its defaults.
func answerSession(h *harness) {
	h.t.Helper()
	for i := 0; i < 4; i++ {
		h.enter() // name, language, rules mode, spectators
	}
}

func TestMetricsHasNoDefault(t *testing.T) {
	b := withToken()
	h := newHarness(t, b)
	toSessionForm(h)
	answerSession(h)
	h.mustContain("Send anonymous metrics?")
	h.enter() // no answer chosen
	h.mustContain("Send anonymous metrics?")
	h.mustContain("choose yes or no")
	if b.called("CreateCluster") != 0 {
		t.Fatal("create ran without a metrics answer")
	}
}

func TestMetricsYesRequiresDestination(t *testing.T) {
	b := withToken()
	h := newHarness(t, b)
	toSessionForm(h)
	answerSession(h)
	h.down() // yes
	h.enter()
	h.mustContain("Metrics destination")
	h.enter() // empty
	h.mustContain("Metrics destination")
	if b.called("CreateCluster") != 0 {
		t.Fatal("yes without a destination must not proceed")
	}
}

func TestMetricsYesUsesConfiguredEndpoint(t *testing.T) {
	b := withToken()
	b.ConfigF = func() ConfigInfo { return ConfigInfo{MetricsEndpoint: "https://m.example"} }
	var got SessionSettings
	b.CreateClusterF = func(_ context.Context, _ ClusterSpec, _ ClusterPlan, st SessionSettings, _ io.Writer) (CreateResult, error) {
		got = st
		return CreateResult{SessionID: "s1", HostKey: "hk-1"}, nil
	}
	h := newHarness(t, b)
	toSessionForm(h)
	answerSession(h)
	h.down() // yes
	h.enter()
	h.mustContain("Metrics destination")
	h.enter() // the configured endpoint is prefilled
	h.drain(300 * time.Millisecond)
	if !got.MetricsChosen || !got.Metrics || got.MetricsDestination != "https://m.example" {
		t.Fatalf("settings = %+v", got)
	}
}

func TestMissingTokenAsksAndStores(t *testing.T) {
	b := &fakeBackend{}
	var stored string
	b.StoreTokenF = func(_ context.Context, p, tok string) error {
		if p != "hetzner" {
			t.Errorf("provider = %q", p)
		}
		stored = tok
		return nil
	}
	h := newHarness(t, b)
	h.enter() // Create
	h.mustContain("API token")
	h.typeText("s3cr3t-token")
	h.mustNotContain("s3cr3t-token") // masked
	h.enter()
	h.drain(300 * time.Millisecond)
	if stored != "s3cr3t-token" {
		t.Fatalf("stored %q", stored)
	}
	h.mustContain("Region")
}

func TestRejectedTokenShowsErrorAndGoesBack(t *testing.T) {
	b := &fakeBackend{StoreTokenF: func(context.Context, string, string) error { return errors.New("hetzner rejected the token") }}
	h := newHarness(t, b)
	h.enter()
	h.typeText("bad")
	h.enter()
	h.drain(300 * time.Millisecond)
	h.mustContain("hetzner rejected the token")
	h.enter()
	h.mustContain("API token")
}

func TestCreateFailureShowsCommandToContinue(t *testing.T) {
	b := withToken()
	b.CreateClusterF = func(context.Context, ClusterSpec, ClusterPlan, SessionSettings, io.Writer) (CreateResult, error) {
		return CreateResult{Kubeconfig: "/k", JobID: "job-9"}, errors.New("deploy failed")
	}
	h := newHarness(t, b)
	toSessionForm(h)
	answerSession(h)
	h.down()
	h.down() // no
	h.enter()
	h.drain(300 * time.Millisecond)
	h.mustContain("deploy failed")
	h.mustContain("goose operator deploy --kubeconfig /k")
	h.mustContain("goose session destroy job-9")
}

func TestProgressCancelShowsContinueInfo(t *testing.T) {
	b := withToken()
	b.CreateClusterF = func(ctx context.Context, _ ClusterSpec, _ ClusterPlan, _ SessionSettings, _ io.Writer) (CreateResult, error) {
		<-ctx.Done()
		return CreateResult{Kubeconfig: "/k", JobID: "job-9"}, ctx.Err()
	}
	h := newHarness(t, b)
	toSessionForm(h)
	answerSession(h)
	h.down()
	h.down() // no
	h.enter()
	h.mustContain("Cancel with ctrl+c") // progress screen is up
	h.ctrlC()
	h.mustContain("ctrl+c again") // the first press only asks
	h.ctrlC()
	if h.quit {
		t.Fatal("ctrl+c during provisioning must cancel it, not quit the program")
	}
	h.drain(500 * time.Millisecond)
	h.mustContain("job-9")
	h.mustContain("goose session destroy job-9")
}

func TestHostKeyNeedsConfirm(t *testing.T) {
	b := withToken()
	h := newHarness(t, b)
	toSessionForm(h)
	answerSession(h)
	h.down()
	h.down() // no
	h.enter()
	h.drain(300 * time.Millisecond)
	h.mustContain("hk-1")
	h.mustContain("shown once")
	h.enter() // default: not yet
	h.mustContain("hk-1")
	h.mustContain("save the host key")
	h.typeText("y") // a stray y must not satisfy the gate
	h.mustContain("hk-1")
	h.down()
	h.enter() // "I saved the host key"
	h.mustNotContain("hk-1")
}

func TestCreateEscGoesBack(t *testing.T) {
	h := newHarness(t, withToken())
	h.enter()
	h.mustContain("Region")
	h.esc()
	h.mustContain("Where to next?")
}

func TestFailedCreateShowsTheHostKeyScreenBeforeTheError(t *testing.T) {
	b := withToken()
	b.CreateClusterF = func(context.Context, ClusterSpec, ClusterPlan, SessionSettings, io.Writer) (CreateResult, error) {
		return CreateResult{Kubeconfig: "/k", JobID: "job-9", HostKey: "hk-lost-otherwise"}, errors.New("host login failed")
	}
	h := newHarness(t, b)
	toSessionForm(h)
	answerSession(h)
	h.down()
	h.down()
	h.enter()
	h.drain(300 * time.Millisecond)
	h.mustContain("hk-lost-otherwise")
	h.mustNotContain("host login failed") // the key comes first and must be acknowledged
	h.enter()                             // not yet
	h.mustContain("hk-lost-otherwise")
	h.down()
	h.enter()
	h.mustContain("host login failed")
	h.mustContain("goose session destroy job-9")
}

func TestHostKeyCannotBeDismissedByY(t *testing.T) {
	h := newHarness(t, withToken())
	toSessionForm(h)
	answerSession(h)
	h.down()
	h.down()
	h.enter()
	h.drain(300 * time.Millisecond)
	h.typeText("yYny")
	h.mustContain("hk-1")
}

func TestHostKeyScreenResistsASingleCtrlC(t *testing.T) {
	h := newHarness(t, withToken())
	toSessionForm(h)
	answerSession(h)
	h.down()
	h.down()
	h.enter()
	h.drain(300 * time.Millisecond)
	h.ctrlC()
	if h.quit {
		t.Fatal("one ctrl+c must not throw away the one-time host key")
	}
	h.mustContain("hk-1")
	h.mustContain("ctrl+c again")
	h.ctrlC()
	if !h.quit {
		t.Fatal("a second ctrl+c quits anyway")
	}
}

func TestStuckOperationCanBeForceQuit(t *testing.T) {
	b := withToken()
	release := make(chan struct{})
	t.Cleanup(func() { close(release) })
	b.CreateClusterF = func(context.Context, ClusterSpec, ClusterPlan, SessionSettings, io.Writer) (CreateResult, error) {
		<-release // ignores ctx
		return CreateResult{}, nil
	}
	h := newHarness(t, b)
	toSessionForm(h)
	answerSession(h)
	h.down()
	h.down()
	h.enter()
	h.ctrlC()
	h.ctrlC()
	h.ctrlC()
	if !h.quit {
		t.Fatal("a third ctrl+c must quit even when the operation ignores cancellation")
	}
}

func TestSummaryRediscoversAfterGoingBack(t *testing.T) {
	stored := false
	b := &fakeBackend{
		TokensF: func() []string {
			if stored {
				return []string{"hetzner"}
			}
			return nil
		},
		StoreTokenF: func(context.Context, string, string) error { stored = true; return nil },
	}
	h := newHarness(t, b)
	h.mustContain("no token yet")
	h.enter() // Create: asks for the token
	h.typeText("tok")
	h.enter()
	h.drain(300 * time.Millisecond)
	h.mustContain("Region")
	h.esc()
	h.drain(300 * time.Millisecond)
	h.mustContain("token stored")
	h.mustNotContain("no token yet")
}
