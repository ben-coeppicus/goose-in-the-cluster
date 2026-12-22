<script lang="ts">
	import '../app.css';
	import { onMount } from 'svelte';
	import { afterNavigate } from '$app/navigation';
	import { page } from '$app/state';
	import { Menu, Search, X } from '@lucide/svelte';
	import { GooseMark, LocaleSwitcher, ThemeToggle, initTheme } from '@goose/ui';
	import { m } from '#lib/paraglide/messages.js';
	import { getLocale, locales, localizeHref } from '#lib/paraglide/runtime.js';
	import { currentSlug, docHref } from '#lib/links.js';
	import Sidebar from '#lib/docs/Sidebar.svelte';
	import SearchDialog from '#lib/docs/SearchDialog.svelte';

	let { data, children } = $props();

	onMount(initTheme);

	let search = $state<SearchDialog>();
	let drawerOpen = $state(false);
	afterNavigate(() => (drawerOpen = false));

	const home = $derived(docHref(''));
	const current = $derived(currentSlug(page.url.pathname));
</script>

<svelte:head>
	{#if __SITE_URL__}
		{#each locales as l (l)}
			<link
				rel="alternate"
				hreflang={l}
				href={__SITE_URL__ + localizeHref(page.url.pathname, { locale: l })}
			/>
		{/each}
		<link
			rel="alternate"
			hreflang="x-default"
			href={__SITE_URL__ + localizeHref(page.url.pathname, { locale: 'en' })}
		/>
		<link rel="canonical" href={__SITE_URL__ + page.url.pathname} />
		<meta property="og:url" content={__SITE_URL__ + page.url.pathname} />
	{/if}
	<meta property="og:site_name" content="GOOSE" />
	<meta property="og:type" content="website" />
	<meta property="og:locale" content={getLocale().replace('-', '_')} />
</svelte:head>

<a
	href="#content"
	class="btn sr-only z-50 btn-primary focus:not-sr-only focus:fixed focus:start-3 focus:top-3"
>
	{m.skip_to_content()}
</a>

<SearchDialog bind:this={search} />

<div class="drawer lg:drawer-open">
	<input
		id="nav-drawer"
		type="checkbox"
		class="drawer-toggle"
		bind:checked={drawerOpen}
		aria-label={m.nav_menu_open()}
	/>

	<div class="drawer-content flex min-h-dvh min-w-0 flex-col bg-base-100">
		<header
			class="sticky top-0 z-30 flex h-14 items-center gap-2 border-b border-base-300 bg-base-100/90 px-3 backdrop-blur lg:px-6"
		>
			<label
				for="nav-drawer"
				class="btn btn-square btn-ghost lg:hidden"
				aria-label={m.nav_menu_open()}
			>
				<Menu size={20} />
			</label>
			<a href={home} class="flex items-center gap-2 font-mono font-bold lg:hidden">
				<GooseMark size={26} />
				<span>GOOSE</span>
			</a>
			<button
				class="btn hidden w-full max-w-sm flex-1 justify-start gap-2 border-base-300 btn-ghost font-normal text-base-content/60 sm:inline-flex"
				onclick={() => search?.open()}
			>
				<Search size={16} aria-hidden="true" />
				<span class="flex-1 text-start">{m.search_placeholder()}</span>
				<kbd class="kbd kbd-sm">⌘K</kbd>
			</button>
			<div class="flex-1"></div>
			<button
				class="btn btn-square btn-ghost sm:hidden"
				onclick={() => search?.open()}
				aria-label={m.search_label()}
			>
				<Search size={20} />
			</button>
			<span
				class="badge hidden badge-ghost font-mono sm:inline-flex"
				title={m.version_label({ version: data.version })}
			>
				{data.version}
			</span>
			<a
				class="btn btn-square btn-ghost"
				href="https://github.com/ben-coeppicus/goose-in-the-cluster"
				aria-label={m.github_label()}
			>
				<svg viewBox="0 0 24 24" width="20" height="20" fill="currentColor" aria-hidden="true">
					<path
						d="M12 .5C5.65.5.5 5.65.5 12c0 5.08 3.29 9.39 7.86 10.91.58.1.79-.25.79-.56v-2c-3.2.7-3.87-1.37-3.87-1.37-.52-1.33-1.28-1.69-1.28-1.69-1.04-.71.08-.7.08-.7 1.15.08 1.76 1.18 1.76 1.18 1.03 1.76 2.69 1.25 3.35.96.1-.75.4-1.25.73-1.54-2.55-.29-5.23-1.28-5.23-5.68 0-1.25.45-2.28 1.18-3.08-.12-.29-.51-1.46.11-3.05 0 0 .96-.31 3.15 1.18a10.9 10.9 0 0 1 5.74 0c2.19-1.49 3.15-1.18 3.15-1.18.62 1.59.23 2.76.11 3.05.74.8 1.18 1.83 1.18 3.08 0 4.41-2.69 5.38-5.25 5.67.41.36.78 1.06.78 2.14v3.17c0 .31.21.67.8.56A11.5 11.5 0 0 0 23.5 12C23.5 5.65 18.35.5 12 .5Z"
					/>
				</svg>
			</a>
			<!-- Link-based switcher so SvelteKit crawls and prerenders every locale. -->
			<LocaleSwitcher
				{locales}
				current={getLocale()}
				hrefFor={(locale) => localizeHref(page.url.pathname, { locale })}
				label={m.language_label()}
			/>
			<ThemeToggle label={m.theme_label()} />
		</header>

		<main id="content" class="flex-1">
			{@render children()}
		</main>

		<footer class="border-t border-base-300 px-5 py-6 text-sm text-base-content/60 lg:px-10">
			{m.footer_license()}
		</footer>
	</div>

	<div class="drawer-side z-40">
		<label for="nav-drawer" class="drawer-overlay" aria-label={m.nav_menu_close()}></label>
		<div class="flex min-h-full w-72 flex-col border-e border-base-300 bg-base-200">
			<div class="flex h-14 items-center justify-between px-5">
				<a
					href={home}
					class="flex items-center gap-2 font-mono text-lg font-bold"
					aria-label={m.brand_label()}
				>
					<GooseMark size={30} />
					<span>GOOSE</span>
					<span class="font-normal text-base-content/60">docs</span>
				</a>
				<label
					for="nav-drawer"
					class="btn btn-square btn-ghost btn-sm lg:hidden"
					aria-label={m.nav_menu_close()}
				>
					<X size={18} />
				</label>
			</div>
			<div class="min-w-0 flex-1 overflow-x-hidden overflow-y-auto pt-2">
				<Sidebar items={data.nav} {current} />
			</div>
		</div>
	</div>
</div>
