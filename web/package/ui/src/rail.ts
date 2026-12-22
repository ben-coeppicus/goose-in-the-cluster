/** Pure vocabulary and mapping for the shared navigation rail. */
export type Connection = 'live' | 'connecting' | 'offline';
export type Health = 'ok' | 'warn' | 'critical' | 'unknown';

export interface RailStatus {
	connection?: Connection;
	health?: Health;
}

/** Daemon `/local/state` connection → rail connection. Unknown input is offline. */
export function connectionFromLocal(connection: string | undefined): Connection {
	switch (connection) {
		case 'connected':
			return 'live';
		case 'reconnecting':
			return 'connecting';
		default:
			return 'offline';
	}
}

/** Operator `VitalsHealth` → rail health. Missing or unknown input is unknown. */
export function healthFromVitals(overall: string | undefined): Health {
	switch (overall) {
		case 'healthy':
			return 'ok';
		case 'degraded':
			return 'warn';
		case 'critical':
			return 'critical';
		default:
			return 'unknown';
	}
}

const trimSlash = (path: string) => (path.length > 1 ? path.replace(/\/+$/, '') : path);

/** Whether a rail item is the current route. Nested paths match unless `exact`. */
export function isActive(item: { href: string; exact?: boolean }, current: string): boolean {
	const href = trimSlash(item.href);
	const path = trimSlash(current);
	if (path === href) return true;
	return !item.exact && path.startsWith(href === '/' ? '/' : `${href}/`);
}
