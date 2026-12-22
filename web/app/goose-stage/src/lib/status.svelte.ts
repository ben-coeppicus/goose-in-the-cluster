import { createSameOriginApi } from '@goose/api';
import { healthFromVitals, type RailStatus } from '@goose/ui';

const POLL_MS = 5000;

/** Live rail status, refreshed by polling. Call `start()` from onMount; it returns the stopper. */
export function createRailStatus() {
	const status = $state<RailStatus>({ connection: 'connecting', health: 'unknown' });

	async function refresh(api = createSameOriginApi()) {
		try {
			const { data } = await api.client.GET('/stage/dashboard');
			status.connection = data ? 'live' : 'offline';
			status.health = healthFromVitals(data?.vitals.overall);
		} catch {
			status.connection = 'offline';
			status.health = 'unknown';
		}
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
