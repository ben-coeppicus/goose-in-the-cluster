#!/usr/bin/env bash
# The real goose-operator on the host, against the isolated goose-dev cluster.
#   dev-operator.sh run     foreground (Ctrl-C to stop)
#   dev-operator.sh start   background; waits until the API answers
#   dev-operator.sh stop    stop the background operator
#   dev-operator.sh reset   stop, wipe its database and the cluster play areas
set -euo pipefail
here="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
# shellcheck source=dev-lib.sh
source "$here/dev-lib.sh"
cd "$DEV_ROOT"

BIN="$DEV_DIR/bin/goose-operator"
PIDFILE="$DEV_DIR/operator.pid"
LOGFILE="$DEV_DIR/operator.log"
DB="$DEV_DIR/goose.db"

build() {
  mkdir -p "$DEV_DIR/bin"
  go build -o "$BIN" ./cmd/goose-operator
}

args() {
  echo --server-addr "$DEV_OPERATOR_ADDR" --db-path "$DB" --host-key "$DEV_HOST_KEY" \
    --metrics-bind-address "$DEV_OPERATOR_METRICS_ADDR" --health-probe-bind-address "$DEV_OPERATOR_PROBE_ADDR" \
    --log-format text
}

ready() { curl -fsS "$DEV_OPERATOR_URL/api/v1/version" >/dev/null 2>&1; }

case "${1:-run}" in
run)
  dev_guard_kubeconfig
  build
  # shellcheck disable=SC2046
  KUBECONFIG="$DEV_KUBECONFIG" exec "$BIN" $(args)
  ;;
start)
  dev_guard_kubeconfig
  if dev_pid_alive "$PIDFILE" goose-operator; then dev_log operator "already running (pid $(cat "$PIDFILE"))"; exit 0; fi
  for p in 18080 18081 18082; do dev_require_free_port "$p" "operator"; done
  build
  # shellcheck disable=SC2046
  KUBECONFIG="$DEV_KUBECONFIG" nohup "$BIN" $(args) >"$LOGFILE" 2>&1 &
  echo $! >"$PIDFILE"
  for _ in $(seq 1 600); do
    ready && { dev_log operator "up on $DEV_OPERATOR_URL (log: .dev/operator.log)"; exit 0; }
    dev_pid_alive "$PIDFILE" goose-operator || { tail -n 20 "$LOGFILE" >&2; dev_die "operator exited during start"; exit 1; }
    sleep 0.1
  done
  tail -n 20 "$LOGFILE" >&2
  dev_die "operator did not become ready within 60s"
  ;;
stop)
  dev_stop_pidfile "$PIDFILE" 15 goose-operator
  ;;
reset)
  dev_guard_kubeconfig
  dev_stop_pidfile "$PIDFILE" 15 goose-operator
  rm -f "$DB" "$DB-wal" "$DB-shm"
  # Only namespaces the operator itself labelled as play areas — never anything else.
  dev_kubectl delete namespace -l goose.dev/play-area=true --wait=true --ignore-not-found
  dev_log operator "database and play areas wiped"
  ;;
*)
  dev_die "usage: dev-operator.sh run|start|stop|reset"
  ;;
esac
