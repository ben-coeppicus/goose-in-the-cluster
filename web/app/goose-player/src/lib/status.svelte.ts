import { createSameOriginApi } from '@goose/api';
import { connectionFromLocal, type RailStatus } from '@goose/ui';

const POLL_MS = 3000;

/** Live rail status, refreshed by polling. Call `start()` from onMount; it returns the stopper. */
export function createRailStatus() {
	const status = $state<RailStatus>({ connection: 'connecting', health: 'unknown' });

	async function refresh(api = createSameOriginApi()) {
		try {
			const { data } = await api.client.GET('/local/state');
			status.connection = connectionFromLocal(data?.connection);
		} catch {
			status.connection = 'offline';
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
