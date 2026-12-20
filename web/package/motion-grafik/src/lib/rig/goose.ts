import type { PartDef, Rig } from './types.js';

/**
 * The base goose: a pure-flat side-profile cutout facing right, in a 200×200
 * viewBox with the ground at y=184. Every part is a fill (no strokes/gradients),
 * with a pivot so it can be animated as a paper-doll joint.
 *
 * Hierarchy: root → rock (whole-body waddle) → { legs, tail, body → { wing,
 * neck → head → { beak, eye } } }. Accessories anchor to `head` or `body`.
 */
export const GOOSE_VIEWBOX = '0 0 200 200';
export const GOOSE_GROUND_Y = 184;

const parts: PartDef[] = [
	// Flat ground shadow (does not rock with the body).
	{
		id: 'shadow',
		d: 'M54 184 A42 6 0 1 1 138 184 A42 6 0 1 1 54 184 Z',
		slot: 'shadow',
		pivot: [96, 184],
		z: 0
	},
	// Whole-body rock container; pivot at the feet so waddle stays grounded.
	{ id: 'rock', d: '', slot: 'body', pivot: [96, 182], z: 1 },

	{
		id: 'legBack',
		d: 'M84 148 L82 172 L72 180 L96 180 L86 172 L90 148 Z',
		slot: 'feet',
		pivot: [87, 150],
		parent: 'rock',
		z: 1
	},
	{
		id: 'tail',
		d: 'M60 116 C50 108 38 100 30 96 C36 106 40 116 44 124 C50 122 56 120 60 116 Z',
		slot: 'body',
		pivot: [60, 118],
		parent: 'rock',
		z: 2
	},
	{
		id: 'body',
		d: 'M56 120 C58 102 78 94 100 96 C118 98 132 108 136 124 C139 138 130 154 110 159 C90 164 66 156 58 140 C55 133 55 126 56 120 Z',
		slot: 'body',
		pivot: [96, 156],
		parent: 'rock',
		z: 3
	},
	{
		id: 'legFront',
		d: 'M100 148 L98 172 L88 180 L112 180 L102 172 L106 148 Z',
		slot: 'feet',
		pivot: [103, 150],
		parent: 'rock',
		z: 4
	},
	{
		id: 'neck',
		d: 'M108 106 C104 88 112 72 122 60 C126 55 132 52 138 52 L146 64 C138 66 132 72 128 82 C124 92 126 100 130 108 C122 110 114 110 108 106 Z',
		slot: 'body',
		pivot: [118, 106],
		parent: 'body',
		z: 5
	},
	{
		id: 'wing',
		d: 'M84 112 C98 106 116 110 124 122 C120 134 104 142 90 138 C82 134 80 122 84 112 Z',
		slot: 'wing',
		pivot: [86, 112],
		parent: 'body',
		z: 6
	},
	{
		id: 'wingUp',
		d: 'M86 114 C70 100 52 84 38 64 C36 78 40 96 52 110 C62 120 78 122 86 114 Z',
		slot: 'wing',
		pivot: [86, 112],
		parent: 'body',
		z: 7,
		opacity: 0
	},
	{
		id: 'head',
		d: 'M125 50 A15 15 0 1 1 155 50 A15 15 0 1 1 125 50 Z',
		slot: 'body',
		pivot: [136, 62],
		parent: 'neck',
		z: 1
	},
	{
		id: 'beakLower',
		d: 'M152 52 C160 53 170 54 178 51 C172 56 162 57 152 56 Z',
		slot: 'beak',
		pivot: [152, 53],
		parent: 'head',
		z: 1
	},
	{
		id: 'beakUpper',
		d: 'M152 44 C162 45 172 48 178 51 C172 53 162 53 152 52 Z',
		slot: 'beak',
		pivot: [152, 50],
		parent: 'head',
		z: 2
	},
	{
		id: 'eye',
		d: 'M140.4 46 A2.6 2.6 0 1 1 145.6 46 A2.6 2.6 0 1 1 140.4 46 Z',
		slot: 'eye',
		pivot: [143, 46],
		parent: 'head',
		z: 3
	}
];

export const BASE_GOOSE: Rig = {
	viewBox: GOOSE_VIEWBOX,
	width: 200,
	height: 200,
	groundY: GOOSE_GROUND_Y,
	parts
};

const byId = new Map(parts.map((p) => [p.id, p]));

/** Look up a base part (used to resolve GSAP svgOrigin for scripted sequences). */
export function basePart(id: string): PartDef | undefined {
	return byId.get(id);
}

/** Children of a part (or top-level parts when parentId is undefined), in paint order. */
export function childrenOf(all: PartDef[], parentId?: string): PartDef[] {
	return all.filter((p) => p.parent === parentId).sort((a, b) => a.z - b.z);
}
