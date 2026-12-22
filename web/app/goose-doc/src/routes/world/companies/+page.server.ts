import { catalog } from '#lib/catalog.server.js';

export function load() {
	const { companies, modules } = catalog();
	return {
		companies: companies.map(({ slug, name, industry, domain, tagline, difficultyOrder }) => ({
			slug,
			name,
			industry,
			domain,
			tagline,
			difficultyOrder,
			moduleCount: modules.filter((m) => m.companySlug === slug).length
		}))
	};
}
