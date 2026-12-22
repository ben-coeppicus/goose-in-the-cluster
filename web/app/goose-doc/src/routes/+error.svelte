<script lang="ts">
	import { page } from '$app/state';
	import { m } from '#lib/paraglide/messages.js';
	import { docHref } from '#lib/links.js';
</script>

<svelte:head>
	<title>{page.status === 404 ? m.not_found_title() : m.error_title()} · {m.app_title()}</title>
</svelte:head>

<div class="mx-auto max-w-xl px-6 py-24 text-center">
	{#if page.status === 404}
		<h1 class="text-4xl font-extrabold">{m.not_found_title()}</h1>
		<p class="mt-4 text-base-content/70">{m.not_found_body()}</p>
	{:else}
		<h1 class="text-4xl font-extrabold">{m.error_title()}</h1>
		<p class="mt-4 text-base-content/70">{m.error_body()}</p>
	{/if}
	<a class="btn mt-8 btn-primary" href={docHref('')}>{m.not_found_home()}</a>
</div>
