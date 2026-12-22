<script lang="ts">
	import type { GameState } from '@goose/api';
	import { m } from '#lib/paraglide/messages.js';
	import type { Text } from './text.js';

	let { game, t }: { game: GameState | null; t: Text } = $props();

	const score = (value: number) => value.toFixed(1);
	const board = $derived(game?.run?.scoreboard ?? null);
</script>

<section
	data-testid="dash-scores"
	data-state={!game ? 'unavailable' : board ? 'ok' : 'empty'}
	class="flex flex-col gap-4 border-t border-base-300 pt-10"
>
	<h2 class="text-xl font-semibold">{m.dash_scores()}</h2>
	{#if !game}
		<p class="text-base-content/60">{m.dash_unavailable()}</p>
	{:else if !board}
		<p class="text-base-content/60">{m.dash_no_run()}</p>
	{:else}
		<div class="flex flex-wrap items-baseline gap-x-8 gap-y-2">
			<p>
				<span class="text-base-content/60">{m.dash_flock_total()}</span>
				<span class="ms-2 text-3xl font-semibold tabular-nums">{score(board.flock.total)}</span>
			</p>
			<ul class="flex flex-wrap gap-x-5 gap-y-1 text-base-content/60">
				{#each board.flock.dimensions as d (d.dimension)}
					<li>{t.of('dimension', d.dimension)} <span class="tabular-nums">{d.raw}</span></li>
				{/each}
			</ul>
		</div>
		<div class="overflow-x-auto">
			<table class="table">
				<thead>
					<tr>
						<th>{m.dash_rank()}</th>
						<th>{m.dash_player()}</th>
						<th>{m.dash_role()}</th>
						<th class="text-end">{m.dash_total()}</th>
					</tr>
				</thead>
				<tbody>
					{#each board.players as p (p.playerId)}
						<tr>
							<td class="tabular-nums">{p.rank ?? '—'}</td>
							<td>{p.displayName}</td>
							<td class="text-base-content/60">{p.role ?? '—'}</td>
							<td class="text-end tabular-nums">{score(p.total)}</td>
						</tr>
					{/each}
				</tbody>
			</table>
		</div>
	{/if}
</section>
