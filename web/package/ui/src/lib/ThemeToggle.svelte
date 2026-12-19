<script lang="ts">
	import { onMount } from 'svelte';
	import { Moon, Sun } from '@lucide/svelte';
	import { getTheme, setTheme, type Theme } from '../theme.js';

	let { label = 'Toggle theme' }: { label?: string } = $props();

	let theme = $state<Theme>('light');
	onMount(() => {
		theme = getTheme();
	});

	function toggle() {
		theme = theme === 'light' ? 'dark' : 'light';
		setTheme(theme);
	}
</script>

<button class="btn btn-circle btn-ghost" onclick={toggle} aria-label={label}>
	{#if theme === 'light'}
		<Moon size={20} />
	{:else}
		<Sun size={20} />
	{/if}
</button>
