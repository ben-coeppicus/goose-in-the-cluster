import type { components } from './gen/schema.js';
import type { GooseApi, Run, Session } from './index.js';

export type Beat = components['schemas']['Beat'];

/** What the home pages show: the session, its active run and that run's current beat. */
export interface GameState {
	session: Session;
	run: Run | null;
	beat: Beat | null;
}

/**
 * Read the game state the same way for every app. The session is required
 * (throws when unreadable, so callers can show "offline"); the run and beat
 * are best-effort, so a failing story call never hides the run.
 */
export async function fetchGameState(api: GooseApi): Promise<GameState> {
	const { data: session } = await api.client.GET('/session');
	if (!session) throw new Error('session unavailable');
	const runId = session.activeRunId;
	if (!runId) return { session, run: null, beat: null };

	const params = { params: { path: { runId } } };
	const [run, story] = await Promise.allSettled([
		api.client.GET('/runs/{runId}', params),
		api.client.GET('/runs/{runId}/story', params)
	]);
	return {
		session,
		run: (run.status === 'fulfilled' && run.value.data) || null,
		beat: (story.status === 'fulfilled' && story.value.data?.currentBeat) || null
	};
}
