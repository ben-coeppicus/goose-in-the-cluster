package hetzner

import (
	"github.com/pulumi/pulumi-hcloud/sdk/go/hcloud"
	"github.com/pulumi/pulumi/sdk/v3/go/pulumi"
)

// hardeningRules builds the firewall ingress rules for a hardening level. The
// play area is a boundary of behavior, not permission (FR-87), but the cloud
// firewall still limits who can reach SSH and the API server.
//
//   - relaxed:  SSH and API open to the world (a throwaway teaching sandbox).
//   - standard: SSH/API restricted to the player's IP when known.
//   - hardened: SSH/API restricted to the player's IP; no world ingress.
//
// Node-to-node traffic on the private network is always allowed.
func hardeningRules(level, playerIP string) hcloud.FirewallRuleArray {
	sshSource, apiSource := "0.0.0.0/0", "0.0.0.0/0"
	switch level {
	case "standard", "hardened":
		if playerIP != "" {
			sshSource = cidr(playerIP)
			apiSource = cidr(playerIP)
		}
	}
	rules := hcloud.FirewallRuleArray{
		&hcloud.FirewallRuleArgs{
			Description: pulumi.String("SSH"),
			Direction:   pulumi.String("in"),
			Protocol:    pulumi.String("tcp"),
			Port:        pulumi.String("22"),
			SourceIps:   pulumi.StringArray{pulumi.String(sshSource)},
		},
		&hcloud.FirewallRuleArgs{
			Description: pulumi.String("Kubernetes API"),
			Direction:   pulumi.String("in"),
			Protocol:    pulumi.String("tcp"),
			Port:        pulumi.String("6443"),
			SourceIps:   pulumi.StringArray{pulumi.String(apiSource)},
		},
		&hcloud.FirewallRuleArgs{
			Description: pulumi.String("private node traffic (tcp)"),
			Direction:   pulumi.String("in"),
			Protocol:    pulumi.String("tcp"),
			Port:        pulumi.String("any"),
			SourceIps:   pulumi.StringArray{pulumi.String("10.0.0.0/16")},
		},
		&hcloud.FirewallRuleArgs{
			Description: pulumi.String("private node traffic (udp)"),
			Direction:   pulumi.String("in"),
			Protocol:    pulumi.String("udp"),
			Port:        pulumi.String("any"),
			SourceIps:   pulumi.StringArray{pulumi.String("10.0.0.0/16")},
		},
	}
	// Hardened clusters also expose NodePorts only to the player.
	if level == "hardened" && playerIP != "" {
		rules = append(rules, &hcloud.FirewallRuleArgs{
			Description: pulumi.String("NodePorts"),
			Direction:   pulumi.String("in"),
			Protocol:    pulumi.String("tcp"),
			Port:        pulumi.String("30000-32767"),
			SourceIps:   pulumi.StringArray{pulumi.String(cidr(playerIP))},
		})
	}
	return rules
}

// cidr ensures a bare IP becomes a /32 (or /128) source CIDR.
func cidr(ip string) string {
	for _, r := range ip {
		if r == '/' {
			return ip
		}
	}
	if containsColon(ip) {
		return ip + "/128"
	}
	return ip + "/32"
}

func containsColon(s string) bool {
	for _, r := range s {
		if r == ':' {
			return true
		}
	}
	return false
}
