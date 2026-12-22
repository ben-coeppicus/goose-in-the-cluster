import { beforeAll, describe, expect, it, vi } from 'vitest';
import { catalog, firstParagraph, resetCatalog } from './catalog.server.ts';

const appDir = new URL('../../', import.meta.url).pathname;

beforeAll(() => {
	vi.spyOn(process, 'cwd').mockReturnValue(appDir);
	resetCatalog();
});

describe('firstParagraph', () => {
	it('keeps only the opening paragraph, on one line', () => {
		expect(firstParagraph('One\ntwo.\n\nThree.')).toBe('One two.');
		expect(firstParagraph(undefined)).toBe('');
	});
});

describe('public catalog (spoiler guard)', () => {
	const all = () => JSON.stringify(catalog());

	it('loads every kind from content/official', () => {
		const c = catalog();
		expect(c.modules.length).toBeGreaterThanOrEqual(5);
		expect(c.companies.length).toBeGreaterThanOrEqual(4);
		expect(c.roles.length).toBe(8);
		expect(c.badges.length).toBeGreaterThan(50);
		expect(c.campaigns.length).toBeGreaterThanOrEqual(1);
	});

	it('publishes only allow-listed module fields', () => {
		const allowed = [
			'slug',
			'title',
			'tagline',
			'premise',
			'companySlug',
			'campaignSlug',
			'lengthBand',
			'frames',
			'minPlayers',
			'maxPlayers',
			'difficulty',
			'hardening',
			'clusterPaths',
			'assumedKnowledge',
			'recommendedRoles',
			'concepts',
			'tools',
			'difficultyKnobs',
			'scoringWeights'
		];
		for (const m of catalog().modules) expect(Object.keys(m).sort()).toEqual([...allowed].sort());
	});

	it('never carries story, objective, briefing or incident data', () => {
		const out = all();
		for (const key of [
			'"beats"',
			'"objectives"',
			'"briefings"',
			'"quizzes"',
			'"staging"',
			'"chaos"',
			'"problemCatalog"',
			'"information"',
			'"personality"',
			'"narrative"'
		]) {
			expect(out).not.toContain(key);
		}
	});

	it('does not leak the reveals the source text contains', () => {
		// The Night Outage: full description and Honkart fiction name the culprit and the twist.
		const out = all().toLowerCase();
		for (const word of ['culprit', 'tampered', 'trickster', 'sympathetic', 'prank']) {
			expect(out, `public catalog contains "${word}"`).not.toContain(word);
		}
		const night = catalog().modules.find((m) => m.slug === 'the-night-outage')!;
		expect(night.premise).toContain('find the goose');
		expect(night.premise).not.toMatch(/honkifer/i);
	});
});
