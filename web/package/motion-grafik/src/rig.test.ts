import { describe, expect, it } from 'vitest';
import { BASE_GOOSE, childrenOf } from './lib/rig/goose.js';
import { CHARACTERS, characterParts, resolveCharacter } from './lib/rig/characters.js';
import { CLIPS } from './lib/rig/clips.js';
import { buildGooseCss } from './lib/rig/css.js';
import { PALETTES } from './lib/rig/palettes.js';
import type { Mood, PaletteSlot } from './lib/rig/types.js';

const MOODS: Mood[] = ['idle', 'waddle', 'honk', 'flap', 'panic'];
const SLOTS: PaletteSlot[] = [
	'body',
	'wing',
	'beak',
	'feet',
	'eye',
	'shadow',
	'accessory',
	'accessoryAlt'
];
const ROLES = [
	'sre',
	'developer',
	'security',
	'observability',
	'network',
	'release',
	'lead',
	'intern'
];

describe('goose rig data', () => {
	it('every part parent exists (no orphans) and top-level parts are present', () => {
		const ids = new Set(BASE_GOOSE.parts.map((p) => p.id));
		for (const p of BASE_GOOSE.parts) {
			if (p.parent) expect(ids.has(p.parent), `${p.id} -> ${p.parent}`).toBe(true);
		}
		expect(childrenOf(BASE_GOOSE.parts, undefined).map((p) => p.id)).toContain('rock');
	});

	it('paint order is deterministic among siblings', () => {
		const top = childrenOf(BASE_GOOSE.parts, undefined);
		const zs = top.map((p) => p.z);
		expect([...zs].sort((a, b) => a - b)).toEqual(zs);
	});
});

describe('mood clips', () => {
	it('covers exactly the five API moods', () => {
		expect(CLIPS.map((c) => c.mood).sort()).toEqual([...MOODS].sort());
	});

	it('only targets real parts, with keyframes spanning 0..1', () => {
		const ids = new Set(BASE_GOOSE.parts.map((p) => p.id));
		for (const clip of CLIPS) {
			expect(clip.duration).toBeGreaterThan(0);
			for (const track of clip.tracks) {
				expect(ids.has(track.part), `${clip.mood}:${track.part}`).toBe(true);
				expect(track.frames[0].t).toBe(0);
				expect(track.frames[track.frames.length - 1].t).toBe(1);
				for (const f of track.frames) {
					expect(f.t).toBeGreaterThanOrEqual(0);
					expect(f.t).toBeLessThanOrEqual(1);
				}
			}
		}
	});
});

describe('characters', () => {
	it('defines the eight roles plus the two story geese and a default', () => {
		for (const id of [...ROLES, 'honkbert', 'honkifer', 'default']) {
			expect(CHARACTERS[id as keyof typeof CHARACTERS], id).toBeDefined();
		}
	});

	it('falls back to default for unknown ids', () => {
		expect(resolveCharacter('nope').id).toBe('default');
	});

	it('every palette fills every slot', () => {
		for (const [id, palette] of Object.entries(PALETTES)) {
			for (const slot of SLOTS) expect(palette[slot], `${id}:${slot}`).toBeTruthy();
		}
	});

	it('accessories anchor to real base parts', () => {
		const ids = new Set(BASE_GOOSE.parts.map((p) => p.id));
		for (const id of Object.keys(CHARACTERS)) {
			for (const a of characterParts(id).slice(BASE_GOOSE.parts.length)) {
				expect(a.parent && ids.has(a.parent), `${id}:${a.id}`).toBe(true);
			}
		}
	});
});

describe('compiled CSS', () => {
	const css = buildGooseCss();

	it('emits a keyframes block and a mood rule for every track', () => {
		for (const clip of CLIPS) {
			for (const track of clip.tracks) {
				expect(css).toContain(`@keyframes gg-${clip.mood}-${track.part}`);
				expect(css).toContain(`[data-mood="${clip.mood}"] [data-part="${track.part}"]`);
			}
		}
	});

	it('honors reduced motion, still mode, and flock desync', () => {
		expect(css).toContain('prefers-reduced-motion: reduce');
		expect(css).toContain('[data-still="true"]');
		expect(css).toContain('var(--goose-delay,0s)');
	});
});
