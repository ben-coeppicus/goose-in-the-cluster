#!/usr/bin/env bash
# Build the three web apps and refresh the embedded assets (FR-7).
# Required before release builds: the real assets under
# internal/platform/web/*/dist are generated, not committed. Without them
# the binaries serve the committed placeholders.
set -euo pipefail
cd "$(dirname "$0")/../.."

task web:install
task web:build

for app in player stage doc; do
	src="web/app/goose-${app}/build"
	dst="internal/platform/web/${app}/dist"
	if [[ ! -f "${src}/index.html" ]]; then
		echo "missing build output: ${src}/index.html" >&2
		exit 1
	fi
	rm -rf "${dst}"
	mkdir -p "${dst}"
	cp -R "${src}/." "${dst}/"
	# Keep the tracked marker alive so the directory survives a fresh clone.
	touch "${dst}/.gitkeep"
	echo "embedded goose-${app} -> ${dst}"
done