import { describe, expect, it } from 'vitest';
import { JOURNEY, chaosLevel, clampPercent, journeyIndex, journeyPercent } from './game.js';

describe('journeyIndex', () => {
	it('orders the phases of a run from lobby to ended', () => {
		expect(JOURNEY).toEqual([
			'lobby',
			'staging',
			'brief',
			'adventure',
			'reckoning',
			'debrief',
			'ended'
		]);
		expect(journeyIndex('lobby')).toBe(0);
		expect(journeyIndex('adventure')).toBe(3);
		expect(journeyIndex('ended')).toBe(6);
	});

	it('treats reset as the end of the journey and unknown phases as the start', () => {
		expect(journeyIndex('reset')).toBe(6);
		expect(journeyIndex('something-new')).toBe(0);
	});
});

describe('journeyPercent', () => {
	it('places each phase evenly along the track', () => {
		expect(journeyPercent(0)).toBe(0);
		expect(journeyPercent(3)).toBe(50);
		expect(journeyPercent(6)).toBe(100);
	});
});

describe('chaosLevel', () => {
	it('is calm for low tiers, rising in the middle, intense from tier 4', () => {
		expect(chaosLevel(0)).toBe('calm');
		expect(chaosLevel(2)).toBe('calm');
		expect(chaosLevel(3)).toBe('rising');
		expect(chaosLevel(4)).toBe('intense');
		expect(chaosLevel(9)).toBe('intense');
	});
});

describe('clampPercent', () => {
	it('keeps values in 0..100 and rounds', () => {
		expect(clampPercent(-5)).toBe(0);
		expect(clampPercent(140)).toBe(100);
		expect(clampPercent(24.6)).toBe(25);
		expect(clampPercent(undefined)).toBe(0);
	});
});
