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
</script>

<svelte:head>
	<title>{m.nav_dashboard()} — {m.app_title()}</title>
</svelte:head>

<main class="mx-auto flex w-full max-w-5xl flex-col gap-10 p-6 sm:p-10 lg:p-14">
	<h1 class="sr-only">{m.nav_dashboard()}</h1>
	{#if data}
		<RunSection game={data.game} {t} />
		<ObjectivesSection game={data.game} {t} />
		<ScoresSection game={data.game} {t} />
		<ClusterSection vitals={data.vitals} {t} />
		<ReadinessSection readiness={data.readiness} />
	{/if}
</main>
