import { error } from '@sveltejs/kit';
import { getLocale } from '#lib/paraglide/runtime.js';
import { allSlugs, fileFor, getPage } from '#lib/content.server.js';
import { relative, join, sep } from 'node:path';

export const entries = () => allSlugs().map((slug) => ({ slug }));

export function load({ params }) {
	const page = getPage(getLocale(), params.slug);
	if (!page) error(404, 'Not found');

	const root = join(process.cwd(), 'src');
	const abs = fileFor(page.sourceLocale, page.slug)!;
	return {
		page,
		/** Key into import.meta.glob in +page.ts. */
		module: `/src/${relative(root, abs).split(sep).join('/')}`
	};
}
