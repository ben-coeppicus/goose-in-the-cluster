# Security Policy

GOOSE deploys workloads to real Kubernetes clusters and can provision cloud
infrastructure (for example on Hetzner), so security reports are taken
seriously.

## Reporting a vulnerability

**Please do not open a public issue.** Use GitHub's private vulnerability
reporting instead: open the repository's **Security** tab and choose
**Report a vulnerability**.

Helpful details: affected component (CLI, operator, web apps, example apps),
version or commit, reproduction steps, and the impact you expect.

You can expect an acknowledgement within a few days. Fixes are coordinated
with you before public disclosure, and we credit reporters who want it.

## Scope

In scope: the goose CLI, the goose-operator, the web apps (player, stage, doc),
the API, provisioning code, and release artifacts and images.

Out of scope: intentionally broken scenarios in the game content. The mission
modules in `content/` and the example apps are *meant* to be vulnerable or
misconfigured so players can fix them. Report real flaws in the engine around
them, such as a scenario escaping its sandbox or leaking credentials.

## Supported versions

GOOSE is pre-1.0. Only the latest release and `main` receive security fixes.

## Secrets

Never include real credentials (such as cloud API tokens) in reports, issues,
or pull requests. If you find a committed secret, report it privately.
