---
title: Your first game
summary: From a bare goose command to a healthy pod, with Honkbert holding your wing.
order: 2
---

The first module is [First Day on the Job](/world/modules/first-day-on-the-job). It is a small,
survivable incident with a guide goose, **Honkbert**, who walks you through it. There is no tutorial
wall and no clock, and it is always open: it is never locked behind anything.

## Before you start

You need the goose CLI ([install](/get-started/install)) and a cluster you are happy to lose. Run the
[readiness checks](/get-started/readiness) once so you know the machine is ready.

## Start the session

Run `goose` in a terminal. A guided launcher looks at what is configured on your machine and walks you
through creating a cluster, using your own, or joining a session, and on to picking a module and starting
the run. Everything the launcher does is also available as plain commands, which is what the rest of this
page shows.

::::tabs
:::tab(title="Create a session")
Creating a session picks a cluster and deploys the operator into it. You are the **host**.

```shellsession
$ goose session create
```

goose asks one question before anything is provisioned: whether you want to share
[anonymous usage metrics](/run-extend/metrics). There is no default; you must answer yes or no. The
host key is shown exactly once, so keep it somewhere safe.

On a cluster you brought yourself, use `goose operator deploy` instead. goose shows a dry-run preview of
what it will touch and asks you to confirm that the cluster is disposable. More in
[Clusters](/run-extend/clusters).
:::
:::tab(title="Join a session")
Your host gives you a join code or an invite link.

```shellsession
$ goose session join <join-code>
```

Joining stores your token in the OS keychain, writes role-scoped cluster credentials to a kubeconfig if
you have a role, and starts the background process that keeps you live with the game.
:::
::::

## Open your personal view

Joining starts a background process on your machine. It serves **goose-player** on `localhost` (by
default at `http://127.0.0.1:7777`). Open it in a browser. It always shows the current point of the
story: the active beat, your objectives, hints on tap, and your role.

:::tip
Put goose-stage on a big screen if you are playing in a room. Everyone sees the story, the objectives and
the cluster vitals without crowding around one laptop.
:::

## Play the loop

First Day on the Job teaches the loop every module uses:

:::steps
1. **Read reality.** `kubectl get pods` shows a pod that keeps restarting.
2. **Diagnose.** Logs and events tell you why.
3. **Act.** Fix the cause, not the symptom.
4. **Verify.** The game watches the cluster itself, so a fix only counts when the cluster agrees.
:::

You can also tell the game what you have found or suspect; that steers the story, but only the cluster
earns points. [The core loop](/play/core-loop) explains why.

::media[Honkbert guiding the first diagnosis](id=first-game-honkbert, alt="goose-player showing Honkbert's hint during the first incident")

## When it is over

There is no hard fail. The run ends in a debrief that shows what you fixed, what slipped and why, and which
concepts you demonstrated (your first [badges](/world/badges)). See [Debrief and endings](/play/debrief).
When you are done with a provisioned cluster, the host ends the session and goose disposes of it after
confirmation.

## Next

Pick another [module](/world/modules), or read how roles and flocks change the game in
[solo or with a flock](/get-started/solo-and-flock).
