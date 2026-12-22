import { createSameOriginApi, type GooseApi } from '@goose/api';
import { connectionFromLocal, healthFromVitals, type RailStatus } from '@goose/ui';

const POLL_MS = 3000;

/** Live rail status, refreshed by polling. Call `start()` from onMount; it returns the stopper. */
export function createRailStatus() {
	const status = $state<RailStatus>({ connection: 'connecting', health: 'unknown' });

	async function refresh(api: GooseApi) {
		// Independent calls: a failing vitals read must not mask the connection, nor vice versa.
		const [state, vitals] = await Promise.allSettled([
			api.client.GET('/local/state'),
			api.client.GET('/cluster/vitals')
		]);
		const connection =
			state.status === 'fulfilled' ? connectionFromLocal(state.value.data?.connection) : 'offline';
		status.connection = connection;
		// Stale or unreachable health would mislead, so anything but fresh vitals is unknown.
		status.health =
			connection !== 'offline' && vitals.status === 'fulfilled'
				? healthFromVitals(vitals.value.data?.overall)
				: 'unknown';
	}

	return {
		status,
		start() {
			const api = createSameOriginApi();
			void refresh(api);
			const timer = setInterval(() => void refresh(api), POLL_MS);
			return () => clearInterval(timer);
		}
	};
}
