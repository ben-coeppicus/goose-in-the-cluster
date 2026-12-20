# Example Apps Slice + Verified Hetzner Run Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Ship 9 real example-app images (+ the existing operator image) that the launch modules reference, prove each module plays and verifies on a local kind cluster, then on a real Hetzner cluster.

**Architecture:** Apps are small static Go services under `cmd/apps/<name>` + `internal/apps/<name>`, sharing `internal/platform/appkit` (logging, metrics, health, fault flags). One `Dockerfile.app` (ARG `APP`, ARG `BASE`) builds every image; `apps.yaml` is the single list of app → version → base. The chaos engine is fixed so its effects hit real objects. Verification is e2e: stage module → apply the intended fix with the kube client → assert the operator's verifier passes.

**Tech Stack:** Go 1.27, client-go / controller-runtime (already in go.mod), `log/slog`, `prometheus/client_golang` (check go.mod; add only if absent), Docker buildx, GitHub Actions, kind, Pulumi/Hetzner (existing).

**Spec:** `docs/superpowers/specs/2026-12-20-example-apps-and-hetzner-e2e-design.md`

## Global Constraints

- Image names: `ghcr.io/ben-coeppicus/<app>:<version>`; versions exactly as pinned today in `content/official/modules/*.yaml` (hello-goose 1.0.0, checkout 2.4.1, storefront 3.1.0, nightly-tidy 1.2.0, fleet-registry 2.0.1, telemetry-ingest 1.3.0, telemetry-generator 1.0.0, records-service 2.2.0, privacy-audit 1.4.0).
- Service apps listen on `:8080`, serve `GET /healthz` (200 when healthy), `GET /metrics`, log JSON via `slog` to stdout.
- Service images: `gcr.io/distroless/static-debian12:nonroot`, `CGO_ENABLED=0`. Job images (`nightly-tidy`, `telemetry-generator`) run `/bin/sh -c "<bin> ..."` in module YAML, so they use `busybox:1.37-musl` with the binary in `/usr/local/bin`.
- Resource limits in module YAML must stay satisfiable: hello-goose 64Mi, telemetry-ingest 64Mi, checkout 256Mi.
- No secrets in repo, logs or SQLite. Hetzner token only via env/keychain, never committed. `pulumi destroy` on the prod stack is off-limits.
- Hand-written Go files ≤ ~250 lines; generated files untouched. Conventional commits ending with `Co-Authored-By: Claude Sonnet 5.5 <noreply@anthropic.com>`. Commit straight to `main`; never push or tag without the owner asking.
- Real-cluster tests behind `//go:build e2e_cluster`; unit tests use httptest / fakes.

## Review Focus

- `GOOSE_SABOTAGE=true` set mid-life must make a running app fail visibly (readiness 503 + error log naming the key), not be silently ignored.
- Apps must exit promptly and cleanly on SIGTERM (rollouts, `kubectl delete pod`) with no goroutine leak.
- `/healthz` must not depend on downstream apps (a dead neighbour must not cascade-fail the readiness of a healthy app).
- Generators must be rate-bounded: `--rate=flood` must pressure ingest memory but never run unbounded or exceed the generator's own run duration.
- Re-applying staging (re-run / reset) must be idempotent with the new ConfigMaps.

---

## File Structure

- `apps.yaml` — `apps: [{name, version, base: static|shell}]`; read by Taskfile, CI, tests.
- `Dockerfile.app` — parameterized image build.
- `internal/platform/appkit/` — `server.go` (HTTP server with graceful shutdown, `/healthz`, `/metrics`), `log.go`, `fault.go` (sabotage/flag reader), `config.go` (env → struct helpers).
- `internal/apps/<name>/` + `cmd/apps/<name>/main.go` for each app.
- `internal/scenario/chaos/effects.go`, `effects_pods.go` (new) — engine fixes.
- `content/official/modules/*.yaml` — image prefix, added ConfigMaps/`envFrom`.
- `test/e2e/cluster/` (`//go:build e2e_cluster`) — per-module cluster e2e.
- `.github/workflows/images.yml`, `Taskfile.yml`, `tool/Taskfile.yml` — build/publish.

---

### Task 1: appkit + app registry

**Files:**
- Create: `internal/platform/appkit/{server,log,fault,config}.go`, `apps.yaml`, `internal/platform/appkit/appkit_test.go`
- Create: `internal/platform/appkit/registry.go` (loads `apps.yaml` via `//go:embed`-free read from path)

**Interfaces:**
- Produces:
  - `appkit.New(name, version string) *App` — `(*App).Mux() *http.ServeMux` (pre-registers `/healthz`, `/metrics`), `(*App).SetReady(bool)`, `(*App).Run(ctx context.Context, addr string) error` (graceful shutdown on ctx cancel; main wires `signal.NotifyContext(SIGTERM, SIGINT)`), `(*App).Log *slog.Logger`.
  - `appkit.Sabotage(dir string) *Fault` — `(*Fault).Active() bool`, `(*Fault).Watch(ctx)`; reads env `GOOSE_SABOTAGE` at start and the file `<dir>/GOOSE_SABOTAGE` (ConfigMap volume) every 5s.
  - `appkit.LoadRegistry(path string) ([]AppSpec, error)`; `AppSpec{Name, Version, Base string}`.
- Consumes: nothing.

- [ ] **Step 1: Write failing tests** in `appkit_test.go`: `TestHealthzReflectsReady` (503 before `SetReady(true)`, 200 after), `TestMetricsExposed` (`GET /metrics` body contains `goose_app_info{app="x",version="1"} 1`), `TestRunShutsDownOnCancel` (cancel ctx → `Run` returns nil within 2s), `TestSabotageFromEnvAndFile` (env `GOOSE_SABOTAGE=true` → Active; file containing `true` in a temp dir flips Active within one tick when tick overridden to 10ms), `TestLoadRegistry` (all 9 names/versions above, base `shell` only for `nightly-tidy`, `telemetry-generator`).
- [ ] **Step 2:** `go test ./internal/platform/appkit/...` → FAIL (undefined).
- [ ] **Step 3:** Implement the above signatures. Use `slog.NewJSONHandler`; `/metrics` via prometheus client's `promhttp` (add dep with `go get` only if missing). Write `apps.yaml` with the 9 entries.
- [ ] **Step 4:** Tests pass; `go vet ./internal/platform/appkit/...`.
- [ ] **Step 5: Commit** `feat(apps): appkit shared service kit and apps.yaml registry`.

### Task 2: Dockerfile.app, Taskfile, local build/load

**Files:** Create `Dockerfile.app`, `tool/apps.go`-free: add tasks to `Taskfile.yml` (`image:app`, `image:apps`, `image:kind-load`). Test: `internal/platform/appkit/registry_test.go::TestDockerfileBaseValues` (asserts every `base` in apps.yaml is `static` or `shell`).

**Interfaces:** Consumes `apps.yaml`. Produces: `task image:app APP=<name> [PUSH=true]` building `ghcr.io/ben-coeppicus/<name>:<version-from-apps.yaml>`; `task image:kind-load CLUSTER=<name>` loading all images (+operator) into kind.

- [ ] **Step 1:** Write `TestDockerfileBaseValues`; run (FAIL if registry lacks validation), add `Validate()` to `LoadRegistry` rejecting unknown base/empty version.
- [ ] **Step 2:** `Dockerfile.app`: build stage `golang:1.27` builds `./cmd/apps/${APP}` to `/out/app`; `FROM ${BASE_IMAGE}` where `BASE_IMAGE` is `gcr.io/distroless/static-debian12:nonroot` (static) or `busybox:1.37-musl` (shell, binary copied to `/usr/local/bin/${BIN}`; `USER 65532`). Taskfile maps base→image and reads version via a tiny `go run ./tool/appversion <name>` (add `tool/appversion/main.go`, ≤30 lines, prints version).
- [ ] **Step 3:** Verify with `task image:app APP=hello-goose` after Task 3 exists (deferred check, see Task 3 step 5).
- [ ] **Step 4: Commit** `build(apps): parameterized Dockerfile.app and image tasks`.

### Task 3: hello-goose (+ prefix rewrite)

**Files:** Create `cmd/apps/hello-goose/main.go`, `internal/apps/hello/hello.go`, `hello_test.go`. Modify all `content/official/modules/*.yaml` image refs `ghcr.io/goose-in-the-cluster/` → `ghcr.io/ben-coeppicus/` (10 places incl. capstone refs; leave capstone-only images' prefix rewritten too for consistency). Test: `content/…` validation test (existing content loader tests) must stay green; add `TestAllImageRefsUseRegistryPrefix` in `internal/feature/content` asserting no `goose-in-the-cluster/` prefix remains and every ref in the slice has an entry in `apps.yaml`.

**Interfaces:** Produces `hello.Run(ctx, args []string, out io.Writer) int` (exit code). Valid args: `--greet=world` or `--greet=goose`; anything else logs `fatal: unknown --greet value "<v>" (expected one of: world, goose)` and returns 2; valid → serves `/` greeting + `/healthz` on :8080.

- [ ] **Step 1:** Tests: `TestBadGreetExitsTwoWithClearLastLine` (args `--greet=wrld` → code 2, last stdout line contains `wrld` and `world, goose`), `TestGoodGreetServes` (httptest, `/` returns `Hello, world!`), `TestMissingArgExitsTwo`.
- [ ] **Step 2:** Run → FAIL. **Step 3:** Implement; `main.go` calls `os.Exit(hello.Run(ctx, os.Args[1:], os.Stdout))`. **Step 4:** pass.
- [ ] **Step 5:** `task image:app APP=hello-goose` builds and `docker run --rm ghcr.io/ben-coeppicus/hello-goose:1.0.0 --greet=wrld` exits 2 with the log line; `--greet=world` answers `curl`.
- [ ] **Step 6: Commit** `feat(apps): hello-goose and ghcr.io/ben-coeppicus image prefix`.

### Task 4: Chaos effects hit real objects

**Files:** Modify `internal/scenario/chaos/effects.go`; Create `effects_pods.go`; Modify `internal/scenario/chaos/chaos_test.go` (or new `effects_test.go`) using the controller-runtime fake client already used there.

**Interfaces:** Produces `(*Engine).deletePodsFor(ctx, ns, name string) (string, error)`: deletes the pod named `name` if it exists; otherwise one pod selected by label `app=<name>` (first Ready one), returns the pod name; NotFound everywhere → nil. `badConfig` additionally calls `(*Engine).restartDependents(ctx, ns, cmName string)` which sets annotation `kubectl.kubernetes.io/restartedAt=<RFC3339>` on pod templates of Deployments in `ns` whose pods reference the ConfigMap via `envFrom.configMapRef` or a `configMap` volume.

- [ ] **Step 1: Failing tests:** `TestDeletePodResolvesByAppLabel` (deployment-style pod `checkout-abc` labelled `app=checkout`, effect name `checkout` → exactly that pod deleted), `TestBadConfigRestartsDependentDeployment` (ConfigMap `telemetry-ingest` + Deployment with envFrom → ConfigMap has `GOOSE_SABOTAGE=true` and Deployment template carries `restartedAt`), `TestBadConfigMissingConfigMapIsReportedNotPanic` (returns error, no restart).
- [ ] **Step 2:** FAIL. **Step 3:** Implement. **Step 4:** `go test ./internal/scenario/...` green. **Step 5: Commit** `fix(chaos): deletePod resolves by app label, badConfig restarts dependents`.

### Task 5: Night Outage apps — checkout, storefront, nightly-tidy

**Files:** `cmd/apps/{checkout,storefront,nightly-tidy}/main.go`; `internal/apps/{checkout,storefront,tidy}/*.go` + tests. Modify `the-night-outage.yaml` (checkout gets optional `envFrom` of ConfigMap `checkout`; add ConfigMap `checkout` in `honkart` with `LOG_LEVEL: info`).

**Interfaces / behavior:**
- checkout: `POST /orders` (JSON `{sku,qty}` → 201 `{id}` in-memory store, 400 on invalid), `GET /orders/{id}`, metrics `checkout_orders_total`, `checkout_order_errors_total`; logs one JSON line per order; sabotage → `/healthz` 503 + error log `GOOSE_SABOTAGE set in config; refusing traffic`. Memory stays far below 256Mi.
- storefront: `GET /` HTML page, `GET /api/products` (static catalog); calls checkout via env `CHECKOUT_URL` (default `http://checkout.honkart.svc`) for `/api/checkout`; health independent of checkout (Review Focus). Logs errors when checkout is down (the red-herring-friendly honest signal).
- tidy (`nightly-tidy` binary name `tidy`): flags `--target`, `--mode=gentle|aggressive`, env `TIDY_MODE`/`TIDY_TARGET`/`TIDY_NAMESPACE` (default `honkart`); logs the plan; in aggressive mode attempts in-cluster delete of pods labelled `app=<target>`; on API error logs it and exits 1. `Run(ctx, args, client kubernetes.Interface, out io.Writer) int` so tests use the client-go fake.

- [ ] **Step 1:** Tests: `TestCheckoutCreatesOrder`, `TestCheckoutRejectsBadQty`, `TestCheckoutSabotageFailsReadiness`, `TestStorefrontHealthyWhenCheckoutDown`, `TestTidyGentleDeletesNothing`, `TestTidyAggressiveDeletesTargetPods` (fake clientset with 3 pods → 0 left matching label, other app untouched), `TestTidyForbiddenExitsOneAndLogs`.
- [ ] **Step 2:** FAIL. **Step 3:** Implement. **Step 4:** pass. **Step 5:** `task image:app` for all three; run checkout locally, `curl` `/orders`. **Step 6: Commit** `feat(apps): checkout, storefront and nightly-tidy`.

### Task 6: Fleet Fever apps — fleet-registry, telemetry-ingest, telemetry-generator

**Files:** `cmd/apps/{fleet-registry,telemetry-ingest,telemetry-generator}`, `internal/apps/{fleet,ingest,generator}`; modify `fleet-fever.yaml`: add ConfigMaps `telemetry-ingest` and `fleet-registry` in `featherworks` (`LOG_LEVEL: info`), `envFrom` optional on both Deployments (`optional: true`), and set `telemetry-generator` CronJob `restartPolicy`/`activeDeadlineSeconds: 300` if absent.

**Behavior:**
- fleet-registry: `GET/POST /devices`, `GET /devices/{id}`, seeded with 50 devices; metrics `fleet_devices`; sabotage → 503 health.
- telemetry-ingest: `POST /ingest` (JSON batch `{deviceId, readings[]}` → 202), keeps a bounded ring buffer sized so **sustained flood at the module's generator rate exceeds 64Mi while normal load stays under ~20Mi** (constants `ringCap`, tuned in the test below); on allocation beyond buffer cap it keeps buffering until the kernel OOM-kills (the honest "manner of death"), log lines include `buffered_bytes`; sabotage → 503 health.
- generator (`generate`): flags `--rate=low|normal|flood`, `--target=<service>`, `--duration` (default 120s, max 290s); posts batches to `http://<target>.<ns>.svc`; exits 0 at deadline. Pure `Plan(rate) (batchesPerSec, batchSize int)` function.

- [ ] **Step 1:** Tests: `TestRegistryCRUD`, `TestIngestAcceptsBatch`, `TestIngestMemoryGrowsWithFloodNotNormal` (feed `generator.Plan(flood)` volume vs `normal` through the handler in-process and assert `buffered_bytes` crosses 64Mi only for flood within the 120s plan volume; no real sleeping), `TestGeneratorPlanBounded`, `TestGeneratorStopsAtDuration` (fake clock/ctx), `TestSabotageFailsReadiness` for both services.
- [ ] **Step 2–4:** FAIL → implement → pass. **Step 5:** Build the three images. **Step 6: Commit** `feat(apps): fleet-registry, telemetry-ingest, telemetry-generator`.

### Task 7: The Audit apps — records-service, privacy-audit

**Files:** `cmd/apps/{records-service,privacy-audit}`, `internal/apps/{records,privacyaudit}`.

**Behavior:**
- records-service: reads `DB_USER`, `DB_PASSWORD` from env; `GET/POST /patients` (in-memory, 20 seeded fictional patients), `GET /patients/{id}`; logs a warning at start if the password looks weak (`honkart-was-here-2am` contained in value) **without logging the value**; runs fine as uid 10001; metrics `records_requests_total`.
- privacy-audit: `GET /audit` returns recent access events recorded by records-service (records-service posts `POST /events` to `PRIVACY_AUDIT_URL` when set; failure to deliver never fails the request); `GET /summary`; bounded buffer (1000 events).

- [ ] **Step 1:** Tests: `TestRecordsNeverLogsPassword` (capture slog output, assert no password substring), `TestRecordsServesPatients`, `TestAuditStoresAndBoundsEvents`, `TestRecordsSurvivesAuditDown`.
- [ ] **Step 2–4:** FAIL → implement → pass. **Step 5:** build images. **Step 6: Commit** `feat(apps): records-service and privacy-audit`.

### Task 8: Publish pipeline

**Files:** Create `.github/workflows/images.yml`; modify `.github/workflows/ci.yml` (add an `apps` job: `task image:apps` with `--load`, no push, on PRs) and `.goreleaser.yaml` untouched.

**Interfaces:** `images.yml` triggers on tag `v*` and `workflow_dispatch`; permissions `packages: write`; matrix generated from `apps.yaml` (a first job runs `go run ./tool/appversion --matrix` printing JSON; add that flag to `tool/appversion`); builds `linux/amd64,linux/arm64`, pushes `ghcr.io/ben-coeppicus/<name>:<version>` and `:latest`. The operator image stays published by the existing GoReleaser job.

- [ ] **Step 1:** Test `TestMatrixJSON` in `tool/appversion` (9 entries, each with name/version/base). **Step 2–4:** FAIL → implement → pass. **Step 5:** Validate workflow YAML with `actionlint` if installed, else `python -c yaml.safe_load`. **Step 6: Commit** `ci(apps): publish example-app images to ghcr.io`.

### Task 9: Local kind e2e per module

**Files:** Create `test/e2e/cluster/{main_test.go,firstday_test.go,nightoutage_test.go,fleetfever_test.go,audit_test.go}` (`//go:build e2e_cluster`), `test/Taskfile.yml` task `e2e:cluster` (creates kind cluster `goose-e2e` if absent, `kind load docker-image` for operator + 9 apps, runs `go test -tags e2e_cluster ./test/e2e/cluster/...`, deletes cluster unless `KEEP=1`).

**Flow per test (helper `stageAndVerify(t, moduleSlug)`):** deploy operator via `deploy.Deploy` (image `ghcr.io/ben-coeppicus/goose-operator:dev`, local); start a run for the module; wait for staged workloads; perform the module's intended fix with the Kubernetes client; poll the verifier until each monitoring objective is `passed`; assert debrief reachable.
- first-day: patch ConfigMap `hello-config` `STARTUP_ARG=--greet=world`, rollout restart; expect `diagnose`/`fix`/`confirm` objectives (`podRunning` on `hello-goose`) pass. (First-day's `podRunning` uses the pod name — resolve/adjust verifier to match the Deployment's pod by label if it fails here; fix in `internal/scenario/verifier/checks.go` with a test.)
- night-outage: chaos `scale-down-checkout` → scale back → `deploymentHealthy`; suspend `nightly-tidy` → `cronjobSuspended`; narrow Role `nightly-job-editor` → `rbacTightened`.
- fleet-fever: `bad-config-ingest` → pods crash-loop with the sabotage log; fix ConfigMap + restart → healthy; set limits/HPA → `resourceLimitsSet`; flood run leads to OOMKilled event (assert `lastState.terminated.reason=OOMKilled` within 6 min, tolerate skip if generator not scheduled).
- audit: create NetworkPolicy, rotate Secret `records-db`, tighten Role `records-admin` → `networkPolicyExists`, `secretRotated`, `rbacTightened`, composite `securityAudit`.

- [ ] **Step 1:** Install kind (`brew install kind`) — owner approved. **Step 2:** Write `main_test.go` helpers + first-day test; run `task test:e2e:cluster` → expect FAIL where staging/verifier mismatches exist. **Step 3:** Fix what it reveals (content, verifier, apps) with a failing unit test for each fix first. **Step 4:** Repeat for night-outage, fleet-fever, audit. **Step 5:** Full `task test:e2e:cluster` green on kind. **Step 6: Commit per module** `test(e2e): kind e2e for <module>` (+ separate `fix:` commits for discovered bugs).

### Task 10: Publish, then Hetzner e2e (owner-gated)

**Files:** Create `test/e2e/hetzner/hetzner_test.go` (`//go:build e2e_hetzner`, skipped unless `GOOSE_E2E_HETZNER=1` and `HCLOUD_TOKEN` set), `test/Taskfile.yml` task `e2e:hetzner`.

- [ ] **Step 1 (owner):** Owner says "push". I `git push origin main`, then tag (e.g. `v0.1.0`) only on their word; Actions publishes images; owner sets each package Public in the GitHub UI. Verify anonymously: `docker manifest inspect ghcr.io/ben-coeppicus/<app>:<version>` succeeds for all 10 images.
- [ ] **Step 2 (owner):** Owner provides `HCLOUD_TOKEN` (environment only). I confirm spend envelope (1 control plane + 2 workers, cx22/cpx21-class, EU location, single run) and run `hcloud` read-only listing to record the pre-run baseline of servers/volumes/networks/firewalls/SSH keys.
- [ ] **Step 3:** `go test -tags e2e_hetzner ./test/e2e/hetzner/... -run TestHetznerFullLoop -timeout 90m`: `goose session create` (provision → kubeadm → deploy operator → join) → first-day flow and one company module flow as in Task 9 against the real cluster → `goose session destroy`.
- [ ] **Step 4:** Post-run: `hcloud` listing equals the baseline (nothing left). If anything remains, destroy it (resources I created only) and report.
- [ ] **Step 5:** Record results (what ran, what failed, cost estimate) in `docs/superpowers/specs/…` follow-up note and tick the ROADMAP boxes for the delivered M2 items and M13 e2e items; commit `docs(roadmap): mark example-app slice and e2e done`.

---

## Self-review notes

- Spec coverage: apps (T3,5,6,7), layout/Dockerfile (T1,2), prefix rewrite (T3), CI publish (T8), faults (T1,4,5,6), verification e2e (T9), kind (T9), Hetzner + destroy check (T10), chaos wiring (T4), commit policy (constraints). Deferred per spec: capstone apps, Proxmox, web.
- Own calls beyond the spec: `badConfig` triggers rollout restart; `deletePod` resolves by label; busybox base for the two shell-invoked images; tidy performs a real, RBAC-limited delete; sabotage read from env and ConfigMap-volume file.
- Names consistent: `appkit.New/App/Fault`, `apps.yaml`, `AppSpec`, `deletePodsFor`, `restartDependents`.
