import { catalog } from '#lib/catalog.server.js';

export function load() {
	const { campaigns, modules } = catalog();
	const title = new Map(modules.map((m) => [m.slug, m.title]));
	return {
		campaigns: campaigns.map((c) => ({
			...c,
			chapters: c.chapters.map((ch) => ({ ...ch, moduleTitle: title.get(ch.moduleSlug) ?? '' }))
		}))
	};
}
