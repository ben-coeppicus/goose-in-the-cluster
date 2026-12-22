import { expect, it } from 'vitest';
import { renderInline } from './inline.ts';

it('renders bold, italic and code', () => {
	expect(renderInline('a **b** *c* `d`')).toBe('a <strong>b</strong> <em>c</em> <code>d</code>');
});

it('escapes HTML before formatting', () => {
	expect(renderInline('<img src=x onerror=alert(1)> **ok**')).toBe(
		'&lt;img src=x onerror=alert(1)&gt; <strong>ok</strong>'
	);
});
