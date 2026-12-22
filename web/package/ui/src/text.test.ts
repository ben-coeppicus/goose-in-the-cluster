import { describe, expect, it } from 'vitest';
import { excerpt, timeAgo } from './text.js';

describe('timeAgo', () => {
	const now = Date.parse('2026-12-22T12:00:00Z');
	it('uses the largest sensible unit', () => {
		expect(timeAgo('2026-12-22T11:59:30Z', now, 'en')).toBe('30 seconds ago');
		expect(timeAgo('2026-12-22T11:56:00Z', now, 'en')).toBe('4 minutes ago');
		expect(timeAgo('2026-12-22T09:00:00Z', now, 'en')).toBe('3 hours ago');
		expect(timeAgo('2026-12-20T12:00:00Z', now, 'en')).toBe('2 days ago');
	});
	it('follows the locale', () => {
		expect(timeAgo('2026-12-22T11:56:00Z', now, 'de')).toBe('vor 4 Minuten');
	});
	it('is empty for a missing or invalid time', () => {
		expect(timeAgo(undefined, now, 'en')).toBe('');
		expect(timeAgo('nope', now, 'en')).toBe('');
	});
});

describe('excerpt', () => {
	it('keeps the first paragraph, drops code blocks and markdown marks', () => {
		const md =
			'Two places tell the **truth**. The `logs` first:\n\n```\nkubectl logs x\n```\n\nMore.';
		expect(excerpt(md)).toBe('Two places tell the truth. The logs first:');
	});
	it('cuts long text at a word with an ellipsis', () => {
		const long = 'word '.repeat(100);
		const out = excerpt(long, 40);
		expect(out.length).toBeLessThanOrEqual(41);
		expect(out.endsWith('…')).toBe(true);
	});
	it('collapses whitespace', () => {
		expect(excerpt('a\n  b   c')).toBe('a b c');
	});
});
