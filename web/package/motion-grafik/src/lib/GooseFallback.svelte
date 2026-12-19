<script lang="ts">
	/** Static 2D fallback for no-WebGL / low-bandwidth / accessibility (doc/architecture.md). */
	let { caption = '' }: { caption?: string } = $props();
</script>

<div class="flex h-full w-full flex-col items-center justify-center gap-2 bg-base-200">
	<span class="text-7xl" role="img" aria-label="goose">🪿</span>
	{#if caption}
		<p class="text-sm opacity-70">{caption}</p>
	{/if}
</div>
