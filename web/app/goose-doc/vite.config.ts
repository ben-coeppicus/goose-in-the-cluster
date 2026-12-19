import { sveltekit } from '@sveltejs/kit/vite';
import adapter from '@sveltejs/adapter-static';
import { vitePreprocess } from '@sveltejs/vite-plugin-svelte';
import tailwindcss from '@tailwindcss/vite';
import { paraglideVitePlugin } from '@inlang/paraglide-js';
import { defineConfig } from 'vite';

export default defineConfig({
	plugins: [
		tailwindcss(),
		sveltekit({
			preprocess: vitePreprocess(),
			// goose-doc doubles as the marketing site (FR-101): fully
			// prerendered static build, one page per locale.
			adapter: adapter(),
			paths: { relative: false }
		}),
		paraglideVitePlugin({
			project: './project.inlang',
			outdir: './src/lib/paraglide',
			emitTsDeclarations: true,
			// Public docs: SEO-friendly localized URLs (/de/..., /fr/...).
			strategy: ['url', 'cookie', 'baseLocale']
		})
	],
	server: { port: 5175, strictPort: true },
	preview: { port: 5175, strictPort: true }
});
