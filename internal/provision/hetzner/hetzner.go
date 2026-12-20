// Package hetzner provisions disposable play clusters on Hetzner Cloud (FR-8):
// Ubuntu VMs bootstrapped with kubeadm (FR-80), a private network and firewall,
// and a variable hardening level. It is the first provider; others implement
// the same provision.Provider interface.
package hetzner

import (
	"fmt"

	"github.com/pulumi/pulumi/sdk/v3/go/auto"
	"github.com/pulumi/pulumi/sdk/v3/go/pulumi"

	"github.com/ben-coeppicus/goose-in-the-cluster/internal/provision"
)

// Provider is the Hetzner Cloud provisioning provider.
type Provider struct{}

func init() { provision.Register(Provider{}) }

// Name is the provider key.
func (Provider) Name() string { return "hetzner" }

// Plugins lists the Pulumi provider plugins the program needs.
func (Provider) Plugins() []provision.Plugin {
	return []provision.Plugin{
		{Name: "hcloud", Version: "v1.45.0"},
		{Name: "command", Version: "v1.3.0"},
	}
}

// Program returns the inline Pulumi program for the cluster.
func (Provider) Program(spec provision.Spec, creds provision.Credentials) pulumi.RunFunc {
	return func(ctx *pulumi.Context) error {
		return buildCluster(ctx, spec, creds)
	}
}

// Config sets the Hetzner API token as a stack secret. It is read from the OS
// keychain by the caller and never sent in a request body (FR-89).
func (Provider) Config(_ provision.Spec, creds provision.Credentials) map[string]auto.ConfigValue {
	return map[string]auto.ConfigValue{
		"hcloud:token": {Value: creds.Token, Secret: true},
	}
}

// monthlyCost is a rough per-node display estimate by server type (EUR). It is
// indicative only — the player pays their own provider (FR-79).
var monthlyCost = map[string]float64{
	"cx23": 3.49, "cx33": 5.49, "cx43": 9.49, "cx53": 17.49,
	"cpx21": 4.49, "cpx31": 8.49, "cpx41": 14.49, "cpx51": 24.49,
}

// EstimateCost returns a display cost estimate for the preview.
func (Provider) EstimateCost(spec provision.Spec) string {
	nodes := spec.NodeCount
	if nodes < 1 {
		nodes = 1
	}
	size := spec.Size
	if size == "" {
		size = "cx33"
	}
	per, ok := monthlyCost[size]
	if !ok {
		per = 5.49
	}
	return fmt.Sprintf("≈ €%.2f/month (%d × %s, indicative)", per*float64(nodes), nodes, size)
}
