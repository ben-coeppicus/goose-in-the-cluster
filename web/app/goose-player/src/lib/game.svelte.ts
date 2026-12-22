import {
	createSameOriginApi,
	fetchGameState,
	latestClusterEvent,
	type ClusterEvent,
	type GameState
} from '@goose/api';
import { timeAgo, type GameEvent, type GameStatusLabels } from '@goose/ui';
import { getLocale } from '#lib/paraglide/runtime.js';
import { m } from '#lib/paraglide/messages.js';

const POLL_MS = 3000;

/** Live game state (session, run, beat), refreshed by polling. Call `start()` from onMount. */
export function createGame() {
	const view = $state<{ game: GameState | null; offline: boolean; cluster: ClusterEvent | null }>({
		game: null,
		offline: false,
		cluster: null
	});

	async function refresh(api = createSameOriginApi()) {
		const [game, vitals] = await Promise.allSettled([
			fetchGameState(api),
			api.client.GET('/cluster/vitals')
		]);
		if (game.status === 'rejected') {
			view.offline = true;
			return;
		}
		view.game = game.value;
		view.offline = false;
		view.cluster = latestClusterEvent(
			vitals.status === 'fulfilled' ? (vitals.value.data ?? null) : null
		);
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

/** The newest cluster event as the home page's "what just happened" line. */
export function clusterEvent(event: ClusterEvent | null): GameEvent | null {
	if (!event) return null;
	const ago = timeAgo(event.at, Date.now(), getLocale());
	return {
		label: m.event_cluster(),
		text: `${event.reason}: ${event.message}`,
		meta: [event.objectRef, ago].filter(Boolean).join(' · '),
		tone: event.type === 'warning' ? 'warning' : 'normal'
	};
}
