---
title: Host controls
summary: Pause, skip beats, tune chaos, help struggling flocks, adjudicate disputes and keep the table in order, all from the CLI.
order: 4
---

Modules run on their own by default: the story, the chaos director and the scoring all keep going without a human. A host can take the wheel at any time. All host controls live in the CLI as `goose host ...`; goose-stage and the spectator view are read-only by design.

Every `goose host` command needs the host role, acts on the session's active run unless you pass `--run`, and asks for confirmation before anything destructive. Add `-y` to skip the prompts in scripts, and `-o json` to get machine-readable output from read commands.

::media[The host dashboard in a terminal during a run](id=run-host-dashboard, alt="goose host dashboard listing runs, flocks, chaos and pending items")

## See what is going on

```shellsession
$ goose host dashboard
$ goose host run status
$ goose host trail
```

`dashboard` shows runs, flocks, chaos and pending items. `run status` shows the run's phase, chaos, objectives and score. `trail` shows the cluster action trail: who did what, with masked entries staying hidden.

## Run the run

```shellsession
$ goose host run start MODULE --flock FLOCK
$ goose host run pause
$ goose host run resume
$ goose host run advance --skip-beat
$ goose host run advance --to debrief
```

`run start` takes the module slug and optional `--campaign`, `--chapter`, `--chaos-pack`, `--scoring`, `--skin`, `--hardening` and `--solo`. `run advance` skips the current beat or jumps to a phase: `staging`, `brief`, `adventure`, `reckoning`, `debrief` or `ended`. `run reset` puts the play area back to its clean state.

## Tune the chaos

```shellsession
$ goose host chaos incidents
$ goose host chaos tune --tier 2 --budget 30 --director manual
$ goose host chaos fire INCIDENT_ID --target deployment/checkout
```

`tune` sets the chaos tier, the remaining budget, or the director mode (`adaptive` or `manual`). `fire` triggers a manual incident, which is how a human plays the goose. `incidents` lists what has happened.

:::tip
Switch the director to `manual` if you want to run the chaos yourself, and back to `adaptive` to let it read the room again.
:::

## Help flocks

- `goose host assist` sends a nudge to a struggling flock or player: `--note` for the hint text, `--objective` for what they are stuck on, `--player` for one player.
- `goose host beat --title ... --body ...` injects your own story beat, optionally with `--speaker`.
- `goose host flock` forms and manages flocks: `create`, `add`, `remove`, `seat`, `set-role`, `list`, `show`, `release` and `dissolve`. Roles are `developer`, `sre`, `security`, `network`, `observability`, `release`, `lead` and `intern`.

## Gatherings

For many flocks at once, `goose host gathering` creates several flocks in one go (`create --flock NAME=PLAYER,PLAYER`), lists them, shows open honks and flags, calls a honk for a flock, and `penalize` deducts points for rule-breaking with a reason shown in the debrief.

## Adjudicate disputes

```shellsession
$ goose host score show
$ goose host score adjust PLAYER_ID teamwork=+2 speed=-1.5 --reason "disputed outage assist"
```

Scores come from the cluster, not from declarations; `score adjust` is for the rare case where the human referee disagrees with the machine. A `--reason` is required.

## Keep the table in order

| Command | Purpose |
| --- | --- |
| `goose host mute PLAYER_ID` | Mute a player in table talk (`--minutes` optional). Votes and accusations are unaffected. |
| `goose host unmute PLAYER_ID` | Lift the mute. |
| `goose host message delete MESSAGE_ID` | Delete a message; it stays as a tombstone in replays. |
| `goose host rotate-code` | Rotate the join code. The old one stops working. |
| `goose host transfer PLAYER_ID` | Hand the host role to someone else. |
| `goose host reveal` | Trigger the saboteur reveal now, in frames that have one. |
| `goose host unmask SEQ PLAYER_ID` | Unmask a trail entry by naming a suspect, with evidence via `--evidence`. |

## Save and resume

`goose host snapshot --file run.json` exports a run snapshot so you can resume later or on another cluster. `goose host cliffhanger "TEXT"` saves a cliffhanger for the next session in multi-day campaigns. `goose host end` ends the session for everyone.

## The spectator view

Instructors and observers get a read-only view. It shows the table without any controls, so a teacher can watch without accidentally helping. See [Sessions](/run-extend/sessions) for how spectators fit into a session.

:::note[Status]
All the commands above exist in the CLI today. The dedicated web surfaces for playing and watching are still being built, so some of what the commands do is easiest to observe from the CLI itself.
:::
