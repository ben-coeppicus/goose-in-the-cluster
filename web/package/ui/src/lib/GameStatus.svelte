<script module lang="ts">
	/** Structural view of @goose/api's GameState, so @goose/ui needs no API dependency. */
	export interface GameView {
		session: { phase: string };
		run: { phase: string; paused: boolean; moduleTitle: string } | null;
		beat: { title: string; kind: string } | null;
	}

	/** The latest thing that happened, already translated by the app that owns the source. */
	export interface GameEvent {
		/** Where it came from, e.g. "Latest cluster event" or the narrator's name. */
		label: string;
		text: string;
		/** Secondary detail, e.g. the affected object and how long ago. */
		meta?: string;
		tone?: 'normal' | 'warning';
	}

	export interface GameStatusLabels {
		run: string;
		paused: string;
		noRun: string;
		offline: string;
		loading: string;
		/** Phase names, keyed by the API's phase value; unknown values show raw. */
		phases: Record<string, string>;
		beatKinds: Record<string, string>;
	}
</script>

<script lang="ts">
	import { LoaderCircle, Pause, WifiOff } from '@lucide/svelte';

	let {
		game,
		offline = false,
		event = null,
		labels
	}: {
		game: GameView | null;
		offline?: boolean;
		event?: GameEvent | null;
		labels: GameStatusLabels;
	} = $props();

	const name = (map: Record<string, string>, key: string) => map[key] ?? key;

	const state = $derived(offline ? 'offline' : !game ? 'loading' : game.run ? 'run' : 'no-run');
	// What is happening now: the beat while a run is on, otherwise the session phase.
	const headline = $derived(
		!game
			? ''
			: game.run
				? (game.beat?.title ?? name(labels.phases, game.run.phase))
				: name(labels.phases, game.session.phase)
	);
</script>

<section
	data-testid="game-status"
	data-state={state}
	class="grid w-full flex-1 grid-rows-[minmax(0,1fr)_auto]"
	aria-live="polite"
>
	{#if offline || !game}
		<div class="row-span-2 flex flex-col items-center justify-center gap-4 text-base-content/50">
			{#if offline}
				<WifiOff class="size-10" aria-hidden="true" />
				<p class="text-xl">{labels.offline}</p>
			{:else}
				<LoaderCircle class="size-10 motion-safe:animate-spin" aria-hidden="true" />
				<p class="text-xl">{labels.loading}</p>
			{/if}
		</div>
	{:else}
		<div class="grid place-items-center p-8 sm:p-16">
			{#key headline}
				<div class="fade flex max-w-5xl flex-col items-center gap-8 text-center">
					<p class="flex items-center gap-3 text-lg text-base-content/50">
						{#if game.run}
							<span data-testid="module-title">{game.run.moduleTitle}</span>
							<span aria-hidden="true">/</span>
							<span data-testid="run-phase">
								<span class="sr-only">{labels.run}:</span>
								{name(labels.phases, game.run.phase)}
							</span>
						{:else}
							<span data-testid="module-title">{labels.noRun}</span>
						{/if}
						{#if game.run?.paused}
							<span class="badge gap-1.5 badge-warning" data-testid="paused">
								<Pause class="size-3.5" aria-hidden="true" />
								{labels.paused}
							</span>
						{/if}
					</p>

					<p
						class="text-[clamp(2.5rem,7vw,8rem)] leading-[1.02] font-semibold tracking-tight text-balance"
						data-testid="beat"
					>
						{headline}
					</p>

					{#if game.run && game.beat}
						<p class="text-lg text-base-content/50" data-testid="beat-kind">
							{name(labels.beatKinds, game.beat.kind)}
						</p>
					{/if}
				</div>
			{/key}
		</div>

		{#if event}
			{#key event.text}
				<footer
					class="fade mx-8 grid items-start gap-x-12 gap-y-2 border-t border-base-300 py-6 sm:mx-16 sm:py-8 lg:grid-cols-[minmax(12rem,1fr)_3fr]"
					data-testid="event"
					data-tone={event.tone ?? 'normal'}
				>
					<p class="flex items-center gap-3 pt-1.5 text-base-content/50" data-testid="event-label">
						<span
							class="status {event.tone === 'warning' ? 'status-warning' : 'bg-base-content/40'}"
							aria-hidden="true"
						></span>
						{event.label}
					</p>
					<div class="flex min-w-0 flex-col gap-1">
						<p
							class="line-clamp-3 text-xl leading-snug text-pretty sm:text-2xl"
							data-testid="event-text"
						>
							{event.text}
						</p>
						{#if event.meta}
							<p class="truncate text-base-content/50" data-testid="event-meta">{event.meta}</p>
						{/if}
					</div>
				</footer>
			{/key}
		{/if}
	{/if}
</section>

<style>
	.fade {
		animation: fade 700ms ease-out both;
	}
	@keyframes fade {
		from {
			opacity: 0;
			transform: translateY(0.5rem);
		}
	}
	@media (prefers-reduced-motion: reduce) {
		.fade {
			animation: none;
		}
	}
</style>
