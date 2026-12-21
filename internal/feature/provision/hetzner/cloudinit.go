package hetzner

// kubernetesMinor is the kubeadm/kubelet/kubectl minor version installed on
// every node. Pinned so a cluster is reproducible; bump deliberately.
const kubernetesMinor = "v1.31"

// cloudInit is the base node preparation run by cloud-init on first boot:
// kernel prerequisites, containerd, and the kubeadm/kubelet/kubectl packages.
// The actual kubeadm init/join is orchestrated separately over SSH so the
// control-plane join token can be handed to workers reliably.
const cloudInit = `#cloud-config
package_update: true
package_upgrade: false
packages:
  - apt-transport-https
  - ca-certificates
  - curl
  - gpg
  - socat
  - conntrack
  - ethtool
write_files:
  - path: /etc/modules-load.d/k8s.conf
    content: |
      overlay
      br_netfilter
  - path: /etc/sysctl.d/k8s.conf
    content: |
      net.bridge.bridge-nf-call-iptables  = 1
      net.bridge.bridge-nf-call-ip6tables = 1
      net.ipv4.ip_forward                 = 1
  # Hetzner attaches the private network as a second NIC that Ubuntu leaves
  # unconfigured; bring it up with DHCP (it carries the node's 10.0.x.y IP).
  - path: /etc/netplan/60-goose-private.yaml
    permissions: "0600"
    content: |
      network:
        version: 2
        ethernets:
          goose-private:
            match:
              name: "en*"
            dhcp4: true
            dhcp4-overrides:
              use-dns: false
              route-metric: 200
  - path: /etc/goose-k8s-version
    content: "` + kubernetesMinor + `"
runcmd:
  - netplan apply
  # netplan apply bounces the network: wait until the package hosts answer.
  - until curl -fsSI https://download.docker.com/linux/ubuntu/gpg >/dev/null && curl -fsSI https://pkgs.k8s.io >/dev/null; do sleep 2; done
  - swapoff -a
  - sed -i '/ swap / s/^/#/' /etc/fstab
  - modprobe overlay
  - modprobe br_netfilter
  - sysctl --system
  # containerd
  - install -m 0755 -d /etc/apt/keyrings
  - curl -fsSL --retry 5 --retry-all-errors https://download.docker.com/linux/ubuntu/gpg -o /etc/apt/keyrings/docker.asc
  - echo "deb [arch=$(dpkg --print-architecture) signed-by=/etc/apt/keyrings/docker.asc] https://download.docker.com/linux/ubuntu $(. /etc/os-release && echo $VERSION_CODENAME) stable" > /etc/apt/sources.list.d/docker.list
  - apt-get update
  - apt-get install -y containerd.io
  - mkdir -p /etc/containerd
  - containerd config default > /etc/containerd/config.toml
  - sed -i 's/SystemdCgroup = false/SystemdCgroup = true/' /etc/containerd/config.toml
  - systemctl restart containerd
  - systemctl enable containerd
  # kubeadm / kubelet / kubectl
  - curl -fsSL --retry 5 --retry-all-errors https://pkgs.k8s.io/core:/stable:/` + kubernetesMinor + `/deb/Release.key | gpg --dearmor -o /etc/apt/keyrings/kubernetes-apt-keyring.gpg
  - echo "deb [signed-by=/etc/apt/keyrings/kubernetes-apt-keyring.gpg] https://pkgs.k8s.io/core:/stable:/` + kubernetesMinor + `/deb/ /" > /etc/apt/sources.list.d/kubernetes.list
  - apt-get update
  - apt-get install -y kubelet kubeadm kubectl
  - apt-mark hold kubelet kubeadm kubectl
  - systemctl enable kubelet
`
