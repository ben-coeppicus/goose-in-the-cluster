#!/usr/bin/env bash
# Print the ldflags carrying goose version metadata.
# Shared by tool/script/build.sh and the go install tasks so bin/ and GOBIN
# binaries report the same version.
set -euo pipefail
cd "$(dirname "$0")/../.."

# GOOSE_VERSION overrides it, e.g. a published release tag (task install:release).
version="${GOOSE_VERSION:-$(git describe --tags --always --dirty 2>/dev/null || echo dev)}"
commit="$(git rev-parse --short HEAD 2>/dev/null || echo none)"
date="$(date -u +%Y-%m-%dT%H:%M:%SZ)"
pkg="github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/buildinfo"

printf -- "-s -w -X %s.Version=%s -X %s.Commit=%s -X %s.Date=%s" \
	"$pkg" "$version" "$pkg" "$commit" "$pkg" "$date"