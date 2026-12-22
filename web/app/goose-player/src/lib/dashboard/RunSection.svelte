<script lang="ts">
	import type { GameState } from '@goose/api';
	import { m } from '#lib/paraglide/messages.js';
	import type { Text } from './text.js';

	let { game, t }: { game: GameState | null; t: Text } = $props();
</script>

<section
	data-testid="dash-run"
	data-state={!game ? 'unavailable' : game.run ? 'ok' : 'empty'}
	class="flex flex-col gap-3"
>
	{#if !game}
		<p class="text-base-content/60">{m.dash_unavailable()}</p>
	{:else if !game.run}
		<h2 class="text-3xl font-semibold">{m.dash_no_run()}</h2>
		<p class="text-base-content/60">{m.dash_session()}: {t.of('phase', game.session.phase)}</p>
	{:else}
		<h2 class="text-3xl font-semibold text-balance">{game.run.moduleTitle}</h2>
		<p class="flex flex-wrap items-center gap-x-4 gap-y-1 text-base-content/60">
			<span>{m.dash_session()}: {t.of('phase', game.session.phase)}</span>
			<span class="font-semibold text-primary">{t.of('phase', game.run.phase)}</span>
			{#if game.run.paused}
				<span class="badge badge-warning">{t.paused}</span>
			{/if}
		</p>
		<dl class="grid grid-cols-[auto_1fr] gap-x-6 gap-y-1">
			<dt class="text-base-content/60">{m.dash_beat()}</dt>
			<dd>
				{#if game.beat}
					{game.beat.title} ({t.of('beatKind', game.beat.kind)})
				{:else}
					—
				{/if}
			</dd>
			<dt class="text-base-content/60">{m.dash_chaos()}</dt>
			<dd>
				{m.dash_chaos_summary({
					tier: game.run.chaos.tier,
					mode: t.of('director', game.run.chaos.directorMode),
					budget: Math.round(game.run.chaos.budgetRemaining)
				})}
			</dd>
		</dl>
	{/if}
</section>
