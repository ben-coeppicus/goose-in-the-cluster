---
title: Install goose
summary: Get the goose CLI onto your machine and check that it is ready to play.
order: 1
---

The goose CLI is your entry point: it creates and joins sessions, deploys the
operator into your cluster, and starts the background process that serves your
personal web view on `localhost`.

## Requirements

- A Kubernetes cluster you are happy to lose. Bring your own, or let goose
  provision a disposable one on Hetzner.
- Any tool you like for operating a cluster: `kubectl`, k9s, Lens, scripts.

:::warning
goose needs a high-privilege service account on the play cluster, and every
scenario starts from a clean slate. Never point it at a cluster you care about.
:::

## Get the CLI

::::tabs
:::tab(title="Release download")
A one-line install script and prebuilt binaries arrive with the first release.
Until then, build from source.
:::
:::tab(title="From source")
You need Go 1.27+, [Task](https://task.dev) and Node 22.17+ with pnpm.

```bash
git clone https://github.com/ben-coeppicus/goose-in-the-cluster
cd goose-in-the-cluster
task build
```

`task build` produces `bin/goose` and installs the CLI into your `GOBIN`.
:::
::::

## Check your setup

```shellsession
$ goose doctor
```

`goose doctor` checks your connection, tools and cluster access. Run it any
time something feels off.
