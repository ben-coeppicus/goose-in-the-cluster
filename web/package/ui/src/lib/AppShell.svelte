<script lang="ts">
	import type { ComponentProps, Snippet } from 'svelte';
	import NavRail from './NavRail.svelte';

	let { children, ...rail }: ComponentProps<typeof NavRail> & { children: Snippet } = $props();
</script>

<NavRail {...rail} />
<div class="flex min-h-dvh flex-col bg-base-200 max-md:pt-12 max-md:pb-16 md:ps-16">
	{@render children()}
</div>
