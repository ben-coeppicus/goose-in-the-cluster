<script lang="ts">
	import '../app.css';
	import { onMount } from 'svelte';
	import { initTheme } from '@goose/ui';

	let { children } = $props();

	onMount(initTheme);
</script>

<div class="min-h-screen bg-base-200">
	{@render children()}
</div>
