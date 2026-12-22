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
		tasks: string;
		noTasks: string;
		/** Phase names, keyed by the API's phase value; unknown values show raw. */
		phases: Record<string, string>;
		objectiveStates: Record<string, string>;
		beatKinds: Record<string, string>;
		directorModes: Record<string, string>;
		/** Formats the chaos line, e.g. "tier 1 · adaptive · budget 100%". */
		chaosSummary: (c: { tier: number; mode: string; budget: number }) => string;
	}
</script>

<script lang="ts">
	let {
		game,
		offline = false,
		labels
	}: { game: GameView | null; offline?: boolean; labels: GameStatusLabels } = $props();

	const name = (map: Record<string, string>, key: string) => map[key] ?? key;
</script>

<section
	data-testid="game-status"
	data-state={offline ? 'offline' : !game ? 'loading' : game.run ? 'run' : 'no-run'}
	class="flex w-full max-w-xl flex-col items-center gap-6 text-center"
	aria-live="polite"
>
	{#if offline}
		<p class="text-xl opacity-70">{labels.offline}</p>
	{:else if !game}
		<p class="text-xl opacity-70">{labels.loading}</p>
	{:else}
		<div class="flex flex-wrap items-center justify-center gap-2">
			<span class="badge badge-soft badge-lg" data-testid="session-phase">
				{labels.session}: {name(labels.phases, game.session.phase)}
			</span>
			{#if game.run}
				<span class="badge badge-soft badge-lg badge-primary" data-testid="run-phase">
					{labels.run}: {name(labels.phases, game.run.phase)}
				</span>
				{#if game.run.paused}
					<span class="badge badge-lg badge-warning" data-testid="paused">{labels.paused}</span>
				{/if}
			{/if}
		</div>

		{#if game.run}
			<h2 class="text-3xl font-bold" data-testid="module-title">{game.run.moduleTitle}</h2>
			<dl class="grid grid-cols-[auto_1fr] gap-x-4 gap-y-1 text-start">
				<dt class="opacity-60">{labels.beat}</dt>
				<dd data-testid="beat">
					{#if game.beat}
						{game.beat.title} ({name(labels.beatKinds, game.beat.kind)})
					{:else}
						—
					{/if}
				</dd>
				<dt class="opacity-60">{labels.chaos}</dt>
				<dd data-testid="chaos">
					{labels.chaosSummary({
						tier: game.run.chaos.tier,
						mode: name(labels.directorModes, game.run.chaos.directorMode),
						budget: game.run.chaos.budgetRemaining
					})}
				</dd>
			</dl>

			<div class="w-full">
				<h3 class="mb-2 text-sm font-semibold tracking-wide uppercase opacity-60">
					{labels.tasks}
				</h3>
				{#if game.run.objectives.length === 0}
					<p class="opacity-70">{labels.noTasks}</p>
				{:else}
					<ul class="flex flex-col gap-1" data-testid="tasks">
						{#each game.run.objectives as task (task.id)}
							<li class="flex items-baseline justify-between gap-4" data-task={task.id}>
								<span class="text-start">{task.title}</span>
								<span class="shrink-0 opacity-70">
									{name(labels.objectiveStates, task.state)} · {Math.round(task.progress ?? 0)}%
								</span>
							</li>
						{/each}
					</ul>
				{/if}
			</div>
		{:else}
			<p class="text-xl opacity-70">{labels.noRun}</p>
		{/if}
	{/if}
</section>
