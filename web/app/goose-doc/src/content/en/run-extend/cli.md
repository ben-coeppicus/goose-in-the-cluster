---
title: CLI reference
summary: Every goose command group with its subcommands and flags, global flags, configuration precedence and the guided launcher.
order: 6
---

This page is checked against `goose --help` and the group help texts. For the last word on any command, run it with `--help`.

## Guided launcher or scriptable commands

Run bare `goose` in a terminal and a guided dialog opens. It looks at what is configured on your machine, then walks you through creating a cluster, using your own, or joining a session, and on to starting a run. It continues sessions you already have.

::media[The guided launcher in a terminal](id=run-terminal-launcher, alt="The goose launcher dialog with options to create a cluster, use your own, or join a session")

Everything the launcher does is also available as plain commands. Anywhere without a terminal on both ends, such as pipes, CI and scripts, bare `goose` just prints help instead of opening the dialog. Commands stay scriptable.

## Global flags

| Flag | Meaning |
| --- | --- |
| `--config FILE` | Config file (default `~/.config/goose/config.yaml`) |
| `--log-format` | `json` (default), `text` or `logfmt` |
| `--log-level` | `debug`, `info` (default), `warn` or `error` |
| `--session ID` | Act on this local session id (default: the newest active session) |

## Configuration precedence

```text
flags > GOOSE_* environment > config file > defaults
```

Each setting has an environment variable named `GOOSE_` plus the key in capitals with dots as underscores: `session.hardening` is `GOOSE_SESSION_HARDENING`. Settings include `log.level`, `log.format`, `server.addr`, `db.path`, the `session.*` family (name, clusterPath, hardening, language, allowSpectators, rulesMode), `oidc.*`, `metrics.collector`, `metrics.endpoint`, `daemon.addr`, `cluster.kubeconfig` and `cluster.context`. `goose config list` shows every key with its value and source.

## Command groups

### session

Create, join, end and inspect game sessions.

| Command | Purpose |
| --- | --- |
| `session create` | Provision a disposable cluster, deploy the operator, join as host |
| `session join [CODE or LINK]` | Join as a player, or as host with `--host-key` |
| `session end` | End the session (host only) |
| `session destroy JOB_ID` | Dispose a provisioned cluster |
| `session list` | Sessions this machine knows about |
| `session status` | The daemon's live connection and active session |
| `session login` | Sign in through the operator's OIDC provider, when configured |

`create` flags: `--name`, `--language`, `--rules-mode coop|race`, `--allow-spectators`, `--hardening`, `--provider`, `--region`, `--size`, `--nodes`, `--metrics`, `--metrics-destination`, `--version`, `--image`, `--rollout-timeout`, `--no-deploy`, `--acknowledge-disposable`, `-y`.
`join` flags: `--name`, `--host-key`, `--kubeconfig`, `--operator-url`, `--foreground`.
`login` flags: `--no-browser`, `--operator-url`, `--timeout`.

### doctor

Checks kubeconfig, cluster reachability, credentials, tooling, cluster version, operator health and CLI/operator compatibility, plus the local daemon. Exits non-zero when a blocking check fails. Flags: `--byo`, `--context`, `--kubeconfig`. See [Readiness](/get-started/readiness).

### operator

| Command | Purpose |
| --- | --- |
| `operator deploy` | Deploy the operator; brought clusters get a preview and a disposable acknowledgement |
| `operator inspect` | Show the deployed operator's status |
| `operator undeploy` | Remove the operator; `--remove-play-area` also deletes play-area namespaces |

`deploy` shares the session settings flags (`--name`, `--language`, `--rules-mode`, `--allow-spectators`, `--metrics`, `--metrics-destination`, `--version`, `--image`, `--rollout-timeout`) and adds `--byo`, `--context`, `--kubeconfig` and `--acknowledge-disposable`.

### host

Host controls for the current session. Needs the host role. Common flags: `--run`, `-o table|json`, `-y`. Full tour on [Host controls](/run-extend/host-controls). Subcommands: `assist`, `beat`, `chaos` (`fire`, `incidents`, `tune`), `cliffhanger`, `cluster-reset`, `dashboard`, `end`, `flock`, `gathering`, `message`, `mute`, `reveal`, `rotate-code`, `run` (`advance`, `list`, `pause`, `reset`, `resume`, `start`, `status`), `score` (`adjust`, `show`), `snapshot`, `trail`, `transfer`, `unmask`, `unmute`.

### content

| Command | Purpose |
| --- | --- |
| `content list` | List modules from the operator, or from a local directory with `--path` |
| `content validate PATH` | Validate a local content directory, with the same rules the operator applies |
| `content sources add REPO_URL` | Point the operator at a content repository; `--ref` picks a branch, tag or commit |
| `content sources list` | List content sources |
| `content sources sync SOURCE_ID` | Re-fetch a source now |
| `content sources remove SOURCE_ID` | Remove a source |

Adding, syncing and removing sources are host-only. See [Authoring modules](/run-extend/authoring).

### config

| Command | Purpose |
| --- | --- |
| `config list` | All settings with value, source and description (`--reveal` prints secrets) |
| `config get KEY` | Effective value |
| `config describe KEY` | Type, allowed values, default, flag and environment variable |
| `config set KEY VALUE` | Validate and persist to the config file |
| `config unset KEY` | Remove from the file so the default applies again |
| `config edit` | Open the file in `$VISUAL` or `$EDITOR`, then validate |
| `config path` | Print the config file path |
| `config language` | Set the language in your local profile, for example `de` |
| `config metrics` | Answer the metrics question (same as `goose metrics consent`) |
| `config set-token PROVIDER` | Validate and store a provider token in the keychain, read from stdin (`--no-validate` skips the check) |
| `config tokens list` / `delete` | List providers and whether a token is stored, or delete one; tokens are never shown |
| `config profile show` / `export` / `delete` | Look at, export (`--file`) or erase your local data |

### metrics

`metrics status`, `metrics catalog` and `metrics consent yes|no`. See [Metrics and your data](/run-extend/metrics).

### daemon

Runs the background process that serves goose-player on localhost (`--addr` to change the bind address). `daemon status` reports whether it is running; `daemon stop` stops it and your seat is held.

### version and completion

`goose version` prints the version. `goose completion` generates shell autocompletion for the shell you use.

## Safe habits

:::tip
Use `goose config describe KEY` before `config set`. It tells you the type, the allowed values and which environment variable overrides it.
:::

:::note[Status]
`goose --help` is authoritative. If a command here is missing from your build, you are probably on an older version.
:::
