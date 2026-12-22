---
title: Scoring and fair play
summary: Six scored dimensions, weighted per module, with the monitored cluster as the only authority and a replayable audit trail behind every run.
order: 4
---

Scoring answers one question: what did you actually do to the cluster, and how well? Because the cluster is real and monitored, the answer does not rest on anyone's say-so.

## The six dimensions

Each dimension is scored from 0 to 100.

| Dimension | What it rewards |
|-----------|-----------------|
| **Speed** | Objectives met and incidents contained, quickly. |
| **Correctness and quality** | Clean fixes, with no hacky band-aids that break later. |
| **Cost efficiency** | Resources used well, waste avoided. |
| **Style and creativity** | Elegant, inventive solutions, and the guide goose's approval. |
| **Learning milestones** | Concepts demonstrated, lessons completed. |
| **Teamwork** | Mentoring, coordination, lifting the whole flock. |

Each module (or scoring variant) **weights** the dimensions to suit its story and frame. The three official scoring variants:

| Variant | Weights (speed / correctness / cost / style / learning / teamwork) | Fits |
|---------|-------------------------------------------------------------------|------|
| Balanced | 15% / 20% / 15% / 15% / 20% / 15% | The default. A fair table for a mixed flock. Co-op and mastery. |
| Speed Run | 40% / 20% / 10% / 5% / 10% / 15% | Race and parallel runs. A fast wrong fix is just a fast mistake. |
| Thoroughness | 5% / 30% / 10% / 5% / 30% / 20% | Co-op and mastery. Doing it right matters most. |

::media[A score breakdown across the six dimensions at the end of a run](id=play-scoring-dimensions, alt="Six bars showing a player's score on each dimension")

:::tip
Mixed table? The balanced weighting is deliberately friendly to it. Learning and teamwork carry real weight, so the beginner who asks good questions and the expert who explains them both score well.
:::

## Monitoring is the authority

The cluster is fully monitored, and what really happens in it is the source of truth.

- Operational objectives are verified against real cluster state.
- **Declarations alone never earn points.** Telling the game you fixed something is a story move. Fixing it is the scoring move.
- Verification reads the cluster, not your tooling, so it does not matter whether you used `kubectl`, k9s or a script.

## The replay audit trail

Every run leaves an audit trail that can be reconstructed at the debrief. It records who did what, in order, which is what makes the following possible:

- Debriefs that can show what slipped and why. See [Debrief and endings](/play/debrief).
- Investigable trails in race frames, where actions are attributed and can be unmasked during play.
- Separating an honest accident from deliberate grief in gatherings.

## Host adjudication

Automated scoring covers the default case, but a human host can step in. Hosts can adjudicate disputes and adjust results, and can reveal a saboteur when the story calls for it. Scoring a race or a gathering with a person who can make the call is the point of the feature. See [Host controls](/run-extend/host-controls).

:::warning[Interference is visible]
In races and gatherings, sabotage is legal only where the frame allows it, and it is always attributed. Scoring reflects interference, and repeated deliberate meddling in a co-op gathering draws host penalties.
:::

## Where scores go

Scores feed your personal bests and local or per-session standings, and learning milestones feed your mastery badges. See [Progression and campaigns](/play/progression).

:::note[Status]
Scoring across all six dimensions, monitoring-based verification, the audit trail and host adjudication are implemented in the engine. Score and leaderboard displays in the browser are in progress per the roadmap.
:::
