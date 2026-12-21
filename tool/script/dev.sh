#!/usr/bin/env bash
# The local dev environment: kind cluster + real operator + two real daemons +
# the Vite apps. See doc/development.md.
#
#   dev.sh up [SCENARIO]      everything, in the foreground (Ctrl-C stops it all)
#   dev.sh scenario NAME      clean slate: reset operator, rejoin daemons, seed NAME
#   dev.sh stop               stop whatever a previous run left behind
#   dev.sh check-ports        fail naming the first port that is taken
set -euo pipefail
here="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
# shellcheck source=dev-lib.sh
source "$here/dev-lib.sh"
cd "$DEV_ROOT"

PLAYER_ADDR="$DEV_PLAYER_ADDR"
HOST_ADDR="$DEV_HOST_ADDR"
BIN="$DEV_DIR/bin"
WEB_PID="$DEV_DIR/web.pid"
SCENARIOS="lobby mid-run incident gathering debrief"
PORTS="18080 18081 18082 17777 17778 5173 5174 5175"

check_ports() {
  local p
  for p in $PORTS; do dev_require_free_port "$p" || return 1; done
}

build_tools() {
  mkdir -p "$BIN"
  go build -o "$BIN/goose" ./cmd/goose
  go build -o "$BIN/devscenario" ./tool/devscenario
}

scn() { "$BIN/devscenario" --operator "$DEV_OPERATOR_URL" --host-key "$DEV_HOST_KEY" "$@"; }

# goose_as ROLE ARGS... — the goose CLI against one role's isolated daemon/profile.
goose_as() {
  local role="$1"; shift
  local addr="$PLAYER_ADDR"; [ "$role" = host ] && addr="$HOST_ADDR"
  mkdir -p "$DEV_DIR/$role/config" "$DEV_DIR/$role/data"
  GOOSE_DAEMON_ADDR="$addr" XDG_CONFIG_HOME="$DEV_DIR/$role/config" XDG_DATA_HOME="$DEV_DIR/$role/data" \
    "$BIN/goose" "$@"
}

stop_daemons() {
  local r
  for r in player host; do goose_as "$r" daemon stop >/dev/null 2>&1 || true; done
}

join_daemons() {
  local code
  code="$(scn code)"
  dev_log daemons "joining session $code (player 'Dev' on $PLAYER_ADDR, host on $HOST_ADDR)"
  goose_as player session join "$code" --operator-url "$DEV_OPERATOR_URL" --name Dev >/dev/null
  goose_as host session join --host-key "$DEV_HOST_KEY" --operator-url "$DEV_OPERATOR_URL" --kubeconfig "$DEV_KUBECONFIG" >/dev/null
}

mint_token() { scn token --out "$DEV_DIR/view-token" >/dev/null; }

# fresh_scenario NAME — the clean-slate flow every scenario switch goes through.
fresh_scenario() {
  local name="$1"
  case " $SCENARIOS " in *" $name "*) ;; *) dev_die "unknown scenario '$name' (valid: $SCENARIOS)"; return 1;; esac
  stop_daemons
  bash "$here/dev-operator.sh" reset
  # Wiped daemons would resume a session that no longer exists.
  rm -rf "$DEV_DIR/player" "$DEV_DIR/host"
  bash "$here/dev-operator.sh" start
  join_daemons
  mint_token
  scn seed "$name"
}

cleanup() {
  trap - EXIT INT TERM
  echo
  dev_log dev "stopping…"
  dev_stop_pidfile "$WEB_PID" 10 pnpm
  stop_daemons
  bash "$here/dev-operator.sh" stop
  dev_log dev "stopped (the goose-dev cluster keeps running: task dev:cluster:delete removes it)"
}

cmd="${1:-up}"
case "$cmd" in
check-ports)
  check_ports
  ;;
stop)
  dev_stop_pidfile "$WEB_PID" 10 pnpm
  [ -x "$BIN/goose" ] && stop_daemons
  bash "$here/dev-operator.sh" stop
  ;;
scenario)
  [ -n "${2:-}" ] || { dev_die "usage: dev.sh scenario NAME ($SCENARIOS)"; exit 1; }
  build_tools
  fresh_scenario "$2"
  ;;
up)
  scenario="${2:-}"
  dev_require_tools go pnpm kind docker kubectl task curl
  check_ports
  bash "$here/dev-cluster.sh" up
  build_tools
  trap cleanup EXIT INT TERM
  if [ -n "$scenario" ] || [ ! -f "$DEV_DIR/goose.db" ]; then
    fresh_scenario "${scenario:-mid-run}"
  else
    bash "$here/dev-operator.sh" start
    join_daemons
    mint_token
  fi
  dev_log web "starting the Vite apps: player http://localhost:5173  stage http://localhost:5174  doc http://localhost:5175"
  (cd web && exec pnpm dev) &
  echo $! >"$WEB_PID"
  wait "$(cat "$WEB_PID")" || true
  ;;
*)
  dev_die "usage: dev.sh up [SCENARIO] | scenario NAME | stop | check-ports"
  exit 1
  ;;
esac
