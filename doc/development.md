# Development

Status: **Scaffold** — the Go project builds, installs and is wired end to
end; game features are not implemented yet. Design decisions live in
[architecture.md](architecture.md) and [requirements.md](requirements.md).

## Prerequisites

- Go 1.27+
- [Task](https://task.dev) 3.x
- golangci-lint v2
- Node 22.17+ and pnpm 12 (web apps, embedded assets)
- GoReleaser (release builds only)

`task tool:check` verifies the toolchain.

## Everyday tasks

| Task | What it does |
|------|--------------|
| `task build` | Build `bin/goose` and `bin/goose-operator` with version metadata, and `go install` the goose CLI into GOBIN |
| `task install` | `go install` both binaries into GOBIN |
| `task test` | Go unit tests |
| `task e2e` | E2E smoke tests (build the CLI, exercise version/config) |
| `task lint` / `task fmt` | golangci-lint run / format |
| `task embed` | Build the web apps and refresh the embedded assets |
| `task api:lint` / `task api:bundle` | Redocly lint / bundle the OpenAPI spec |
| `task generate` | Regenerate API clients from the spec: Go types + client (`pkg/api`), chi server interface (`internal/feature/api`), TS types (`@goose/api`) |
| `task api:check` | Fail if committed generated code drifted from the spec |
| `task ci` | Everything CI runs for the Go side |
| `task web:*` | Web workspace tasks (see web/Taskfile.yml) |

## Layout

| Path | Responsibility |
|------|----------------|
| cmd/goose | CLI entry point (FR-1) |
| cmd/goose-operator | Operator entry point: controller-runtime manager skeleton (FR-4) |
| internal/feature/tui | Guided launcher shown by a bare `goose` on a terminal (FR-93) |
| internal/feature/cli | Cobra command layer of the goose CLI (FR-93) |
| internal/platform/ | Shared modules used across binaries: config, log, buildinfo, web |
| internal/platform/config | Viper loader: flags > GOOSE_* env > file > defaults |
| internal/platform/log | Charm log/v2 wrapper (JSON by default) |
| internal/platform/buildinfo | Version metadata injected via ldflags |
| internal/platform/web | Embedded web apps: committed placeholders, generated builds (FR-7) |
| internal/feature/api | Generated chi server interface of the operator API (implements `ServerInterface`) |
| internal/scenario, internal/feature/ | Game logic (private), organized per feature |
| pkg/ | Public extension surface (FR-54); `pkg/api` holds the generated API types + client |
| api/ | Multi-file OpenAPI 3.1 source + Redocly config + codegen configs (FR-53); see [api.md](api.md) |
| test/e2e | Build-tagged (`e2e`) smoke tests |
| tool/script | Build and embed scripts |
| deploy/ | Future deployment manifests |

Shared code used by more than one binary or feature lives under
`internal/platform/`; feature-specific code stays in its own internal
package.

## Configuration

Precedence: **flags > `GOOSE_*` environment > config file > defaults**.

- File: `$XDG_CONFIG_HOME/goose/config.yaml` (default
  `~/.config/goose/config.yaml`), override with `--config`.
- Keys today: `log.level` (debug, info, warn, error; default info) and
  `log.format` (json, text, logfmt; default json). Both binaries log JSON.
- Inspect and edit with `goose config path|list|get|set`. `set` persists to
  the file only — env and flag overrides are never written back.

## Embedded web apps

The web apps are embedded from `internal/platform/web/{player,stage,doc}/dist`
(FR-7). The real builds are **generated, not committed**: run `task embed`
(builds the web apps and copies their static output into the embed dirs).
Without it, the binaries build fine and serve the committed placeholders
(`*/placeholder/index.html`), which tell the user to run `task embed`.

- `task embed` is **required before release builds** — GoReleaser runs it as
  a before-hook, and CI runs it before building.
- Only the placeholders and a `.gitkeep` marker per dist dir are committed;
  everything else under the embed dist dirs is gitignored.
- Serving handlers arrive with the daemon (FR-5) and the operator's web
  surface (FR-4); they use `web.Player()`, `web.Stage()` and `web.Doc()`,
  which pick the real build when present and the placeholder otherwise.

## Versioning & releases

`tool/script/build.sh` and `.goreleaser.yaml` inject Version/Commit/Date
into `internal/platform/buildinfo` via ldflags. Releases are milestone-based
(FR-102): tag a milestone, then `goreleaser release` (draft by default).
GoReleaser runs `task embed` as a before-hook, so release environments need
node/pnpm and Task. `goreleaser release --snapshot --clean` produces local
cross-builds.

## CI

`.github/workflows/ci.yml` runs the API side (Redocly lint, regenerate
clients, committed-codegen drift check), the Go side (lint, unit tests,
build, e2e) and the web side (install, check, lint, test, build) on push to
main and on pull requests.