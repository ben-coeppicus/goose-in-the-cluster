import { describe, expect, it, vi } from 'vitest';
import { createGooseApi, createSameOriginApi } from './index.js';
import type { GooseEvent, Session } from './index.js';

const session: Session = {
	id: '01J9ZKQ8M3V4N5P6R7S8T9V0W1',
	phase: 'lobby',
	clusterPath: 'byo',
	hardening: 'standard',
	createdAt: '2026-12-19T12:00:00Z',
	settings: { name: 'Friday night flock', language: 'en', allowSpectators: true },
	metricsConsent: 'no',
	operatorVersion: '0.1.0',
	playerCount: 3
};

describe('createGooseApi', () => {
	it('calls the typed paths with the bearer token', async () => {
		const fetchMock = vi.fn(async () => Response.json(session, { status: 200 }));
		const api = createGooseApi({
			baseUrl: 'http://localhost:8080/api/v1',
			token: 'player-token',
			fetch: fetchMock as unknown as typeof fetch
		});

		const { data, error } = await api.client.GET('/session');
		expect(error).toBeUndefined();
		expect(data?.id).toBe(session.id);

		const [input] = fetchMock.mock.calls[0] as unknown as [Request];
		expect(new URL(input.url).pathname).toBe('/api/v1/session');
		expect(input.headers.get('Authorization')).toBe('Bearer player-token');
	});

	it('parses the SSE event stream and unsubscribes', async () => {
		const event: GooseEvent = {
			id: '01J9ZKQ8M3V4N5P6R7S8T9V0W2',
			type: 'run.phase',
			time: '2026-12-19T12:01:00Z',
			visibility: 'public',
			payload: {
				type: 'run.phase',
				runId: '01J9ZKQ8M3V4N5P6R7S8T9V0W3',
				phase: 'adventure'
			}
		};
		const sse = `id: ${event.id}\ndata: ${JSON.stringify(event)}\n\n`;
		const stream = new ReadableStream<Uint8Array>({
			start(controller) {
				controller.enqueue(new TextEncoder().encode(sse));
				// Keep the stream open like a real SSE connection.
			}
		});
		const fetchMock = vi.fn(
			async () =>
				new Response(stream, {
					status: 200,
					headers: { 'content-type': 'text/event-stream' }
				})
		);
		const api = createGooseApi({
			baseUrl: 'http://localhost:8080/api/v1',
			token: 'view-token',
			fetch: fetchMock as unknown as typeof fetch
		});

		const received: GooseEvent[] = [];
		const unsubscribe = api.subscribeEvents((e) => received.push(e), {
			topics: ['run.']
		});
		await vi.waitFor(() => expect(received).toHaveLength(1));
		expect(received[0]?.type).toBe('run.phase');
		if (received[0]?.payload.type === 'run.phase') {
			expect(received[0].payload.phase).toBe('adventure');
		}

		const [input] = fetchMock.mock.calls[0] as unknown as [string | URL | Request];
		const url =
			input instanceof URL ? input : new URL(typeof input === 'string' ? input : input.url);
		expect(url.pathname).toBe('/api/v1/events');
		expect(url.searchParams.get('topics')).toBe('run.');
		unsubscribe();
	});

	it('createSameOriginApi targets /api/v1 on the page origin', async () => {
		vi.stubGlobal('location', { origin: 'http://localhost:5174' });
		try {
			const fetchMock = vi.fn(async () => Response.json(session, { status: 200 }));
			const api = createSameOriginApi({
				token: 't',
				fetch: fetchMock as unknown as typeof fetch
			});
			await api.client.GET('/session');
			const [input] = fetchMock.mock.calls[0] as unknown as [Request];
			const url = new URL(input.url);
			expect(url.origin).toBe('http://localhost:5174');
			expect(url.pathname).toBe('/api/v1/session');
			expect(input.headers.get('Authorization')).toBe('Bearer t');
		} finally {
			vi.unstubAllGlobals();
		}
	});
});
