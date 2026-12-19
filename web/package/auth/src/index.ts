/**
 * Identity seam for the web apps (doc/architecture.md, decisions #118–125):
 * local-bound goose profile by default, optional OIDC later.
 *
 * Placeholder scaffold: the local provider below really persists a profile,
 * but the shape will be regenerated/aligned with the api/ OpenAPI schemas
 * once the auth & identity area of the spec lands.
 */

export interface GooseProfile {
	id: string;
	name: string;
	rank: string;
	badges: string[];
}

export interface AuthProvider {
	readonly kind: 'local' | 'oidc';
	getProfile(): Promise<GooseProfile | null>;
	saveProfile(profile: GooseProfile): Promise<void>;
	clearProfile(): Promise<void>;
}

/** Structural subset of Storage, so this package stays DOM-lib-free and testable in node. */
export interface ProfileStorage {
	getItem(key: string): string | null;
	setItem(key: string, value: string): void;
	removeItem(key: string): void;
}

const PROFILE_KEY = 'goose-profile';

export function createLocalAuthProvider(storage: ProfileStorage): AuthProvider {
	return {
		kind: 'local',
		async getProfile() {
			const raw = storage.getItem(PROFILE_KEY);
			if (raw === null) return null;
			try {
				return JSON.parse(raw) as GooseProfile;
			} catch {
				return null;
			}
		},
		async saveProfile(profile) {
			storage.setItem(PROFILE_KEY, JSON.stringify(profile));
		},
		async clearProfile() {
			storage.removeItem(PROFILE_KEY);
		}
	};
}

// TODO(#oidc): createOidcAuthProvider() once the operator's optional OIDC
// provider is specified in api/ — use an established OIDC client library
// (guiding principle: official SDKs & existing libraries).
