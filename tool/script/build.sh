#!/usr/bin/env bash
# Build one goose binary into bin/ with version metadata injected.
# Usage: tool/script/build.sh <goose|goose-operator>
set -euo pipefail

name="${1:?usage: build.sh <goose|goose-operator>}"
cd "$(dirname "$0")/../.."

version="$(git describe --tags --always --dirty 2>/dev/null || echo dev)"
commit="$(git rev-parse --short HEAD 2>/dev/null || echo none)"
date="$(date -u +%Y-%m-%dT%H:%M:%SZ)"
pkg="github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/buildinfo"

mkdir -p bin
CGO_ENABLED=0 go build -trimpath \
	-ldflags "-s -w -X ${pkg}.Version=${version} -X ${pkg}.Commit=${commit} -X ${pkg}.Date=${date}" \
	-o "bin/${name}" "./cmd/${name}"
echo "built bin/${name} (${version})"