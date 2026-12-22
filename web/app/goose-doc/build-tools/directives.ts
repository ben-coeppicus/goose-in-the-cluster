// Names of the Markdown directives, kept apart from the components so
// vite.config.ts can read them without loading Svelte. Keep in sync with
// src/lib/md/directives.ts (a unit test checks).
export const directiveNames = [
	'note',
	'tip',
	'warning',
	'caution',
	'steps',
	'tabs',
	'tab',
	'media'
] as const;
