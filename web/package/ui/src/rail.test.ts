import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { connectionFromLocal, healthFromVitals, isActive } from './rail.js';
import { createIdleHider } from './idle.js';

describe('connectionFromLocal', () => {
	it('maps the daemon connection onto the rail vocabulary', () => {
		expect(connectionFromLocal('connected')).toBe('live');
		expect(connectionFromLocal('reconnecting')).toBe('connecting');
		expect(connectionFromLocal('offline')).toBe('offline');
	});
	it('treats anything unexpected as offline', () => {
		expect(connectionFromLocal(undefined)).toBe('offline');
		expect(connectionFromLocal('weird')).toBe('offline');
	});
});

describe('healthFromVitals', () => {
	it('maps vitals health onto the rail vocabulary', () => {
		expect(healthFromVitals('healthy')).toBe('ok');
		expect(healthFromVitals('degraded')).toBe('warn');
		expect(healthFromVitals('critical')).toBe('critical');
		expect(healthFromVitals('unknown')).toBe('unknown');
	});
	it('is unknown without data', () => {
		expect(healthFromVitals(undefined)).toBe('unknown');
	});
});

describe('isActive', () => {
	it('matches an exact path, ignoring a trailing slash', () => {
		expect(isActive({ href: '/' }, '/')).toBe(true);
		expect(isActive({ href: '/stage', exact: true }, '/stage/')).toBe(true);
		expect(isActive({ href: '/stage/' }, '/stage')).toBe(true);
	});
	it('matches nested paths unless exact', () => {
		expect(isActive({ href: '/flock' }, '/flock/geese')).toBe(true);
		expect(isActive({ href: '/', exact: true }, '/flock')).toBe(false);
		expect(isActive({ href: '/flock' }, '/flockers')).toBe(false);
	});
});

describe('createIdleHider', () => {
	beforeEach(() => vi.useFakeTimers());
	afterEach(() => vi.useRealTimers());

	it('starts visible and hides after the delay without input', () => {
		const seen: boolean[] = [];
		createIdleHider({ delay: 5000, onChange: (v) => seen.push(v) });
		vi.advanceTimersByTime(4999);
		expect(seen).toEqual([]);
		vi.advanceTimersByTime(1);
		expect(seen).toEqual([false]);
	});

	it('input shows it again and restarts the countdown', () => {
		const seen: boolean[] = [];
		const hider = createIdleHider({ delay: 1000, onChange: (v) => seen.push(v) });
		vi.advanceTimersByTime(1000);
		hider.poke();
		expect(seen).toEqual([false, true]);
		vi.advanceTimersByTime(999);
		expect(seen).toEqual([false, true]);
		vi.advanceTimersByTime(1);
		expect(seen).toEqual([false, true, false]);
	});

	it('never hides while held (focus inside)', () => {
		const seen: boolean[] = [];
		const hider = createIdleHider({ delay: 1000, onChange: (v) => seen.push(v) });
		hider.hold(true);
		vi.advanceTimersByTime(60_000);
		expect(seen).toEqual([]);
		hider.hold(false);
		vi.advanceTimersByTime(1000);
		expect(seen).toEqual([false]);
	});

	it('stops after destroy', () => {
		const seen: boolean[] = [];
		const hider = createIdleHider({ delay: 1000, onChange: (v) => seen.push(v) });
		hider.destroy();
		vi.advanceTimersByTime(5000);
		expect(seen).toEqual([]);
	});
});
