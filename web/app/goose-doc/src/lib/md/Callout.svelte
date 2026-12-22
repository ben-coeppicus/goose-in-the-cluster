<script lang="ts">
	import type { Snippet } from 'svelte';
	import { Info, Lightbulb, OctagonAlert, TriangleAlert } from '@lucide/svelte';
	import { m } from '#lib/paraglide/messages.js';

	type Kind = 'note' | 'tip' | 'warning' | 'caution';

	let {
		kind = 'note',
		label,
		children
	}: { kind?: Kind; label?: Snippet; children?: Snippet } = $props();

	const icons = { note: Info, tip: Lightbulb, warning: TriangleAlert, caution: OctagonAlert };
	const titles = {
		note: () => m.callout_note(),
		tip: () => m.callout_tip(),
		warning: () => m.callout_warning(),
		caution: () => m.callout_caution()
	};
	const tones: Record<Kind, string> = {
		note: 'border-info bg-info/10 [--tone:var(--color-info)]',
		tip: 'border-success bg-success/10 [--tone:var(--color-success)]',
		warning: 'border-warning bg-warning/10 [--tone:var(--color-warning)]',
		caution: 'border-error bg-error/10 [--tone:var(--color-error)]'
	};
	const Icon = $derived(icons[kind]);
</script>

<aside class={['callout my-6 rounded-box border-s-4 p-4', tones[kind]]} role="note">
	<p class="mb-2 flex items-center gap-2 font-semibold">
		<Icon class="size-5 shrink-0" style="color: var(--tone)" aria-hidden="true" />
		{#if label}{@render label()}{:else}{titles[kind]()}{/if}
	</p>
	<div class="callout-body">{@render children?.()}</div>
</aside>
