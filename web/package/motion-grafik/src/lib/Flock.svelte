<script lang="ts">
	import Goose from './Goose.svelte';
	import type { FlockEntry } from './rig/types.js';

	/**
	 * Many geese in one scene (the stage flock, 30+ at gatherings). Each is the
	 * same CSS-driven SVG rig; per-goose `delay` desynchronizes the loops. No
	 * WebGL, no per-frame JS — cheap enough for a whole gathering.
	 */
	let {
		geese,
		baseWidth = 13
	}: {
		geese: FlockEntry[];
		/** Base goose width as a percentage of the scene width. */
		baseWidth?: number;
	} = $props();
</script>

<div class="relative h-full w-full">
	{#each geese as g (g.id)}
		<div
			class="absolute aspect-square"
			style="left:{g.x}%;top:{g.y}%;width:{baseWidth *
				(g.scale ?? 1)}%;transform:translate(-50%,-100%)"
		>
			<Goose
				character={g.character ?? 'default'}
				mood={g.mood ?? 'idle'}
				flip={g.flip ?? false}
				delay={g.delay ?? 0}
				title={g.character ?? 'goose'}
			/>
		</div>
	{/each}
</div>
