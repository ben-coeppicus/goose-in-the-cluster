import { fetchGameState, type GameState } from './gamestate.js';
import type { components } from './gen/schema.js';
import type { GooseApi, Vitals } from './index.js';

export type ReadinessReport = components['schemas']['ReadinessReport'];

/** Everything the player dashboard shows. A `null` section is unavailable right now. */
export interface DashboardData {
	game: GameState | null;
	vitals: Vitals | null;
	readiness: ReadinessReport | null;
}

const orNull = async <T>(read: () => Promise<T | undefined>): Promise<T | null> => {
	try {
		return (await read()) ?? null;
	} catch {
		return null;
	}
};

/**
 * Read the dashboard sections independently, so one failing call never blanks
 * the page. The run already embeds its objectives and scoreboard.
 */
export async function fetchDashboard(api: GooseApi): Promise<DashboardData> {
	const [game, vitals, readiness] = await Promise.all([
		orNull(() => fetchGameState(api)),
		orNull(async () => (await api.client.GET('/cluster/vitals')).data),
		orNull(async () => (await api.client.GET('/local/readiness')).data)
	]);
	return { game, vitals, readiness };
}
