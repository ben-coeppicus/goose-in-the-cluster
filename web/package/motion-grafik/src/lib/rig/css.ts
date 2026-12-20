import { CLIPS } from './clips.js';

/**
 * Compiles mood clips to CSS @keyframes. Idle loops run entirely in CSS (zero
 * JS per frame), which is what keeps a 30+ goose flock cheap. The stylesheet is
 * global and injected once for the whole page, shared by every goose instance.
 * Per-instance `--goose-delay` desynchronizes the flock so they don't move in
 * lockstep.
 */
function keyframesName(mood: string, part: string): string {
	return `gg-${mood}-${part}`;
}

/** Compile all mood clips to a CSS stylesheet (exported for tests/reuse). */
export function buildGooseCss(): string {
	const rules: string[] = [
		'.goose-svg [data-part]{transform-box:view-box;}',
		'.goose-svg[data-still="true"] [data-part]{animation:none !important;}',
		'@media (prefers-reduced-motion: reduce){.goose-svg [data-part]{animation:none !important;}}'
	];

	for (const clip of CLIPS) {
		for (const track of clip.tracks) {
			const name = keyframesName(clip.mood, track.part);
			const frames = track.frames
				.map((f) => {
					const decls: string[] = [];
					if (f.transform !== undefined) decls.push(`transform:${f.transform}`);
					if (f.opacity !== undefined) decls.push(`opacity:${f.opacity}`);
					return `${Math.round(f.t * 100)}%{${decls.join(';')}}`;
				})
				.join('');
			rules.push(`@keyframes ${name}{${frames}}`);
			rules.push(
				`.goose-svg[data-mood="${clip.mood}"] [data-part="${track.part}"]{` +
					`animation:${name} ${clip.duration}s ease-in-out infinite;` +
					'animation-delay:var(--goose-delay,0s);}'
			);
		}
	}
	return rules.join('\n');
}

const GOOSE_CSS = buildGooseCss();
const STYLE_ID = 'goose-rig-css';

/** Inject the shared rig stylesheet once (client-only, idempotent). */
export function ensureGooseStyles(): void {
	if (typeof document === 'undefined') return;
	if (document.getElementById(STYLE_ID)) return;
	const el = document.createElement('style');
	el.id = STYLE_ID;
	el.textContent = GOOSE_CSS;
	document.head.appendChild(el);
}
