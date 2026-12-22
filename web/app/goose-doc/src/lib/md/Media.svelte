<script lang="ts">
	import type { Snippet } from 'svelte';
	import { onMount } from 'svelte';
	import { asset } from '$app/paths';
	import { Play } from '@lucide/svelte';
	import { GooseMark } from '@goose/ui';
	import { m } from '#lib/paraglide/messages.js';
	import { kindOf, lookupMedia } from '#lib/media.js';

	let {
		id,
		alt = '',
		label,
		children
	}: { id: string; alt?: string; label?: Snippet; children?: Snippet } = $props();

	const entry = $derived(lookupMedia(id));
	const kind = $derived(entry ? kindOf(entry) : undefined);
	const description = $derived(alt || entry?.alt || id);

	// Animated media respects reduced motion: a still with an explicit play.
	let reduced = $state(false);
	let playing = $state(false);
	onMount(() => {
		reduced = matchMedia('(prefers-reduced-motion: reduce)').matches;
	});
	const animate = $derived(!reduced || playing);
	// asset() is typed to the files SvelteKit knows at sync time; media is added later.
	const file = (path: string) => asset(`/media/${path}` as Parameters<typeof asset>[0]);
</script>

<figure class="media my-6" data-media-id={id}>
	{#if entry && kind}
		<div class="overflow-hidden rounded-box border border-base-300 bg-base-300">
			{#if kind === 'video'}
				<video
					class="block w-full"
					controls
					muted
					loop
					playsinline
					preload="metadata"
					autoplay={animate}
					poster={entry.poster ? file(entry.poster) : undefined}
					aria-label={description}
					width={entry.width}
					height={entry.height}
				>
					<source src={file(entry.src)} />
				</video>
			{:else if kind === 'gif' && !animate && entry.poster}
				<div class="relative">
					<img
						class="block w-full"
						src={file(entry.poster)}
						alt={description}
						width={entry.width}
						height={entry.height}
					/>
					<button
						class="btn absolute start-1/2 top-1/2 btn-circle -translate-x-1/2 -translate-y-1/2 btn-primary"
						onclick={() => (playing = true)}
						aria-label={m.media_play()}
					>
						<Play size={20} />
					</button>
				</div>
			{:else}
				<img
					class="block w-full"
					src={file(entry.src)}
					alt={description}
					width={entry.width}
					height={entry.height}
					loading="lazy"
				/>
			{/if}
		</div>
	{:else}
		<!-- Placeholder slot: keeps the layout honest until the recording exists. -->
		<div
			class="media-slot grid aspect-video place-items-center rounded-box border border-dashed border-base-content/30 text-base-content/60"
			role="img"
			aria-label={description}
		>
			<div class="flex flex-col items-center gap-2 text-center">
				<GooseMark size={40} />
				<span class="text-sm font-medium">{m.media_placeholder()}</span>
				<code class="text-xs opacity-70">{id}</code>
			</div>
		</div>
	{/if}
	<figcaption class="mt-2 text-sm text-base-content/70">
		{#if label}{@render label()}{:else if children}{@render children()}{/if}
	</figcaption>
</figure>
