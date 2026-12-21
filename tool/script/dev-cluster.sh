#!/usr/bin/env bash
# Create (once) and prepare the dedicated goose-dev kind cluster:
#   dev-cluster.sh up      create if missing, export .dev/kubeconfig, load images
#   dev-cluster.sh delete  delete the cluster and the kubeconfig
set -euo pipefail
here="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
# shellcheck source=dev-lib.sh
source "$here/dev-lib.sh"
cd "$DEV_ROOT"

cmd="${1:-up}"
dev_require_tools kind docker kubectl task
mkdir -p "$DEV_DIR"

case "$cmd" in
up)
  clusters="$(kind get clusters 2>/dev/null || true)"
  if ! grep -qx "$DEV_CLUSTER" <<<"$clusters"; then
    dev_log cluster "creating kind cluster $DEV_CLUSTER (first run takes a minute or two)"
    # --kubeconfig keeps kind away from ~/.kube/config (it would add the cluster
    # and switch the user's current context).
    rm -f "$DEV_KUBECONFIG"
    kind create cluster --name "$DEV_CLUSTER" --config test/kind-config.yaml --wait 120s --kubeconfig "$DEV_KUBECONFIG"
  else
    rm -f "$DEV_KUBECONFIG"
    kind export kubeconfig --name "$DEV_CLUSTER" --kubeconfig "$DEV_KUBECONFIG"
  fi
  chmod 600 "$DEV_KUBECONFIG"
  dev_guard_kubeconfig
  # Example-app images: rebuilt/loaded only when apps.yaml changed.
  want="$(shasum -a 256 apps.yaml | cut -d' ' -f1)"
  have="$(cat "$DEV_DIR/images.stamp" 2>/dev/null || true)"
  if [ "$want" != "$have" ]; then
    dev_log cluster "building and loading the example-app images (slow the first time)"
    task image:apps
    task image:kind-load CLUSTER="$DEV_CLUSTER" SKIP_OPERATOR=1
    echo "$want" >"$DEV_DIR/images.stamp"
  fi
  dev_kubectl get nodes
  ;;
delete)
  # --kubeconfig: without it kind would edit ~/.kube/config.
  kind delete cluster --name "$DEV_CLUSTER" --kubeconfig "$DEV_KUBECONFIG"
  dev_forget_state
  rm -f "$DEV_KUBECONFIG"
  ;;
*)
  dev_die "usage: dev-cluster.sh up|delete"
  ;;
esac
