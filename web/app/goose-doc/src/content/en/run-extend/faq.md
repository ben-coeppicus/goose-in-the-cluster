---
title: FAQ
summary: Honest answers to the questions people ask before they run goose.
order: 13
---

## Do I need a cloud account?

No. You need a Kubernetes cluster you are willing to lose. Bring your own (a local kind or k3d cluster is a fine choice) or let goose provision one on Hetzner, which does need a Hetzner account and API token.

## Can I use my work cluster?

Almost certainly not. goose needs a cluster-admin service account and every scenario starts from a clean slate, with real incidents on purpose. Using a cluster other people depend on is a bad idea, and your employer would agree. Read [Is it safe to run?](/run-extend/safety).

## Can I play solo?

Yes. Modules scale down for one player, keeping the story, the verbs and the ending, with fewer parallel tasks. See [Solo and flock](/get-started/solo-and-flock).

## Is it free?

The game is free for noncommercial use under the PolyForm Noncommercial License 1.0.0: personal learning, self-organized groups, research, and teaching or study at educational and nonprofit institutions. Commercial use, including company-run or paid training, needs a license; a commercial edition is offered by bcp-education. Not sure which side you are on? Ask before you start.

## What does it cost to provision on Hetzner?

We cannot state prices here. goose shows an indicative estimate in the plan before you confirm anything, but it is a rough display figure; your provider's own pricing is the real answer. You pay your provider directly, and a forgotten cluster keeps billing, so dispose of it when you finish.

## What is collected?

By default, nothing leaves your machine. Metrics are optional and anonymous, and you must answer yes or no at every operator setup. Run `goose metrics catalog` to see every point that could be sent. Your profile lives locally and you can export or delete it. See [Metrics and your data](/run-extend/metrics).

## Which tools can I use?

Any. The game is tool-agnostic: kubectl, k9s, Lens, scripts. The browser tells the story; the operating happens in your tools.

## Do I need to know Kubernetes already?

No. The first module is a gentle, heavily guided onboarding, and the curriculum builds up from there. See [Your first game](/get-started/first-game) and [Curriculum](/play/curriculum).

## Which languages are supported?

Six launch languages: English, German, French, Spanish, Traditional Chinese and Simplified Chinese. English is complete today; other languages fall back to English where a page is not translated yet. See [Translating](/run-extend/translating).

## How many people can play?

Anywhere from one to a large table. Flocks are the unit, and a gathering puts several flocks on one cluster. Official modules declare their own minimum and maximum player counts.

## Does the goose really break things?

Yes, in the play area, on purpose, using real Kubernetes operations. There is no hard fail: every run ends in a debrief with what slipped and why.

## Can I make my own adventures?

Yes. Modules, chaos packs, roles, skins and scoring variants are all YAML. Start at [Authoring modules](/run-extend/authoring).

## Is there an install script or prebuilt download?

Not yet. Both arrive with the first release. For now, build from source; see [Install goose](/get-started/install) and [How goose is built](/run-extend/architecture).

## How do I contribute?

Open an issue for anything larger than a small fix, then send a focused pull request with tests. Translations, docs and modules are all welcome. See [Translating](/run-extend/translating), and CONTRIBUTING.md in the repository.
