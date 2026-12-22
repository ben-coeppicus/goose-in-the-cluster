<script lang="ts">
	import { onMount } from 'svelte';
	import { Moon, Sun } from '@lucide/svelte';
	import { getTheme, setTheme, type Theme } from '../theme.js';

	let {
		label = 'Toggle theme',
		placement = 'default'
	}: {
		label?: string;
		/** 'rail': tooltip beside a left rail (mirrored in RTL); 'default': below. */
		placement?: 'default' | 'rail';
	} = $props();

	let theme = $state<Theme>('light');
	onMount(() => {
		theme = getTheme();
	});

	function toggle() {
		theme = theme === 'light' ? 'dark' : 'light';
		setTheme(theme);
	}
</script>

<button
	class={[
		'tooltip btn btn-circle btn-ghost',
		placement === 'rail' ? 'tooltip-right rtl:tooltip-left' : 'tooltip-bottom'
	]}
	data-tip={label}
	onclick={toggle}
	aria-label={label}
>
	{#if theme === 'light'}
		<Moon size={20} />
	{:else}
		<Sun size={20} />
	{/if}
</button>
