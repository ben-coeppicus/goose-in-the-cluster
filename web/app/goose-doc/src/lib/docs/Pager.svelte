<script lang="ts">
	import { ArrowLeft, ArrowRight } from '@lucide/svelte';
	import { m } from '#lib/paraglide/messages.js';
	import { docHref } from '#lib/links.js';

	type Item = { slug: string; title: string; prefix?: boolean };

	let { nav, current }: { nav: Item[]; current: string } = $props();

	// A detail page (a module under "Modules") pages from its parent entry.
	const index = $derived(
		nav.findIndex((i) => i.slug === current || (!!i.prefix && current.startsWith(`${i.slug}/`)))
	);
	const prev = $derived(index > 0 ? nav[index - 1] : undefined);
	const next = $derived(index >= 0 ? nav[index + 1] : undefined);
</script>

{#if prev || next}
	<nav class="grid gap-3 sm:grid-cols-2" aria-label="{m.page_prev()} / {m.page_next()}">
		{#if prev}
			<a
				href={docHref(prev.slug)}
				class="rounded-box border border-base-300 p-4 hover:border-primary"
			>
				<span class="flex items-center gap-1 text-xs text-base-content/60">
					<ArrowLeft size={14} class="rtl:rotate-180" aria-hidden="true" />{m.page_prev()}
				</span>
				<span class="mt-1 block font-medium">{prev.title}</span>
			</a>
		{:else}
			<span></span>
		{/if}
		{#if next}
			<a
				href={docHref(next.slug)}
				class="rounded-box border border-base-300 p-4 text-end hover:border-primary"
			>
				<span class="flex items-center justify-end gap-1 text-xs text-base-content/60">
					{m.page_next()}<ArrowRight size={14} class="rtl:rotate-180" aria-hidden="true" />
				</span>
				<span class="mt-1 block font-medium">{next.title}</span>
			</a>
		{/if}
	</nav>
{/if}
