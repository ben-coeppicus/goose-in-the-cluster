<script lang="ts">
	import { ArrowRight, BookOpen, Gamepad2, Globe, Wrench } from '@lucide/svelte';
	import { m } from '#lib/paraglide/messages.js';
	import { docHref } from '#lib/links.js';
	import Media from '#lib/md/Media.svelte';

	const cards = $derived([
		{
			slug: 'get-started',
			icon: BookOpen,
			title: m.home_card_start_title(),
			body: m.home_card_start_body()
		},
		{
			slug: 'play',
			icon: Gamepad2,
			title: m.home_card_play_title(),
			body: m.home_card_play_body()
		},
		{
			slug: 'world',
			icon: Globe,
			title: m.home_card_world_title(),
			body: m.home_card_world_body()
		},
		{
			slug: 'run-extend',
			icon: Wrench,
			title: m.home_card_run_title(),
			body: m.home_card_run_body()
		}
	]);
	const features = $derived([
		[m.home_feature_real_title(), m.home_feature_real_body()],
		[m.home_feature_ways_title(), m.home_feature_ways_body()],
		[m.home_feature_roles_title(), m.home_feature_roles_body()],
		[m.home_feature_tools_title(), m.home_feature_tools_body()],
		[m.home_feature_open_title(), m.home_feature_open_body()],
		[m.home_feature_lang_title(), m.home_feature_lang_body()]
	]);
</script>

<svelte:head>
	<title>{m.app_title()}</title>
	<meta name="description" content={m.home_lede()} />
	<meta property="og:title" content={m.app_title()} />
	<meta property="og:description" content={m.home_lede()} />
</svelte:head>

<div class="mx-auto w-full max-w-5xl px-5 py-10 lg:px-10 lg:py-14">
	<section>
		<p class="font-mono text-sm tracking-wide text-primary uppercase">{m.home_eyebrow()}</p>
		<h1 class="mt-3 max-w-3xl text-5xl leading-[1.05] font-black tracking-tight lg:text-6xl">
			{m.home_title()}
		</h1>
		<p class="mt-5 max-w-2xl text-lg text-base-content/75">{m.home_lede()}</p>
		<div class="mt-7 flex flex-wrap gap-3">
			<a class="btn btn-primary" href={docHref('get-started')}>
				{m.home_cta_start()}<ArrowRight size={18} class="rtl:rotate-180" aria-hidden="true" />
			</a>
			<a class="btn border-base-300 btn-ghost" href={docHref('world/modules')}>
				{m.home_cta_modules()}
			</a>
		</div>

		<div
			class="mt-8 max-w-2xl overflow-hidden rounded-box border border-[#30363d] bg-[#0d1117] text-[#e6edf3]"
		>
			<p class="border-b border-[#30363d] px-4 py-2 font-mono text-xs text-[#8b949e]">
				{m.home_try_label()}
			</p>
			<pre class="overflow-x-auto px-4 py-3 font-mono text-sm leading-relaxed"><code
					><span class="text-[#7ee787]">$</span
					> git clone https://github.com/ben-coeppicus/goose-in-the-cluster
<span class="text-[#7ee787]">$</span> cd goose-in-the-cluster &amp;&amp; task build
<span class="text-[#7ee787]">$</span> goose</code
				></pre>
		</div>
		<p class="mt-3 max-w-2xl text-sm text-base-content/60">{m.home_status()}</p>
	</section>

	<section class="mt-16" aria-labelledby="home-sections">
		<h2 id="home-sections" class="sr-only">{m.home_sections()}</h2>
		<ul class="grid gap-4 sm:grid-cols-2">
			{#each cards as card (card.slug)}
				<li>
					<a
						href={docHref(card.slug)}
						class="group flex h-full gap-4 rounded-box border border-base-300 bg-base-100 p-5 transition-colors hover:border-primary"
					>
						<card.icon class="mt-0.5 shrink-0 text-primary" size={24} aria-hidden="true" />
						<span>
							<span class="flex items-center gap-1.5 text-lg font-bold">
								{card.title}
								<ArrowRight
									size={16}
									class="opacity-0 transition-opacity group-hover:opacity-100 rtl:rotate-180"
									aria-hidden="true"
								/>
							</span>
							<span class="mt-1 block text-sm text-base-content/70">{card.body}</span>
						</span>
					</a>
				</li>
			{/each}
		</ul>
	</section>

	<section class="mt-16">
		<h2 class="text-2xl font-bold">{m.home_showcase()}</h2>
		<div class="mt-2 grid items-start gap-x-6 md:grid-cols-3">
			<div class="md:col-span-2 md:row-span-2">
				<Media id="home-reel" alt={m.home_media_reel()}>{m.home_media_reel()}</Media>
			</div>
			<Media id="home-stage" alt={m.home_media_stage()}>{m.home_media_stage()}</Media>
			<Media id="home-player" alt={m.home_media_player()}>{m.home_media_player()}</Media>
		</div>
	</section>

	<section class="mt-12">
		<h2 class="text-2xl font-bold">{m.home_features()}</h2>
		<dl class="mt-5 grid gap-x-8 gap-y-6 sm:grid-cols-2 lg:grid-cols-3">
			{#each features as [title, body] (title)}
				<div>
					<dt class="font-semibold">{title}</dt>
					<dd class="mt-1 text-sm text-base-content/70">{body}</dd>
				</div>
			{/each}
		</dl>
	</section>
</div>
