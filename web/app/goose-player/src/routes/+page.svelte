<script lang="ts">
	import { onMount } from 'svelte';
	import { Goose, GooseFallback, GooseScene, isWebGLAvailable } from '@goose/motion-grafik';
	import { m } from '#lib/paraglide/messages.js';

	let webgl = $state(false);
	onMount(() => {
		webgl = isWebGLAvailable();
	});
</script>

<svelte:head>
	<title>{m.app_title()}</title>
</svelte:head>

<!--
	FR-108: goose-player is a guided progression showing the current point.
	This card is the placeholder for the active story beat / objective moment.
-->
<div class="grid gap-6 md:grid-cols-[1fr_20rem]">
	<div class="card bg-base-100 shadow-sm">
		<div class="card-body">
			<p class="text-sm font-semibold tracking-wide uppercase opacity-60">{m.tagline()}</p>
			<h1 class="card-title text-2xl">{m.current_point_title()}</h1>
			<p>{m.current_point_body()}</p>
		</div>
	</div>
	<div class="card bg-base-100 shadow-sm">
		<figure class="h-64">
			{#if webgl}
				<GooseScene cameraPosition={[3, 2.2, 4]}>
					<Goose />
				</GooseScene>
			{:else}
				<GooseFallback />
			{/if}
		</figure>
		<div class="card-body">
			<p class="text-sm opacity-70">{m.avatar_caption()}</p>
		</div>
	</div>
</div>

<div class="mt-6 alert alert-info">
	<span>{m.scaffold_notice()}</span>
</div>
