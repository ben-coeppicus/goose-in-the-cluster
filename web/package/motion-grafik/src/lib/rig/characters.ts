import { ACCESSORIES } from './accessories.js';
import { BASE_GOOSE } from './goose.js';
import { PALETTES, type CharacterId } from './palettes.js';
import type { CharacterDef, PartDef } from './types.js';

/**
 * The character registry: the eight roles (RoleId), the two story geese, and a
 * default. A character is a palette + accessory parts layered onto BASE_GOOSE.
 * `characterParts` returns the full merged rig the renderer draws.
 */
export const CHARACTERS: Record<CharacterId, CharacterDef> = Object.fromEntries(
	(Object.keys(PALETTES) as CharacterId[]).map((id) => [
		id,
		{ id, palette: PALETTES[id], accessories: ACCESSORIES[id] ?? [] }
	])
) as Record<CharacterId, CharacterDef>;

export function resolveCharacter(id: string): CharacterDef {
	return CHARACTERS[id as CharacterId] ?? CHARACTERS.default;
}

/** Base rig parts plus a character's accessories, ready to render. */
export function characterParts(id: string): PartDef[] {
	const c = resolveCharacter(id);
	return [...BASE_GOOSE.parts, ...(c.accessories ?? [])];
}

export type { CharacterId };
