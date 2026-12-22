<script lang="ts">
	import { m } from '#lib/paraglide/messages.js';
	import { docHref } from '#lib/links.js';
	import { domainLabel } from '#lib/labels.js';
	import DocPage from '#lib/docs/DocPage.svelte';

	let { data } = $props();
</script>

<DocPage title={m.catalog_companies()} summary={m.catalog_companies_lede()} wide>
	<ul class="grid gap-4 sm:grid-cols-2">
		{#each data.companies as c (c.slug)}
			<li>
				<a
					href={docHref(`world/companies/${c.slug}`)}
					class="flex h-full flex-col gap-3 rounded-box border border-base-300 bg-base-100 p-5 transition-colors hover:border-primary"
				>
					<div class="flex items-center justify-between gap-2">
						<h2 class="text-xl font-bold">{c.name}</h2>
						<span class="badge badge-outline">{domainLabel(c.domain)}</span>
					</div>
					<p class="font-mono text-xs text-base-content/60">{c.industry}</p>
					<p class="flex-1 text-base-content/80">{c.tagline}</p>
				</a>
			</li>
		{/each}
	</ul>
</DocPage>
