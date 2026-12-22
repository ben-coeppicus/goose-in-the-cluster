import { resolve } from '$app/paths';
import { deLocalizeHref, localizeHref, type Locale } from '#lib/paraglide/runtime.js';

/** Base-aware, locale-prefixed href of a docs page. `slug` is '' for the home page. */
export function docHref(slug: string, locale?: Locale): string {
	const path = slug ? resolve('/[...slug]', { slug }) : resolve('/');
	return localizeHref(path, locale ? { locale } : undefined);
}

/** Bare page slug for a URL pathname: no base, no locale prefix, no slashes at the ends. '' is home. */
export function currentSlug(pathname: string): string {
	const base = resolve('/').replace(/\/$/, '');
	const path = deLocalizeHref(pathname);
	return (base && path.startsWith(base) ? path.slice(base.length) : path).replace(/^\/+|\/+$/g, '');
}

const asset = /\.(png|jpe?g|gif|webp|avif|svg|mp4|webm|pdf)$/i;

/**
 * Applied by mdsvex (`links.base`) to every root-relative Markdown link or image,
 * so authors write `[Roles](/world/roles)`. Pages get the base and the locale
 * prefix; media files only the base.
 */
export function mdHref(url: string): string {
	const base = resolve('/').replace(/\/$/, '');
	const [path] = url.split(/[?#]/, 1);
	return asset.test(path) ? base + url : localizeHref(base + url);
}
