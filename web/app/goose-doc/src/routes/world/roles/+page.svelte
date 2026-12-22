<script lang="ts">
	import { m } from '#lib/paraglide/messages.js';
	import { abilityLabel } from '#lib/labels.js';
	import DocPage from '#lib/docs/DocPage.svelte';

	let { data } = $props();
	const headings = $derived(
		data.roles.map((r) => ({ depth: 2 as const, text: r.title, id: r.id }))
	);
</script>

<DocPage title={m.catalog_roles()} summary={m.catalog_roles_lede()} {headings} wide>
	<div class="space-y-6">
		{#each data.roles as role (role.id)}
			<section id={role.id} class="scroll-mt-20 rounded-box border border-base-300 p-5">
				<h2 class="text-xl font-bold">{role.title}</h2>
				<p class="mt-2 text-base-content/80">{role.description}</p>
				<h3 class="mt-4 text-sm font-semibold">{m.section_abilities()}</h3>
				<ul class="mt-2 grid gap-3 md:grid-cols-2">
					{#each role.abilities as ability (ability.id)}
						<li class="rounded-field bg-base-200 p-3">
							<p class="flex items-center justify-between gap-2 font-medium">
								{ability.name}
								<span class="badge badge-ghost badge-sm">{abilityLabel(ability.kind)}</span>
							</p>
							<p class="mt-1 text-sm text-base-content/75">{ability.description}</p>
						</li>
					{/each}
				</ul>
			</section>
		{/each}
	</div>
</DocPage>
