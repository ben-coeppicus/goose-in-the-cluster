// The generated half of "World & catalog": companies, modules, roles, badges and
// campaigns, read at build time from content/official/*.yaml.
//
// The YAML is the game's own data and carries spoilers: culprits, secret
// objectives, saboteur briefings, incident beats. Everything here goes through
// an ALLOW-LIST: each kind has an explicit mapper that copies only public
// fields, and anything not named never reaches a page, a __data.json or the
// search index. Free text that may hold a reveal (module descriptions, company
// fiction) is cut to its opening paragraph. catalog.server.test.ts guards both.
import { readdirSync, readFileSync } from 'node:fs';
import { join } from 'node:path';
import { parse as parseYaml } from 'yaml';

const root = () => join(process.cwd(), '..', '..', '..', 'content', 'official');

type Doc = Record<string, unknown>;

function load(kind: string): Doc[] {
	const dir = join(root(), kind);
	return readdirSync(dir)
		.filter((f) => f.endsWith('.yaml'))
		.sort()
		.map((f) => parseYaml(readFileSync(join(dir, f), 'utf8')) as Doc);
}

const str = (v: unknown): string => (typeof v === 'string' ? v : '');
const strs = (v: unknown): string[] => (Array.isArray(v) ? v.map(String) : []);
const num = (v: unknown): number => (typeof v === 'number' ? v : 0);
const rec = (v: unknown): Record<string, number> =>
	v && typeof v === 'object'
		? (Object.fromEntries(Object.entries(v).filter(([, n]) => typeof n === 'number')) as Record<
				string,
				number
			>)
		: {};

/** Opening paragraph only: authors put the premise first and the reveal later. */
export function firstParagraph(text: unknown): string {
	return str(text)
		.trim()
		.split(/\n\s*\n/)[0]
		.replace(/\s*\n\s*/g, ' ')
		.trim();
}

export type PublicModule = {
	slug: string;
	title: string;
	tagline: string;
	premise: string;
	companySlug: string;
	campaignSlug: string;
	lengthBand: string;
	frames: string[];
	minPlayers: number;
	maxPlayers: number;
	difficulty: string;
	hardening: string;
	clusterPaths: string[];
	assumedKnowledge: string[];
	recommendedRoles: string[];
	concepts: string[];
	tools: string[];
	difficultyKnobs: Record<string, number>;
	scoringWeights: Record<string, number>;
};

export type PublicCompany = {
	slug: string;
	name: string;
	industry: string;
	domain: string;
	difficultyOrder: number;
	tagline: string;
	intro: string;
	cast: { id: string; name: string; appearance: string }[];
	applications: { slug: string; name: string; architecture: string; description: string }[];
};

export type PublicRole = {
	id: string;
	title: string;
	description: string;
	abilities: { id: string; kind: string; name: string; description: string }[];
};

export type PublicBadge = {
	id: string;
	title: string;
	concept: string;
	domain: string;
	description: string;
};

export type PublicCampaign = {
	slug: string;
	title: string;
	tagline: string;
	intro: string;
	capstone: boolean;
	chapters: { id: string; moduleSlug: string; title: string; dayIndex: number }[];
};

const toModule = (d: Doc): PublicModule => {
	const req = (d.entryRequirements ?? {}) as Doc;
	return {
		slug: str(d.slug),
		title: str(d.title),
		tagline: str(d.tagline),
		premise: firstParagraph(d.description),
		companySlug: str(d.companySlug),
		campaignSlug: str(d.campaignSlug),
		lengthBand: str(d.lengthBand),
		frames: strs(d.frames),
		minPlayers: num(d.minPlayers),
		maxPlayers: num(d.maxPlayers),
		difficulty: str(d.difficulty),
		hardening: str(d.hardening),
		clusterPaths: strs(d.clusterPaths),
		assumedKnowledge: strs(d.assumedKnowledge),
		recommendedRoles: strs(d.recommendedRoles),
		concepts: strs(d.concepts),
		tools: strs(req.tools),
		difficultyKnobs: rec(d.difficultyKnobs),
		scoringWeights: rec(d.scoringWeights)
	};
};

const toCompany = (d: Doc): PublicCompany => ({
	slug: str(d.slug),
	name: str(d.name),
	industry: str(d.industry),
	domain: str(d.domain),
	difficultyOrder: num(d.difficultyOrder),
	tagline: str(d.tagline),
	intro: firstParagraph(d.fiction),
	cast: ((d.cast as Doc[]) ?? []).map((c) => ({
		id: str(c.id),
		name: str(c.name),
		appearance: str(c.appearance)
	})),
	applications: ((d.applications as Doc[]) ?? []).map((a) => ({
		slug: str(a.slug),
		name: str(a.name),
		architecture: str(a.architecture),
		description: str(a.description)
	}))
});

const toRole = (d: Doc): PublicRole => ({
	id: str(d.id),
	title: str(d.title),
	description: str(d.description),
	abilities: ((d.abilities as Doc[]) ?? []).map((a) => ({
		id: str(a.id),
		kind: str(a.kind),
		name: str(a.name),
		description: str(a.description)
	}))
});

const toBadge = (d: Doc): PublicBadge => ({
	id: str(d.id),
	title: str(d.title),
	concept: str(d.concept),
	domain: str(d.domain),
	description: str(d.description)
});

const toCampaign = (d: Doc): PublicCampaign => ({
	slug: str(d.slug),
	title: str(d.title),
	tagline: str(d.tagline),
	intro: firstParagraph(d.description),
	capstone: d.capstone === true,
	chapters: ((d.chapterList as Doc[]) ?? []).map((c) => ({
		id: str(c.id),
		moduleSlug: str(c.moduleSlug),
		title: str(c.title),
		dayIndex: num(c.dayIndex)
	}))
});

// Loaded once per build process.
let cached: ReturnType<typeof build> | undefined;
function build() {
	return {
		modules: load('modules').map(toModule),
		companies: load('companies')
			.map(toCompany)
			.sort((a, b) => a.difficultyOrder - b.difficultyOrder),
		roles: load('roles').map(toRole),
		badges: load('badges').map(toBadge),
		campaigns: load('campaigns').map(toCampaign)
	};
}

export const catalog = () => (cached ??= build());
/** Test hook: the cache is keyed to process.cwd(). */
export const resetCatalog = () => (cached = undefined);
