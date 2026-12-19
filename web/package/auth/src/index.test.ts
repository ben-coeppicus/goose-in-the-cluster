import { describe, expect, it } from 'vitest';
import { createLocalAuthProvider, type GooseProfile, type ProfileStorage } from './index.js';

function memoryStorage(): ProfileStorage {
	const map = new Map<string, string>();
	return {
		getItem: (key) => map.get(key) ?? null,
		setItem: (key, value) => void map.set(key, value),
		removeItem: (key) => void map.delete(key)
	};
}

const profile: GooseProfile = {
	id: 'goose-1',
	name: 'Honkbert',
	rank: 'Cadet',
	badges: ['first-honk']
};

describe('createLocalAuthProvider', () => {
	it('round-trips a profile through storage', async () => {
		const auth = createLocalAuthProvider(memoryStorage());
		expect(await auth.getProfile()).toBeNull();
		await auth.saveProfile(profile);
		expect(await auth.getProfile()).toEqual(profile);
		await auth.clearProfile();
		expect(await auth.getProfile()).toBeNull();
	});

	it('treats corrupt storage as no profile', async () => {
		const storage = memoryStorage();
		storage.setItem('goose-profile', '{not json');
		const auth = createLocalAuthProvider(storage);
		expect(await auth.getProfile()).toBeNull();
	});
});
