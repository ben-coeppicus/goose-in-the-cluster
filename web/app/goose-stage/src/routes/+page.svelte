<script lang="ts">
	import { onMount } from 'svelte';
	import { Goose, GooseFallback, GooseScene, isWebGLAvailable } from '@goose/motion-grafik';
	import { m } from '#lib/paraglide/messages.js';

	let webgl = $state(false);
	onMount(() => {
		webgl = isWebGLAvailable();
	});

	const flock: { position: [number, number, number]; color: string }[] = [
		{ position: [-2, 0, -1], color: '#f8fafc' },
		{ position: [0, 0, 0.5], color: '#e2e8f0' },
		{ position: [2, 0, -0.5], color: '#f8fafc' },
		{ position: [-0.8, 0, 1.8], color: '#cbd5e1' },
		{ position: [1.4, 0, 1.6], color: '#f1f5f9' }
	];
</script>

<svelte:head>
	<title>{m.app_title()}</title>
</svelte:head>

<main class="mx-auto max-w-6xl p-8">
	<section class="py-8 text-center">
		<h1 class="text-5xl font-black">🪿 {m.app_title()}</h1>
		<p class="mt-3 text-xl opacity-70">{m.tagline()}</p>
	</section>

	<section class="card bg-base-100 shadow-sm">
		<figure class="h-96">
			{#if webgl}
				<GooseScene>
					{#each flock as goose (goose.position.join(','))}
						<Goose position={goose.position} color={goose.color} />
					{/each}
				</GooseScene>
			{:else}
				<GooseFallback caption={m.flock_caption()} />
			{/if}
		</figure>
		<div class="card-body">
			<p class="text-sm opacity-70">{m.flock_caption()}</p>
		</div>
	</section>

	<section class="mt-8 grid gap-6 md:grid-cols-3">
		<div class="card bg-base-100 shadow-sm">
			<div class="card-body">
				<h2 class="card-title">{m.objectives_title()}</h2>
				<p class="opacity-70">{m.coming_soon()}</p>
			</div>
		</div>
		<div class="card bg-base-100 shadow-sm">
			<div class="card-body">
				<h2 class="card-title">{m.vitals_title()}</h2>
				<p class="opacity-70">{m.coming_soon()}</p>
			</div>
		</div>
		<div class="card bg-base-100 shadow-sm">
			<div class="card-body">
				<h2 class="card-title">{m.chaos_title()}</h2>
				<p class="opacity-70">{m.coming_soon()}</p>
			</div>
		</div>
	</section>

	<div class="mt-8 alert alert-info">
		<span>{m.scaffold_notice()}</span>
	</div>
</main>
