import { createSameOriginApi, fetchGameState, type GameState } from '@goose/api';
import { excerpt, timeAgo, type GameEvent, type GameStatusLabels } from '@goose/ui';
import { getLocale } from '#lib/paraglide/runtime.js';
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
		run: m.game_run(),
		paused: m.game_paused(),
		noRun: m.game_no_run(),
		offline: m.game_offline(),
		loading: m.game_loading(),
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
		beatKinds: {
			scripted: m.beat_scripted(),
			chaos: m.beat_chaos(),
			reactive: m.beat_reactive(),
			choice: m.beat_choice()
		}
	};
}

/** The newest narrator line as the home page's "what just happened" line. */
export function narratorEvent(game: GameState | null): GameEvent | null {
	const line = game?.narration;
	if (!line) return null;
	const spoken = line.speaker.replace(/-/g, ' ');
	const speaker = spoken.charAt(0).toUpperCase() + spoken.slice(1);
	return {
		label: speaker || m.event_narrator(),
		text: excerpt(line.text),
		meta: timeAgo(line.at, Date.now(), getLocale())
	};
}
