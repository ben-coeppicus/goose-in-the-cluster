package cli

import (
	"strings"
	"testing"

	"github.com/ben-coeppicus/goose-in-the-cluster/internal/feature/deploy"
)

func TestOperatorDeployRefusesWithoutMetricsChoice(t *testing.T) {
	e := newEnv(t)
	out, err := e.run("", "operator", "deploy") // no flag, nothing on stdin
	if err == nil || !strings.Contains(err.Error(), "metrics choice required") {
		t.Fatalf("want forced-choice error, got %v\n%s", err, out)
	}
	if len(e.op.deploys) != 0 {
		t.Fatal("deploy must not run without an explicit metrics choice")
	}
}

func TestOperatorDeployMetricsPromptHasNoDefault(t *testing.T) {
	e := newEnv(t)
	// An empty line is not an answer; the prompt repeats until yes/no.
	out, err := e.run("\nmaybe\nno\n", "operator", "deploy")
	if err != nil {
		t.Fatalf("deploy: %v\n%s", err, out)
	}
	if len(e.op.deploys) != 1 || e.op.deploys[0].MetricsChoice == nil || *e.op.deploys[0].MetricsChoice {
		t.Fatalf("deploys = %+v", e.op.deploys)
	}
	if strings.Count(out, "Send anonymous metrics?") < 3 {
		t.Fatalf("prompt should repeat until answered:\n%s", out)
	}
}

func TestOperatorDeployShowsHostKeyOnce(t *testing.T) {
	e := newEnv(t)
	out, err := e.run("", "operator", "deploy", "--metrics", "no")
	if err != nil {
		t.Fatalf("deploy: %v\n%s", err, out)
	}
	if strings.Count(out, "HOST-KEY-123") != 1 {
		t.Fatalf("host key should be printed exactly once:\n%s", out)
	}
}

func TestOperatorDeployMetricsYesNeedsDestination(t *testing.T) {
	e := newEnv(t)
	_, err := e.run("", "operator", "deploy", "--metrics", "yes")
	if err == nil || !strings.Contains(err.Error(), "no destination") {
		t.Fatalf("want destination error, got %v", err)
	}
	if _, err := e.run("", "operator", "deploy", "--metrics", "yes", "--metrics-destination", "https://m.example/ingest"); err != nil {
		t.Fatal(err)
	}
	if e.op.deploys[0].MetricsDestination != "https://m.example/ingest" {
		t.Fatalf("destination = %q", e.op.deploys[0].MetricsDestination)
	}
}

func TestOperatorDeployBYOPreviewsThenRequiresTypedAcknowledgement(t *testing.T) {
	e := newEnv(t)
	out, err := e.run("yes\n", "operator", "deploy", "--byo", "--metrics", "no") // "yes" is not the phrase
	if err == nil || !strings.Contains(err.Error(), "not acknowledged as disposable") {
		t.Fatalf("want refusal, got %v\n%s", err, out)
	}
	if len(e.op.deploys) != 1 || !e.op.deploys[0].DryRun {
		t.Fatalf("only the dry-run may run before acknowledgement: %+v", e.op.deploys)
	}
	for _, want := range []string{"goose-system", "play-area namespaces only", "namespaces are deleted"} {
		if !strings.Contains(out, want) {
			t.Errorf("preview missing %q:\n%s", want, out)
		}
	}

	e.op.deploys = nil
	if out, err = e.run("disposable\n", "operator", "deploy", "--byo", "--metrics", "no"); err != nil {
		t.Fatalf("deploy: %v\n%s", err, out)
	}
	if len(e.op.deploys) != 2 || !e.op.deploys[0].DryRun || e.op.deploys[1].DryRun || !e.op.deploys[1].AcknowledgeDisposable {
		t.Fatalf("want dry-run then acknowledged apply: %+v", e.op.deploys)
	}
}

func TestOperatorDeployBYOAcknowledgeFlagIsNonInteractive(t *testing.T) {
	e := newEnv(t)
	if out, err := e.run("", "operator", "deploy", "--byo", "--metrics", "no", "--acknowledge-disposable"); err != nil {
		t.Fatalf("deploy: %v\n%s", err, out)
	}
	if !e.op.deploys[1].AcknowledgeDisposable {
		t.Fatal("apply should carry the acknowledgement")
	}
}

func TestOperatorUndeployConfirms(t *testing.T) {
	e := newEnv(t)
	out, err := e.run("n\n", "operator", "undeploy", "--remove-play-area")
	if err != nil || len(e.op.undeploys) != 0 || !strings.Contains(out, "Aborted") {
		t.Fatalf("declined undeploy ran: %v %v\n%s", err, e.op.undeploys, out)
	}
	if _, err := e.run("y\n", "operator", "undeploy", "--remove-play-area"); err != nil {
		t.Fatal(err)
	}
	if len(e.op.undeploys) != 1 || !e.op.undeploys[0].RemovePlayArea {
		t.Fatalf("undeploys = %+v", e.op.undeploys)
	}
	if _, err := e.run("", "operator", "undeploy", "--yes"); err != nil || len(e.op.undeploys) != 2 {
		t.Fatalf("--yes should skip the prompt: %v %v", err, e.op.undeploys)
	}
}

func TestOperatorInspectTable(t *testing.T) {
	e := newEnv(t)
	e.op.status = deploy.Status{Deployed: true, Healthy: true, Version: "v0.3.0", ReadyReplicas: 1, Replicas: 1}
	out, err := e.run("", "operator", "inspect")
	if err != nil || !strings.Contains(out, "v0.3.0") || !strings.Contains(out, "healthy") {
		t.Fatalf("inspect: %v\n%s", err, out)
	}
	e.op.status = deploy.Status{}
	if out, _ = e.run("", "operator", "inspect"); !strings.Contains(out, "not deployed") {
		t.Fatalf("want not-deployed hint:\n%s", out)
	}
}

func TestOperatorTargetFromConfigAndFlags(t *testing.T) {
	e := newEnv(t)
	t.Setenv("GOOSE_CLUSTER_KUBECONFIG", "/from/env.yaml")
	if _, err := e.run("", "operator", "deploy", "--metrics", "no"); err != nil {
		t.Fatal(err)
	}
	if got := e.op.targets[0].Kubeconfig; got != "/from/env.yaml" {
		t.Fatalf("env kubeconfig = %q", got)
	}
	if _, err := e.run("", "operator", "deploy", "--metrics", "no", "--kubeconfig", "/flag.yaml"); err != nil {
		t.Fatal(err)
	}
	if got := e.op.targets[1].Kubeconfig; got != "/flag.yaml" {
		t.Fatalf("flag kubeconfig = %q (flags must beat env)", got)
	}
}
