package hetzner

import "fmt"

// podCIDR is the Flannel pod network; kubeadm init must match it.
const podCIDR = "10.244.0.0/16"

// waitScript blocks until cloud-init has finished and kubeadm is installed.
const waitScript = `set -eu
cloud-init status --wait || true
until command -v kubeadm >/dev/null 2>&1; do sleep 5; done
until command -v kubectl >/dev/null 2>&1; do sleep 5; done
if ! systemctl is-active --quiet containerd; then
  echo "containerd is not running after cloud-init; repairing"
  dpkg -s containerd.io >/dev/null 2>&1 || { apt-get update; apt-get install -y containerd.io; }
  mkdir -p /etc/containerd
  containerd config default > /etc/containerd/config.toml
  sed -i 's/SystemdCgroup = false/SystemdCgroup = true/' /etc/containerd/config.toml
  systemctl enable --now containerd
  systemctl restart containerd
fi
PRIV_IP=""
for i in $(seq 1 60); do
  PRIV_IP="$(ip -4 -o addr show | awk '{print $4}' | grep '^10[.]0[.]' | cut -d/ -f1 | head -n 1 || true)"
  [ -n "$PRIV_IP" ] && break
  sleep 3
done
[ -n "$PRIV_IP" ] || { echo "no private IP on this node"; ip -4 -o addr show; exit 1; }
echo "KUBELET_EXTRA_ARGS=--node-ip=$PRIV_IP" > /etc/default/kubelet
`

// initScript bootstraps the control plane. advertiseAddr is the node's private
// IP, used as both the advertise address and the internal control-plane
// endpoint so workers join over the private network. The exported kubeconfig
// is rewritten to the public IP separately. Hardened clusters enable audit.
func initScript(advertiseAddr, hardening string) string {
	audit := ""
	auditFlag := ""
	if hardening == "hardened" {
		audit = `cat > /etc/kubernetes/audit-policy.yaml <<'EOF'
apiVersion: audit.k8s.io/v1
kind: Policy
rules:
  - level: Metadata
EOF
`
		auditFlag = "  --audit-policy-file=/etc/kubernetes/audit-policy.yaml \\\n  --audit-log-path=/var/log/kubernetes/audit.log \\\n"
	}
	return fmt.Sprintf(`set -eux
%s
for i in $(seq 1 60); do
  ip -4 -o addr show | grep -q " %s/" && break
  echo "waiting for private IP %s to be assigned ($i/60)"; sleep 3
done
ip -4 -o addr show | grep -q " %s/" || { echo "private IP %s never appeared"; ip -4 -o addr show; exit 1; }
PUBLIC_IP="$(curl -fsS http://169.254.169.254/hetzner/v1/metadata/public-ipv4)"
kubeadm init \
  --apiserver-cert-extra-sans="$PUBLIC_IP" \
  --pod-network-cidr=%s \
  --apiserver-advertise-address=%s \
  --control-plane-endpoint=%s:6443 \
  --upload-certs \
%s  --cri-socket=unix:///run/containerd/containerd.sock || {
  echo "=== kubeadm init failed: diagnostics ==="
  journalctl -u kubelet --no-pager | tail -n 40 || true
  export CONTAINER_RUNTIME_ENDPOINT=unix:///run/containerd/containerd.sock
  crictl ps -a | tail -n 15 || true
  for c in kube-apiserver etcd; do
    id="$(crictl ps -a --name "$c" -q | head -n 1)"
    [ -n "$id" ] && { echo "=== $c logs ==="; crictl logs --tail 25 "$id" 2>&1 || true; }
  done
  exit 1
}
mkdir -p /root/.kube
cp /etc/kubernetes/admin.conf /root/.kube/config
kubectl --kubeconfig=/etc/kubernetes/admin.conf apply -f https://github.com/flannel-io/flannel/releases/latest/download/kube-flannel.yml
kubectl --kubeconfig=/etc/kubernetes/admin.conf -n kube-flannel patch ds kube-flannel-ds --type=json -p '[{"op":"add","path":"/spec/template/spec/containers/0/args/-","value":"--iface-regex=^10[.]0[.]"}]'
kubectl --kubeconfig=/etc/kubernetes/admin.conf -n kube-flannel rollout status ds/kube-flannel-ds --timeout=300s
kubectl --kubeconfig=/etc/kubernetes/admin.conf wait --for=condition=Ready node --all --timeout=300s
`, audit, advertiseAddr, advertiseAddr, advertiseAddr, advertiseAddr, podCIDR, advertiseAddr, advertiseAddr, auditFlag)
}

// joinCommandScript prints a fresh worker join command (token + CA hash).
const joinCommandScript = `set -eu
kubeadm token create --print-join-command
`

// kubeconfigScript reads the admin kubeconfig and rewrites the internal
// control-plane endpoint to the public host (one %s verb, filled via
// pulumi.Sprintf) so the player can reach the API from outside.
func kubeconfigScript(privateIP string) string {
	return fmt.Sprintf(`set -eu
sed 's#https://%s:6443#https://%%s:6443#' /etc/kubernetes/admin.conf
`, privateIP)
}

// joinFailureDiagnostics runs when `kubeadm join` fails, so the job output
// says why (kubelet journal, runtime state) instead of just "exit status 1".
const joinFailureDiagnostics = `|| {
  echo "=== kubeadm join failed: diagnostics ==="
  journalctl -u kubelet --no-pager | tail -n 40 || true
  systemctl is-active containerd || true
  tail -n 40 /var/log/cloud-init-output.log || true
  ip -4 -o addr show || true
  cat /etc/default/kubelet || true
  exit 1
}`
