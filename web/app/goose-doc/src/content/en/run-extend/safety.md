---
title: Is it safe to run?
summary: What goose touches, where the boundary really is, what never to point it at, and a one-paragraph data posture.
order: 3
---

Short answer: safe on a cluster you are happy to lose, not safe on one you care about. Here is the long answer.

## What goose touches

On a cluster, goose creates:

- the `goose-system` namespace, holding the operator, its service account and a **cluster-admin** binding;
- **play-area namespaces**, created by the game as modules stage their workloads, labelled `goose.dev/play-area=true`;
- per-role RBAC templates and role-scoped credentials for players;
- real broken things, on purpose: scaled-down deployments, deleted pods, bad configuration, over-permissive roles and similar, drawn from the active module's chaos packs.

On your machine, goose writes a config file, a local profile, a kubeconfig for your role credentials, and stores tokens in the OS keychain.

## A boundary of behavior, not of permission

The operator has cluster-admin. The play area is where goose *chooses* to work, not a wall Kubernetes enforces. If the operator were buggy or compromised, the cluster-admin binding is what an attacker would use.

That is why the rule is about the cluster, not about the namespaces: **if you would mind losing the cluster, do not run goose on it.**

:::warning[Never point goose at]
- A production cluster, or one that shares anything with production.
- A shared team, staging or CI cluster that other people depend on.
- A work cluster, even a quiet one, unless you have explicit permission and it is truly disposable.
- A cluster holding data, secrets or credentials you cannot replace.
:::

## The safeguards that do exist

- A **typed disposable acknowledgement** before anything is applied to a brought cluster.
- A **dry-run preview** of every object the operator deploy would touch.
- **Role-scoped player credentials**, enforced by the cluster.
- **Full reset** and **undeploy** commands, with confirmations. See [Clusters](/run-extend/clusters).
- A clean-slate start for every scenario.

None of these make a production cluster a good idea. They make a disposable cluster tidy.

## Provisioned clusters

If goose provisions the cluster, the cluster is its own isolated set of VMs in your provider account, paid for by you. Dispose of it when you are done (`goose session end` offers to, or use `goose session destroy`), and remember that a forgotten VM keeps billing.

Your provider API token is stored in the OS keychain.

## Data and metrics in one paragraph

Your profile (career, badges, personal bests, session history) lives on your own machine. goose keeps minimal data and you can export or delete all of it (`goose config profile export`, `goose config profile delete`); keychain tokens are never exported. Usage metrics are optional, anonymous, and a forced yes or no at every operator setup with no default. Read [Metrics and your data](/run-extend/metrics) for what could be sent.

## Found a security problem?

Do not file it as a public issue. The repository has a `SECURITY.md` describing how to report it.
