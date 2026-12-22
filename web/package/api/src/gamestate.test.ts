import { describe, expect, it } from 'vitest';
import { createGooseApi } from './index.js';
import { fetchGameState } from './gamestate.js';

const session = { id: 'S1', phase: 'brief', activeRunId: 'R1' };
const run = { id: 'R1', phase: 'adventure', paused: false, moduleTitle: 'First Day' };
const story = { currentBeat: { id: 'b1', title: 'Logs and Events', kind: 'scripted' } };

function apiFor(routes: Record<string, () => Response>) {
	const fetchMock = async (input: Request | string | URL) => {
		const path = new URL(input instanceof Request ? input.url : String(input)).pathname.replace(
			'/api/v1',
			''
		);
		const route = routes[path];
		return route ? route() : Response.json({ code: 'not-found', message: 'x' }, { status: 404 });
	};
	return createGooseApi({
		baseUrl: 'http://x/api/v1',
		fetch: fetchMock as unknown as typeof fetch
	});
}

describe('fetchGameState', () => {
	it('combines the session, its active run and the current beat', async () => {
		const api = apiFor({
			'/session': () => Response.json(session),
			'/runs/R1': () => Response.json(run),
			'/runs/R1/story': () => Response.json(story)
		});
		const state = await fetchGameState(api);
		expect(state.session?.phase).toBe('brief');
		expect(state.run?.moduleTitle).toBe('First Day');
		expect(state.beat?.title).toBe('Logs and Events');
	});

	it('has no run or beat when the session has no active run', async () => {
		const api = apiFor({ '/session': () => Response.json({ ...session, activeRunId: undefined }) });
		const state = await fetchGameState(api);
		expect(state.session?.id).toBe('S1');
		expect(state.run).toBeNull();
		expect(state.beat).toBeNull();
	});

	it('keeps the run when the story call fails', async () => {
		const api = apiFor({
			'/session': () => Response.json(session),
			'/runs/R1': () => Response.json(run)
		});
		const state = await fetchGameState(api);
		expect(state.run?.id).toBe('R1');
		expect(state.beat).toBeNull();
	});

	it('throws when the session cannot be read, so callers can show offline', async () => {
		const api = apiFor({});
		await expect(fetchGameState(api)).rejects.toThrow();
	});
});
