---
name: goose-tui
description: Use when adding, changing or reviewing anything in the goose guided TUI launcher (internal/feature/tui, internal/feature/cli/tui_backend.go, launch.go) — new screens, flows, forms, backend actions, or a new wish that touches what bare `goose` does in a terminal. Encodes the architecture, look-and-feel, safeguards and test rules the launcher was built to.
---

# goose TUI conventions

Bare `goose` in a terminal opens a centered Charm dialog (Bubble Tea v2 + huh v2 + bubbles v2 + lipgloss v2) that discovers what exists and guides the player to a running module. The user likes it as is: **extend it in its own style; do not redesign it.** Specs live in `docs/superpowers/` (gitignored, local only — never `git add` them).

## Architecture (keep these boundaries)

- `internal/feature/tui` is the UI only. It talks to the world **only through `tui.Backend`** (`backend.go`). It never imports `cli`, the daemon, deploy, provisioning or the keychain.
- `internal/feature/cli/tui_backend.go` implements `Backend` by reusing command code (`previewCluster`, `provisionConfirmed`, `bootstrapSession`, `joinAsPlayer`, `runStartRequest`, …). Need new behavior? Refactor the command to expose a reusable function (behavior-preserving, with a test), then call it from the backend. Never duplicate command logic in the TUI.
- **One program, one model** (`app.go`): a state machine of screens. A screen is a pointer implementing `Init() tea.Cmd; Update(tea.Msg) (screen, tea.Cmd); View() string; Title() string`. Returning a *different* screen from `Update` is navigation; the model then runs its `Init`. Returning the receiver is "stay".
- Screens: `formScreen` (huh form + intro text, `onDone`/`onBack`), `progressScreen` (long op off the UI loop, spinner, log tail), `objectsScreen` (scrollable viewport), `hostKeyScreen`, `errScreen`, player status, summary. Prefer composing these over new bespoke screens. A flow is a `flow_*.go` file wiring screens together with closures; `toSummary` returns `newDiscoverScreen(e)` so the summary **re-discovers** on every return.
- A screen running a long operation implements `Busy() bool` so ctrl+c belongs to it, not to the program.
- Long operations run via `progressScreen` with a `Backend` call that takes `ctx` and an `io.Writer` for progress. Never block `Update`.
- Backend deps are opened **per action / lazily** (`withDeps`, `provDeps`) so merely launching never touches the keychain. Anything with state across steps (e.g. the provisioning confirmation token, which lives in the issuing service's memory) must share one dependency set from preview to create.

## Launch gate

`rootAction` (`launch.go`): TUI only when **no args** and **both stdin and stdout are TTYs**. Otherwise print help exactly as before. Pipes, CI, scripts, `goose <anything>` must be unchanged — and a broken config must never block bare `goose` (help on a pipe, launcher on a terminal; `PersistentPreRunE` treats root like `config`). Add a `launch_test.go` case for any change here.

## Look and feel

- Palette and styles only from `theme.go` (`colAccent #F5A623`, `stTitle`, `stMuted`, `stOK/stWarn/stErr`, `stLabel`, `formTheme`); it mirrors `internal/platform/cliui`. No ad-hoc colors.
- Everything renders inside `dialog()` (rounded accent border, title, body, one muted help line), centered with `lipgloss.Place`. Content width via `innerWidth` (max `maxInner` = 68).
- Alt screen, `tea.NewView`. Keys: Enter confirms, Esc goes back/home, ctrl+c quits (or cancels on a busy screen), ↑/↓ and `/` filter come from huh.
- Copy: plain, short, second person; say what will happen and what it costs. Failure screens say what exists now and give **recovery commands each on their own line** (copy/paste safe, never wrapped mid-command).
- Minimum terminal is **80×24** (`minWidth/minHeight`); smaller shows "terminal too small". Every screen must fit it: cap lists (`… and N more`), use `clip`/`trunc`, split big forms into several `huh.NewGroup`s, set `.Height(n)` on selects, use a `viewport` for long content. Never let an input fall off the bottom.

## Safeguards — never weaken, never move into the TUI only

Each lives in the **backend/command layer** and is also reflected in the UI:
- **FR-52 metrics yes/no has no default.** huh preselects the first option, so use the "— choose —" sentinel plus a validator; backend refuses `!MetricsChosen`.
- **Cost preview + explicit confirm (default No)** before provisioning; the token from the preview is what create redeems.
- **BYO needs the typed phrase `disposable`**; `DeployBYO` re-checks it (`BYOTarget.Acknowledgement`). The full object list (namespace/context/server, scrollable) is shown before the phrase.
- **Host key is shown once**: a select ("I saved the host key") that a stray `y` can't satisfy, one ctrl+c only warns, and it comes **before** any error screen. Never write it to the progress log or any file.
- Secrets masked (`huh.EchoModePassword`), never logged or echoed.
- Cancelling provisioning is two-step (ctrl+c asks, again cancels, a third force-quits) and says plainly that requested servers may still exist.

## Adding a feature (checklist)

1. Does it need new data/actions? Add a method to `Backend` (+ types in `backend.go`), implement it in `tui_backend.go` reusing command code, add a backend test with a **real** service/fake runner where state crosses steps (a shared fake once hid a real bug).
2. Add the screen(s)/flow in `internal/feature/tui` using existing screen types; wire it from `nextSteps` (`options.go`) or an existing flow.
3. TDD: write the failing test first, watch it fail, then implement.
4. Tests (`harness_test.go`, `fake_test.go`): drive the model with `newHarness(t, &fakeBackend{...})`, `h.enter()/down()/typeText()/esc()/ctrlC()`, `h.drain(d)` to let async work finish, `h.mustContain/mustNotContain`. Add the flow to a `fit_test.go` walk with `fitHarness` so it is checked at 80×24 (`assertFits` fails on any overflow). Remember `huh.Confirm` advances on `y`.
5. If it can lose data, spend money, or touch a cluster: add the safeguard to the backend first, then the UI step, and a test that the backend refuses without it.
6. Run: `go build ./...`, `GOOS=windows go build ./cmd/goose`, `go vet ./internal/... ./cmd/...`, `go test -race ./internal/feature/...`, `golangci-lint run ./internal/feature/tui/... ./internal/feature/cli/...` (0 issues).
7. Smoke it for real: build the binary, run it under a pty with an isolated `HOME` (a terminal that answers OSC-11/CPR queries, or the first frame takes seconds). Also check non-TTY: `goose </dev/null` prints help.
8. Reinstall to see it yourself: the `goose` on PATH is `~/go/bin/goose` and goes stale — `task install` for UI work. **Creating a real cluster needs a published version** (operator image `ghcr.io/ben-coeppicus/goose-operator:<version>` must exist; `dev` and git-describe versions are refused by `PreviewCluster`): use `task install:release` (RELEASE=0.0.1 by default the latest tag).

## Known gaps (don't "fix" silently; they are tracked decisions)

Esc discards the whole flow (no per-step back); real cancellation of an in-flight Pulumi `up` isn't implemented; run id/URLs vanish with the alt screen after quit; player polling has no per-request timeout. Raise these as their own wish.
