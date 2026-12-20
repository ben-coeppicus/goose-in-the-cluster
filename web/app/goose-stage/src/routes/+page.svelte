<script lang="ts">
	import { page } from '$app/state';
	import { Flock, GooseScene, type FlockEntry, type Mood } from '@goose/motion-grafik';
	import { m } from '#lib/paraglide/messages.js';

	// Placeholder flock until avatar.state SSE drives live moods (FR-110).
	const curated: FlockEntry[] = [
		{ id: 'honkbert', character: 'honkbert', x: 52, y: 96, scale: 1.35, mood: 'idle' },
		{ id: 'honkifer', character: 'honkifer', x: 84, y: 87, mood: 'honk', flip: true, delay: -0.3 },
		{ id: 'sre', character: 'sre', x: 16, y: 88, scale: 0.95, mood: 'waddle', delay: -0.1 },
		{ id: 'developer', character: 'developer', x: 26, y: 95, mood: 'idle', delay: -0.5 },
		{ id: 'security', character: 'security', x: 60, y: 88, scale: 0.95, mood: 'idle', delay: -0.9 },
		{ id: 'observability', character: 'observability', x: 78, y: 96, mood: 'flap', delay: -0.2 },
		{ id: 'network', character: 'network', x: 8, y: 96, mood: 'idle', delay: -1.3 },
		{ id: 'lead', character: 'lead', x: 40, y: 97, mood: 'idle', delay: -0.7 },
		{ id: 'intern', character: 'intern', x: 66, y: 98, mood: 'panic', delay: -0.4 },
		{
			id: 'release',
			character: 'release',
			x: 93,
			y: 90,
			scale: 0.95,
			mood: 'waddle',
			flip: true,
			delay: -1.1
		}
	];

	const CAST = [
		'sre',
		'developer',
		'security',
		'observability',
		'network',
		'release',
		'lead',
		'intern',
		'honkbert',
		'honkifer'
	];
	const MOODS: Mood[] = ['idle', 'idle', 'waddle', 'honk', 'flap', 'panic'];

	// ?count=N renders a gathering of N geese (FR-38: 12–30+) — also the stress test.
	function gathering(n: number): FlockEntry[] {
		const cols = Math.ceil(Math.sqrt(n * 2));
		return Array.from({ length: n }, (_, i) => {
			const row = Math.floor(i / cols);
			const col = i % cols;
			return {
				id: `g${i}`,
				character: CAST[i % CAST.length],
				mood: MOODS[i % MOODS.length],
				x: ((col + 0.5) / cols) * 100,
				y: 84 + row * 5 + ((i * 7) % 3),
				scale: 0.8 + ((i * 13) % 5) * 0.08,
				flip: i % 3 === 0,
				delay: -((i * 37) % 40) / 10
			};
		});
	}

	const count = $derived(Number(page.url.searchParams.get('count')) || 0);
	const flock = $derived(count > 0 ? gathering(count) : curated);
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
			<GooseScene>
				<Flock geese={flock} />
			</GooseScene>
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
