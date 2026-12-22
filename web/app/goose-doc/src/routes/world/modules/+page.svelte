<script lang="ts">
	import { m } from '#lib/paraglide/messages.js';
	import { docHref } from '#lib/links.js';
	import { difficultyLabel, frameLabel, lengthLabel } from '#lib/labels.js';
	import DocPage from '#lib/docs/DocPage.svelte';

	let { data } = $props();

	let length = $state('');
	let difficulty = $state('');
	let frame = $state('');
	let players = $state('');

	const uniq = (xs: string[]) => [...new Set(xs)];
	const lengths = $derived(
		['short', 'medium', 'long', 'capstone'].filter((l) =>
			data.modules.some((x) => x.lengthBand === l)
		)
	);
	const difficulties = $derived(
		['gentle', 'standard', 'spicy'].filter((d) => data.modules.some((x) => x.difficulty === d))
	);
	const frames = $derived(uniq(data.modules.flatMap((x) => x.frames)));

	const shown = $derived(
		data.modules.filter(
			(x) =>
				(!length || x.lengthBand === length) &&
				(!difficulty || x.difficulty === difficulty) &&
				(!frame || x.frames.includes(frame)) &&
				(!players || (x.minPlayers <= +players && +players <= x.maxPlayers))
		)
	);
	const filtered = $derived(!!(length || difficulty || frame || players));
	const reset = () => {
		length = difficulty = frame = players = '';
	};
</script>

<DocPage title={m.catalog_modules()} summary={m.catalog_modules_lede()} wide>
	<form class="mb-6 flex flex-wrap items-end gap-3" onsubmit={(e) => e.preventDefault()}>
		<label class="grid gap-1 text-sm">
			<span class="font-medium">{m.filter_length()}</span>
			<select class="select select-sm" bind:value={length}>
				<option value="">{m.filter_any()}</option>
				{#each lengths as l (l)}<option value={l}>{lengthLabel(l)}</option>{/each}
			</select>
		</label>
		<label class="grid gap-1 text-sm">
			<span class="font-medium">{m.filter_difficulty()}</span>
			<select class="select select-sm" bind:value={difficulty}>
				<option value="">{m.filter_any()}</option>
				{#each difficulties as d (d)}<option value={d}>{difficultyLabel(d)}</option>{/each}
			</select>
		</label>
		<label class="grid gap-1 text-sm">
			<span class="font-medium">{m.filter_frame()}</span>
			<select class="select select-sm" bind:value={frame}>
				<option value="">{m.filter_any()}</option>
				{#each frames as f (f)}<option value={f}>{frameLabel(f)}</option>{/each}
			</select>
		</label>
		<label class="grid gap-1 text-sm">
			<span class="font-medium">{m.filter_players()}</span>
			<input
				class="input w-24 input-sm"
				type="number"
				min="1"
				max="30"
				placeholder={m.filter_any()}
				bind:value={players}
			/>
		</label>
		{#if filtered}
			<button type="button" class="btn btn-ghost btn-sm" onclick={reset}>{m.filter_reset()}</button>
		{/if}
		<p class="ms-auto text-sm text-base-content/60" aria-live="polite">
			{m.filter_count({ count: shown.length, total: data.modules.length })}
		</p>
	</form>

	{#if shown.length === 0}
		<p
			class="rounded-box border border-dashed border-base-300 p-8 text-center text-base-content/70"
		>
			{m.filter_none()}
		</p>
	{:else}
		<ul class="grid gap-4 md:grid-cols-2">
			{#each shown as mod (mod.slug)}
				<li>
					<a
						href={docHref(`world/modules/${mod.slug}`)}
						class="flex h-full flex-col gap-3 rounded-box border border-base-300 bg-base-100 p-5 transition-colors hover:border-primary"
					>
						<div>
							<h2 class="text-lg font-bold">{mod.title}</h2>
							{#if mod.companySlug}
								<p class="font-mono text-xs text-base-content/60">
									{data.companies[mod.companySlug]}
								</p>
							{/if}
						</div>
						<p class="flex-1 text-sm text-base-content/80">{mod.tagline}</p>
						<div class="flex flex-wrap gap-1.5">
							<span class="badge badge-outline badge-sm">{lengthLabel(mod.lengthBand)}</span>
							<span class="badge badge-outline badge-sm">{difficultyLabel(mod.difficulty)}</span>
							{#each mod.frames as f (f)}
								<span class="badge badge-ghost badge-sm">{frameLabel(f)}</span>
							{/each}
						</div>
					</a>
				</li>
			{/each}
		</ul>
	{/if}
</DocPage>
