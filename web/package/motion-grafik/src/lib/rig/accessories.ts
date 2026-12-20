import type { PartDef } from './types.js';

/**
 * Paper-doll accessories: swappable parts anchored to the base rig's `head` or
 * `body`. Each role reads through its accessory + palette (FR-60). All pure
 * flat fills. Add a new role by adding an accessory set + palette here.
 */
function part(
	id: string,
	d: string,
	parent: 'head' | 'body',
	slot: 'accessory' | 'accessoryAlt' = 'accessory',
	z = 20,
	fillRule?: 'evenodd'
): PartDef {
	const pivot: [number, number] = parent === 'head' ? [140, 46] : [100, 128];
	return { id, d, slot, pivot, parent, z, fillRule };
}

export const ACCESSORIES: Record<string, PartDef[]> = {
	// SRE — hard hat.
	sre: [part('hardhat', 'M125 45 C127 31 153 31 155 45 L160 45 L160 49 L120 49 L120 45 Z', 'head')],
	// Developer — round glasses (ring so the eye shows through) + bridge.
	developer: [
		part(
			'glasses',
			'M136 46 A7 7 0 1 1 150 46 A7 7 0 1 1 136 46 Z M138.5 46 A4.5 4.5 0 1 0 147.5 46 A4.5 4.5 0 1 0 138.5 46 Z M150 44 L157 43 L157 45 L150 47 Z',
			'head',
			'accessory',
			20,
			'evenodd'
		)
	],
	// Security — chest badge/shield.
	security: [
		part(
			'badge',
			'M106 120 L118 120 L118 130 C118 136 112 140 112 140 C112 140 106 136 106 130 Z',
			'body'
		)
	],
	// Observability — headset band + ear cup.
	observability: [
		part('headsetBand', 'M126 40 C130 28 150 28 154 40 L152 42 C148 32 132 32 128 42 Z', 'head'),
		part('headsetCup', 'M123 44 L130 44 L130 55 L123 55 Z', 'head', 'accessoryAlt')
	],
	// Network — hi-vis vest + reflective stripe.
	network: [
		part('vest', 'M78 108 L100 104 L108 130 L96 150 L78 140 Z', 'body'),
		part('vestStripe', 'M84 118 L100 114 L102 122 L86 126 Z', 'body', 'accessoryAlt', 21)
	],
	// Release/CI — baseball cap.
	release: [
		part('cap', 'M126 44 C128 32 152 32 154 44 Z M150 44 L172 46 L172 50 L150 48 Z', 'head')
	],
	// Lead — necktie.
	lead: [
		part(
			'tie',
			'M114 110 L122 110 L120 116 L116 116 Z M116 116 L120 116 L122 138 L118 144 L114 138 Z',
			'body'
		)
	],
	// Intern — simple cap + button.
	intern: [
		part('internCap', 'M126 44 C128 33 152 33 154 44 Z', 'head'),
		part(
			'internButton',
			'M138 32 A2 2 0 1 1 142 32 A2 2 0 1 1 138 32 Z',
			'head',
			'accessoryAlt',
			21
		)
	],
	// Honkbert — bow tie at the neck base.
	honkbert: [
		part(
			'bowtie',
			'M110 104 L118 108 L110 112 Z M126 104 L118 108 L126 112 Z M116 106 L120 106 L120 110 L116 110 Z',
			'body'
		)
	],
	// Honkifer — mischievous angled brow.
	honkifer: [part('brow', 'M135 40 L151 37 L151 40 L135 43 Z', 'head', 'accessoryAlt')]
};
