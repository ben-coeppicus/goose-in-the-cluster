---
title: Metrics and your data
summary: Usage metrics are optional, anonymous, a forced yes or no at every operator setup, and sent only where you point them.
order: 5
---

goose can send anonymous usage metrics, used to improve the game. You never need them to play, and the choice is yours.

## The rules

- **Optional.** Nothing about the game depends on metrics.
- **Forced choice, no default.** Every time an operator is set up, you must answer yes or no before setup continues. There is no pre-ticked box.
- **Anonymous only.** No personal identifiers. Points carry slugs, enums, durations and counts. A declaration reports its kind, never its text.
- **Pluggable destination.** The person who sets up the operator decides where points go.

## How the question appears

At `goose session create` and `goose operator deploy`, goose asks first, before anything is provisioned or applied. In scripts, answer up front:

```shellsession
$ goose session create --metrics no
$ goose operator deploy --metrics yes --metrics-destination https://collector.example/ingest
```

`--metrics yes` needs a destination (`--metrics-destination` or the `metrics.endpoint` setting). The host can change the answer later with `goose metrics consent yes|no`; switching to `no` stops collection immediately.

## See before you decide

```shellsession
$ goose metrics catalog
$ goose metrics status
```

`catalog` lists every metric point goose can send, so the decision is informed. `status` shows the current choice, the collector and send counters.

## What may be covered

The catalog groups points into three families.

| Family | Examples of what is described |
| --- | --- |
| Gameplay | Sessions and runs starting and ending, phases, chaos incidents fired and contained, hints requested, resets performed |
| Learning | Badges awarded, quiz and comprehension check outcomes, mentorships, concepts demonstrated |
| Setup and environment | Cluster path and hardening, operating system and architecture, goose version, which tools were present, provisioning outcome |

:::note
The catalog is the authority. If a point is not listed in `goose metrics catalog`, goose does not send it.
:::

## Where points go

`metrics.collector` chooses the collector: `noop` (the default, which discards points) or `http`, which posts batches of points as JSON to `metrics.endpoint`. If you answer no, or no destination is configured, nothing leaves.

Collectors are pluggable in Go through the `pkg/metrics` interface; see [Extending goose](/run-extend/extending).

## Your own data

Your profile (career, badges, personal bests, session history) is **local-bound**: it lives on your machine, and session progress is merged back into it so it survives teardown. You can look at it, export it and delete it:

```shellsession
$ goose config profile show
$ goose config profile export --file my-goose-data.json
$ goose config profile delete
```

Tokens in the OS keychain are never exported. `delete` erases the profile, session history and session tokens.

:::tip
The metrics question is also answerable as `goose config metrics`, which is the same as `goose metrics consent`.
:::
