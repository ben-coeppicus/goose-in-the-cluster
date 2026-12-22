<script lang="ts">
	import type { Attachment } from 'svelte/attachments';
	import { m } from '#lib/paraglide/messages.js';

	type Heading = { depth: 2 | 3; text: string; id: string };

	let { headings }: { headings: Heading[] } = $props();

	let active = $state('');

	// Scroll-spy: the active entry is the last heading that has passed the top edge.
	const spy: Attachment = () => {
		const targets = headings
			.map((h) => document.getElementById(h.id))
			.filter((el): el is HTMLElement => !!el);
		if (!targets.length) return;
		const io = new IntersectionObserver(
			(entries) => {
				for (const e of entries) {
					if (e.isIntersecting) active = e.target.id;
				}
			},
			{ rootMargin: '-80px 0px -70% 0px' }
		);
		targets.forEach((t) => io.observe(t));
		return () => io.disconnect();
	};
</script>

{#if headings.length > 1}
	<nav aria-label={m.toc_title()} class="text-sm" {@attach spy}>
		<p class="mb-2 font-semibold">{m.toc_title()}</p>
		<ul class="space-y-1.5 border-s border-base-300">
			{#each headings as h (h.id)}
				<li>
					<a
						href={`#${h.id}`}
						class={[
							'-ms-px block border-s py-0.5 hover:text-base-content',
							h.depth === 3 ? 'ps-6' : 'ps-3',
							active === h.id
								? 'border-primary font-medium text-base-content'
								: 'border-transparent text-base-content/65'
						]}
						aria-current={active === h.id ? 'location' : undefined}
					>
						{h.text}
					</a>
				</li>
			{/each}
		</ul>
	</nav>
{/if}
