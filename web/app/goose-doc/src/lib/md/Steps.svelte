<script lang="ts">
	import type { Snippet } from 'svelte';
	let { children }: { children?: Snippet } = $props();
</script>

<!-- Wraps an ordered list; numbering and the rail are pure CSS (app.css `.steps`). -->
<div class="steps my-6">{@render children?.()}</div>
