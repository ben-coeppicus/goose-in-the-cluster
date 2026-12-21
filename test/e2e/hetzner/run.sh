#!/usr/bin/env bash
# Real-cluster smoke on Hetzner: provision 1 control plane + 2 workers, deploy the
# published operator image, play First Day on the Job through the in-cluster
# operator, then destroy and verify the project is back to its baseline.
# Costs a few cents. Needs: hcloud, kubectl, curl, python3, and HETZNER_API_TOKEN
# in ./.env (or the environment). Never writes the token anywhere but an isolated,
# throwaway goose keychain.
set -euo pipefail
cd "$(dirname "$0")/../../.."
[ -f .env ] && set -a && . ./.env && set +a
: "${HETZNER_API_TOKEN:?set HETZNER_API_TOKEN (e.g. in .env)}"
export HCLOUD_TOKEN="$HETZNER_API_TOKEN"
VERSION="${GOOSE_OPERATOR_VERSION:-0.0.1}"
WORK="$(mktemp -d)"; trap 'rm -rf "$WORK"' EXIT
GOOSE="$WORK/goose"; go build -o "$GOOSE" ./cmd/goose
# keep the real Go caches: overriding HOME would re-download (and leave read-only) modules
export GOPATH="$(go env GOPATH)" GOMODCACHE="$(go env GOMODCACHE)" GOCACHE="$(go env GOCACHE)"
export GOOSE_KEYCHAIN=file HOME="$WORK/home" XDG_CONFIG_HOME="$WORK/home/cfg" XDG_DATA_HOME="$WORK/home/data"
mkdir -p "$HOME"
list() { for r in server network firewall ssh-key volume primary-ip; do echo "== $r"; hcloud "$r" list -o noheader -o columns=id; done; }
list > "$WORK/baseline.txt"
printf %s "$HETZNER_API_TOKEN" | "$GOOSE" config set-token hetzner
JOB=""
cleanup() { [ -n "$JOB" ] && "$GOOSE" session destroy "$JOB" -y || true; list > "$WORK/after.txt"; diff "$WORK/baseline.txt" "$WORK/after.txt" && echo "baseline restored"; }
trap 'cleanup; chmod -R u+w "$WORK" 2>/dev/null; rm -rf "$WORK"' EXIT
"$GOOSE" session create --provider hetzner --nodes 3 --size "${GOOSE_HZ_SIZE:-cx23}" --region "${GOOSE_HZ_REGION:-fsn1}" \
  --metrics no --name e2e-hz --image "ghcr.io/ben-coeppicus/goose-operator:$VERSION" -y --log-format text | tee "$WORK/create.log"
KC="$(ls -t "$HOME"/data/goose/kubeconfigs/*.yaml | head -1)"; JOB="$(basename "$KC" .yaml)"; export KUBECONFIG="$KC"
kubectl get nodes -o wide
kubectl run nettest --image=busybox:1.36 --restart=Never --rm -i --command -- nslookup kubernetes.default.svc.cluster.local
GOOSE_E2E_CONTEXT="$(kubectl config current-context)" go test -tags e2e_cluster -count=1 -timeout 40m ./test/e2e/cluster/...
echo "hetzner e2e passed"
