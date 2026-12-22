<script lang="ts">
	import { m } from '#lib/paraglide/messages.js';
	import { docHref } from '#lib/links.js';

	type Item = { slug: string; title: string; section: string; prefix?: boolean };

	let { items, current }: { items: Item[]; current: string } = $props();

	const titles: Record<string, () => string> = {
		'get-started': () => m.section_get_started(),
		play: () => m.section_play(),
		world: () => m.section_world(),
		'run-extend': () => m.section_run_extend()
	};

	// Sections in the order the server sent them (already sidebar order).
	const isCurrent = (i: Item) =>
		i.slug === current || (!!i.prefix && current.startsWith(`${i.slug}/`));

	const groups = $derived(
		items
			.reduce<{ section: string; items: Item[] }[]>((acc, item) => {
				const last = acc.at(-1);
				if (last?.section === item.section) last.items.push(item);
				else acc.push({ section: item.section, items: [item] });
				return acc;
			}, [])
			.map((g) => ({ ...g, open: g.items.some(isCurrent) }))
	);
</script>

<nav aria-label={m.nav_label()} class="px-3 pb-8">
	<ul class="menu w-full flex-nowrap gap-1 p-0 [&_a]:break-words [&_ul]:whitespace-normal">
		{#each groups as group (group.section)}
			<li>
				<details open={group.open}>
					<summary class="font-semibold">{titles[group.section]?.() ?? group.section}</summary>
					<ul>
						{#each group.items as item (item.slug)}
							<li>
								<a
									href={docHref(item.slug)}
									aria-current={isCurrent(item) ? 'page' : undefined}
									class={{ 'menu-active': isCurrent(item) }}
								>
									{item.title}
								</a>
							</li>
						{/each}
					</ul>
				</details>
			</li>
		{/each}
	</ul>
</nav>
