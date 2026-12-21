#!/usr/bin/env bash
# Shared helpers for the local dev environment (`task dev`). Source, don't run.
#
# SAFETY: every cluster call in the dev scripts goes through dev_kubectl, which
# pins an isolated kubeconfig (.dev/kubeconfig) and the kind-goose-dev context.
# The user's own kubeconfig (which may hold production contexts) is never read
# or written.

DEV_ROOT="${DEV_ROOT:-$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)}"
DEV_DIR="${DEV_DIR:-$DEV_ROOT/.dev}"
DEV_CLUSTER="goose-dev"
DEV_CONTEXT="kind-goose-dev"
DEV_KUBECONFIG="${DEV_KUBECONFIG:-$DEV_DIR/kubeconfig}"
DEV_HOST_KEY="devhost"
# High ports on purpose: 8080/7777 are routinely taken (Docker, a real goose daemon).
DEV_OPERATOR_ADDR="127.0.0.1:18080"
DEV_OPERATOR_METRICS_ADDR="127.0.0.1:18082"
DEV_OPERATOR_PROBE_ADDR="127.0.0.1:18081"
DEV_PLAYER_ADDR="127.0.0.1:17777"
DEV_HOST_ADDR="127.0.0.1:17778"
DEV_OPERATOR_URL="http://$DEV_OPERATOR_ADDR"

dev_log() { # dev_log PREFIX MESSAGE...
  local p="$1"; shift
  printf '[%s] %s\n' "$p" "$*"
}

dev_die() { echo "dev: $*" >&2; return 1; }

dev_require_tools() {
  local t missing=()
  for t in "$@"; do command -v "$t" >/dev/null 2>&1 || missing+=("$t"); done
  [ "${#missing[@]}" -eq 0 ] || dev_die "missing required tools: ${missing[*]}"
}

# dev_guard_kubeconfig [FILE] — abort unless FILE (default .dev/kubeconfig) holds
# exactly one context and it is kind-goose-dev.
dev_guard_kubeconfig() {
  local f="${1:-$DEV_KUBECONFIG}" ctxs n
  [ -f "$f" ] || { dev_die "kubeconfig $f not found (run: task dev:cluster)"; return 1; }
  ctxs="$(kubectl --kubeconfig "$f" config get-contexts -o name 2>/dev/null)" ||
    { dev_die "cannot read kubeconfig $f"; return 1; }
  n="$(printf '%s\n' "$ctxs" | grep -c .)"
  if [ "$n" -ne 1 ]; then
    dev_die "kubeconfig $f must hold exactly one context ($DEV_CONTEXT), found $n: $(printf '%s' "$ctxs" | tr '\n' ' ')"
    return 1
  fi
  if [ "$ctxs" != "$DEV_CONTEXT" ]; then
    dev_die "refusing to use context '$ctxs': the dev environment only ever touches $DEV_CONTEXT"
    return 1
  fi
}

# dev_kubectl ARGS... — kubectl pinned to the dev cluster.
dev_kubectl() {
  kubectl --kubeconfig "$DEV_KUBECONFIG" --context "$DEV_CONTEXT" "$@"
}

# dev_port_in_use PORT — true when something listens on 127.0.0.1:PORT.
dev_port_in_use() {
  (exec 3<>"/dev/tcp/127.0.0.1/$1") >/dev/null 2>&1
}

# dev_require_free_port PORT [WHAT] — fail naming the port when it is taken.
dev_require_free_port() {
  if dev_port_in_use "$1"; then
    dev_die "port $1 is already in use${2:+ ($2)} — stop what holds it (try: task dev:stop)"
    return 1
  fi
}

# dev_pid_is PID PATTERN — the process exists and its command line matches.
# A pidfile can outlive its process (reboot, kill -9) and the number then names
# somebody else's process; never act on a PID without this check.
dev_pid_is() {
  [ -n "${2:-}" ] || return 0
  ps -o command= -p "$1" 2>/dev/null | grep -q -- "$2"
}

dev_pid_alive() { # dev_pid_alive PIDFILE [PATTERN]
  [ -f "$1" ] && kill -0 "$(cat "$1")" 2>/dev/null && dev_pid_is "$(cat "$1")" "${2:-}"
}

# dev_forget_state — wipe the operator database, profiles and tokens. Needed when
# the cluster is deleted: the state would otherwise describe a world that is gone.
dev_forget_state() {
  rm -rf "$DEV_DIR/player" "$DEV_DIR/host"
  rm -f "$DEV_DIR"/goose.db "$DEV_DIR"/goose.db-* "$DEV_DIR/view-token" "$DEV_DIR/images.stamp" \
    "$DEV_DIR/operator.pid" "$DEV_DIR/web.pid"
}

# dev_descendants PID — every descendant PID, children first.
dev_descendants() {
  local c
  for c in $(pgrep -P "$1" 2>/dev/null || true); do
    dev_descendants "$c"
    echo "$c"
  done
}

# dev_stop_pidfile PIDFILE [SECONDS] [PATTERN] — TERM the recorded process and
# everything it spawned (pnpm -> vite -> node would otherwise outlive it), wait,
# then KILL. Only ever the PIDs the dev scripts recorded themselves, and only
# while the command line still matches PATTERN (a stale pidfile is just dropped).
dev_stop_pidfile() {
  local f="$1" wait="${2:-10}" pat="${3:-}" pid i all
  [ -f "$f" ] || return 0
  pid="$(cat "$f")"
  if kill -0 "$pid" 2>/dev/null && dev_pid_is "$pid" "$pat"; then
    all="$(dev_descendants "$pid") $pid"
    # shellcheck disable=SC2086
    kill $all 2>/dev/null || true
    for ((i = 0; i < wait * 10; i++)); do
      # shellcheck disable=SC2086
      kill -0 $pid 2>/dev/null || break
      sleep 0.1
    done
    for p in $all; do kill -0 "$p" 2>/dev/null && kill -9 "$p" 2>/dev/null || true; done
  fi
  rm -f "$f"
}
