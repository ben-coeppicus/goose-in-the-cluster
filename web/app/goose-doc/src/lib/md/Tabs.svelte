<script lang="ts" module>
	import { createContext } from 'svelte';

	/** Shared by a Tabs group so its Tab children share a radio group and know who is first. */
	export type TabsContext = { name: string; next: () => number };
	export const [getTabs, setTabs] = createContext<TabsContext>();
</script>

<script lang="ts">
	import type { Snippet } from 'svelte';

	let { children }: { children?: Snippet } = $props();

	const id = $props.id();
	let count = 0;
	setTabs({ name: `tabs-${id}`, next: () => count++ });
</script>

<!-- daisyUI radio tabs: every panel is in the HTML, so it prerenders, searches and works without JS. -->
<div role="tablist" class="tabs-lift my-6 tabs">{@render children?.()}</div>
