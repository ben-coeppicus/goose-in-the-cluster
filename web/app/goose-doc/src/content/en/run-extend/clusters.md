---
title: Clusters
summary: Bring your own cluster or let goose provision a disposable one, and how the play area, previews and resets keep it contained.
order: 2
---

goose plays on a real Kubernetes cluster. There are two ways to get one, and one rule that applies to both: **the cluster is expendable**.

## Two paths

::::tabs
:::tab(title="Bring your own")
Any conformant Kubernetes cluster works: kind, k3d, a homelab, a spare cloud cluster. You point goose at a kubeconfig and it deploys the operator.

```shellsession
$ goose doctor --byo
$ goose operator deploy --byo
```

Before anything is applied, goose shows a **dry-run preview** and asks you to acknowledge that the cluster is disposable. Details below.
:::
:::tab(title="Provisioned on Hetzner")
goose provisions Ubuntu VMs on Hetzner, bootstraps Kubernetes with kubeadm, deploys the operator and joins you as host. You pay your own provider; goose uses your own API token.

```shellsession
$ goose config set-token hetzner
$ goose session create --provider hetzner --nodes 3
```

`set-token` reads the token from stdin, checks it with the provider, and stores it in your OS keychain. Hetzner is the first provider. Other providers appear in the project plan but are not shipped yet.
:::
::::

Useful `session create` options: `--region`, `--size`, `--nodes` (control plane plus workers, default 3) and `--hardening relaxed|standard|hardened`. The hardening level is chosen to match what a module teaches: a basics module is happy on a relaxed cluster, a security module wants a hardened one.

:::note
Before provisioning, goose shows a plan including an indicative monthly cost estimate. It is a rough display figure only. goose cannot know what your provider charges today, so check the provider's own pricing before you confirm.
:::

## "This cluster is disposable"

Pointing goose at a cluster you brought requires an explicit acknowledgement. In a terminal you type the word `disposable`; in scripts you pass `--acknowledge-disposable`. If you do not confirm, nothing is changed.

This is not a formality. See [Is it safe to run?](/run-extend/safety).

::media[The disposable-cluster preview and confirmation on a brought cluster](id=run-byo-preview, alt="Terminal showing the list of objects goose will create and the typed confirmation")

## The dry-run preview

For a brought cluster, `goose operator deploy` first runs a server-side dry-run and prints a table of exactly what it would create or change: action, kind, namespace and name. It also prints two statements:

- **The play-area boundary.** goose creates objects in the `goose-system` namespace (operator, service account, cluster-admin binding) plus play-area namespaces labelled `goose.dev/play-area=true`, created later by the game. Game workloads, chaos and player actions stay inside the play area.
- **The reset contract.** A full reset deletes every play-area namespace and recreates the starting world. Undeploy removes the operator and its namespace and only deletes the play area when you ask.

:::note[Status]
The preview in the CLI covers the operator deploy. The API also has a staging preview for what a module will stage, followed by a confirm step, but there is no dedicated CLI command for it today.
:::

## Why a high-privilege service account

The operator's service account is bound to `cluster-admin`. That is deliberate: goose has to stage workloads, break them, watch the result and put things back, across namespaces it creates on the fly. A service account too weak to do that would make the game worse and the cluster no safer.

The play area is therefore **a boundary of behavior, not of permission**. goose chooses to stay inside it; Kubernetes does not force it to.

Players are different. Each player gets credentials scoped to their role's RBAC, and the cluster itself enforces them, not the browser. A security goose can do security things; an intern can look at things.

## The isolated play area

Everything the game creates lives in labelled play-area namespaces and `goose-system`. Nothing else is touched. The labels are what let goose find its own mess when it is time to clean up.

## Clean slate and full reset

Every scenario starts from a clean slate, and you can start over without rebuilding the cluster.

| Command | What it does |
| --- | --- |
| `goose host run reset` | Resets one run's play area to its clean state (asks to confirm) |
| `goose host cluster-reset` | Resets the whole play-area cluster (typed confirmation) |
| `goose operator undeploy` | Removes the operator, keeps the play area |
| `goose operator undeploy --remove-play-area` | Also deletes play-area namespaces (destructive) |
| `goose session destroy JOB_ID` | Disposes a provisioned cluster |

Check the operator any time with `goose operator inspect`, and the readiness of your machine and cluster with `goose doctor` (see [Readiness](/get-started/readiness)).
