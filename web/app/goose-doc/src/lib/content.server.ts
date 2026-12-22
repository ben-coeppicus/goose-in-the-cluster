// Build-time index of the Markdown pages under src/content/<locale>/**.
//
// English is canonical: it defines which pages exist and in what order.
// Another locale overrides a page by shipping the same path; a missing file
// falls back to English and the page says so (FR-98, "not yet translated").
// Runs only on the server / at prerender, so none of this reaches the client.
import { readdirSync, readFileSync, existsSync } from 'node:fs';
import { join, relative, sep } from 'node:path';
import GithubSlugger from 'github-slugger';
import { parse as parseYaml } from 'yaml';

export const baseLocale = 'en';

/** Section folders in sidebar order. A folder not listed here is ignored. */
export const sections = ['get-started', 'play', 'world', 'run-extend'] as const;
export type Section = (typeof sections)[number];

export type Heading = { depth: 2 | 3; text: string; id: string };

export type Frontmatter = {
	title: string;
	summary?: string;
	/** Sort key within a section; ties fall back to the title. */
	order?: number;
	/** Hide from the sidebar but keep the page (e.g. a stub). */
	hidden?: boolean;
};

export type PageEntry = Frontmatter & {
	slug: string;
	section: Section;
	headings: Heading[];
	/** True when the page body comes from the requested locale. */
	translated: boolean;
	/** Locale the body was read from. */
	sourceLocale: string;
	/** Repo-relative path of the file that backs this page, for "Edit this page". */
	file: string;
};

// Resolved per call: the build runs from the app dir, tests set their own cwd.
const contentRoot = () => join(process.cwd(), 'src', 'content');
const repoPath = 'web/app/goose-doc/src/content';

type Raw = { fm: Frontmatter; body: string };
const cache = new Map<string, Raw | null>();

/** `a/b.md`, or `a/b/index.md` for a section landing page. Returns the absolute path or null. */
export function fileFor(locale: string, slug: string): string | null {
	for (const candidate of [`${slug}.md`, `${slug}/index.md`]) {
		const p = join(contentRoot(), locale, candidate);
		if (existsSync(p)) return p;
	}
	return null;
}

function readPage(locale: string, slug: string): Raw | null {
	const key = `${locale}/${slug}`;
	if (cache.has(key)) return cache.get(key)!;
	const path = fileFor(locale, slug);
	let raw: Raw | null = null;
	if (path) {
		const text = readFileSync(path, 'utf8').replace(/\r\n/g, '\n');
		const match = /^---\n([\s\S]*?)\n---\n?/.exec(text);
		if (!match) throw new Error(`${path}: missing frontmatter`);
		const fm = parseYaml(match[1]) as Frontmatter;
		if (!fm?.title) throw new Error(`${path}: frontmatter needs a title`);
		raw = { fm, body: text.slice(match[0].length) };
	}
	cache.set(key, raw);
	return raw;
}

/** Strip the inline markdown a heading can carry, leaving what github-slugger sees. */
function plainText(heading: string): string {
	return heading
		.replace(/\[([^\]]*)\]\([^)]*\)/g, '$1')
		.replace(/[`*_~]/g, '')
		.replace(/<[^>]+>/g, '')
		.trim();
}

/** h2/h3 of a document, outside code fences, with the ids mdsvex gives them (heading_ids). */
export function extractHeadings(body: string): Heading[] {
	const slugger = new GithubSlugger();
	const out: Heading[] = [];
	let fence: string | null = null;
	for (const line of body.split('\n')) {
		const f = /^\s*(`{3,}|~{3,})/.exec(line);
		if (f) {
			if (!fence) fence = f[1][0];
			else if (f[1][0] === fence) fence = null;
			continue;
		}
		if (fence) continue;
		const h = /^(#{1,6})\s+(.*?)\s*#*\s*$/.exec(line);
		if (!h) continue;
		const text = plainText(h[2]);
		const id = slugger.slug(text);
		if (h[1].length === 2 || h[1].length === 3) {
			out.push({ depth: h[1].length as 2 | 3, text, id });
		}
	}
	return out;
}

/** Every page slug, from the English tree. */
export function allSlugs(): string[] {
	const dir = join(contentRoot(), baseLocale);
	const out: string[] = [];
	const walk = (d: string) => {
		for (const e of readdirSync(d, { withFileTypes: true })) {
			const p = join(d, e.name);
			if (e.isDirectory()) walk(p);
			else if (e.name.endsWith('.md')) {
				out.push(
					relative(dir, p)
						.split(sep)
						.join('/')
						.replace(/(\/index)?\.md$/, '')
				);
			}
		}
	};
	if (existsSync(dir)) walk(dir);
	return out.sort();
}

const sectionOf = (slug: string): Section | undefined =>
	sections.find((s) => slug === s || slug.startsWith(`${s}/`));

/** A page as `locale` sees it, falling back to English. Undefined when no English page exists. */
export function getPage(locale: string, slug: string): PageEntry | undefined {
	const section = sectionOf(slug);
	if (!section) return undefined;
	const own = locale === baseLocale ? null : readPage(locale, slug);
	const raw = own ?? readPage(baseLocale, slug);
	if (!raw) return undefined;
	const sourceLocale = own ? locale : baseLocale;
	return {
		...raw.fm,
		slug,
		section,
		headings: extractHeadings(raw.body),
		translated: sourceLocale === locale,
		sourceLocale,
		file: `${repoPath}/${sourceLocale}/${relative(join(contentRoot(), sourceLocale), fileFor(sourceLocale, slug)!).split(sep).join('/')}`
	};
}

const bySectionThenOrder = (a: PageEntry, b: PageEntry) =>
	sections.indexOf(a.section) - sections.indexOf(b.section) ||
	(a.order ?? 1000) - (b.order ?? 1000) ||
	a.title.localeCompare(b.title);

/** Pages in sidebar order. `index` pages lead their section. */
export function listPages(locale: string): PageEntry[] {
	return allSlugs()
		.map((slug) => getPage(locale, slug))
		.filter((p): p is PageEntry => !!p)
		.sort((a, b) => {
			const ai = a.slug === a.section ? -1 : 0;
			const bi = b.slug === b.section ? -1 : 0;
			return (
				sections.indexOf(a.section) - sections.indexOf(b.section) ||
				ai - bi ||
				bySectionThenOrder(a, b)
			);
		});
}

/** Slugs missing a translation, per locale: printed at build time (FR-98). */
export function untranslated(locales: readonly string[]): Record<string, string[]> {
	const slugs = allSlugs();
	return Object.fromEntries(
		locales.filter((l) => l !== baseLocale).map((l) => [l, slugs.filter((s) => !readPage(l, s))])
	);
}
