import { describe, expect, it } from 'vitest';
import { resolveTheme } from './theme.js';

describe('resolveTheme', () => {
	it('defaults to light (design decision: light default, dark option)', () => {
		expect(resolveTheme(null)).toBe('light');
		expect(resolveTheme('')).toBe('light');
		expect(resolveTheme('nonsense')).toBe('light');
	});

	it('honors an explicit stored choice', () => {
		expect(resolveTheme('dark')).toBe('dark');
		expect(resolveTheme('light')).toBe('light');
	});
});
