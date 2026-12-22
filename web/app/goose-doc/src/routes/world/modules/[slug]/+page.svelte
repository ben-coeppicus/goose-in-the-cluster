<script lang="ts">
	import { m } from '#lib/paraglide/messages.js';
	import { docHref } from '#lib/links.js';
	import {
		clusterLabel,
		difficultyLabel,
		frameLabel,
		knobLabel,
		lengthLabel,
		scoreLabel
	} from '#lib/labels.js';
	import { renderInline } from '#lib/inline.js';
	import DocPage from '#lib/docs/DocPage.svelte';

	let { data } = $props();
	const mod = $derived(data.module);
	const players = $derived(
		mod.minPlayers === 1
			? m.players_solo_up({ max: mod.maxPlayers })
			: m.players_range({ min: mod.minPlayers, max: mod.maxPlayers })
	);
	const headings = $derived([
		{ depth: 2 as const, text: m.section_premise(), id: 'premise' },
		{ depth: 2 as const, text: m.section_knobs(), id: 'knobs' },
		{ depth: 2 as const, text: m.section_scoring(), id: 'scoring' }
	]);
	// Concept tier is 1–5; the other knobs are 0–100; weights sum to 1.
	const knobs = $derived(Object.entries(mod.difficultyKnobs));
	const weights = $derived(Object.entries(mod.scoringWeights).sort((a, b) => b[1] - a[1]));
</script>

<DocPage title={mod.title} summary={mod.tagline} {headings} wide>
	{#snippet eyebrow()}
		<a class="link link-hover" href={docHref('world/modules')}>← {m.catalog_back_modules()}</a>
	{/snippet}

	<div class="prose-doc">
		<h2 id="premise">{m.section_premise()}</h2>
		<p>{@html renderInline(mod.premise)}</p>
	</div>

	<dl class="my-6 grid gap-x-8 gap-y-4 rounded-box border border-base-300 p-5 sm:grid-cols-2">
		<div>
			<dt class="text-xs text-base-content/60">{m.fact_players()}</dt>
			<dd class="font-medium">{players}</dd>
		</div>
		<div>
			<dt class="text-xs text-base-content/60">{m.fact_length()}</dt>
			<dd class="font-medium">{lengthLabel(mod.lengthBand)}</dd>
		</div>
		<div>
			<dt class="text-xs text-base-content/60">{m.fact_difficulty()}</dt>
			<dd class="font-medium">{difficultyLabel(mod.difficulty)}</dd>
		</div>
		<div>
			<dt class="text-xs text-base-content/60">{m.fact_frames()}</dt>
			<dd class="font-medium">{mod.frames.map(frameLabel).join(' · ')}</dd>
		</div>
		<div>
			<dt class="text-xs text-base-content/60">{m.fact_cluster()}</dt>
			<dd class="font-medium">{mod.clusterPaths.map(clusterLabel).join(' · ')}</dd>
		</div>
		{#if data.company}
			<div>
				<dt class="text-xs text-base-content/60">{m.fact_company()}</dt>
				<dd class="font-medium">
					<a class="link" href={docHref(`world/companies/${mod.companySlug}`)}>{data.company}</a>
				</dd>
			</div>
		{/if}
		{#if data.campaign}
			<div>
				<dt class="text-xs text-base-content/60">{m.fact_campaign()}</dt>
				<dd class="font-medium">
					<a class="link" href={docHref('world/campaigns')}>{data.campaign}</a>
				</dd>
			</div>
		{/if}
		{#if mod.tools.length}
			<div>
				<dt class="text-xs text-base-content/60">{m.fact_tools()}</dt>
				<dd class="font-mono text-sm font-medium">{mod.tools.join(', ')}</dd>
			</div>
		{/if}
		{#if data.roles.length}
			<div class="sm:col-span-2">
				<dt class="text-xs text-base-content/60">{m.fact_roles()}</dt>
				<dd class="mt-1 flex flex-wrap gap-1.5">
					{#each data.roles as r (r.id)}
						<a class="badge badge-outline" href="{docHref('world/roles')}#{r.id}">{r.title}</a>
					{/each}
				</dd>
			</div>
		{/if}
		{#if data.knowledge.length}
			<div class="sm:col-span-2">
				<dt class="text-xs text-base-content/60">{m.fact_knowledge()}</dt>
				<dd class="mt-1 flex flex-wrap gap-1.5">
					{#each data.knowledge as k (k.id)}
						<a class="badge badge-ghost" href="{docHref('world/badges')}#{k.id}">{k.title}</a>
					{/each}
				</dd>
			</div>
		{/if}
		{#if data.concepts.length}
			<div class="sm:col-span-2">
				<dt class="text-xs text-base-content/60">{m.fact_concepts()}</dt>
				<dd class="mt-1 flex flex-wrap gap-1.5">
					{#each data.concepts as k (k.id)}
						<a class="badge badge-soft badge-primary" href="{docHref('world/badges')}#{k.id}">
							{k.title}
						</a>
					{/each}
				</dd>
			</div>
		{/if}
	</dl>

	<div class="prose-doc mt-10"><h2 id="knobs">{m.section_knobs()}</h2></div>
	<ul class="mt-4 grid gap-3 sm:grid-cols-2">
		{#each knobs as [key, value] (key)}
			<li>
				<div class="flex justify-between text-sm">
					<span>{knobLabel(key)}</span>
					<span class="font-mono">{key === 'conceptTier' ? `${value} / 5` : `${value}`}</span>
				</div>
				<progress
					class="progress progress-primary"
					{value}
					max={key === 'conceptTier' ? 5 : 100}
					aria-label={knobLabel(key)}
				></progress>
			</li>
		{/each}
	</ul>
	<p class="mt-2 mb-10 text-xs text-base-content/60">{m.knob_note()}</p>

	<div class="prose-doc"><h2 id="scoring">{m.section_scoring()}</h2></div>
	<ul class="mt-4 grid gap-3 sm:grid-cols-2">
		{#each weights as [key, value] (key)}
			<li>
				<div class="flex justify-between text-sm">
					<span>{scoreLabel(key)}</span><span class="font-mono">{Math.round(value * 100)}%</span>
				</div>
				<progress
					class="progress progress-secondary"
					value={value * 100}
					max="40"
					aria-label={scoreLabel(key)}
				></progress>
			</li>
		{/each}
	</ul>
</DocPage>
