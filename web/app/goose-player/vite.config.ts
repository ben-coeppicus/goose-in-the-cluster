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
			// goose-player is a localhost SPA served by the goose background
			// process (FR-86): static build with an SPA fallback, no SSR.
			adapter: adapter({ fallback: 'index.html' }),
			paths: { relative: false }
		}),
		paraglideVitePlugin({
			project: './project.inlang',
			outdir: './src/lib/paraglide',
			emitTsDeclarations: true,
			// Personal localhost app: no localized URLs needed; cookie choice.
			strategy: ['cookie', 'baseLocale']
		})
	],
	server: { port: 5173, strictPort: true },
	preview: { port: 5173, strictPort: true }
});
