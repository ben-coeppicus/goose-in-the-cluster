import { error } from '@sveltejs/kit';
import { catalog } from '#lib/catalog.server.js';

export const entries = () => catalog().companies.map(({ slug }) => ({ slug }));

export function load({ params }) {
	const { companies, modules } = catalog();
	const company = companies.find((c) => c.slug === params.slug);
	if (!company) error(404, 'Not found');
	return {
		company,
		modules: modules
			.filter((m) => m.companySlug === company.slug)
			.map(({ slug, title, tagline }) => ({ slug, title, tagline }))
	};
}
