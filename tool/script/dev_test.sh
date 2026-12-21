#!/usr/bin/env bash
# Tests for dev.sh's up-front checks. Run: task dev:test
set -uo pipefail
here="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
fail=0
tmp="$(mktemp -d)"; trap 'rm -rf "$tmp"; kill "${holder:-0}" 2>/dev/null' EXIT

if bash "$here/dev.sh" check-ports >"$tmp/out" 2>&1; then echo "ok   check-ports passes when every dev port is free"
else echo "FAIL check-ports on free ports: $(cat "$tmp/out")"; fail=1; fi

python3 -c 'import socket,time; s=socket.socket(); s.setsockopt(socket.SOL_SOCKET, socket.SO_REUSEADDR, 1); s.bind(("127.0.0.1",18080)); s.listen(); time.sleep(30)' &
holder=$!; sleep 0.5
if bash "$here/dev.sh" check-ports >"$tmp/out" 2>&1; then echo "FAIL check-ports should fail while 18080 is held"; fail=1
elif grep -q 18080 "$tmp/out"; then echo "ok   check-ports names the held port (18080)"
else echo "FAIL check-ports message lacks the port: $(cat "$tmp/out")"; fail=1; fi

if bash "$here/dev.sh" scenario nope >"$tmp/out" 2>&1; then echo "FAIL unknown scenario accepted"; fail=1
elif grep -q "mid-run" "$tmp/out"; then echo "ok   unknown scenario lists the valid names"
else echo "FAIL unknown scenario message: $(cat "$tmp/out")"; fail=1; fi
exit "$fail"
