<script lang="ts">
	import { onMount } from 'svelte';
	import { m } from '#lib/paraglide/messages.js';
	import { createDashboard } from '../../lib/dashboard.svelte.js';
	import ClusterSection from '../../lib/dashboard/ClusterSection.svelte';
	import ObjectivesSection from '../../lib/dashboard/ObjectivesSection.svelte';
	import ReadinessSection from '../../lib/dashboard/ReadinessSection.svelte';
	import RunSection from '../../lib/dashboard/RunSection.svelte';
	import ScoresSection from '../../lib/dashboard/ScoresSection.svelte';
	import { text } from '../../lib/dashboard/text.js';

	const dashboard = createDashboard();
	onMount(() => dashboard.start());

	const t = $derived(text());
	const data = $derived(dashboard.view.data);
	// Sections in a column are separated by a hairline rule.
	const column =
		'flex min-w-0 flex-col gap-12 [&>section+section]:border-t [&>section+section]:border-base-300 [&>section+section]:pt-10';
</script>

<svelte:head>
	<title>{m.nav_dashboard()} — {m.app_title()}</title>
</svelte:head>

<main
	class="grid w-full flex-1 content-start gap-x-14 gap-y-12 p-6 sm:p-10 lg:grid-cols-2 lg:p-12 2xl:grid-cols-3 2xl:p-16"
>
	<h1 class="sr-only">{m.nav_dashboard()}</h1>
	{#if data}
		<div class={column}>
			<RunSection game={data.game} {t} />
			<ObjectivesSection game={data.game} {t} />
		</div>
		<div class={column}>
			<ScoresSection game={data.game} {t} />
		</div>
		<div
			class="{column} lg:col-span-2 lg:grid lg:grid-cols-2 lg:gap-x-14 2xl:col-span-1 2xl:flex lg:[&>section+section]:border-t-0 lg:[&>section+section]:pt-0 2xl:[&>section+section]:border-t 2xl:[&>section+section]:pt-10"
		>
			<ClusterSection vitals={data.vitals} {t} />
			<ReadinessSection readiness={data.readiness} />
		</div>
	{/if}
</main>
