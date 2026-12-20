<script lang="ts">
	import type { Snippet } from 'svelte';

	/**
	 * The 2D stage: a flat sky + ground backdrop (replaces the old 3D camera,
	 * lights and ground plane). Render Goose / Flock as children. Pure flat
	 * fills; colors are props so apps can theme them.
	 */
	let {
		children,
		sky = '#e0f2fe',
		ground = '#86efac',
		groundHeight = 22
	}: {
		children: Snippet;
		sky?: string;
		ground?: string;
		/** Ground strip height as a percentage of the scene. */
		groundHeight?: number;
	} = $props();
</script>

<div class="relative h-full w-full overflow-hidden" style="background:{sky}">
	<svg
		class="pointer-events-none absolute inset-0 h-full w-full"
		viewBox="0 0 100 100"
		preserveAspectRatio="none"
		aria-hidden="true"
	>
		<ellipse cx="20" cy="16" rx="11" ry="4" fill="#ffffff" opacity="0.7" />
		<ellipse cx="72" cy="11" rx="15" ry="5" fill="#ffffff" opacity="0.6" />
	</svg>
	<div class="absolute inset-x-0 bottom-0" style="height:{groundHeight}%;background:{ground}"></div>
	<div class="absolute inset-0">
		{@render children()}
	</div>
</div>
