import { catalog } from '#lib/catalog.server.js';

export function load() {
	const { badges, modules } = catalog();
	const domains = [...new Set(badges.map((b) => b.domain))];
	return {
		groups: domains.map((domain) => ({
			domain,
			badges: badges
				.filter((b) => b.domain === domain)
				.map((b) => ({
					...b,
					modules: modules
						.filter((m) => m.concepts.includes(b.id))
						.map(({ slug, title }) => ({ slug, title }))
				}))
		}))
	};
}
