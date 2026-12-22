<script lang="ts" module>
	import type { Component } from 'svelte';
	import type { Connection, Health } from '../rail.js';

	export interface RailItem {
		href: string;
		label: string;
		icon: Component<{ size?: number }>;
		/** Match only this exact path, not nested ones. */
		exact?: boolean;
	}

	export interface RailLabels {
		nav: string;
		connection: Record<Connection, string>;
		health: Record<Health, string>;
	}

	/** Where the controls popovers open: beside the rail, or below the narrow-screen strip. */
	export type RailPlacement = 'rail' | 'strip';
</script>

<script lang="ts">
	import type { Snippet } from 'svelte';
	import { onMount } from 'svelte';
	import {
		CircleCheck,
		CircleDashed,
		LoaderCircle,
		OctagonAlert,
		Radio,
		TriangleAlert,
		WifiOff
	} from '@lucide/svelte';
	import GooseMark from './GooseMark.svelte';
	import { createIdleHider } from '../idle.js';
	import { isActive, type RailStatus } from '../rail.js';

	let {
		items,
		current,
		status = {},
		labels,
		brandHref,
		brandLabel,
		autoHide = false,
		idleDelay = 5000,
		controls
	}: {
		items: RailItem[];
		/** Current pathname, comparable with each item's href. */
		current: string;
		status?: RailStatus;
		labels: RailLabels;
		brandHref: string;
		brandLabel: string;
		/** Fade out after `idleDelay` ms without input (the stage on a TV). */
		autoHide?: boolean;
		idleDelay?: number;
		controls?: Snippet<[RailPlacement]>;
	} = $props();

	// daisyUI tooltips: beside the rail (mirrored in RTL), below the narrow-screen strip.
	const TIP_RAIL = 'tooltip tooltip-right rtl:tooltip-left';
	const TIP_STRIP = 'tooltip tooltip-bottom';

	let visible = $state(true);

	onMount(() => {
		if (!autoHide) return;
		const hider = createIdleHider({ delay: idleDelay, onChange: (v) => (visible = v) });
		const poke = () => hider.poke();
		const events = ['pointermove', 'pointerdown', 'keydown', 'touchstart'] as const;
		for (const e of events) window.addEventListener(e, poke, { passive: true });
		return () => {
			for (const e of events) window.removeEventListener(e, poke);
			hider.destroy();
		};
	});

	// A hidden rail still takes keyboard focus; focusing into it shows it (see onfocusin).
	const fade = $derived(
		`transition-opacity duration-500 motion-reduce:transition-none ${visible ? '' : 'opacity-0'}`
	);
</script>

{#snippet brand(tip: string)}
	<a
		href={brandHref}
		class="flex items-center justify-center rounded-box p-1 text-base-content {tip}"
		aria-label={brandLabel}
		data-tip={brandLabel}
	>
		<GooseMark size={36} />
	</a>
{/snippet}

{#snippet indicators(tip: string)}
	{#if status.connection}
		<div
			role="status"
			class="flex size-8 items-center justify-center {tip}"
			data-tip={labels.connection[status.connection]}
			aria-label={labels.connection[status.connection]}
			data-status="connection"
			data-value={status.connection}
		>
			{#if status.connection === 'live'}
				<Radio size={22} class="text-success" aria-hidden="true" />
			{:else if status.connection === 'connecting'}
				<LoaderCircle
					size={22}
					class="animate-spin text-warning motion-reduce:animate-none"
					aria-hidden="true"
				/>
			{:else}
				<WifiOff size={22} class="text-error" aria-hidden="true" />
			{/if}
		</div>
	{/if}
	{#if status.health}
		<div
			role="status"
			class="flex size-8 items-center justify-center {tip}"
			data-tip={labels.health[status.health]}
			aria-label={labels.health[status.health]}
			data-status="health"
			data-value={status.health}
		>
			{#if status.health === 'ok'}
				<CircleCheck size={22} class="text-success" aria-hidden="true" />
			{:else if status.health === 'warn'}
				<TriangleAlert size={22} class="text-warning" aria-hidden="true" />
			{:else if status.health === 'critical'}
				<OctagonAlert size={22} class="text-error" aria-hidden="true" />
			{:else}
				<CircleDashed size={22} class="opacity-60" aria-hidden="true" />
			{/if}
		</div>
	{/if}
{/snippet}

<!-- Wide screens: a fixed, non-expanding rail. -->
<aside
	class="fixed inset-y-0 start-0 z-40 hidden w-16 flex-col items-center gap-3 border-e border-base-300 bg-base-100 py-3 md:flex {fade}"
	data-testid="nav-rail"
	onfocusin={() => (visible = true)}
>
	{@render brand(TIP_RAIL)}
	<nav aria-label={labels.nav} class="w-full">
		<ul class="flex w-full flex-col gap-1 p-1">
			{#each items as item (item.href)}
				<li class="w-full {TIP_RAIL}" data-tip={item.label}>
					<a
						href={item.href}
						class={[
							'btn aspect-square h-auto w-full flex-col justify-center gap-1 p-0.5 text-[9px] leading-tight font-medium tracking-tighter',
							isActive(item, current) ? 'btn-soft btn-primary' : 'btn-ghost'
						]}
						aria-current={isActive(item, current) ? 'page' : undefined}
					>
						<item.icon size={22} />
						<span class="w-full text-center break-words">{item.label}</span>
					</a>
				</li>
			{/each}
		</ul>
	</nav>
	<div class="mt-auto flex flex-col items-center gap-1">
		{@render indicators(TIP_RAIL)}
		{@render controls?.('rail')}
	</div>
</aside>

<!-- Narrow screens: a compact top strip and a bottom dock. -->
<header
	class="fixed inset-x-0 top-0 z-40 flex h-12 items-center gap-1 border-b border-base-300 bg-base-100 px-2 md:hidden {fade}"
>
	{@render brand(TIP_STRIP)}
	<div class="ms-auto flex items-center gap-1">
		{@render indicators(TIP_STRIP)}
		{@render controls?.('strip')}
	</div>
</header>
<nav class="dock z-40 md:hidden {fade}" aria-label={labels.nav}>
	{#each items as item (item.href)}
		<a
			href={item.href}
			class={{ 'dock-active': isActive(item, current) }}
			aria-current={isActive(item, current) ? 'page' : undefined}
		>
			<item.icon size={22} />
			<span class="dock-label">{item.label}</span>
		</a>
	{/each}
</nav>
