<script lang="ts">
	import '../app.css';
	import { onMount } from 'svelte';
	import { page } from '$app/state';
	import { resolve } from '$app/paths';
	import type { Path } from '$app/types';
	import { LocaleSwitcher, ThemeToggle, initTheme } from '@goose/ui';
	import { m } from '#lib/paraglide/messages.js';
	import { getLocale, locales, localizeHref } from '#lib/paraglide/runtime.js';

	let { children } = $props();

	onMount(initTheme);
</script>

<div class="min-h-screen bg-base-200">
	<header class="navbar bg-base-100 shadow-sm">
		<div class="flex-1 px-4 text-xl font-bold">
			<a href={resolve(localizeHref('/') as Path)}>🪿 {m.app_title()}</a>
		</div>
		<div class="flex items-center gap-1 px-2">
			<!-- Link-based switcher so SvelteKit crawls and prerenders every locale. -->
			<LocaleSwitcher
				{locales}
				current={getLocale()}
				hrefFor={(locale) => resolve(localizeHref(page.url.pathname, { locale }) as Path)}
				label={m.language_label()}
			/>
			<ThemeToggle label={m.theme_label()} />
		</div>
	</header>
	<main class="mx-auto max-w-4xl p-6">
		{@render children()}
	</main>
</div>
