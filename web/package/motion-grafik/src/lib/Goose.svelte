<script lang="ts">
	import gsap from 'gsap';
	import { childrenOf } from './rig/goose.js';
	import { characterParts, resolveCharacter } from './rig/characters.js';
	import { ensureGooseStyles } from './rig/css.js';
	import type { Mood, SequenceStep } from './rig/types.js';

	/**
	 * A pure-flat 2D goose rendered as a nested SVG cutout rig (architecture.md,
	 * decision #169). Shapes, colors and animation live in code (rig/), not in
	 * binary assets. Mood loops run in CSS; GSAP drives mood transitions and
	 * scripted story sequences. No WebGL — works everywhere, cheap at 30+.
	 */
	let {
		character = 'default',
		mood = 'idle',
		x = 0,
		y = 0,
		scale = 1,
		flip = false,
		still = false,
		shadow = true,
		delay = 0,
		title = '',
		class: className = ''
	}: {
		/** Role id (sre, developer, …) or a story goose (honkbert, honkifer). */
		character?: string;
		mood?: Mood;
		/** Placement within the parent SVG/scene, in viewBox units. */
		x?: number;
		y?: number;
		scale?: number;
		/** Face left instead of right. */
		flip?: boolean;
		/** Force a static pose (low-bandwidth mode; reduced-motion is automatic). */
		still?: boolean;
		shadow?: boolean;
		/** Negative animation delay (seconds) to desynchronize a flock. */
		delay?: number;
		/** Accessible label. */
		title?: string;
		class?: string;
	} = $props();

	let svgEl: SVGSVGElement | undefined = $state();
	let popEl: SVGGElement | undefined = $state();
	let scripting = $state(false);

	const palette = $derived(resolveCharacter(character).palette);
	const parts = $derived(characterParts(character).filter((p) => shadow || p.id !== 'shadow'));

	$effect(() => {
		ensureGooseStyles();
	});

	// A small GSAP "settle" pop on the un-animated wrapper masks the CSS clip swap.
	let prevMood: Mood | undefined;
	$effect(() => {
		const m = mood;
		if (prevMood !== undefined && m !== prevMood && popEl && !still) {
			gsap.fromTo(
				popEl,
				{ scale: 0.94 },
				{ scale: 1, duration: 0.3, ease: 'back.out(2.5)', svgOrigin: '100 130', overwrite: true }
			);
		}
		prevMood = m;
	});

	/**
	 * Play a scripted story sequence (GSAP timeline). CSS mood loops pause for
	 * the duration, then the goose settles back into its mood. Targets are part
	 * ids; pivots come from the rig so rotations stay jointed.
	 */
	export function playSequence(steps: SequenceStep[]) {
		if (!svgEl) return;
		scripting = true;
		const targets: Element[] = [];
		const tl = gsap.timeline({
			onComplete: () => {
				gsap.set(targets, { clearProps: 'transform,opacity' });
				scripting = false;
			}
		});
		for (const step of steps) {
			const el = svgEl.querySelector(`[data-part="${step.part}"]`);
			if (!el) continue;
			targets.push(el);
			const p = parts.find((pp) => pp.id === step.part);
			const svgOrigin = p ? `${p.pivot[0]} ${p.pivot[1]}` : '100 100';
			tl.to(
				el,
				{
					...step.to,
					duration: step.duration ?? 0.4,
					ease: step.ease ?? 'power2.inOut',
					svgOrigin
				},
				step.at
			);
		}
		return tl;
	}
</script>

{#snippet tree(parentId: string | undefined)}
	{#each childrenOf(parts, parentId) as p (p.id)}
		<g
			data-part={p.id}
			style="transform-origin:{p.pivot[0]}px {p.pivot[1]}px"
			opacity={p.opacity ?? undefined}
		>
			{#if p.d}
				<path d={p.d} fill={palette[p.slot]} fill-rule={p.fillRule} />
			{/if}
			{@render tree(p.id)}
		</g>
	{/each}
{/snippet}

<svg
	bind:this={svgEl}
	class="goose-svg h-full w-full {className}"
	viewBox="0 0 200 200"
	preserveAspectRatio="xMidYMax meet"
	data-mood={mood}
	data-still={still || scripting}
	style="--goose-delay:{delay}s"
	role="img"
	aria-label={title || 'goose'}
>
	{#if title}<title>{title}</title>{/if}
	<g transform="translate({x} {y}) scale({scale})">
		<g bind:this={popEl}>
			<g transform={flip ? 'translate(200 0) scale(-1 1)' : undefined}>
				{@render tree(undefined)}
			</g>
		</g>
	</g>
</svg>
