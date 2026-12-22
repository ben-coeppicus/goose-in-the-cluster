// Writes build/sitemap.xml and build/robots.txt from the prerendered pages.
// Only runs when GOOSE_DOC_SITE_URL is set: the operator serves the docs from
// whatever host it runs on, so absolute URLs can't be known otherwise.
import { readdirSync, statSync, writeFileSync } from 'node:fs';
import { join, relative, sep } from 'node:path';

const site = (process.env.GOOSE_DOC_SITE_URL ?? '').replace(/\/$/, '');
if (!site) {
	console.log('sitemap: GOOSE_DOC_SITE_URL not set, skipped');
	process.exit(0);
}

const out = 'build';
const base = '/doc';
const urls: string[] = [];
const walk = (dir: string) => {
	for (const name of readdirSync(dir)) {
		const p = join(dir, name);
		if (statSync(p).isDirectory()) {
			if (name === '_app' || name === 'pagefind') continue;
			walk(p);
		} else if (name.endsWith('.html') && name !== '404.html') {
			const rel = relative(out, p)
				.split(sep)
				.join('/')
				.replace(/(^|\/)index\.html$/, '')
				.replace(/\.html$/, '');
			urls.push(`${site}${base}${rel ? `/${rel}` : '/'}`);
		}
	}
};
walk(out);

const body = urls
	.sort()
	.map((u) => `  <url><loc>${u}</loc></url>`)
	.join('\n');
writeFileSync(
	join(out, 'sitemap.xml'),
	`<?xml version="1.0" encoding="UTF-8"?>\n<urlset xmlns="http://www.sitemaps.org/schemas/sitemap/0.9">\n${body}\n</urlset>\n`
);
writeFileSync(
	join(out, 'robots.txt'),
	`User-agent: *\nAllow: /\nSitemap: ${site}${base}/sitemap.xml\n`
);
console.log(`sitemap: ${urls.length} urls`);
