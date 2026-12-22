import { mkdirSync, mkdtempSync, rmSync, writeFileSync } from 'node:fs';
import { tmpdir } from 'node:os';
import { join } from 'node:path';
import { afterAll, beforeAll, describe, expect, it, vi } from 'vitest';
import { allSlugs, extractHeadings, getPage, listPages, untranslated } from './content.server.ts';

describe('extractHeadings', () => {
	it('keeps h2/h3 with github-style ids and de-duplicates them', () => {
		const out = extractHeadings('# Title\n\n## One\n\n### Sub\n\n## One\n\n#### skipped\n');
		expect(out).toEqual([
			{ depth: 2, text: 'One', id: 'one' },
			{ depth: 3, text: 'Sub', id: 'sub' },
			{ depth: 2, text: 'One', id: 'one-1' }
		]);
	});

	it('ignores headings inside code fences', () => {
		const out = extractHeadings(
			'## Real\n\n```bash\n## not a heading\n```\n\n~~~\n## nor this\n~~~\n'
		);
		expect(out.map((h) => h.text)).toEqual(['Real']);
	});

	it('strips inline markdown the way the slugger sees it', () => {
		const out = extractHeadings('## Use `goose doctor` and [the docs](/x)\n');
		expect(out[0]).toEqual({
			depth: 2,
			text: 'Use goose doctor and the docs',
			id: 'use-goose-doctor-and-the-docs'
		});
	});
});

describe('page index and locale fallback', () => {
	let dir: string;
	const cwd = process.cwd();
	const write = (path: string, body: string) => {
		mkdirSync(join(dir, 'src/content', path, '..'), { recursive: true });
		writeFileSync(join(dir, 'src/content', path), body);
	};

	beforeAll(() => {
		dir = mkdtempSync(join(tmpdir(), 'goose-doc-'));
		write('en/get-started/index.md', '---\ntitle: Get started\norder: 0\n---\n## Hello\n');
		write('en/get-started/install.md', '---\ntitle: Install\norder: 1\n---\n## Steps\n');
		write('en/play/loop.md', '---\ntitle: The loop\n---\nBody\n');
		write('de/get-started/install.md', '---\ntitle: Installieren\n---\n## Schritte\n');
		write('en/stray/x.md', '---\ntitle: Not in a section\n---\n');
		vi.spyOn(process, 'cwd').mockReturnValue(dir);
	});
	afterAll(() => {
		vi.restoreAllMocks();
		rmSync(dir, { recursive: true, force: true });
		process.chdir(cwd);
	});

	it('maps index.md to the section slug', () => {
		expect(allSlugs()).toContain('get-started');
		expect(allSlugs()).not.toContain('get-started/index');
	});

	it('uses the locale file when present and flags translation', () => {
		const p = getPage('de', 'get-started/install')!;
		expect(p.title).toBe('Installieren');
		expect(p.translated).toBe(true);
		expect(p.headings[0].id).toBe('schritte');
	});

	it('falls back to English and says so', () => {
		const p = getPage('de', 'play/loop')!;
		expect(p.title).toBe('The loop');
		expect(p.translated).toBe(false);
		expect(p.sourceLocale).toBe('en');
		expect(p.file).toBe('web/app/goose-doc/src/content/en/play/loop.md');
	});

	it('orders by section, then landing page, then order', () => {
		expect(listPages('en').map((p) => p.slug)).toEqual([
			'get-started',
			'get-started/install',
			'play/loop'
		]);
	});

	it('reports untranslated pages per locale', () => {
		const report = untranslated(['en', 'de', 'fr']);
		expect(report.de).toContain('play/loop');
		expect(report.de).not.toContain('get-started/install');
		expect(report.fr.length).toBe(allSlugs().length);
		expect(report.en).toBeUndefined();
	});
});
