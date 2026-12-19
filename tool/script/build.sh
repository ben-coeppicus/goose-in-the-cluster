#!/usr/bin/env bash
# Build one goose binary into bin/ with version metadata injected.
# Usage: tool/script/build.sh <goose|goose-operator>
set -euo pipefail

name="${1:?usage: build.sh <goose|goose-operator>}"
cd "$(dirname "$0")/../.."

mkdir -p bin
CGO_ENABLED=0 go build -trimpath \
	-ldflags "$(./tool/script/ldflags.sh)" \
	-o "bin/${name}" "./cmd/${name}"
echo "built bin/${name}"