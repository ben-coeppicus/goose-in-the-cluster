package tui

import (
	"context"
	"io"
	"strconv"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
)

func byoBackend() *fakeBackend {
	return &fakeBackend{KubeconfigsF: []string{"/home/x/.kube/config"}}
}

// toBYOPreview opens the BYO flow and answers the cluster form with defaults.
func toBYOPreview(h *harness) {
	h.t.Helper()
	h.down() // Use my own cluster
	h.enter()
	h.mustContain("kubeconfig")
	h.enter() // first candidate
	h.enter() // context: empty = current
}

// toBYOAck passes the object list to the typed acknowledgement.
func toBYOAck(h *harness) {
	h.t.Helper()
	toBYOPreview(h)
	h.mustContain("goose-system")
	h.enter()
	h.mustContain("Type disposable")
}

func TestBYOShowsPreviewBeforeAnything(t *testing.T) {
	b := byoBackend()
	h := newHarness(t, b)
	toBYOPreview(h)
	if b.called("PreviewBYO") != 1 || b.called("DeployBYO") != 0 {
		t.Fatalf("preview=%d deploy=%d", b.called("PreviewBYO"), b.called("DeployBYO"))
	}
	h.mustContain("goose-system")
	h.mustContain("namespaces labelled goose.dev/play-area") // boundary
	h.mustContain("full reset deletes the play area")        // reset contract
}

func TestBYORequiresTypedPhrase(t *testing.T) {
	b := byoBackend()
	h := newHarness(t, b)
	toBYOAck(h)
	h.typeText("yes")
	h.enter()
	h.mustContain("type disposable")
	if b.called("DeployBYO") != 0 || b.called("CreateCluster") != 0 {
		t.Fatal("a wrong phrase must not deploy")
	}
	// clear the field and type the phrase
	for i := 0; i < 3; i++ {
		h.key(tea.KeyBackspace)
	}
	h.typeText("disposable")
	h.enter()
	h.mustContain("Session name") // moved on to the session settings
}

func TestBYOPhraseConstantMatchesCLI(t *testing.T) {
	if disposablePhrase != "disposable" {
		t.Fatalf("the CLI acknowledges a brought cluster with %q", "disposable")
	}
}

func TestBYOMetricsNoDefault(t *testing.T) {
	b := byoBackend()
	h := newHarness(t, b)
	toBYOAck(h)
	h.typeText("disposable")
	h.enter()
	answerSession(h)
	h.enter() // no metrics answer
	h.mustContain("choose yes or no")
	if b.called("DeployBYO") != 0 {
		t.Fatal("deploy ran without a metrics answer")
	}
}

func TestBYODeploysAfterEverySafeguard(t *testing.T) {
	b := byoBackend()
	var gotT BYOTarget
	b.DeployBYOF = func(_ context.Context, t BYOTarget, st SessionSettings, _ io.Writer) (CreateResult, error) {
		gotT = t
		if !st.MetricsChosen {
			panic("metrics not chosen")
		}
		return CreateResult{SessionID: "s1", HostKey: "hk-byo"}, nil
	}
	h := newHarness(t, b)
	toBYOAck(h)
	h.typeText("disposable")
	h.enter()
	answerSession(h)
	h.down()
	h.down() // no
	h.enter()
	h.drain(300 * time.Millisecond)
	if gotT.Acknowledgement != "disposable" {
		t.Fatalf("the typed phrase must travel to the backend, got %q", gotT.Acknowledgement)
	}
	if gotT.Kubeconfig != "/home/x/.kube/config" {
		t.Fatalf("target = %+v", gotT)
	}
	h.mustContain("hk-byo")
}

func TestBYONoKubeconfigOffersTypingPath(t *testing.T) {
	b := &fakeBackend{}
	var gotT BYOTarget
	b.PreviewBYOF = func(_ context.Context, t BYOTarget) (BYOPreview, error) { gotT = t; return BYOPreview{}, nil }
	h := newHarness(t, b)
	h.down()
	h.enter()
	h.mustContain("Path to your kubeconfig")
	h.typeText("/tmp/kc")
	h.enter()
	h.enter() // context
	h.drain(300 * time.Millisecond)
	if gotT.Kubeconfig != "/tmp/kc" {
		t.Fatalf("target = %+v", gotT)
	}
}

func TestBYOPreviewErrorShownNotFatal(t *testing.T) {
	b := byoBackend()
	b.PreviewBYOF = func(context.Context, BYOTarget) (BYOPreview, error) {
		return BYOPreview{}, io.ErrUnexpectedEOF
	}
	h := newHarness(t, b)
	toBYOPreview(h)
	h.drain(300 * time.Millisecond)
	h.mustContain("unexpected EOF")
	h.enter()
	h.mustContain("Where to next?")
}

func TestFailedBYODeployShowsTheHostKeyScreenFirst(t *testing.T) {
	b := byoBackend()
	b.DeployBYOF = func(context.Context, BYOTarget, SessionSettings, io.Writer) (CreateResult, error) {
		return CreateResult{HostKey: "hk-byo-lost"}, io.ErrUnexpectedEOF
	}
	h := newHarness(t, b)
	toBYOAck(h)
	h.typeText("disposable")
	h.enter()
	answerSession(h)
	h.down()
	h.down()
	h.enter()
	h.drain(300 * time.Millisecond)
	h.mustContain("hk-byo-lost")
	h.down()
	h.enter()
	h.mustContain("unexpected EOF")
}

func manyRows(n int) BYOPreview {
	pv := BYOPreview{Boundary: "play-area namespaces only", Reset: "namespaces are deleted"}
	for i := 0; i < n; i++ {
		pv.Rows = append(pv.Rows, PreviewRow{Action: "create", Kind: "ConfigMap", Namespace: "goose-system", Name: "obj-" + strconv.Itoa(i)})
	}
	return pv
}

func TestBYOPreviewListsEveryObjectAndScrolls(t *testing.T) {
	b := byoBackend()
	b.PreviewBYOF = func(context.Context, BYOTarget) (BYOPreview, error) { return manyRows(40), nil }
	h := newHarness(t, b)
	h.send(tea.WindowSizeMsg{Width: 80, Height: 24})
	toBYOPreview(h)
	h.mustContain("play-area namespaces only") // boundary visible at once
	h.mustContain("goose-system")              // namespace column
	h.mustContain("obj-0")
	h.mustNotContain("obj-39")
	for i := 0; i < 6; i++ {
		h.key(tea.KeyPgDown)
	}
	h.mustContain("obj-39")
	h.mustNotContain("Type disposable")
	h.enter()
	h.mustContain("Type disposable")
	h.mustContain("40 objects")
}
