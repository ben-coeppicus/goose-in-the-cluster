// Package buildinfo carries version metadata injected at build time via
// -ldflags -X. See tool/script/build.sh and .goreleaser.yaml.
package buildinfo

// Build metadata. Defaults apply to plain `go build` / `go install`.
var (
	Version = "dev"
	Commit  = "none"
	Date    = "unknown"
)
