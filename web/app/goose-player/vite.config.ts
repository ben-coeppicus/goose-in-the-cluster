import { sveltekit } from '@sveltejs/kit/vite';
import adapter from '@sveltejs/adapter-static';
import { vitePreprocess } from '@sveltejs/vite-plugin-svelte';
import tailwindcss from '@tailwindcss/vite';
import { paraglideVitePlugin } from '@inlang/paraglide-js';
import { defineConfig } from 'vite';

// `task dev` (repo root) runs the real daemon; the player talks to it same-origin.
const daemon = process.env.GOOSE_DEV_DAEMON ?? 'http://127.0.0.1:17777';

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
	server: { port: 5173, strictPort: true, proxy: { '/api': { target: daemon } } },
	preview: { port: 5173, strictPort: true }
});
