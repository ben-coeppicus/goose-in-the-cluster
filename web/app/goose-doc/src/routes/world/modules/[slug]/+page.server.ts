import { error } from '@sveltejs/kit';
import { catalog } from '#lib/catalog.server.js';

export const entries = () => catalog().modules.map(({ slug }) => ({ slug }));

export function load({ params }) {
	const { modules, companies, roles, badges, campaigns } = catalog();
	const module = modules.find((x) => x.slug === params.slug);
	if (!module) error(404, 'Not found');
	const badge = new Map(badges.map((b) => [b.id, b.title]));
	return {
		module,
		company: companies.find((c) => c.slug === module.companySlug)?.name ?? '',
		campaign: campaigns.find((c) => c.slug === module.campaignSlug)?.title ?? '',
		roles: module.recommendedRoles.map((id) => ({
			id,
			title: roles.find((r) => r.id === id)?.title ?? id
		})),
		concepts: module.concepts.map((id) => ({ id, title: badge.get(id) ?? id })),
		knowledge: module.assumedKnowledge.map((id) => ({ id, title: badge.get(id) ?? id }))
	};
}
