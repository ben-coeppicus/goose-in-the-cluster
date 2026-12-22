<script lang="ts">
	import type { Snippet } from 'svelte';
	import { Languages, Pencil } from '@lucide/svelte';
	import { page } from '$app/state';
	import { m } from '#lib/paraglide/messages.js';
	import { currentSlug } from '#lib/links.js';
	import Toc from '#lib/docs/Toc.svelte';
	import Pager from '#lib/docs/Pager.svelte';

	type Heading = { depth: 2 | 3; text: string; id: string };

	let {
		title,
		summary,
		eyebrow,
		headings = [],
		translated = true,
		editFile,
		wide = false,
		indexed = true,
		children
	}: {
		title: string;
		summary?: string;
		eyebrow?: Snippet;
		headings?: Heading[];
		/** False when the body is the English fallback of another locale. */
		translated?: boolean;
		/** Repo path of the source file, for "Edit this page". */
		editFile?: string;
		/** Catalog pages use the full column; prose stays at a reading width. */
		wide?: boolean;
		/** Add to the search index. */
		indexed?: boolean;
		children: Snippet;
	} = $props();

	const editUrl = $derived(
		editFile ? `https://github.com/ben-coeppicus/goose-in-the-cluster/edit/main/${editFile}` : ''
	);
</script>

<svelte:head>
	<title>{title} · {m.app_title()}</title>
	{#if summary}<meta name="description" content={summary} />{/if}
	<meta property="og:title" content={title} />
	{#if summary}<meta property="og:description" content={summary} />{/if}
</svelte:head>

<div class="mx-auto flex w-full max-w-7xl gap-10 px-5 py-8 lg:px-10">
	<article class="min-w-0 flex-1" data-pagefind-body={indexed ? '' : undefined}>
		{#if !translated}
			<div
				role="status"
				class="mb-6 flex max-w-[46rem] items-start gap-3 rounded-box border border-base-300 bg-base-200 p-4 text-sm"
			>
				<Languages size={18} class="mt-0.5 shrink-0" aria-hidden="true" />
				<span>{m.untranslated_banner()}</span>
			</div>
		{/if}

		<header class="mb-8 max-w-[46rem]">
			{#if eyebrow}<div class="mb-3 text-sm">{@render eyebrow()}</div>{/if}
			<h1 class="text-4xl font-extrabold tracking-tight" data-pagefind-meta="title">{title}</h1>
			{#if summary}<p class="mt-3 text-lg text-base-content/70">{summary}</p>{/if}
		</header>

		<div class={wide ? '' : 'prose-doc'}>
			{@render children()}
		</div>

		<footer class="mt-14 max-w-[46rem] border-t border-base-300 pt-6">
			{#if editUrl}
				<p class="mb-6 text-sm">
					<a class="inline-flex link items-center gap-1.5 link-hover" href={editUrl}>
						<Pencil size={14} aria-hidden="true" />{m.edit_page()}
					</a>
				</p>
			{/if}
			<Pager nav={page.data.nav} current={currentSlug(page.url.pathname)} />
		</footer>
	</article>

	{#if headings.length > 1}
		<aside class="hidden w-56 shrink-0 xl:block">
			<div class="sticky top-20 max-h-[calc(100dvh-6rem)] overflow-y-auto">
				<Toc {headings} />
			</div>
		</aside>
	{/if}
</div>
