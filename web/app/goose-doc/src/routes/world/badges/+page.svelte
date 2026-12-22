<script lang="ts">
	import { m } from '#lib/paraglide/messages.js';
	import { docHref } from '#lib/links.js';
	import { domainLabel } from '#lib/labels.js';
	import DocPage from '#lib/docs/DocPage.svelte';

	let { data } = $props();
	const headings = $derived(
		data.groups.map((g) => ({ depth: 2 as const, text: domainLabel(g.domain), id: g.domain }))
	);
</script>

<DocPage title={m.catalog_badges()} summary={m.catalog_badges_lede()} {headings} wide>
	{#each data.groups as group (group.domain)}
		<section class="mb-10">
			<h2 id={group.domain} class="mb-4 scroll-mt-20 text-2xl font-bold">
				{domainLabel(group.domain)}
				<span class="ms-2 font-mono text-sm font-normal text-base-content/50">
					{group.badges.length}
				</span>
			</h2>
			<ul class="grid gap-3 md:grid-cols-2">
				{#each group.badges as badge (badge.id)}
					<li
						id={badge.id}
						class="scroll-mt-20 rounded-box border border-base-300 p-4 target:border-primary target:ring-2 target:ring-primary/30"
					>
						<p class="font-semibold">{badge.title}</p>
						<p class="mt-1 text-sm text-base-content/75">{badge.description}</p>
						{#if badge.modules.length}
							<p class="mt-3 flex flex-wrap gap-1.5">
								{#each badge.modules as mod (mod.slug)}
									<a
										class="badge badge-soft badge-sm badge-primary"
										href={docHref(`world/modules/${mod.slug}`)}
									>
										{mod.title}
									</a>
								{/each}
							</p>
						{/if}
					</li>
				{/each}
			</ul>
		</section>
	{/each}
</DocPage>
