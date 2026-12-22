<script lang="ts">
	import type { GameState } from '@goose/api';
	import { m } from '#lib/paraglide/messages.js';
	import type { Text } from './text.js';

	let { game, t }: { game: GameState | null; t: Text } = $props();

	const TONE: Record<string, { text: string; bar: string }> = {
		pending: { text: 'text-base-content/60', bar: 'progress-neutral' },
		active: { text: 'text-primary', bar: 'progress-primary' },
		verified: { text: 'text-success', bar: 'progress-success' },
		partial: { text: 'text-warning', bar: 'progress-warning' },
		missed: { text: 'text-error', bar: 'progress-error' }
	};
	const tone = (state: string) => TONE[state] ?? TONE.pending;
	const pct = (value: number) => Math.min(100, Math.max(0, Math.round(value)));
</script>

<section
	data-testid="dash-objectives"
	data-state={!game ? 'unavailable' : game.run ? 'ok' : 'empty'}
	class="flex flex-col gap-4 border-t border-base-300 pt-10"
>
	<h2 class="text-xl font-semibold">{m.dash_objectives()}</h2>
	{#if !game}
		<p class="text-base-content/60">{m.dash_unavailable()}</p>
	{:else if !game.run}
		<p class="text-base-content/60">{m.dash_no_run()}</p>
	{:else if game.run.objectives.length === 0}
		<p class="text-base-content/60">{m.dash_no_objectives()}</p>
	{:else}
		<ul class="divide-y divide-base-300">
			{#each game.run.objectives as objective (objective.id)}
				<li class="flex flex-col gap-2 py-3" data-objective={objective.id}>
					<div class="flex items-baseline justify-between gap-6">
						<span class="font-medium">{objective.title}</span>
						<span class="shrink-0 tabular-nums {tone(objective.state).text}">
							{t.of('task', objective.state)} · {pct(objective.progress)}%
						</span>
					</div>
					<progress
						class="progress h-1.5 w-full {tone(objective.state).bar}"
						value={pct(objective.progress)}
						max="100"
						aria-label={objective.title}
					></progress>
				</li>
			{/each}
		</ul>
	{/if}
</section>
