import { sveltekit } from '@sveltejs/kit/vite';
import adapter from '@sveltejs/adapter-static';
import { vitePreprocess } from '@sveltejs/vite-plugin-svelte';
import tailwindcss from '@tailwindcss/vite';
import { paraglideVitePlugin } from '@inlang/paraglide-js';
import { mdsvex } from 'mdsvex';
import { defineConfig } from 'vite';
import { execSync } from 'node:child_process';
import { docBase } from './build-tools/base.js';
import { directiveNames } from './build-tools/directives.js';

// Shown in the top bar: milestone tag when built from one, else the short commit.
function version(): string {
	try {
		return execSync('git describe --tags --always --dirty', { stdio: ['ignore', 'pipe', 'ignore'] })
			.toString()
			.trim();
	} catch {
		return 'dev';
	}
}

const locales = ['en', 'de', 'fr', 'es', 'zh-Hant', 'zh-Hans'];

export default defineConfig(({ command, isPreview }) => {
	const base = docBase(command, isPreview);
	return {
		define: {
			__DOC_VERSION__: JSON.stringify(version()),
			// Absolute origin of the published docs, e.g. https://docs.example.org. Optional:
			// without it the build skips hreflang, canonical, og:url and the sitemap, because the
			// operator serves the site from whatever host it runs on.
			__SITE_URL__: JSON.stringify((process.env.GOOSE_DOC_SITE_URL ?? '').replace(/\/$/, ''))
		},
		plugins: [
			tailwindcss(),
			mdsvex({
				extensions: ['.md'],
				heading_ids: true,
				links: { base: { import: 'mdHref', from: '#lib/links.js' } },
				plugins: [
					{
						name: 'goose',
						module: '#lib/md/directives.ts',
						directives: Object.fromEntries(directiveNames.map((n) => [n, {}]))
					}
				]
			}),
			sveltekit({
				extensions: ['.svelte', '.md'],
				preprocess: [vitePreprocess()],
				// goose-doc doubles as the marketing site (FR-101): fully
				// prerendered static build, one page per locale.
				// 404.html is the shell the operator serves (with a 404 status) for unknown paths.
				adapter: adapter({ fallback: '404.html' }),
				paths: { relative: false, base }
			}),
			paraglideVitePlugin({
				project: './project.inlang',
				outdir: './src/lib/paraglide',
				emitTsDeclarations: true,
				// Public docs: SEO-friendly localized URLs (<base>/de/...). The base
				// is part of the pattern, so pass hrefs through resolve() first.
				strategy: ['url', 'cookie', 'baseLocale'],
				urlPatterns: [
					{
						pattern: `${base}/:path(.*)?`,
						// Order matters: the unprefixed base locale matches everything,
						// so it must come last.
						localized: [...locales.slice(1), locales[0]].map((l) => [
							l,
							l === 'en' ? `${base}/:path(.*)?` : `${base}/${l}/:path(.*)?`
						])
					}
				]
			})
		],
		server: { port: 5175, strictPort: true },
		preview: { port: 5175, strictPort: true }
	};
});
