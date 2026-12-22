import { describe, expect, it } from 'vitest';
import { createGooseApi } from './index.js';
import { fetchDashboard } from './dashboard.js';

const routes = {
	session: { id: 'S1', phase: 'brief', activeRunId: 'R1' },
	run: { id: 'R1', phase: 'adventure', moduleTitle: 'First Day', objectives: [], scoreboard: {} },
	story: { currentBeat: { id: 'b', title: 'Logs', kind: 'scripted' } },
	vitals: { overall: 'critical', nodes: [], workloads: [], recentEvents: [] },
	readiness: { ready: false, checkedAt: 'x', checks: [] }
};

function apiFor(overrides: Partial<Record<keyof typeof routes, Response | null>> = {}) {
	const pick = (key: keyof typeof routes) =>
		key in overrides
			? (overrides[key] ?? Response.json({ code: 'x', message: 'x' }, { status: 503 }))
			: Response.json(routes[key]);
	const table: Record<string, keyof typeof routes> = {
		'/session': 'session',
		'/runs/R1': 'run',
		'/runs/R1/story': 'story',
		'/cluster/vitals': 'vitals',
		'/local/readiness': 'readiness'
	};
	const fetchMock = async (input: Request | string | URL) => {
		const path = new URL(input instanceof Request ? input.url : String(input)).pathname.replace(
			'/api/v1',
			''
		);
		return table[path]
			? pick(table[path])
			: Response.json({ code: 'nf', message: 'x' }, { status: 404 });
	};
	return createGooseApi({
		baseUrl: 'http://x/api/v1',
		fetch: fetchMock as unknown as typeof fetch
	});
}

describe('fetchDashboard', () => {
	it('gathers the game, cluster vitals and readiness', async () => {
		const d = await fetchDashboard(apiFor());
		expect(d.game?.run?.moduleTitle).toBe('First Day');
		expect(d.game?.beat?.title).toBe('Logs');
		expect(d.vitals?.overall).toBe('critical');
		expect(d.readiness?.ready).toBe(false);
	});

	it('marks a failing section as unavailable without hiding the others', async () => {
		const d = await fetchDashboard(apiFor({ vitals: null }));
		expect(d.vitals).toBeNull();
		expect(d.game?.session.id).toBe('S1');
		expect(d.readiness).not.toBeNull();
	});

	it('has no game when the session cannot be read, but still returns the cluster', async () => {
		const d = await fetchDashboard(apiFor({ session: null }));
		expect(d.game).toBeNull();
		expect(d.vitals).not.toBeNull();
	});

	it('treats a network failure as unavailable instead of throwing', async () => {
		const api = createGooseApi({
			baseUrl: 'http://x/api/v1',
			fetch: (async () => {
				throw new TypeError('network');
			}) as unknown as typeof fetch
		});
		const d = await fetchDashboard(api);
		expect(d).toEqual({ game: null, vitals: null, readiness: null });
	});
});
