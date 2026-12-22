import { readFileSync } from 'node:fs';
import { describe, expect, it } from 'vitest';
import { directiveNames } from './directives.ts';

describe('markdown directives', () => {
	it('registers exactly the components exported by src/lib/md/directives.ts', () => {
		const src = readFileSync(new URL('../src/lib/md/directives.ts', import.meta.url), 'utf8');
		const exported = [...src.matchAll(/export \{ default as (\w+) \}/g)].map((m) => m[1]);
		expect([...directiveNames].sort()).toEqual(exported.sort());
	});
});
