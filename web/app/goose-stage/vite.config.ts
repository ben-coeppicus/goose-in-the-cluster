import { sveltekit } from '@sveltejs/kit/vite';
import adapter from '@sveltejs/adapter-static';
import { vitePreprocess } from '@sveltejs/vite-plugin-svelte';
import tailwindcss from '@tailwindcss/vite';
import { paraglideVitePlugin } from '@inlang/paraglide-js';
import { readFileSync } from 'node:fs';
import { defineConfig } from 'vite';

// `task dev` (repo root) runs the real operator and writes a long-lived view
// token to .dev/view-token; the proxy injects it, so the stage stays read-only
// and never holds a credential in the browser. The file is re-read per request:
// `task dev:scenario` resets the operator and mints a new token.
const operator = process.env.GOOSE_DEV_OPERATOR ?? 'http://127.0.0.1:18080';
const tokenFile = new URL('../../../.dev/view-token', import.meta.url);

function viewToken(): string | undefined {
	if (process.env.GOOSE_DEV_VIEW_TOKEN) return process.env.GOOSE_DEV_VIEW_TOKEN;
	try {
		return readFileSync(tokenFile, 'utf8').trim() || undefined;
	} catch {
		return undefined;
	}
}

export default defineConfig(({ command }) => ({
	plugins: [
		tailwindcss(),
		sveltekit({
			preprocess: vitePreprocess(),
			// goose-stage is served by the operator as a static SPA (FR-95,
			// FR-109): read-only big-screen presentation, host controls in the CLI.
			adapter: adapter({ fallback: 'index.html' }),
			// The operator serves the embedded build under /stage (internal/feature/api/web.go),
			// so production asset URLs need that prefix. Dev serves at /.
			paths: { relative: false, base: command === 'build' ? '/stage' : '' }
		}),
		paraglideVitePlugin({
			project: './project.inlang',
			outdir: './src/lib/paraglide',
			emitTsDeclarations: true,
			strategy: ['cookie', 'baseLocale']
		})
	],
	server: {
		port: 5174,
		strictPort: true,
		proxy: {
			'/api': {
				target: operator,
				configure: (proxy) => {
					proxy.on('proxyReq', (proxyReq) => {
						const token = viewToken();
						if (token) proxyReq.setHeader('Authorization', `Bearer ${token}`);
					});
				}
			}
		}
	},
	preview: { port: 5174, strictPort: true }
}));
