#!/usr/bin/env bash
# Tests for dev-lib.sh (the kubeconfig guard and helpers). Run: task dev:test
set -uo pipefail
here="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
# shellcheck source=dev-lib.sh
source "$here/dev-lib.sh"

fail=0
tmp="$(mktemp -d)"
trap 'rm -rf "$tmp"' EXIT

kubeconfig() { # kubeconfig FILE CONTEXT... — one cluster/user per context name
  local f="$1"; shift
  {
    echo "apiVersion: v1"; echo "kind: Config"; echo "clusters:"
    for c in "$@"; do printf -- "- name: %s\n  cluster: {server: https://127.0.0.1:1}\n" "$c"; done
    echo "users:"
    for c in "$@"; do printf -- "- name: %s\n  user: {token: x}\n" "$c"; done
    echo "contexts:"
    for c in "$@"; do printf -- "- name: %s\n  context: {cluster: %s, user: %s}\n" "$c" "$c" "$c"; done
    echo "current-context: $1"
  } >"$f"
}

expect_ok() { # expect_ok NAME CMD...
  local name="$1"; shift
  if "$@" >"$tmp/out" 2>&1; then echo "ok   $name"; else echo "FAIL $name (expected success): $(cat "$tmp/out")"; fail=1; fi
}
expect_fail() { # expect_fail NAME PATTERN CMD...
  local name="$1" pat="$2"; shift 2
  if "$@" >"$tmp/out" 2>&1; then echo "FAIL $name (expected failure)"; fail=1
  elif grep -q -- "$pat" "$tmp/out"; then echo "ok   $name"
  else echo "FAIL $name (message lacks '$pat'): $(cat "$tmp/out")"; fail=1; fi
}

kubeconfig "$tmp/good" kind-goose-dev
kubeconfig "$tmp/prod" kubernetes-admin@bcp
kubeconfig "$tmp/two" kind-goose-dev kubernetes-admin@bcp
kubeconfig "$tmp/e2e" kind-goose-e2e

expect_ok   "guard accepts a lone kind-goose-dev context" dev_guard_kubeconfig "$tmp/good"
expect_fail "guard rejects a prod context, naming it"  "kubernetes-admin@bcp" dev_guard_kubeconfig "$tmp/prod"
expect_fail "guard rejects the e2e cluster"            "kind-goose-e2e"       dev_guard_kubeconfig "$tmp/e2e"
expect_fail "guard rejects a kubeconfig with two contexts" "exactly one"      dev_guard_kubeconfig "$tmp/two"
expect_fail "guard rejects a missing file"             "not found"            dev_guard_kubeconfig "$tmp/nope"

# dev_kubectl must always pin kubeconfig and context.
DEV_KUBECONFIG="$tmp/good"
expect_ok "dev_kubectl pins kubeconfig and context" bash -c \
  'source "'"$here"'/dev-lib.sh"; DEV_KUBECONFIG="'"$tmp"'/good"; kubectl() { echo "$*"; }; export -f kubectl; dev_kubectl get ns | grep -q -- "--kubeconfig '"$tmp"'/good --context kind-goose-dev"'

# Port helper: a held port is reported, a free port is not.
python3 -c 'import socket,time; s=socket.socket(); s.bind(("127.0.0.1",0)); print(s.getsockname()[1],flush=True); s.listen(); time.sleep(30)' >"$tmp/port" &
holder=$!; sleep 0.5; port="$(cat "$tmp/port")"
expect_fail "dev_require_free_port names a held port" "$port" dev_require_free_port "$port"
kill "$holder" 2>/dev/null; wait "$holder" 2>/dev/null
expect_ok   "dev_require_free_port passes once released" dev_require_free_port "$port"

# dev_stop_pidfile must take the whole process tree down (pnpm -> vite -> node).
bash -c 'sleep 61 & sleep 62 & wait' & tree=$!
echo "$tree" >"$tmp/tree.pid"; sleep 0.5
dev_stop_pidfile "$tmp/tree.pid" 3
if pgrep -f "sleep 6[12]" >/dev/null; then echo "FAIL dev_stop_pidfile left descendants running"; pkill -f "sleep 6[12]"; fail=1
else echo "ok   dev_stop_pidfile stops the whole process tree"; fi

# A stale pidfile (reboot, kill -9) may name an unrelated process: it must be
# left alone, and the pidfile dropped.
sleep 63 & other=$!
echo "$other" >"$tmp/stale.pid"
dev_stop_pidfile "$tmp/stale.pid" 2 goose-operator
if kill -0 "$other" 2>/dev/null; then echo "ok   dev_stop_pidfile leaves an unrelated process alone"; else echo "FAIL dev_stop_pidfile killed an unrelated process"; fail=1; fi
[ ! -f "$tmp/stale.pid" ] && echo "ok   stale pidfile is dropped" || { echo "FAIL stale pidfile kept"; fail=1; }
echo "$other" >"$tmp/stale2.pid"
if dev_pid_alive "$tmp/stale2.pid" goose-operator; then echo "FAIL dev_pid_alive trusted an unrelated pid"; fail=1; else echo "ok   dev_pid_alive checks the process identity"; fi
kill "$other" 2>/dev/null; wait "$other" 2>/dev/null

# Forgetting dev state (cluster deleted) wipes the database and profiles, nothing else.
d="$tmp/devdir"; mkdir -p "$d/player" "$d/host" "$d/bin"; touch "$d/goose.db" "$d/goose.db-wal" "$d/view-token" "$d/images.stamp" "$d/bin/keep"
DEV_DIR="$d" dev_forget_state
left="$(cd "$d" && find . -type f | sort | tr '\n' ' ')"
if [ "$left" = "./bin/keep " ]; then echo "ok   dev_forget_state wipes state, keeps bin/"; else echo "FAIL dev_forget_state left: $left"; fail=1; fi

# Every kind call that can write a kubeconfig must pin --kubeconfig.
if grep -nE 'kind (create|delete|export)' "$here/dev-cluster.sh" | grep -v -- '--kubeconfig' | grep -v '^[0-9]*:#' | grep -q .; then
  echo "FAIL a kind call in dev-cluster.sh lacks --kubeconfig"; fail=1
else echo "ok   every kind create/delete/export pins --kubeconfig"; fi

exit "$fail"
