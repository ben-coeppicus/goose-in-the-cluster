export { default as Goose } from './lib/Goose.svelte';
export { default as GooseScene } from './lib/GooseScene.svelte';
export { default as Flock } from './lib/Flock.svelte';
export { default as GooseFallback } from './lib/GooseFallback.svelte';

// The rig is public so apps and future renderers can build on the same data.
export { BASE_GOOSE, basePart } from './lib/rig/goose.js';
export { CHARACTERS, characterParts, resolveCharacter } from './lib/rig/characters.js';
export { PALETTES } from './lib/rig/palettes.js';
export { CLIPS } from './lib/rig/clips.js';
export type {
	CharacterDef,
	Clip,
	FlockEntry,
	Keyframe,
	Mood,
	Palette,
	PaletteSlot,
	PartDef,
	Rig,
	SequenceStep,
	Track
} from './lib/rig/types.js';
export type { CharacterId } from './lib/rig/palettes.js';
