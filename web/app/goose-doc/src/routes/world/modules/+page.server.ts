import { catalog } from '#lib/catalog.server.js';

export function load() {
	const { modules, companies } = catalog();
	return {
		companies: Object.fromEntries(companies.map((c) => [c.slug, c.name])),
		modules: modules.map(
			({
				slug,
				title,
				tagline,
				companySlug,
				lengthBand,
				difficulty,
				frames,
				minPlayers,
				maxPlayers
			}) => ({
				slug,
				title,
				tagline,
				companySlug,
				lengthBand,
				difficulty,
				frames,
				minPlayers,
				maxPlayers
			})
		)
	};
}
