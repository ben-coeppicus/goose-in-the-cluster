<script lang="ts">
	import { m } from '#lib/paraglide/messages.js';
	import { docHref } from '#lib/links.js';
	import { domainLabel } from '#lib/labels.js';
	import { renderInline } from '#lib/inline.js';
	import DocPage from '#lib/docs/DocPage.svelte';

	let { data } = $props();
	const c = $derived(data.company);
	const headings = $derived([
		{ depth: 2 as const, text: m.section_cast(), id: 'cast' },
		{ depth: 2 as const, text: m.section_apps(), id: 'applications' },
		...(data.modules.length
			? [{ depth: 2 as const, text: m.section_modules_here({ company: c.name }), id: 'modules' }]
			: [])
	]);
</script>

<DocPage title={c.name} summary={c.tagline} {headings} wide>
	{#snippet eyebrow()}
		<a class="link link-hover" href={docHref('world/companies')}>← {m.catalog_back_companies()}</a>
		<span class="mx-2 text-base-content/40">·</span>
		<span class="font-mono">{c.industry}</span>
		<span class="ms-2 badge badge-outline badge-sm">{domainLabel(c.domain)}</span>
	{/snippet}

	<div class="prose-doc">
		<p>{@html renderInline(c.intro)}</p>

		<h2 id="cast">{m.section_cast()}</h2>
	</div>
	<ul class="mt-4 grid gap-3 sm:grid-cols-2">
		{#each c.cast as member (member.id)}
			<li class="rounded-box border border-base-300 p-4">
				<p class="font-semibold">{member.name}</p>
				<p class="mt-1 text-sm text-base-content/70">{member.appearance}</p>
			</li>
		{/each}
	</ul>

	<div class="prose-doc mt-10"><h2 id="applications">{m.section_apps()}</h2></div>
	<ul class="mt-4 grid gap-3 sm:grid-cols-2">
		{#each c.applications as app (app.slug)}
			<li class="rounded-box border border-base-300 p-4">
				<p class="font-mono font-semibold">{app.name}</p>
				<p class="text-xs text-base-content/60">{app.architecture}</p>
				<p class="mt-2 text-sm">{app.description}</p>
			</li>
		{/each}
	</ul>

	{#if data.modules.length}
		<div class="prose-doc mt-10">
			<h2 id="modules">{m.section_modules_here({ company: c.name })}</h2>
		</div>
		<ul class="mt-4 space-y-3">
			{#each data.modules as mod (mod.slug)}
				<li>
					<a
						href={docHref(`world/modules/${mod.slug}`)}
						class="block rounded-box border border-base-300 p-4 hover:border-primary"
					>
						<span class="font-semibold">{mod.title}</span>
						<span class="mt-1 block text-sm text-base-content/70">{mod.tagline}</span>
					</a>
				</li>
			{/each}
		</ul>
	{/if}
</DocPage>
