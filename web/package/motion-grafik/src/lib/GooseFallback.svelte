<script lang="ts">
	import Goose from './Goose.svelte';

	/**
	 * Static fallback for low-bandwidth mode and accessibility (NFR-1/7). It is
	 * the same code-defined rig with animation off — real goose art, not an
	 * emoji, and far cheaper than the old WebGL probe path.
	 */
	let {
		caption = '',
		character = 'default'
	}: {
		caption?: string;
		character?: string;
	} = $props();
</script>

<div class="flex h-full w-full flex-col items-center justify-center gap-2 bg-base-200">
	<div class="h-40 w-40">
		<Goose {character} still shadow={false} title="goose" />
	</div>
	{#if caption}
		<p class="text-sm opacity-70">{caption}</p>
	{/if}
</div>
