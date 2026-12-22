<script lang="ts">
	import '../app.css';
	import { onMount } from 'svelte';
	import { page } from '$app/state';
	import { resolve } from '$app/paths';
	import type { Path } from '$app/types';
	import { House } from '@lucide/svelte';
	import { AppShell, LocaleSwitcher, ThemeToggle, initTheme, type RailItem } from '@goose/ui';
	import { m } from '#lib/paraglide/messages.js';
	import { deLocalizeHref, getLocale, locales, localizeHref } from '#lib/paraglide/runtime.js';

	let { children } = $props();

	onMount(initTheme);

	const home = $derived(resolve(localizeHref('/') as Path));
	const items = $derived<RailItem[]>([
		{ href: home, label: m.nav_home(), icon: House, exact: true }
	]);
</script>

<AppShell
	{items}
	current={deLocalizeHref(page.url.pathname)}
	brandHref={home}
	brandLabel={m.brand_label()}
	labels={{
		nav: m.nav_label(),
		connection: { live: '', connecting: '', offline: '' },
		health: { ok: '', warn: '', critical: '', unknown: '' }
	}}
>
	{#snippet controls(placement)}
		<ThemeToggle label={m.theme_label()} placement={placement === 'rail' ? 'rail' : 'default'} />
		<!-- Link-based switcher so SvelteKit crawls and prerenders every locale. -->
		<LocaleSwitcher
			{locales}
			current={getLocale()}
			hrefFor={(locale) => resolve(localizeHref(page.url.pathname, { locale }) as Path)}
			label={m.language_label()}
			placement={placement === 'rail' ? 'rail' : 'default'}
		/>
	{/snippet}
	{@render children()}
</AppShell>
