import { getLocale } from '#lib/paraglide/runtime.js';
import { buildNav } from '#lib/nav.server.js';

export function load() {
	// Compact on purpose: this rides along with every page.
	return {
		nav: buildNav(getLocale()).map(({ slug, title, section, prefix }) => ({
			slug,
			title,
			section,
			prefix
		})),
		version: __DOC_VERSION__
	};
}
