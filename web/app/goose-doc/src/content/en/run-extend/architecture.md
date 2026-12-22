---
title: How goose is built
summary: For contributors. The CLI, operator and background process, the three embedded web apps, the OpenAPI spec, pkg/ versus internal/, and how to build from source.
order: 7
---

This page is a tour for people who want to read or change the code. If you only want to play, you can skip it with a clear conscience.

## The moving parts

```text
your machine                              the play cluster
------------                              ----------------
goose (CLI)  ---- deploys ------------->  goose-operator
goose daemon <--- API + live events ----  (the game, the API, /stage, /doc)
  `- goose-player on localhost
```

- **The goose CLI** (`cmd/goose`) is the entry point: Cobra commands, Viper configuration, and a Charm v2 guided launcher for a bare `goose` on a terminal.
- **The goose-operator** (`cmd/goose-operator`) runs in the cluster and holds the actual game: story engine, chaos director, verification against real cluster state, scoring, staging and the session itself. It stores state in SQLite.
- **The background process** (the daemon) runs on a player's machine. It proxies the operator's API one to one, adds the player's token from the keychain, follows the live event stream, owns the local-bound profile and serves goose-player on localhost. Local-only endpoints live under `/local`.
- **Provisioning** uses Pulumi directly inside the CLI (Hetzner provider, Ubuntu VMs, kubeadm). Cluster access uses client-go.

## The three web apps

| App | Served by | Notes |
| --- | --- | --- |
| goose-player | The daemon, on localhost | Personal, guided view of the current moment. Static SPA. |
| goose-stage | The operator at `/stage` | Read-only, story-forward big-screen view. |
| goose-doc | The operator at `/doc` | This site. Prerendered, with localized URLs. |

All three are SvelteKit apps with TypeScript and daisyUI, built as static sites and embedded into the Go binaries (`internal/platform/web`). The geese themselves are a code-defined 2D SVG rig in the `motion-grafik` package, not image files.

The real builds are generated, not committed. Without `task embed`, the binaries build fine and serve a small placeholder page that tells you to run it.

## The API

The HTTP API is an **OpenAPI 3.1** spec under `api/`: a root document, per-area path files and shared schemas, bundled into one artifact by Redocly. Go types and client (`pkg/api`), the chi server interface for the operator, and the TypeScript client for the web apps are all generated from it, committed, and checked for drift in CI. Live events are a single server-sent-event stream. See [Extending goose](/run-extend/extending).

## Repository layout

| Path | What lives there |
| --- | --- |
| `api/` | OpenAPI source files, Redocly and codegen config |
| `cmd/` | Entry points: `goose` and `goose-operator` |
| `internal/` | Private game logic and platform code. Never imported from outside. |
| `pkg/` | The public extension surface: stable and versioned |
| `web/` | The pnpm workspace with the three apps and shared packages |
| `content/` | Official modules, companies, roles, badges, chaos packs, scoring variants, skins and campaigns |
| `test/` | End-to-end tests |

### pkg/ versus internal/

`pkg/` is the contract with the outside world. Anything an extension author could need lives there, under semantic versioning with backward compatibility. `internal/` is private and free to change. Where the OpenAPI schemas and `pkg/` types overlap, they are kept in sync.

### The content repository layout

Official content lives in `content/official`, one YAML document per file, grouped into `modules`, `companies`, `roles`, `badges`, `chaos`, `scoring`, `skins` and `campaigns`. Each document carries a `kind`. The loader walks a directory recursively, so a community repository can organize its files however it likes. See [Authoring modules](/run-extend/authoring).

## Build from source

You need Go 1.27+, [Task](https://task.dev) 3.x, and Node 22.17+ with pnpm. `task tool:check` verifies the toolchain.

```bash
git clone https://github.com/ben-coeppicus/goose-in-the-cluster
cd goose-in-the-cluster
task build        # bin/goose and bin/goose-operator, and installs goose into GOBIN
task embed        # build the web apps and embed them (needed for the real web UIs)
task test         # Go unit tests
task ci           # everything CI runs for the Go side
```

Other handy tasks: `task lint`, `task fmt`, `task generate` (regenerate API clients after editing the spec), `task api:check` and `task web:*` for the web workspace.

### Web workspace

From `web/`:

```bash
pnpm install
pnpm dev       # all three apps in parallel (player 5173, stage 5174, doc 5175)
pnpm check
pnpm test
```

### Run the whole game locally

`task dev` runs the real operator, two daemons and the web apps against a throwaway kind cluster called `goose-dev`, so nothing is faked. It needs Docker, kind, kubectl, Task, Go and pnpm. Your own `~/.kube/config` is never touched. `task dev SCENARIO=incident` seeds a known situation; the scenarios are `lobby`, `mid-run`, `incident`, `gathering` and `debrief`.

## Principles

Official SDKs and existing libraries first: client-go, Pulumi, Cobra and Viper, Charm v2, SvelteKit and daisyUI. The project does not hand-roll what a maintained library already does.

:::note[Status]
`doc/development.md` still describes the repository as a scaffold with two config keys. The code has moved on: the CLI has all its command groups and the operator implements the full API. Trust the code and `--help`.
:::

New to the repository? [CONTRIBUTING.md](https://github.com/ben-coeppicus/goose-in-the-cluster/blob/main/CONTRIBUTING.md) lists the conventions: Conventional Commits, focused pull requests, green CI.
