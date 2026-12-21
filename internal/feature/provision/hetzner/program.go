package hetzner

import (
	"fmt"
	"strconv"

	"github.com/pulumi/pulumi-command/sdk/go/command/remote"
	"github.com/pulumi/pulumi-hcloud/sdk/go/hcloud"
	"github.com/pulumi/pulumi/sdk/v3/go/pulumi"

	"github.com/ben-coeppicus/goose-in-the-cluster/internal/feature/provision/engine"
)

// buildCluster is the inline Pulumi program: an SSH key, a private network and
// firewall, N Ubuntu nodes, then kubeadm orchestration over SSH (init on the
// control plane, join on workers) and a kubeconfig rewritten to the public IP.
func buildCluster(ctx *pulumi.Context, spec engine.Spec, creds engine.Credentials) error {
	name := orDefault(spec.Name, "goose")
	region := orDefault(spec.Region, "nbg1")
	size := orDefault(spec.Size, "cx33")
	hardening := orDefault(spec.Hardening, "standard")
	nodes := spec.NodeCount
	if nodes < 1 {
		nodes = 1
	}

	sshKey, err := hcloud.NewSshKey(ctx, name+"-key", &hcloud.SshKeyArgs{
		Name:      pulumi.String(name + "-key"),
		PublicKey: pulumi.String(creds.SSHPublicKey),
	})
	if err != nil {
		return err
	}

	network, err := hcloud.NewNetwork(ctx, name+"-net", &hcloud.NetworkArgs{
		Name:    pulumi.String(name + "-net"),
		IpRange: pulumi.String("10.0.0.0/16"),
	})
	if err != nil {
		return err
	}
	subnet, err := hcloud.NewNetworkSubnet(ctx, name+"-subnet", &hcloud.NetworkSubnetArgs{
		Type:        pulumi.String("cloud"),
		NetworkId:   toInt(network.ID()),
		NetworkZone: pulumi.String("eu-central"),
		IpRange:     pulumi.String("10.0.1.0/24"),
	})
	if err != nil {
		return err
	}

	firewall, err := hcloud.NewFirewall(ctx, name+"-fw", &hcloud.FirewallArgs{
		Name:  pulumi.String(name + "-fw"),
		Rules: hardeningRules(hardening, creds.PlayerIP),
	})
	if err != nil {
		return err
	}
	fwID := toInt(firewall.ID())

	servers := make([]*hcloud.Server, 0, nodes)
	for i := 0; i < nodes; i++ {
		role := "worker"
		if i == 0 {
			role = "control-plane"
		}
		nodeName := fmt.Sprintf("%s-%d", name, i)
		privateIP := fmt.Sprintf("10.0.1.%d", 10+i)
		srv, err := hcloud.NewServer(ctx, nodeName, &hcloud.ServerArgs{
			Name:       pulumi.String(nodeName),
			Image:      pulumi.String("ubuntu-24.04"),
			ServerType: pulumi.String(size),
			Location:   pulumi.String(region),
			SshKeys:    pulumi.StringArray{sshKey.Name},
			UserData:   pulumi.String(cloudInit),
			Networks: hcloud.ServerNetworkTypeArray{
				&hcloud.ServerNetworkTypeArgs{SubnetId: subnet.ID(), Ip: pulumi.String(privateIP)},
			},
			PublicNets: hcloud.ServerPublicNetArray{
				&hcloud.ServerPublicNetArgs{Ipv4Enabled: pulumi.Bool(true), Ipv6Enabled: pulumi.Bool(false)},
			},
			FirewallIds: pulumi.IntArray{fwID},
			Labels: pulumi.StringMap{
				"goose-cluster": pulumi.String(name),
				"goose-role":    pulumi.String(role),
			},
		})
		if err != nil {
			return err
		}
		servers = append(servers, srv)
	}

	cp := servers[0]
	cpPrivateIP := "10.0.1.10"
	cpConn := connection(cp.Ipv4Address, creds.SSHPrivateKey)

	wait, err := remote.NewCommand(ctx, name+"-wait", &remote.CommandArgs{
		Connection: cpConn,
		Create:     pulumi.String(waitScript),
	})
	if err != nil {
		return err
	}

	initCmd, err := remote.NewCommand(ctx, name+"-init", &remote.CommandArgs{
		Connection: cpConn,
		Create:     pulumi.String(initScript(cpPrivateIP, hardening)),
	}, pulumi.DependsOn([]pulumi.Resource{wait}))
	if err != nil {
		return err
	}

	joinCmd, err := remote.NewCommand(ctx, name+"-joincmd", &remote.CommandArgs{
		Connection: cpConn,
		Create:     pulumi.String(joinCommandScript),
	}, pulumi.DependsOn([]pulumi.Resource{initCmd}))
	if err != nil {
		return err
	}

	for i := 1; i < nodes; i++ {
		workerConn := connection(servers[i].Ipv4Address, creds.SSHPrivateKey)
		// Wait for the worker's cloud-init, then run the join command.
		joinScript := pulumi.Sprintf(waitScript+"\n%s "+joinFailureDiagnostics, joinCmd.Stdout)
		if _, err := remote.NewCommand(ctx, fmt.Sprintf("%s-join-%d", name, i), &remote.CommandArgs{
			Connection: workerConn,
			Create:     joinScript,
		}, pulumi.DependsOn([]pulumi.Resource{joinCmd})); err != nil {
			return err
		}
	}

	kubeconfig, err := remote.NewCommand(ctx, name+"-kubeconfig", &remote.CommandArgs{
		Connection: cpConn,
		Create:     pulumi.Sprintf(kubeconfigScript(cpPrivateIP), cp.Ipv4Address),
	}, pulumi.DependsOn([]pulumi.Resource{initCmd}))
	if err != nil {
		return err
	}

	ctx.Export("kubeconfig", kubeconfig.Stdout)
	ctx.Export("apiEndpoint", pulumi.Sprintf("https://%s:6443", cp.Ipv4Address))
	ctx.Export("controlPlaneIp", cp.Ipv4Address)
	return nil
}

// connection builds an SSH connection to a node as root with the ephemeral
// key. It retries dialing until the node accepts SSH (cloud-init still booting).
func connection(host pulumi.StringOutput, privateKey string) *remote.ConnectionArgs {
	return &remote.ConnectionArgs{
		Host:           host,
		User:           pulumi.String("root"),
		PrivateKey:     pulumi.String(privateKey),
		DialErrorLimit: pulumi.Int(-1),
		PerDialTimeout: pulumi.Int(30),
	}
}

// toInt converts a Pulumi ID output to an int output (hcloud IDs are numeric
// strings).
func toInt(id pulumi.IDOutput) pulumi.IntOutput {
	return id.ToStringOutput().ApplyT(func(s string) int {
		n, _ := strconv.Atoi(s)
		return n
	}).(pulumi.IntOutput)
}

func orDefault(s, def string) string {
	if s == "" {
		return def
	}
	return s
}
