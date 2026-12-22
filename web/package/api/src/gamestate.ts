import type { components } from './gen/schema.js';
import type { GooseApi, Run, Session, Vitals } from './index.js';

export type Beat = components['schemas']['Beat'];
export type NarratorLine = components['schemas']['NarratorLine'];
export type ClusterEvent = components['schemas']['ClusterEvent'];

/** What the home pages show: the session, its active run and that run's current beat. */
export interface GameState {
	session: Session;
	run: Run | null;
	beat: Beat | null;
	/** The newest narrator line of the run's story. */
	narration: NarratorLine | null;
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
	if (!runId) return { session, run: null, beat: null, narration: null };

	const params = { params: { path: { runId } } };
	const [run, story] = await Promise.allSettled([
		api.client.GET('/runs/{runId}', params),
		api.client.GET('/runs/{runId}/story', params)
	]);
	return {
		session,
		run: (run.status === 'fulfilled' && run.value.data) || null,
		beat: (story.status === 'fulfilled' && story.value.data?.currentBeat) || null,
		narration: (story.status === 'fulfilled' && story.value.data?.narration?.at(-1)) || null
	};
}

/** The newest cluster event in the vitals, whatever order the API lists them in. */
export function latestClusterEvent(
	vitals: Pick<Vitals, 'recentEvents'> | null
): ClusterEvent | null {
	const events = vitals?.recentEvents ?? [];
	return events.reduce<ClusterEvent | null>(
		(newest, e) => (!newest || Date.parse(e.at) > Date.parse(newest.at) ? e : newest),
		null
	);
}
