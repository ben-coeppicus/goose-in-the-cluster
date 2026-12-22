---
title: Run & extend
summary: Run sessions, host a table, understand what goose touches, and build your own modules, packs and tools.
order: 0
---

Playing goose is the easy part. This section is for the people who set the table: whoever creates the session, brings the cluster, keeps an eye on the chaos, or wants to write adventures of their own.

## Run a game

:::steps
1. Read [Is it safe to run?](/run-extend/safety) before you point goose at anything.
2. Pick a cluster: [bring your own or let goose provision one](/run-extend/clusters).
3. [Create or join a session](/run-extend/sessions).
4. Take the wheel with the [host controls](/run-extend/host-controls), or let the story run on its own.
:::

If you have not installed goose yet, start at [Install goose](/get-started/install).

## Pages in this section

| Page | What it covers |
| --- | --- |
| [Sessions](/run-extend/sessions) | Creating, joining and ending a session, and what runs where |
| [Clusters](/run-extend/clusters) | Brought versus provisioned clusters, the disposable confirmation, the play area |
| [Is it safe to run?](/run-extend/safety) | What goose touches and what it never should |
| [Host controls](/run-extend/host-controls) | Pausing, skipping, tuning chaos, helping flocks |
| [Metrics and your data](/run-extend/metrics) | The optional, anonymous metrics choice |
| [CLI reference](/run-extend/cli) | Every command group, global flags and configuration |
| [How goose is built](/run-extend/architecture) | The moving parts, for contributors |
| [Authoring modules](/run-extend/authoring) | The module format |
| [Chaos packs, roles, skins and scoring variants](/run-extend/authoring-packs) | The other content types |
| [Extending goose](/run-extend/extending) | The public `pkg/` surface and the API |
| [Translating](/run-extend/translating) | Help the docs and the apps speak your language |
| [Glossary](/run-extend/glossary) | Flocks, beats, frames and other honking vocabulary |
| [FAQ](/run-extend/faq) | Honest answers to the usual questions |

:::note[Status]
goose is in active development. Pages here say so wherever a feature is designed but not shipped yet. The one-line install script and prebuilt releases arrive with the first release; until then you build from source.
:::

## Where things come from

The code is the source of truth for commands and flags; the design documents in the repository explain the intent. When this site and `goose --help` disagree, trust `--help` and please open an issue.
