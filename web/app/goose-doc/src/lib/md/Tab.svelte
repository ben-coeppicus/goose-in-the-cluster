<script lang="ts">
	import type { Snippet } from 'svelte';
	import { getTabs } from './Tabs.svelte';

	let { title, children }: { title: string; children?: Snippet } = $props();

	const tabs = getTabs();
	const first = tabs.next() === 0;
</script>

<input type="radio" name={tabs.name} class="tab" role="tab" aria-label={title} checked={first} />
<div role="tabpanel" class="tab-content rounded-box border-base-300 bg-base-100 p-5">
	{@render children?.()}
</div>
