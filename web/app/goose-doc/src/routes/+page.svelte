<script lang="ts">
	import { resolve } from '$app/paths';
	import type { Path } from '$app/types';
	import { m } from '#lib/paraglide/messages.js';
	import { localizeHref } from '#lib/paraglide/runtime.js';
</script>

<svelte:head>
	<title>{m.app_title()}</title>
</svelte:head>

<section class="hero py-12">
	<div class="hero-content text-center">
		<div class="max-w-2xl">
			<h1 class="text-4xl font-black">{m.hero_title()}</h1>
			<p class="py-6 text-lg opacity-80">{m.hero_body()}</p>
			<a class="btn btn-primary" href={resolve(localizeHref('/getting-started') as Path)}>
				{m.getting_started_title()}
			</a>
		</div>
	</div>
</section>

<section class="card bg-base-100 shadow-sm">
	<div class="card-body">
		<h2 class="card-title">{m.topics_title()}</h2>
		<ul class="list-inside list-disc">
			<li>
				<a class="link" href={resolve(localizeHref('/getting-started') as Path)}>
					{m.getting_started_title()}
				</a>
			</li>
		</ul>
		<p class="text-sm opacity-70">{m.scaffold_notice()}</p>
	</div>
</section>
