<script lang="ts">
	import { resolve } from '$app/paths';
	import type { Path } from '$app/types';
	import { m } from '#lib/paraglide/messages.js';
	import { localizeHref } from '#lib/paraglide/runtime.js';
</script>

<svelte:head>
	<title>{m.getting_started_title()} — {m.app_title()}</title>
</svelte:head>

<div class="card bg-base-100 shadow-sm">
	<div class="card-body">
		<h1 class="card-title text-2xl">{m.getting_started_title()}</h1>
		<p>{m.getting_started_body()}</p>
		<p class="text-sm opacity-70">{m.scaffold_notice()}</p>
		<div class="card-actions">
			<a class="btn btn-ghost btn-sm" href={resolve(localizeHref('/') as Path)}>
				← {m.back_home()}
			</a>
		</div>
	</div>
</div>
