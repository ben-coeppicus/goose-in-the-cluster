// Package provision creates disposable play clusters on cloud infrastructure
// (FR-8/79/80/112). It drives the Pulumi Automation API with inline Go
// programs — no hand-rolled provisioning. Providers are pluggable: Hetzner is
// the first; others register the same interface.
//
// State stays on the player's machine (a local file backend, passphrase
// secrets); credentials come from the OS keychain and never enter the request
// body or the state in plaintext. The cluster is expendable (FR-13): destroy
// disposes everything.
package provision

import (
	"crypto/ed25519"
	"crypto/rand"
	"encoding/pem"
	"fmt"

	"golang.org/x/crypto/ssh"

	"github.com/pulumi/pulumi/sdk/v3/go/auto"
	"github.com/pulumi/pulumi/sdk/v3/go/pulumi"
)

// Spec describes the cluster to provision. It is provider-agnostic; each
// provider interprets Region/Size in its own terms.
type Spec struct {
	JobID     string // unique job id; names the Pulumi stack
	Provider  string // "hetzner" initially
	Region    string // provider location, e.g. nbg1
	Size      string // VM size class, e.g. cx33
	NodeCount int    // total nodes (1 control-plane + workers)
	Hardening string // relaxed | standard | hardened
	Name      string // cluster name prefix
}

// Credentials carries provider secrets and the ephemeral SSH identity used to
// bootstrap the nodes. The private key never leaves the machine.
type Credentials struct {
	Token         string // provider API token (e.g. HCLOUD_TOKEN)
	SSHPrivateKey string // OpenSSH PEM private key
	SSHPublicKey  string // OpenSSH authorized_keys public key
	PlayerIP      string // optional: restrict SSH ingress to this CIDR/IP
}

// Plugin is a Pulumi provider plugin a program needs installed.
type Plugin struct {
	Name    string
	Version string
}

// Provider builds the Pulumi program for a cluster on a specific cloud.
type Provider interface {
	// Name is the provider key used in Spec.Provider (e.g. "hetzner").
	Name() string
	// Plugins lists the provider plugins the workspace must install.
	Plugins() []Plugin
	// Program returns the inline Pulumi program for the spec.
	Program(spec Spec, creds Credentials) pulumi.RunFunc
	// Config returns stack configuration (secrets marked Secret).
	Config(spec Spec, creds Credentials) map[string]auto.ConfigValue
	// EstimateCost returns a display cost estimate for the preview (FR-79).
	EstimateCost(spec Spec) string
}

// Progress reports provisioning advancement for the job tracker.
type Progress struct {
	Stage   string // network | vms | kubeadm | hardening | ready
	Percent float64
	Message string
}

// Result is the outcome of a successful provision.
type Result struct {
	KubeconfigPath string // local path; contents never leave the machine
	APIEndpoint    string // https://<public-ip>:6443
	ClusterRef     string // JSON provider reference used to destroy
}

// registry holds the known providers.
var registry = map[string]Provider{}

// Register makes a provider available by name. It is called from provider
// package init functions.
func Register(p Provider) { registry[p.Name()] = p }

// Lookup returns a registered provider by name.
func Lookup(name string) (Provider, bool) {
	p, ok := registry[name]
	return p, ok
}

// Providers lists registered provider names.
func Providers() []string {
	names := make([]string, 0, len(registry))
	for n := range registry {
		names = append(names, n)
	}
	return names
}

// NewSSHKey generates an ephemeral ed25519 SSH identity for bootstrapping the
// nodes. It returns the OpenSSH public key and the PEM private key.
func NewSSHKey() (public, private string, err error) {
	pub, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		return "", "", fmt.Errorf("generate ssh key: %w", err)
	}
	sshPub, err := ssh.NewPublicKey(pub)
	if err != nil {
		return "", "", fmt.Errorf("ssh public key: %w", err)
	}
	block, err := ssh.MarshalPrivateKey(priv, "goose ephemeral cluster key")
	if err != nil {
		return "", "", fmt.Errorf("marshal ssh private key: %w", err)
	}
	public = string(ssh.MarshalAuthorizedKey(sshPub))
	private = string(pem.EncodeToMemory(block))
	return public, private, nil
}
