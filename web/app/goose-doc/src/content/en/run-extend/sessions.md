---
title: Sessions
summary: Create, join, end and inspect a session, and what the operator, goose-player, goose-stage and goose-doc each do.
order: 1
---

A session is one game table on one cluster. The operator running in that cluster *is* the session: one cluster hosts one game at a time, and it lives until its creator ends it. Players come and go; their seats are held.

## Who runs where

| Piece | Where it runs | What it does |
| --- | --- | --- |
| **goose** (CLI) | Your machine | Your entry point. Creates and joins sessions, deploys the operator, hosts the table. |
| **Operator** | In the play cluster | Holds the actual game: story, chaos, scoring, verification against real cluster state. |
| **Background process** (daemon) | Your machine, `127.0.0.1:7777` by default | Keeps you connected to the operator and serves goose-player. |
| **goose-player** | `localhost` through your background process | Your personal, guided view of the current moment. |
| **goose-stage** | Served by the operator at `/stage` | The shared, read-only big-screen view of the table. |
| **goose-doc** | Served by the operator at `/doc` | These docs, embedded in the operator. |

All three web apps are static builds embedded in the Go binaries that serve them. goose-stage is read-only on purpose: host controls live in the CLI (see [Host controls](/run-extend/host-controls)).

::media[The shared stage during a session](id=run-stage-view, alt="goose-stage showing the story, objectives and the flock")

## Create a session

Creating a session means choosing a cluster and deploying the operator into it. The guided launcher walks you through it; the scriptable form is `goose session create`, which provisions a disposable cluster, deploys the operator and joins you as host.

```shellsession
$ goose session create --name "Tuesday table" --metrics no
```

Things worth knowing:

- You are asked the [metrics question](/run-extend/metrics) first, before anything is provisioned. Pass `--metrics yes|no` to answer it up front.
- The **host key is shown exactly once**. Save it. Without it you cannot rejoin as host.
- Useful settings: `--language`, `--rules-mode coop|race`, `--allow-spectators`, `--hardening relaxed|standard|hardened`.
- `--no-deploy` stops after provisioning so you can run `goose operator deploy` later.

On a cluster you already own, use `goose operator deploy` instead; see [Clusters](/run-extend/clusters).

## Join a session

```shellsession
$ goose session join JOIN_CODE
```

Joining stores your token in the OS keychain, writes role-scoped cluster credentials to a kubeconfig if you have a role, and starts the background process so goose-player is available on localhost. A host of a brought cluster rejoins with `--host-key`.

The join code can be rotated by the host (`goose host rotate-code`); the old code stops working immediately.

## Inspect and list

```shellsession
$ goose session status
$ goose session list
$ goose daemon status
```

`status` shows the daemon's live connection and the active session. `list` shows the sessions this machine knows about. If you have several, `--session ID` picks one; the default is the newest active session.

## Sign in with OIDC (optional)

By default your identity is local: your profile lives on your machine. If the operator is configured with an OIDC provider, `goose session login` opens your browser to sign in and stores the token in the keychain like a join token.

## The background process

`goose daemon` runs the background process in the foreground; joining normally starts it for you. It binds to localhost only (`daemon.addr`, default `127.0.0.1:7777`).

- `goose daemon status` reports whether it is running.
- `goose daemon stop` stops it. Your seat is held and resumes on the next start.

## End a session

Only the host can end a session.

```shellsession
$ goose session end
```

Ending removes the operator. For a provisioned cluster, goose then asks to dispose of it. A cluster you brought keeps running and is never deleted by goose. To tear down a provisioned cluster by job id, use `goose session destroy JOB_ID`.

:::tip
Seats are held. If your laptop sleeps mid-incident, your role and progress are waiting when it wakes up.
:::

## Spectators

When `allowSpectators` is on (the default), the session can issue read-only spectator tokens for instructors and observers. goose-stage is built on the same read-only view.

:::note[Status]
The API issues view and instructor tokens. We could not find a dedicated CLI command for handing out a spectator link, so for now treat the spectator flow as available through the API and the stage rather than a polished command.
:::
