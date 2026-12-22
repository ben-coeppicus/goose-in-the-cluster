<script lang="ts">
	import type { Vitals } from '@goose/api';
	import { m } from '#lib/paraglide/messages.js';
	import type { Text } from './text.js';

	let { vitals, t }: { vitals: Vitals | null; t: Text } = $props();

	const DOT: Record<string, string> = {
		healthy: 'status-success',
		degraded: 'status-warning',
		critical: 'status-error',
		unknown: 'status-neutral'
	};
	const attention = $derived((vitals?.workloads ?? []).filter((w) => w.health !== 'healthy'));
	const healthyNodes = $derived((vitals?.nodes ?? []).filter((n) => n.health === 'healthy').length);
</script>

<section
	data-testid="dash-cluster"
	data-state={vitals ? 'ok' : 'unavailable'}
	class="flex flex-col gap-5 border-t border-base-300 pt-10"
>
	<h2 class="text-xl font-semibold">{m.dash_cluster()}</h2>
	{#if !vitals}
		<p class="text-base-content/60">{m.dash_unavailable()}</p>
	{:else}
		<p class="flex items-center gap-3 text-2xl font-semibold">
			<span class="status status-lg {DOT[vitals.overall] ?? DOT.unknown}" aria-hidden="true"></span>
			{t.of('vital', vitals.overall)}
		</p>
		<p class="text-base-content/60">
			{m.dash_nodes({ healthy: healthyNodes, total: vitals.nodes.length })}
		</p>

		<div class="flex flex-col gap-2">
			<h3 class="font-semibold">{m.dash_attention()}</h3>
			{#if attention.length === 0}
				<p class="text-base-content/60">{m.dash_all_ok()}</p>
			{:else}
				<ul class="divide-y divide-base-300">
					{#each attention as w (w.namespace + w.kind + w.name)}
						<li class="flex flex-wrap items-baseline justify-between gap-x-6 py-2">
							<span>
								<span class="status {DOT[w.health] ?? DOT.unknown} me-2" aria-hidden="true"></span>
								{w.kind}
								<span class="font-medium">{w.name}</span>
								<span class="text-base-content/60">{w.namespace}</span>
							</span>
							<span class="text-base-content/60">
								{(w.issues ?? []).join(', ')}
								{#if w.restarts > 0}
									· {m.dash_restarts({ n: w.restarts })}
								{/if}
							</span>
						</li>
					{/each}
				</ul>
			{/if}
		</div>

		<div class="flex flex-col gap-2">
			<h3 class="font-semibold">{m.dash_events()}</h3>
			{#if vitals.recentEvents.length === 0}
				<p class="text-base-content/60">{m.dash_no_events()}</p>
			{:else}
				<ul class="divide-y divide-base-300">
					{#each vitals.recentEvents as e (e.at + e.objectRef + e.reason)}
						<li class="py-2">
							<span class={e.type === 'warning' ? 'text-warning' : 'text-base-content/60'}>
								{e.reason}
							</span>
							<span class="ms-2">{e.message}</span>
							<span class="ms-2 text-base-content/50">{e.objectRef}</span>
						</li>
					{/each}
				</ul>
			{/if}
		</div>
	{/if}
</section>
