import { createSameOriginApi, fetchDashboard, type DashboardData } from '@goose/api';

const POLL_MS = 3000;

/** Live dashboard data, refreshed by polling. Call `start()` from onMount. */
export function createDashboard() {
	const view = $state<{ data: DashboardData | null }>({ data: null });

	async function refresh(api = createSameOriginApi()) {
		view.data = await fetchDashboard(api);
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
