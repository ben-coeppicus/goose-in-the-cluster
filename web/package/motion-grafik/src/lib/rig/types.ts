/**
 * The goose rig is pure data: parts (SVG paths + pivots + hierarchy), palettes,
 * and animation clips (keyframe tracks). One source of truth, defined in code.
 * The Svelte SVG renderer is one consumer of this data; a canvas renderer could
 * consume the same rig later if a benchmark ever demands it (architecture.md).
 */

/** A named color slot in a character palette. Parts reference slots, not hex. */
export type PaletteSlot =
	'body' | 'wing' | 'beak' | 'feet' | 'eye' | 'shadow' | 'accessory' | 'accessoryAlt';

export type Palette = Record<PaletteSlot, string>;

/** One cutout part. `parent` builds the transform hierarchy (the paper-doll rig). */
export interface PartDef {
	id: string;
	/** SVG path data in the rig's viewBox coordinates. Empty for pure containers. */
	d: string;
	slot: PaletteSlot;
	/** Transform origin (pivot) in viewBox coordinates. */
	pivot: [number, number];
	/** Parent part id; omitted for top-level parts. */
	parent?: string;
	/** Paint order among siblings (ascending). */
	z: number;
	/** Rest opacity (e.g. the extended wing starts hidden). */
	opacity?: number;
	fillRule?: 'nonzero' | 'evenodd';
}

export interface Rig {
	viewBox: string;
	width: number;
	height: number;
	/** Ground line in viewBox coordinates; feet and shadow sit here. */
	groundY: number;
	parts: PartDef[];
}

/** The animation states already defined by the API contract (common.yaml#/AvatarMood). */
export type Mood = 'idle' | 'waddle' | 'honk' | 'flap' | 'panic';

export interface Keyframe {
	/** Fraction of the clip duration, 0..1. */
	t: number;
	transform?: string;
	opacity?: number;
}

export interface Track {
	part: string;
	frames: Keyframe[];
}

export interface Clip {
	mood: Mood;
	/** Seconds per loop. */
	duration: number;
	tracks: Track[];
}

/** A character = palette + swappable accessory parts layered onto the base rig. */
export interface CharacterDef {
	id: string;
	palette: Palette;
	accessories?: PartDef[];
}

/** A step in a scripted story sequence (GSAP-driven, see Goose.playSequence). */
export interface SequenceStep {
	part: string;
	to: Record<string, unknown>;
	duration?: number;
	ease?: string;
	/** Timeline position (seconds or GSAP label/offset). */
	at?: number | string;
}

/** One goose in a flock. x/y are percentages of the scene; (x,y) is the foot point. */
export interface FlockEntry {
	id: string;
	x: number;
	y: number;
	scale?: number;
	flip?: boolean;
	mood?: Mood;
	character?: string;
	delay?: number;
}
