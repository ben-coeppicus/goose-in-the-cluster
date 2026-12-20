import type { Palette } from './types.js';

/**
 * Pure-flat palettes. Parts reference slots; characters pick a palette. Colors
 * are solid fills (no gradients). The light goose reads on both daisyUI themes;
 * dark characters (Honkifer) invert the contrast.
 */
const base: Palette = {
	body: '#f8fafc',
	wing: '#e2e8f0',
	beak: '#f59e0b',
	feet: '#f59e0b',
	eye: '#0f172a',
	shadow: 'rgba(15, 23, 42, 0.10)',
	accessory: '#38bdf8',
	accessoryAlt: '#0ea5e9'
};

function withAccessory(accessory: string, accessoryAlt: string): Palette {
	return { ...base, accessory, accessoryAlt };
}

export const PALETTES = {
	default: base,
	// Role palettes: white goose, role-colored accessory.
	sre: withAccessory('#facc15', '#ca8a04'),
	developer: withAccessory('#334155', '#94a3b8'),
	security: withAccessory('#fbbf24', '#b45309'),
	observability: withAccessory('#a78bfa', '#7c3aed'),
	network: withAccessory('#fb923c', '#ea580c'),
	release: withAccessory('#34d399', '#059669'),
	lead: withAccessory('#f87171', '#dc2626'),
	intern: withAccessory('#60a5fa', '#2563eb'),
	// Honkbert: warm, friendly guide.
	honkbert: {
		...base,
		body: '#fffbeb',
		wing: '#fef3c7',
		accessory: '#f59e0b',
		accessoryAlt: '#b45309'
	},
	// Honkifer: dark, mischievous chaos goose.
	honkifer: {
		body: '#334155',
		wing: '#1e293b',
		beak: '#f97316',
		feet: '#f97316',
		eye: '#fbbf24',
		shadow: 'rgba(15, 23, 42, 0.18)',
		accessory: '#ef4444',
		accessoryAlt: '#b91c1c'
	}
} satisfies Record<string, Palette>;

export type CharacterId = keyof typeof PALETTES;
