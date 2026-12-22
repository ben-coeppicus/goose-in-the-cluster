import { describe, expect, it } from 'vitest';
import { resolveTheme, themeName, themeFromName } from './theme.js';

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

describe('daisyUI theme names', () => {
	it('maps the light/dark choice onto the flat daisyUI pair', () => {
		expect(themeName('light')).toBe('nord');
		expect(themeName('dark')).toBe('dim');
	});

	it('reads the mode back from the applied theme name', () => {
		expect(themeFromName('dim')).toBe('dark');
		expect(themeFromName('nord')).toBe('light');
		expect(themeFromName(null)).toBe('light');
	});
});
