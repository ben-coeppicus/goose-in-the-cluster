# Go backend completion (ROADMAP M1 + M3 + M4) — design

Approved by the owner in conversation, 2026-12-20.

## Intent
Make the Go side playable end-to-end: provision/bring a cluster → deploy the
operator → join with per-player role-scoped cluster credentials → a full
player daemon (proxy, live SSE, rejoin, local profile) → a complete `goose`
CLI (six groups + host controls). In parallel, shrink large hand-written Go
files and extract reusable helpers.

## Scope
In: ROADMAP M1, M3, M4 (Go parts), file-size refactor.
Out: M2 example apps, M5 Proxmox, M9 engine fidelity, all web work, commercial features.

## Decisions (owner)
- **Credentials:** short-lived client certs through the Kubernetes CSR API.
  Player generates the key + PKCS#10 CSR locally; `POST /cluster/credentials`
  (added to the OpenAPI spec, already generated) signs it with
  CN=`goose-<playerId>`, O=`goose:role:<roleId>`; RBAC bindings tie that
  group to the role's Role/ClusterRole. Private key never leaves the player.
- **Refactor:** split by responsibility within a package, soft cap ~250 lines
  per hand-written file; extract duplicated helpers into `internal/platform/*`.
  Generated files untouched. Behaviour unchanged, tests stay green.
- **Testing:** fakes only (client-go fake clientset, controller-runtime fake
  client, httptest). Real-cluster tests behind `//go:build e2e_cluster`.

## Shared package contracts (so workstreams compose)
- `internal/platform/kube` — `RestConfig(kubeconfigPath, kubeContext string)`,
  `NewClient(cfg)`, `ApplyYAML`, `DeleteYAML`, `WaitDeploymentReady`,
  `PortForward`. Owner: deploy workstream.
- `internal/feature/deploy` — embedded operator manifests; `Deploy`, `Inspect`,
  `Undeploy`, `Tunnel` (port-forward → operator URL). Owner: deploy workstream.
- `internal/feature/doctor` — `Run(ctx, Target) Report` readiness checks.
- `internal/feature/access` — operator-side CSR issuance + role RBAC bindings.
- `internal/platform/opclient` — authenticated wrapper over generated
  `pkg/api` client (bearer token, SSE subscribe with Last-Event-ID). Owner: daemon workstream.
- `internal/platform/cliui` — Lip Gloss styles, tables, prompts, spinners. Owner: CLI workstream.
- daemon declares small interfaces (`OperatorDeployer`, `ReadinessChecker`)
  that deploy/doctor satisfy; wiring happens in `internal/feature/cli`.

## Anti-goals
No hand-rolled replacements for libraries (client-go, controller-runtime,
Cobra/Viper, Charm). No secrets in SQLite or logs. `/local/*` stays refused
by the operator.
