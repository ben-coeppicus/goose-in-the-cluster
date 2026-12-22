// Media library manifest (FR-57): every page can carry an image, GIF or clip by
// id. Ids with no entry render a labelled placeholder until recordings land.
import manifest from '../content/media.json';

export type MediaKind = 'image' | 'gif' | 'video';

export type MediaEntry = {
	/** Path under static/media/, e.g. "reel/full.mp4". */
	src: string;
	kind?: MediaKind;
	/** Still frame: shown for reduced motion and before a video loads. */
	poster?: string;
	alt?: string;
	width?: number;
	height?: number;
};

const entries = manifest.entries as Record<string, MediaEntry>;

export function lookupMedia(id: string): MediaEntry | undefined {
	return entries[id];
}

export function kindOf(entry: MediaEntry): MediaKind {
	if (entry.kind) return entry.kind;
	if (/\.(mp4|webm)$/i.test(entry.src)) return 'video';
	if (/\.gif$/i.test(entry.src)) return 'gif';
	return 'image';
}
