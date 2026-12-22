// Sidebar / pager order: Markdown pages plus the generated catalog pages.
import { m } from '#lib/paraglide/messages.js';
import type { Locale } from '#lib/paraglide/runtime.js';
import { listPages, sections } from '#lib/content.server.js';

export type NavItem = {
	slug: string;
	title: string;
	section: string;
	/** Also current for deeper paths, e.g. a module page under "Modules". */
	prefix?: boolean;
	order: number;
};

/** Generated pages live in the `world` section after its hand-written index. */
const catalogPages = (locale: Locale): NavItem[] =>
	[
		['world/companies', m.catalog_companies({}, { locale })],
		['world/modules', m.catalog_modules({}, { locale })],
		['world/roles', m.catalog_roles({}, { locale })],
		['world/badges', m.catalog_badges({}, { locale })],
		['world/campaigns', m.catalog_campaigns({}, { locale })]
	].map(([slug, title], i) => ({
		slug,
		title,
		section: 'world',
		prefix: true,
		order: 100 + i
	}));

export function buildNav(locale: Locale): NavItem[] {
	const pages = listPages(locale)
		.filter((p) => !p.hidden)
		.map((p) => ({ slug: p.slug, title: p.title, section: p.section, order: p.order ?? 50 }));
	return [...pages, ...catalogPages(locale)].sort(
		(a, b) =>
			sections.indexOf(a.section as never) - sections.indexOf(b.section as never) ||
			Number(b.slug === b.section) - Number(a.slug === a.section) ||
			a.order - b.order ||
			a.title.localeCompare(b.title)
	);
}
