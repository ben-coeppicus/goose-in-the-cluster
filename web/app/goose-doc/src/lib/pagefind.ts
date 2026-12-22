// Thin typed wrapper over the Pagefind browser API. The index is produced after
// the static build (`pagefind --site build`) and served beside the pages, so it
// only exists in built output, not under `vite dev`.
import { resolve } from '$app/paths';

// SvelteKit 3 has no `base` export; resolve('/') is `<base>/` ('/' in dev).
const base = () => resolve('/').replace(/\/$/, '');

type PagefindResultData = {
	url: string;
	excerpt: string;
	meta: { title?: string };
};
type PagefindResult = { id: string; data: () => Promise<PagefindResultData> };
type PagefindApi = {
	options: (o: { baseUrl?: string }) => Promise<void>;
	init: () => Promise<void>;
	search: (q: string) => Promise<{ results: PagefindResult[] }>;
};

export type Hit = { url: string; title: string; excerpt: string };

let loading: Promise<PagefindApi> | undefined;

function load(): Promise<PagefindApi> {
	loading ??= (async () => {
		const api = (await import(/* @vite-ignore */ `${base()}/pagefind/pagefind.js`)) as PagefindApi;
		await api.options({ baseUrl: `${base()}/` });
		await api.init();
		return api;
	})();
	// A failed load (e.g. dev server) must not stick: allow a retry.
	loading.catch(() => (loading = undefined));
	return loading;
}

/** Top hits for `query` in the language of the current page. Throws if no index is available. */
export async function search(query: string, limit = 8): Promise<Hit[]> {
	const api = await load();
	const { results } = await api.search(query);
	const data = await Promise.all(results.slice(0, limit).map((r) => r.data()));
	// Pagefind derives URLs from files (`/de/play/loop.html`); the site uses clean URLs.
	const clean = (url: string) => url.replace(/(\/index)?\.html$/, '');
	return data.map((d) => ({
		url: clean(d.url),
		title: d.meta.title ?? d.url,
		excerpt: d.excerpt
	}));
}
