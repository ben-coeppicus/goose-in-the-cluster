package engine_test

import (
	"context"
	"os"
	"testing"

	"github.com/go-logr/logr"

	"github.com/ben-coeppicus/goose-in-the-cluster/internal/feature/provision/engine"
	_ "github.com/ben-coeppicus/goose-in-the-cluster/internal/feature/provision/hetzner"
)

// TestEnginePreviewE2E exercises the real Pulumi engine (plugin download +
// preview against Hetzner). Opt-in and needs a real token:
//
//	GOOSE_PROVISION_E2E=1 HCLOUD_TOKEN=<64-char token> go test -run E2E -timeout 300s
//
// Preview only plans; it creates no billable resources.
func TestEnginePreviewE2E(t *testing.T) {
	if os.Getenv("GOOSE_PROVISION_E2E") != "1" {
		t.Skip("set GOOSE_PROVISION_E2E=1 to run real pulumi preview")
	}
	token := os.Getenv("HCLOUD_TOKEN")
	if token == "" {
		t.Skip("set HCLOUD_TOKEN to a real Hetzner token for preview")
	}
	dir := t.TempDir()
	eng := engine.NewEngine(dir+"/state", dir+"/work", dir+"/kc", "test-passphrase", logr.Discard())
	spec := engine.Spec{JobID: "e2epreview", Provider: "hetzner", NodeCount: 2, Hardening: "standard", Name: "goose-e2e"}
	pv, err := eng.Preview(context.Background(), spec, engine.Credentials{Token: token})
	if err != nil {
		t.Fatalf("preview error: %v", err)
	}
	t.Logf("cost=%s changes=%d", pv.EstimatedCost, len(pv.Changes))
	for _, c := range pv.Changes {
		t.Logf("  %s %s", c.Action, c.Resource)
	}
	if len(pv.Changes) == 0 {
		t.Fatalf("expected planned resources")
	}
}
