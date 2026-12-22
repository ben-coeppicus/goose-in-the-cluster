<script module lang="ts">
	/** Structural view of @goose/api's GameState, so @goose/ui needs no API dependency. */
	export interface GameView {
		session: { phase: string };
		run: {
			phase: string;
			paused: boolean;
			moduleTitle: string;
			chaos: { tier: number; budgetRemaining: number; directorMode: string };
			objectives: { id: string; title: string; state: string; progress?: number }[];
		} | null;
		beat: { title: string; kind: string } | null;
	}

	export interface GameStatusLabels {
		session: string;
		run: string;
		paused: string;
		noRun: string;
		offline: string;
		loading: string;
		beat: string;
		chaos: string;
		tier: string;
		budget: string;
		tasks: string;
		noTasks: string;
		/** Phase names, keyed by the API's phase value; unknown values show raw. */
		phases: Record<string, string>;
		objectiveStates: Record<string, string>;
		beatKinds: Record<string, string>;
		directorModes: Record<string, string>;
		/** Formats the chaos line, e.g. "tier 1 · adaptive · budget 100%". Read by screen readers. */
		chaosSummary: (c: { tier: number; mode: string; budget: number }) => string;
	}
</script>

<script lang="ts">
	import {
		BadgeCheck,
		BookOpenText,
		CircleDashed,
		CircleDot,
		CircleX,
		LoaderCircle,
		Pause,
		Radio,
		ScrollText,
		Split,
		WifiOff,
		Zap
	} from '@lucide/svelte';
	import { JOURNEY, chaosLevel, clampPercent, journeyIndex, journeyPercent } from '../game.js';

	let {
		game,
		offline = false,
		labels
	}: { game: GameView | null; offline?: boolean; labels: GameStatusLabels } = $props();

	const name = (map: Record<string, string>, key: string) => map[key] ?? key;

	const TASK_ICON = {
		pending: CircleDashed,
		active: LoaderCircle,
		verified: BadgeCheck,
		partial: CircleDot,
		missed: CircleX
	} as Record<string, typeof CircleDashed>;
	const TASK_TONE = {
		pending: { text: 'text-base-content/50', bar: 'progress-neutral' },
		active: { text: 'text-primary', bar: 'progress-primary' },
		verified: { text: 'text-success', bar: 'progress-success' },
		partial: { text: 'text-warning', bar: 'progress-warning' },
		missed: { text: 'text-error', bar: 'progress-error' }
	} as Record<string, { text: string; bar: string }>;
	const KIND_ICON = {
		scripted: BookOpenText,
		chaos: Zap,
		reactive: Radio,
		choice: Split
	} as Record<string, typeof Zap>;
	const LEVEL_TONE = {
		calm: { seg: 'bg-success', bar: 'progress-success' },
		rising: { seg: 'bg-warning', bar: 'progress-warning' },
		intense: { seg: 'bg-error', bar: 'progress-error' }
	};
	const TIER_SEGMENTS = [1, 2, 3, 4, 5];

	const tasks = $derived(
		(game?.run?.objectives ?? []).map((task) => ({
			task,
			TaskIcon: TASK_ICON[task.state] ?? CircleDashed,
			tone: TASK_TONE[task.state] ?? TASK_TONE.pending
		}))
	);
	const phase = $derived(game ? (game.run?.phase ?? game.session.phase) : 'lobby');
	const stop = $derived(journeyIndex(phase));
	const level = $derived(chaosLevel(game?.run?.chaos.tier ?? 0));
	const paused = $derived(game?.run?.paused ?? false);
	const BeatIcon = $derived(KIND_ICON[game?.beat?.kind ?? ''] ?? ScrollText);
	const state = $derived(offline ? 'offline' : !game ? 'loading' : game.run ? 'run' : 'no-run');
</script>

<section
	data-testid="game-status"
	data-state={state}
	class="fade grid w-full flex-1 grid-rows-[auto_auto_minmax(0,1fr)] gap-8 p-6 sm:p-10 lg:gap-10 lg:p-14"
	aria-live="polite"
>
	{#if offline || !game}
		<div class="row-span-3 grid place-items-center">
			<div class="flex flex-col items-center gap-4 text-center text-base-content/60">
				{#if offline}
					<WifiOff class="size-12" aria-hidden="true" />
					<p class="text-2xl">{labels.offline}</p>
				{:else}
					<LoaderCircle class="size-12 motion-safe:animate-spin" aria-hidden="true" />
					<p class="text-2xl">{labels.loading}</p>
				{/if}
			</div>
		</div>
	{:else}
		<header class="flex flex-wrap items-end justify-between gap-x-10 gap-y-3">
			<h2
				class="min-w-0 text-[clamp(2rem,4vw,4.25rem)] leading-tight font-semibold tracking-tight text-balance"
				data-testid="module-title"
			>
				{game.run ? game.run.moduleTitle : labels.noRun}
			</h2>
			<p class="flex items-center gap-4 text-lg text-base-content/60">
				<span data-testid="session-phase">
					{labels.session}: {name(labels.phases, game.session.phase)}
				</span>
				{#if game.run}
					<span class="text-[1.35em] font-semibold text-primary" data-testid="run-phase">
						<span class="sr-only">{labels.run}:</span>
						{name(labels.phases, game.run.phase)}
					</span>
				{/if}
				{#if paused}
					<span class="badge gap-2 badge-lg badge-warning" data-testid="paused">
						<Pause class="size-4" aria-hidden="true" />
						{labels.paused}
					</span>
				{/if}
			</p>
		</header>

		<!-- Phase track -->
		<div class="px-2 pb-8" data-testid="journey">
			<div class="relative h-1 rounded-full bg-base-300">
				<div
					class="fill absolute inset-y-0 start-0 rounded-full {paused
						? 'bg-warning'
						: 'bg-primary'}"
					style="width:{journeyPercent(stop)}%"
				></div>
				{#each JOURNEY as key, i (key)}
					<div
						class="absolute top-1/2 grid size-6 -translate-x-1/2 -translate-y-1/2 place-items-center"
						style="inset-inline-start:{journeyPercent(i)}%"
						data-stop={key}
						data-current={i === stop}
					>
						<span
							class="block rounded-full border-2 transition-all duration-700 {i < stop
								? 'size-3 border-primary bg-primary'
								: i === stop
									? 'size-5 border-primary bg-base-100 ring-4 ring-primary/20'
									: 'size-3 border-base-300 bg-base-100'}"
						></span>
						<span
							class="absolute start-1/2 top-full mt-3 -translate-x-1/2 text-sm whitespace-nowrap max-sm:hidden {i ===
							stop
								? 'font-semibold text-base-content'
								: 'text-base-content/50'}"
						>
							{name(labels.phases, key)}
						</span>
					</div>
				{/each}
			</div>
		</div>

		{#if game.run}
			<div
				class="grid min-h-0 gap-10 lg:grid-cols-[minmax(0,1fr)_minmax(0,1fr)] lg:gap-0 lg:divide-x lg:divide-base-300"
			>
				<div class="flex min-h-0 flex-col justify-between gap-10 lg:pe-14">
					<div class="flex flex-col gap-4">
						<p class="text-base-content/60">{labels.beat}</p>
						<p
							class="text-[clamp(1.75rem,3.6vw,4rem)] leading-tight font-semibold text-balance"
							data-testid="beat"
						>
							{game.beat ? game.beat.title : '—'}
						</p>
						{#if game.beat}
							<p
								class="flex items-center gap-2 text-lg text-base-content/60"
								data-testid="beat-kind"
							>
								<BeatIcon class="size-5" aria-hidden="true" />
								{name(labels.beatKinds, game.beat.kind)}
							</p>
						{/if}
					</div>

					<div
						class="flex flex-col gap-4 border-t border-base-300 pt-8"
						data-testid="chaos"
						aria-label={labels.chaosSummary({
							tier: game.run.chaos.tier,
							mode: name(labels.directorModes, game.run.chaos.directorMode),
							budget: game.run.chaos.budgetRemaining
						})}
					>
						<div class="flex items-baseline justify-between text-lg">
							<span class="text-base-content/60">{labels.chaos}</span>
							<span>{name(labels.directorModes, game.run.chaos.directorMode)}</span>
						</div>
						<div class="flex items-center gap-4">
							<span class="w-20 text-base-content/60">{labels.tier}</span>
							<div class="flex flex-1 gap-1.5" aria-hidden="true">
								{#each TIER_SEGMENTS as n (n)}
									<span
										class="seg h-2 flex-1 rounded-full {n <= game.run.chaos.tier
											? LEVEL_TONE[level].seg
											: 'bg-base-300'}"
									></span>
								{/each}
							</div>
							<span class="w-16 text-end text-xl font-semibold">{game.run.chaos.tier}</span>
						</div>
						<div class="flex items-center gap-4">
							<span class="w-20 text-base-content/60">{labels.budget}</span>
							<progress
								class="progress h-2 flex-1 {LEVEL_TONE[level].bar}"
								value={clampPercent(game.run.chaos.budgetRemaining)}
								max="100"
								aria-label={labels.budget}
							></progress>
							<span class="w-16 text-end text-xl font-semibold">
								{clampPercent(game.run.chaos.budgetRemaining)}%
							</span>
						</div>
					</div>
				</div>

				<div class="flex min-h-0 flex-col gap-4 lg:ps-14">
					<p class="text-base-content/60">{labels.tasks}</p>
					{#if tasks.length === 0}
						<p class="text-lg text-base-content/60">{labels.noTasks}</p>
					{:else}
						<ul
							class="flex flex-1 flex-col divide-y divide-base-300"
							data-testid="tasks"
							aria-label={labels.tasks}
						>
							{#each tasks as { task, TaskIcon, tone } (task.id)}
								<li
									class="flex flex-1 flex-col justify-center gap-3 py-4"
									data-task={task.id}
									data-state={task.state}
								>
									<div class="flex items-baseline justify-between gap-6">
										<p class="text-xl font-medium text-pretty">{task.title}</p>
										<span
											class="shrink-0 text-xl font-semibold tabular-nums {tone.text}"
											data-testid="task-progress"
										>
											{clampPercent(task.progress)}%
										</span>
									</div>
									<progress
										class="progress h-2 w-full {tone.bar}"
										value={clampPercent(task.progress)}
										max="100"
										aria-label={task.title}
									></progress>
									<span class="flex items-center gap-2 {tone.text}" data-testid="task-state">
										<TaskIcon
											class="size-4 {task.state === 'active' ? 'motion-safe:animate-spin' : ''}"
											aria-hidden="true"
										/>
										{name(labels.objectiveStates, task.state)}
									</span>
								</li>
							{/each}
						</ul>
					{/if}
				</div>
			</div>
		{:else}
			<div class="grid place-items-center text-center">
				<p class="text-2xl text-base-content/60">{labels.noRun}</p>
			</div>
		{/if}
	{/if}
</section>

<style>
	.fade {
		animation: fade 500ms ease-out both;
	}
	@keyframes fade {
		from {
			opacity: 0;
		}
	}
	.fill {
		transition: width 1.2s cubic-bezier(0.65, 0, 0.35, 1);
	}
	.seg {
		transition: background-color 500ms;
	}
	@media (prefers-reduced-motion: reduce) {
		.fade {
			animation: none;
		}
		.fill {
			transition: none;
		}
	}
</style>
