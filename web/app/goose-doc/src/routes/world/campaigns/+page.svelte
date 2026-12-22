<script lang="ts">
	import { m } from '#lib/paraglide/messages.js';
	import { docHref } from '#lib/links.js';
	import { renderInline } from '#lib/inline.js';
	import DocPage from '#lib/docs/DocPage.svelte';

	let { data } = $props();
</script>

<DocPage title={m.catalog_campaigns()} summary={m.catalog_campaigns_lede()} wide>
	{#each data.campaigns as c (c.slug)}
		<section class="mb-10 rounded-box border border-base-300 p-6">
			<h2 class="text-2xl font-bold">{c.title}</h2>
			<p class="mt-1 text-base-content/70">{c.tagline}</p>
			<p class="mt-4 max-w-[46rem]">{@html renderInline(c.intro)}</p>
			<h3 class="mt-6 mb-3 text-sm font-semibold">{m.section_chapters()}</h3>
			<ol class="space-y-2">
				{#each c.chapters as ch (ch.id)}
					<li>
						<a
							class="flex flex-wrap items-baseline justify-between gap-2 rounded-field border border-base-300 p-3 hover:border-primary"
							href={docHref(`world/modules/${ch.moduleSlug}`)}
						>
							<span class="font-medium">{ch.title}</span>
							{#if ch.moduleTitle}<span class="text-sm text-base-content/60">
									{ch.moduleTitle}
								</span>{/if}
						</a>
					</li>
				{/each}
			</ol>
		</section>
	{/each}
</DocPage>
