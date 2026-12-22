// Fast content check, no Vite needed: every page compiles with the real mdsvex
// options and every root-relative link points at a page that exists.
// Run: pnpm content:check
import { readFileSync, readdirSync } from 'node:fs';
import { compile } from 'mdsvex/compile';
import { directiveNames } from './directives.ts';
import { allSlugs, baseLocale, fileFor } from '../src/lib/content.server.ts';
import { catalog } from '../src/lib/catalog.server.ts';

const settings = JSON.parse(readFileSync('project.inlang/settings.json', 'utf8')) as {
	locales: string[];
};

const bundle = {
	name: 'goose',
	module: '#lib/md/directives.ts',
	directives: Object.fromEntries(directiveNames.map((n) => [n, {}]))
};

const cat = catalog();
const known = new Set<string>([
	...allSlugs(),
	'world/companies',
	'world/modules',
	'world/roles',
	'world/badges',
	'world/campaigns',
	...cat.companies.map((c) => `world/companies/${c.slug}`),
	...cat.modules.map((m) => `world/modules/${m.slug}`)
]);

let failures = 0;
const fail = (file: string, msg: string) => {
	failures++;
	console.error(`✖ ${file}: ${msg}`);
};

const locales = settings.locales.filter(
	(l) => l === baseLocale || readdirSync('src/content').includes(l)
);
for (const locale of locales) {
	const prefix = `src/content/${locale}`;
	const slugs = locale === baseLocale ? allSlugs() : allSlugs().filter((s) => fileFor(locale, s));
	for (const slug of slugs) {
		const file = fileFor(locale, slug)!;
		const rel = file.slice(file.indexOf(prefix));
		const src = readFileSync(file, 'utf8');
		try {
			compile(src, { heading_ids: true, plugins: [bundle], filename: file });
		} catch (e) {
			fail(rel, (e as Error).message.split('\n')[0]);
			continue;
		}
		// Links: [text](/path) and [text](/path#frag). Skip code fences.
		const prose = src.replace(/```[\s\S]*?```/g, '');
		for (const m of prose.matchAll(/\]\((\/[^)\s]*)\)/g)) {
			const path = m[1].split(/[#?]/)[0].replace(/^\/|\/$/g, '');
			if (/\.(png|jpe?g|gif|webp|avif|svg|mp4|webm|pdf)$/i.test(path)) continue;
			if (path && !known.has(path)) fail(rel, `broken link ${m[1]}`);
		}
	}
}

if (failures) {
	console.error(`\n${failures} problem(s)`);
	process.exit(1);
}
console.log(`content ok: ${allSlugs().length} English pages, ${locales.length} locale(s) checked`);
