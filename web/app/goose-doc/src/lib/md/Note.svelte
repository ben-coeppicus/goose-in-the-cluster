<script lang="ts">
	import type { Snippet } from 'svelte';
	import Callout from './Callout.svelte';
	let { label, children }: { label?: Snippet; children?: Snippet } = $props();
</script>

<Callout kind="note" {label} {children} />
