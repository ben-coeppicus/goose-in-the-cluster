<script lang="ts">
	import type { ReadinessReport } from '@goose/api';
	import { m } from '#lib/paraglide/messages.js';

	let { readiness }: { readiness: ReadinessReport | null } = $props();

	const failing = $derived((readiness?.checks ?? []).filter((c) => !c.passed));
</script>

<section
	data-testid="dash-readiness"
	data-state={readiness ? 'ok' : 'unavailable'}
	class="flex flex-col gap-4 border-t border-base-300 pt-10"
>
	<h2 class="text-xl font-semibold">{m.dash_readiness()}</h2>
	{#if !readiness}
		<p class="text-base-content/60">{m.dash_unavailable()}</p>
	{:else}
		<p class="text-base-content/60">
			{m.dash_ready({
				passed: readiness.checks.length - failing.length,
				total: readiness.checks.length
			})}
		</p>
		{#if failing.length > 0}
			<ul class="divide-y divide-base-300">
				{#each failing as check (check.name)}
					<li class="py-2">
						<span class="me-2 status status-error" aria-hidden="true"></span>
						<span class="font-medium">{check.name}</span>
						{#if check.detail}
							<span class="ms-2 break-words text-base-content/60">{check.detail}</span>
						{/if}
					</li>
				{/each}
			</ul>
		{/if}
	{/if}
</section>
