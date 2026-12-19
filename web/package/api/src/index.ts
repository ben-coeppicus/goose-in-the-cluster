/**
 * Typed placeholder for the operator API client (decision: defer codegen).
 *
 * When the OpenAPI 3.1 source under api/ exists (multi-file + Redocly
 * bundle, doc/architecture.md), generate types from the bundled artifact
 * and implement this interface against it — live game events arrive over
 * the spec's server-sent event endpoints. Keep these types in sync with
 * the spec and pkg/ types until codegen replaces them.
 */

export interface GooseApiOptions {
	/** Operator base URL, reached via port-forward/tunnel (FR-86). */
	baseUrl: string;
	sessionToken?: string;
}

export interface SessionSummary {
	id: string;
	joinCode: string;
	moduleId: string;
}

export interface StoryEvent {
	id: string;
	kind: string;
	at: string;
	payload: unknown;
}

export interface GooseApi {
	getSession(): Promise<SessionSummary>;
	/** SSE subscription; returns an unsubscribe function. */
	subscribeStoryEvents(onEvent: (event: StoryEvent) => void): Promise<() => void>;
}

export function createGooseApi(_options: GooseApiOptions): GooseApi {
	const notImplemented = (): Promise<never> =>
		Promise.reject(
			new Error('@goose/api: not implemented yet — waiting for the api/ OpenAPI spec')
		);
	return {
		getSession: notImplemented,
		subscribeStoryEvents: notImplemented
	};
}
