/**
 * @goose/api — the typed client for the GOOSE operator API (FR-53/91).
 *
 * Types are generated from the bundled OpenAPI 3.1 artifact
 * (api/dist/openapi.yaml) into src/gen/schema.ts — regenerate with
 * `task generate`. This module wraps them with openapi-fetch and an SSE
 * subscription for the live event stream.
 *
 * The same client serves goose-player (against the local background
 * process, which proxies the operator and adds /local), goose-stage, and
 * goose-doc (against the operator directly).
 */
import { EventSource } from 'eventsource';
import createClient from 'openapi-fetch';
import type { Client } from 'openapi-fetch';
import type { components, paths } from './gen/schema.js';

export type { components, operations, paths } from './gen/schema.js';
export { fetchGameState, latestClusterEvent } from './gamestate.js';
export { fetchDashboard } from './dashboard.js';
export type { DashboardData, ReadinessReport } from './dashboard.js';
export type { Beat, ClusterEvent, GameState, NarratorLine } from './gamestate.js';

/** The SSE event envelope; narrow `payload` on its `type` discriminant. */
export type GooseEvent = components['schemas']['Event'];
export type GooseEventType = components['schemas']['EventType'];
export type Session = components['schemas']['Session'];
export type Run = components['schemas']['Run'];
export type Player = components['schemas']['Player'];
export type PlayerPrivate = components['schemas']['PlayerPrivate'];
export type Module = components['schemas']['Module'];
export type Scoreboard = components['schemas']['Scoreboard'];
export type Vitals = components['schemas']['Vitals'];
export type Flock = components['schemas']['Flock'];
export type Honk = components['schemas']['Honk'];
export type Campaign = components['schemas']['Campaign'];
export type CampaignState = components['schemas']['CampaignState'];
export type StageDashboard = components['schemas']['StageDashboard'];
export type HostDashboard = components['schemas']['HostDashboard'];
export type ChaosAlert = components['schemas']['ChaosAlert'];
export type GooseAvatar = components['schemas']['GooseAvatar'];
export type MetricEvent = components['schemas']['MetricEvent'];
export type RunSnapshot = components['schemas']['RunSnapshot'];

export interface GooseApiOptions {
	/**
	 * API base URL including the version prefix, e.g.
	 * `http://localhost:8080/api/v1` (operator via tunnel, FR-86) or the
	 * local background process URL for goose-player.
	 */
	baseUrl: string;
	/** Bearer token: player, host, or view principal. */
	token?: string;
	/** Override fetch (tests, SvelteKit load functions). */
	fetch?: typeof globalThis.fetch;
}

export interface SubscribeOptions {
	/** Event types or prefixes, e.g. ['story.', 'chaos.']. Omit for everything. */
	topics?: string[];
	onOpen?: () => void;
	onError?: (error: unknown) => void;
}

export interface GooseApi {
	/** Typed openapi-fetch client for every operation in the spec. */
	client: Client<paths>;
	/**
	 * Subscribe to the live SSE stream. Reconnects automatically with
	 * Last-Event-ID resume. Returns an unsubscribe function.
	 */
	subscribeEvents(onEvent: (event: GooseEvent) => void, options?: SubscribeOptions): () => void;
}

export function createGooseApi(options: GooseApiOptions): GooseApi {
	const fetchImpl = options.fetch ?? globalThis.fetch;
	const baseUrl = options.baseUrl.replace(/\/+$/, '');
	const authHeaders: Record<string, string> = options.token
		? { Authorization: `Bearer ${options.token}` }
		: {};

	const client = createClient<paths>({
		baseUrl,
		fetch: fetchImpl,
		headers: authHeaders
	});

	function subscribeEvents(
		onEvent: (event: GooseEvent) => void,
		subscribeOptions: SubscribeOptions = {}
	): () => void {
		const url = new URL(`${baseUrl}/events`);
		if (subscribeOptions.topics?.length) {
			url.searchParams.set('topics', subscribeOptions.topics.join(','));
		}
		// eventsource (v3) is fetch-based, so the Authorization header works —
		// the browser-native EventSource cannot send it.
		const source = new EventSource(url, {
			fetch: (input, init) =>
				fetchImpl(input, {
					...init,
					headers: { ...init?.headers, ...authHeaders }
				})
		});
		source.onopen = () => subscribeOptions.onOpen?.();
		source.onerror = (error) => subscribeOptions.onError?.(error);
		source.onmessage = (message) => {
			try {
				onEvent(JSON.parse(message.data) as GooseEvent);
			} catch (error) {
				subscribeOptions.onError?.(error);
			}
		};
		return () => source.close();
	}

	return { client, subscribeEvents };
}

/**
 * The browser-side client for apps served next to the API: goose-player is
 * served by the local daemon (which proxies the operator) and goose-stage by
 * the operator itself, so `/api/v1` on the page's own origin is always the
 * right base. In `pnpm dev` the Vite proxy forwards it (web/README.md).
 */
export function createSameOriginApi(options: Omit<GooseApiOptions, 'baseUrl'> = {}): GooseApi {
	return createGooseApi({ ...options, baseUrl: `${globalThis.location.origin}/api/v1` });
}
