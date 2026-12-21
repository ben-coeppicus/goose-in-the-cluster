package hetzner

import (
	"strings"
	"sync"
	"testing"

	"github.com/pulumi/pulumi/sdk/v3/go/common/resource"
	"github.com/pulumi/pulumi/sdk/v3/go/pulumi"

	"github.com/ben-coeppicus/goose-in-the-cluster/internal/feature/provision/engine"
)

// mocks records registered resource types and supplies the outputs the program
// reads back (server public IPs, command stdout) so it runs without any cloud.
type mocks struct {
	mu    sync.Mutex
	types []string
}

func (m *mocks) NewResource(args pulumi.MockResourceArgs) (string, resource.PropertyMap, error) {
	m.mu.Lock()
	m.types = append(m.types, args.TypeToken)
	m.mu.Unlock()
	out := args.Inputs.Copy()
	switch args.TypeToken {
	case "hcloud:index/server:Server":
		out["ipv4Address"] = resource.NewStringProperty("203.0.113.10")
	case "command:remote:Command":
		out["stdout"] = resource.NewStringProperty("kubeadm join 10.0.1.10:6443 --token x --discovery-token-ca-cert-hash sha256:y")
	}
	return args.Name + "-id", out, nil
}

func (m *mocks) Call(args pulumi.MockCallArgs) (resource.PropertyMap, error) {
	return args.Args, nil
}

func (m *mocks) count(token string) int {
	m.mu.Lock()
	defer m.mu.Unlock()
	n := 0
	for _, t := range m.types {
		if t == token {
			n++
		}
	}
	return n
}

func runProgram(t *testing.T, spec engine.Spec) *mocks {
	t.Helper()
	m := &mocks{}
	creds := engine.Credentials{Token: "t", SSHPublicKey: "ssh-ed25519 AAAA test", SSHPrivateKey: "pem"}
	err := pulumi.RunErr(func(ctx *pulumi.Context) error {
		return buildCluster(ctx, spec, creds)
	}, pulumi.WithMocks("goose", "test", m))
	if err != nil {
		t.Fatalf("program: %v", err)
	}
	return m
}

func TestBuildClusterThreeNodes(t *testing.T) {
	m := runProgram(t, engine.Spec{JobID: "test", Provider: "hetzner", NodeCount: 3, Hardening: "standard", Name: "goose"})
	if got := m.count("hcloud:index/server:Server"); got != 3 {
		t.Fatalf("servers = %d, want 3", got)
	}
	if got := m.count("hcloud:index/network:Network"); got != 1 {
		t.Fatalf("networks = %d, want 1", got)
	}
	if got := m.count("hcloud:index/firewall:Firewall"); got != 1 {
		t.Fatalf("firewalls = %d, want 1", got)
	}
	if got := m.count("hcloud:index/sshKey:SshKey"); got != 1 {
		t.Fatalf("ssh keys = %d, want 1", got)
	}
	// wait + init + joincmd + 2 worker joins + kubeconfig = 6
	if got := m.count("command:remote:Command"); got != 6 {
		t.Fatalf("remote commands = %d, want 6", got)
	}
}

func TestBuildClusterSingleNode(t *testing.T) {
	m := runProgram(t, engine.Spec{JobID: "solo", Provider: "hetzner", NodeCount: 1, Name: "goose"})
	if got := m.count("hcloud:index/server:Server"); got != 1 {
		t.Fatalf("servers = %d, want 1", got)
	}
	// wait + init + joincmd + kubeconfig = 4 (no worker joins)
	if got := m.count("command:remote:Command"); got != 4 {
		t.Fatalf("remote commands = %d, want 4", got)
	}
}

func TestHardeningRules(t *testing.T) {
	relaxed := hardeningRules("relaxed", "")
	if len(relaxed) < 4 {
		t.Fatalf("relaxed rules = %d", len(relaxed))
	}
	hardened := hardeningRules("hardened", "198.51.100.7")
	// hardened adds a NodePort rule and restricts sources to the player CIDR.
	if len(hardened) != len(relaxed)+1 {
		t.Fatalf("hardened rules = %d, relaxed = %d", len(hardened), len(relaxed))
	}
}

func TestCIDR(t *testing.T) {
	if cidr("198.51.100.7") != "198.51.100.7/32" {
		t.Fatalf("ipv4 cidr wrong")
	}
	if cidr("10.0.0.0/16") != "10.0.0.0/16" {
		t.Fatalf("existing cidr should pass through")
	}
	if cidr("2001:db8::1") != "2001:db8::1/128" {
		t.Fatalf("ipv6 cidr wrong")
	}
}

func TestEstimateCost(t *testing.T) {
	p := Provider{}
	got := p.EstimateCost(engine.Spec{NodeCount: 3, Size: "cx33"})
	if !strings.Contains(got, "3 × cx33") {
		t.Fatalf("estimate = %q", got)
	}
}

func TestNewSSHKey(t *testing.T) {
	pub, priv, err := engine.NewSSHKey()
	if err != nil {
		t.Fatalf("new ssh key: %v", err)
	}
	if !strings.HasPrefix(pub, "ssh-ed25519 ") {
		t.Fatalf("public key = %q", pub)
	}
	if !strings.Contains(priv, "PRIVATE KEY") {
		t.Fatalf("private key not PEM")
	}
}

// The player reaches the API on the control plane's public IP, so the API
// server certificate must carry it as a SAN (found on the first real run).
func TestInitScriptAddsThePublicIPAsACertSAN(t *testing.T) {
	s := initScript("10.0.1.10", "standard")
	if !strings.Contains(s, "--apiserver-cert-extra-sans=") || !strings.Contains(s, "public-ipv4") {
		t.Fatalf("kubeadm init must add the node's public IPv4 as a cert SAN:\n%s", s)
	}
}

// A control plane that never comes up must explain itself in the job output.
func TestInitScriptDumpsDiagnosticsWhenKubeadmFails(t *testing.T) {
	s := initScript("10.0.1.10", "standard")
	for _, want := range []string{"journalctl -u kubelet", "crictl", "exit 1"} {
		if !strings.Contains(s, want) {
			t.Fatalf("init script missing %q:\n%s", want, s)
		}
	}
}

// etcd binds the private IP; on a fresh Hetzner server the NIC may not carry it
// yet, so kubeadm init must wait for the address (found on the real run).
func TestInitScriptWaitsForThePrivateIPToBeAssigned(t *testing.T) {
	s := initScript("10.0.1.10", "standard")
	w := strings.Index(s, "ip -4 -o addr show")
	k := strings.Index(s, "kubeadm init")
	if w < 0 || k < 0 || w > k || !strings.Contains(s, "10.0.1.10/") {
		t.Fatalf("init script must wait for 10.0.1.10 on a NIC before kubeadm init:\n%s", s)
	}
}

// Ubuntu on Hetzner only configures eth0; the private-network NIC must be
// brought up with DHCP or the nodes have no private IP (found on the real run).
func TestCloudInitConfiguresThePrivateNIC(t *testing.T) {
	for _, want := range []string{"dhcp4: true", `name: "en*"`, "netplan apply"} {
		if !strings.Contains(cloudInit, want) {
			t.Fatalf("cloud-init missing %q", want)
		}
	}
}

// Nodes must register with their private IP: the API server dials kubelets on
// 10250, which the firewall only allows inside the private network.
func TestWaitScriptPinsTheKubeletNodeIPToThePrivateAddress(t *testing.T) {
	for _, want := range []string{"/etc/default/kubelet", "--node-ip="} {
		if !strings.Contains(waitScript, want) {
			t.Fatalf("waitScript missing %q", want)
		}
	}
	if strings.Contains(waitScript, "%") {
		t.Fatal("waitScript is used as a Sprintf format; it must not contain %")
	}
}

func TestJoinDumpsKubeletDiagnosticsOnFailure(t *testing.T) {
	if !strings.Contains(joinFailureDiagnostics, "journalctl -u kubelet") || !strings.Contains(joinFailureDiagnostics, "exit 1") {
		t.Fatalf("join diagnostics incomplete: %q", joinFailureDiagnostics)
	}
}

// containerd was observed inactive on a worker after cloud-init; the shared
// wait step must verify it and repair it before kubeadm runs.
func TestWaitScriptRepairsAStoppedContainerd(t *testing.T) {
	for _, want := range []string{"systemctl is-active --quiet containerd", "SystemdCgroup = true", "enable --now containerd"} {
		if !strings.Contains(waitScript, want) {
			t.Fatalf("waitScript missing %q", want)
		}
	}
	if !strings.Contains(joinFailureDiagnostics, "cloud-init-output.log") {
		t.Fatal("join diagnostics should include the cloud-init output")
	}
}

// netplan apply bounces the network; the package-repo key downloads that follow
// must wait for connectivity and retry, or containerd is never installed.
func TestCloudInitWaitsForNetworkAfterNetplanAndRetriesKeyFetches(t *testing.T) {
	np := strings.Index(cloudInit, "netplan apply")
	wait := strings.Index(cloudInit, "until curl")
	gpg := strings.Index(cloudInit, "docker.asc")
	if np < 0 || wait < np || gpg < wait {
		t.Fatalf("expected netplan apply, then a connectivity wait, then key fetches (np=%d wait=%d gpg=%d)", np, wait, gpg)
	}
	if strings.Count(cloudInit, "--retry 5 --retry-all-errors") < 2 {
		t.Fatal("both repository key downloads must retry")
	}
}

// Flannel defaults to the public NIC; the firewall only admits node traffic from
// the private network, so cross-node pod traffic (even DNS) would time out.
func TestInitScriptBindsFlannelToThePrivateNetwork(t *testing.T) {
	s := initScript("10.0.1.10", "standard")
	apply := strings.Index(s, "kube-flannel.yml")
	patch := strings.Index(s, "--iface-regex=^10[.]0[.]")
	wait := strings.Index(s, "wait --for=condition=Ready node")
	if apply < 0 || patch < apply || wait < patch {
		t.Fatalf("flannel must be patched to the private network after apply and before waiting for nodes (apply=%d patch=%d wait=%d)", apply, patch, wait)
	}
}
