// Serves ./build under /doc the way the operator does (internal/feature/api/web.go):
// clean URLs resolve to prerendered pages, unknown paths get 404.html with a 404 status.
// Used by the production e2e project and handy for a manual look: node build-tools/serve-build.mjs 5176
import http from 'node:http';
import { readFileSync, existsSync, statSync } from 'node:fs';
import { join, extname } from 'node:path';

const root = new URL('../build', import.meta.url).pathname;
const port = Number(process.argv[2] ?? 5176);
const types = {
	'.html': 'text/html; charset=utf-8',
	'.js': 'text/javascript',
	'.css': 'text/css',
	'.json': 'application/json',
	'.svg': 'image/svg+xml',
	'.woff2': 'font/woff2',
	'.wasm': 'application/wasm',
	'.xml': 'application/xml',
	'.txt': 'text/plain'
};

const file = (p) => (existsSync(p) && statSync(p).isFile() ? p : null);

http
	.createServer((req, res) => {
		const url = decodeURIComponent(new URL(req.url, 'http://x').pathname);
		if (url === '/') {
			res.writeHead(302, { location: '/doc/' }).end();
			return;
		}
		if (!url.startsWith('/doc')) return res.writeHead(404).end('not under /doc');
		const p = url.slice(4).replace(/^\/+|\/+$/g, '');
		const hit = p
			? [p, `${p}.html`, `${p}/index.html`].map((c) => file(join(root, c))).find(Boolean)
			: file(join(root, 'index.html'));
		if (hit) {
			res.writeHead(200, { 'content-type': types[extname(hit)] ?? 'application/octet-stream' });
			return res.end(readFileSync(hit));
		}
		res.writeHead(404, { 'content-type': types['.html'] });
		res.end(readFileSync(join(root, '404.html')));
	})
	.listen(port, () => console.log(`serving build on http://localhost:${port}/doc/`));
