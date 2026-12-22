---
title: Readiness checks
summary: What goose doctor verifies before play begins, and how to read its answer.
order: 3
---

Before play begins, goose checks that this machine and the cluster are ready. Run it any time:

```shellsession
$ goose doctor
```

`goose doctor` exits non-zero when a **blocking** check fails, so it is safe to use in scripts.

## What it checks

- **Kubeconfig** and which context goose would use.
- **Cluster reachability** and the **cluster version**.
- **Credentials** for the cluster.
- **Tooling** on your machine.
- **Operator health**, once an operator is deployed.
- **CLI and operator compatibility**, so a newer CLI does not talk to an older operator blindly.
- That the **local background process** (the daemon behind goose-player) is reachable.

## Useful flags

| Flag | What it does |
| --- | --- |
| `--kubeconfig <path>` | Use this kubeconfig. Default: `cluster.kubeconfig` in your config, then `$KUBECONFIG`, then `~/.kube/config`. |
| `--context <name>` | Use this kubeconfig context. Default: `cluster.context`, then the current context. |
| `--byo` | The cluster is one you brought: the safety rails (dry-run preview, disposable acknowledgement) apply. |

## Configuration

goose reads settings in this order: **flags, then `GOOSE_*` environment variables, then
`~/.config/goose/config.yaml`, then defaults.** `goose config` inspects and edits the local file.

:::warning[Brought clusters]
If you point goose at a cluster you brought, it will ask you to confirm that the cluster is disposable.
Read [Is it safe to run?](/run-extend/safety) before you do.
:::

## If something fails

Run `goose doctor` again after each fix; every blocking line is something to resolve before you create or
join a session. Add `--log-level debug` for detail and `--log-format text` for human-readable logs.
