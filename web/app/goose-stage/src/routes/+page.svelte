<script lang="ts">
	import { m } from '#lib/paraglide/messages.js';
</script>

<svelte:head>
	<title>{m.app_title()}</title>
</svelte:head>

<main class="grid flex-1 place-items-center p-8">
	<h1 class="text-center text-5xl font-black">{m.app_title()}</h1>
</main>
