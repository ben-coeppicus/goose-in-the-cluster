# Example apps vertical slice + verified Hetzner run — design

Status: awaiting owner approval (2026-12-20). Decisions below are the owner's
unless marked **[my call]**.

## Intent and why
M1/M3/M4/M9 are done, but a real cluster has nothing for players to fix: every
module references `ghcr.io/.../<app>` images that do not exist. Goal: a player
can `goose session create` on Hetzner, play the launch modules against real
workloads, and objectives verify against real signals (FR-58/103/104). Proven
by an actual Hetzner run.

## Scope (ROADMAP: thin slice of M2, plus M13 e2e, M15 publish bits)
In — 10 images, 4 modules:
- onboarding: `hello-goose` (crash-loops on bad ConfigMap startup arg)
- The Night Outage: `checkout` (keeps dying), `storefront`, `nightly-tidy`
  (legit + tampered/rogue forms)
- Fleet Fever: `fleet-registry`, `telemetry-ingest`, `telemetry-generator`
- The Audit: `records-service`, `privacy-audit`

Plus: image publishing (operator + apps), local kind e2e, opt-in Hetzner e2e,
chaos-pack wiring to real incidents, objectives verifying real signals.

## Non-goals / anti-goals
- GaggleCorp capstone apps (retail-core, logistics-api, finance-ledger,
  media-stream, log-shipper, nightly-reconcile), cart/payments/search,
  billing/scheduling/patient-portal, factory-dashboard, ota-updater: deferred.
- Proxmox (M5), web apps, localization, a11y, playtests, recordings.
- Anti-goal: apps that merely serve /healthz; they must emit real logs,
  metrics and failure modes the modules' objectives read.
- No long-lived secrets in the session; no pushing without being asked.

## Approaches considered
1. **Behavior-faithful small Go services, one parameterized Dockerfile
   (chosen).** Each app: HTTP API, `/healthz`, structured logs, Prometheus
   metrics, in-memory/SQLite model, scripted failure modes driven by
   env/ConfigMap. Built as static distroless non-root images.
2. Thin stubs: rejected, weak signals.
3. Fuller domain apps with inter-service calls and persistence: rejected for
   this slice, 2-3x effort; can deepen later.

## Design
- Layout: `cmd/apps/<name>/main.go` entrypoints, shared code in
  `internal/apps/<name>` and `internal/platform/appkit` (**[my call]**:
  logging, metrics, health, config-from-env, fault injection helpers).
  Reuse existing platform helpers; no hand-rolled replacements.
- One `Dockerfile.app` with `ARG APP`; image tag = the version the content
  already pins (e.g. `checkout:2.4.1`) via a small app-manifest file
  (**[my call]**: `apps.yaml` mapping name -> version) that CI and Taskfile read.
- Registry: `ghcr.io/ben-coeppicus/<app>` (matches the operator's existing
  `ghcr.io/ben-coeppicus/goose-operator`). The 10 content references and any
  operator manifests are rewritten to that prefix; the prefix lives in one
  constant/place.
- Publishing: CI workflow on tag builds a matrix (operator + 10 apps) with the
  built-in `GITHUB_TOKEN` (`packages: write`), multi-arch. After first publish
  the owner sets each package to Public in the GitHub UI (no API exists), so
  nodes pull anonymously.
- Faults: each module's scripted problem is a real app behavior (e.g.
  hello-goose exits with a clear last log line on a bad `STARTUP_ARG`;
  checkout OOMs / fails readiness under its limits; nightly-tidy tampered
  form deletes what it should not). Chaos packs reference real resources.
- Verification: each module's objectives are exercised against a live cluster
  by an e2e that applies staging, performs the intended fix with kubectl, and
  asserts the operator marks the objective verified.
- Tests: unit tests per app with httptest; fakes for client-go/controller-runtime
  as before; real-cluster tests behind `//go:build e2e_cluster`.
- Local e2e: `kind` via Homebrew (owner approved). Flow: operator image loaded
  into kind -> `goose operator deploy` -> staging -> fix -> verify -> debrief.
- Hetzner e2e (opt-in, funded): 1 control plane + 2 workers, small
  cx22/cpx21-class in an EU location, one run, a few hours at most, then
  `session destroy`; destroy and leftover-resource check are part of the test.
  Hetzner token is supplied by the owner at that point; never written to disk
  in the repo or logged. `pulumi destroy` on the prod stack stays off-limits.
- Git: commit straight to `main` in conventional-commit style, tests green per
  commit. Pushing (and the tag that triggers publishing) happens only when the
  owner says so.

## Order of work
1. appkit + hello-goose + image build + content prefix rewrite
2. Night Outage apps, then Fleet Fever, then The Audit (each with unit tests)
3. CI/release matrix, Taskfile targets
4. kind e2e per module; fix whatever it reveals
5. Owner pushes tag, flips packages public, provides Hetzner token
6. Hetzner run end to end, then destroy and confirm nothing is left

## Left to the builder
Exact endpoints and metric names per app, generator rates, log formats,
resource limits (kept consistent with the existing module YAML).
