import { createSameOriginApi, fetchGameState, type GameState } from '@goose/api';
import type { GameStatusLabels } from '@goose/ui';
import { m } from '#lib/paraglide/messages.js';

const POLL_MS = 3000;

/** Live game state (session, run, beat), refreshed by polling. Call `start()` from onMount. */
export function createGame() {
	const view = $state<{ game: GameState | null; offline: boolean }>({ game: null, offline: false });

	async function refresh(api = createSameOriginApi()) {
		try {
			view.game = await fetchGameState(api);
			view.offline = false;
		} catch {
			view.offline = true;
		}
	}

	return {
		view,
		start() {
			const api = createSameOriginApi();
			void refresh(api);
			const timer = setInterval(() => void refresh(api), POLL_MS);
			return () => clearInterval(timer);
		}
	};
}

/** Translated text for the status panel; call inside a reactive context so it follows the locale. */
export function gameLabels(): GameStatusLabels {
	return {
		session: m.game_session(),
		run: m.game_run(),
		paused: m.game_paused(),
		noRun: m.game_no_run(),
		offline: m.game_offline(),
		loading: m.game_loading(),
		beat: m.game_beat(),
		chaos: m.game_chaos(),
		tier: m.game_tier(),
		budget: m.game_budget(),
		tasks: m.game_tasks(),
		noTasks: m.game_no_tasks(),
		phases: {
			lobby: m.phase_lobby(),
			staging: m.phase_staging(),
			brief: m.phase_brief(),
			adventure: m.phase_adventure(),
			reckoning: m.phase_reckoning(),
			debrief: m.phase_debrief(),
			reset: m.phase_reset(),
			ended: m.phase_ended()
		},
		objectiveStates: {
			pending: m.task_pending(),
			active: m.task_active(),
			verified: m.task_verified(),
			partial: m.task_partial(),
			missed: m.task_missed()
		},
		beatKinds: {
			scripted: m.beat_scripted(),
			chaos: m.beat_chaos(),
			reactive: m.beat_reactive(),
			choice: m.beat_choice()
		},
		directorModes: { adaptive: m.director_adaptive(), manual: m.director_manual() },
		chaosSummary: ({ tier, mode, budget }) => m.game_chaos_summary({ tier, mode, budget })
	};
}
