package cli

import (
	"bytes"
	"path/filepath"
	"strings"
	"testing"

	provisionfeat "github.com/ben-coeppicus/goose-in-the-cluster/internal/feature/provision"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/keychain"
)

func TestConfigSetTokenStoresInKeychain(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("XDG_DATA_HOME", dir)
	t.Setenv("XDG_CONFIG_HOME", dir)
	t.Setenv("GOOSE_KEYCHAIN", "file")

	root := NewRootCommand()
	root.SetArgs([]string{"config", "set-token", "hetzner"})
	root.SetIn(strings.NewReader("my-secret-token\n"))
	var out bytes.Buffer
	root.SetOut(&out)
	root.SetErr(&out)
	if err := root.Execute(); err != nil {
		t.Fatalf("execute: %v\n%s", err, out.String())
	}

	kc := keychain.NewFile(filepath.Join(dir, "goose"))
	tok, err := kc.Get(provisionfeat.TokenKey("hetzner"))
	if err != nil || tok != "my-secret-token" {
		t.Fatalf("token = %q, %v", tok, err)
	}
}

func TestConfigSetTokenUnknownProvider(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("XDG_DATA_HOME", dir)
	t.Setenv("XDG_CONFIG_HOME", dir)
	t.Setenv("GOOSE_KEYCHAIN", "file")

	root := NewRootCommand()
	root.SetArgs([]string{"config", "set-token", "aws"})
	root.SetIn(strings.NewReader("tok\n"))
	var out bytes.Buffer
	root.SetOut(&out)
	root.SetErr(&out)
	if err := root.Execute(); err == nil {
		t.Fatalf("expected unknown-provider error")
	}
}

func TestConfirm(t *testing.T) {
	var out bytes.Buffer
	ok, err := confirm(strings.NewReader("y\n"), &out, "Proceed?")
	if err != nil || !ok {
		t.Fatalf("confirm y = %v, %v", ok, err)
	}
	ok, _ = confirm(strings.NewReader("n\n"), &out, "Proceed?")
	if ok {
		t.Fatalf("confirm n should be false")
	}
	ok, _ = confirm(strings.NewReader("\n"), &out, "Proceed?")
	if ok {
		t.Fatalf("empty answer should default to no")
	}
}

func TestRequestBuilders(t *testing.T) {
	pv := previewRequest("hetzner", "nbg1", "cx33", "hardened", 5)
	if pv.Provider != "hetzner" || pv.Region == nil || *pv.Region != "nbg1" || pv.NodeCount == nil || *pv.NodeCount != 5 {
		t.Fatalf("preview request = %+v", pv)
	}
	if pv.Hardening == nil || string(*pv.Hardening) != "hardened" {
		t.Fatalf("hardening = %v", pv.Hardening)
	}
	pr := provisionRequest("hetzner", "", "", "", 3, "tok")
	if pr.ConfirmationToken != "tok" || pr.Region != nil {
		t.Fatalf("provision request = %+v", pr)
	}
}

func TestRootHasSessionAndDaemon(t *testing.T) {
	root := NewRootCommand()
	found := map[string]bool{}
	for _, c := range root.Commands() {
		found[c.Name()] = true
	}
	for _, want := range []string{"session", "config", "daemon", "version"} {
		if !found[want] {
			t.Fatalf("root missing command %q", want)
		}
	}
}
