<script lang="ts">
	import '../app.css';
	import { onMount } from 'svelte';
	import { page } from '$app/state';
	import { resolve } from '$app/paths';
	import { House, LayoutDashboard } from '@lucide/svelte';
	import { AppShell, LocaleSwitcher, ThemeToggle, initTheme, type RailItem } from '@goose/ui';
	import { m } from '#lib/paraglide/messages.js';
	import { getLocale, locales, setLocale } from '#lib/paraglide/runtime.js';
	import { createRailStatus } from '../lib/status.svelte.js';

	let { children } = $props();

	const rail = createRailStatus();
	onMount(() => {
		initTheme();
		return rail.start();
	});

	const items = $derived<RailItem[]>([
		{ href: resolve('/'), label: m.nav_home(), icon: House, exact: true },
		{ href: resolve('/dashboard'), label: m.nav_dashboard(), icon: LayoutDashboard }
	]);
</script>

<AppShell
	{items}
	current={page.url.pathname}
	status={rail.status}
	brandHref={resolve('/')}
	brandLabel={m.brand_label()}
	labels={{
		nav: m.nav_label(),
		connection: {
			live: m.connection_live(),
			connecting: m.connection_connecting(),
			offline: m.connection_offline()
		},
		health: {
			ok: m.health_ok(),
			warn: m.health_warn(),
			critical: m.health_critical(),
			unknown: m.health_unknown()
		}
	}}
>
	{#snippet controls(placement)}
		<ThemeToggle label={m.theme_label()} placement={placement === 'rail' ? 'rail' : 'default'} />
		<LocaleSwitcher
			{locales}
			current={getLocale()}
			onselect={(locale) => setLocale(locale)}
			label={m.language_label()}
			placement={placement === 'rail' ? 'rail' : 'default'}
		/>
	{/snippet}
	{@render children()}
</AppShell>
