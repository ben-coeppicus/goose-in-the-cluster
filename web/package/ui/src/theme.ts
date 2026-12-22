/**
 * Theme handling for the daisyUI light/dark pair.
 * Design decision (doc/architecture.md): light default, dark as an option.
 */
export type Theme = 'light' | 'dark';

const STORAGE_KEY = 'goose-theme';

/** The flat (depth 0) daisyUI themes behind the two modes. Keep in sync with each app's app.css. */
const THEME_NAMES: Record<Theme, string> = { light: 'nord', dark: 'dim' };

export function themeName(theme: Theme): string {
	return THEME_NAMES[theme];
}

export function themeFromName(name: string | null): Theme {
	return name === THEME_NAMES.dark ? 'dark' : 'light';
}

export function resolveTheme(stored: string | null): Theme {
	return stored === 'dark' ? 'dark' : 'light';
}

function applyTheme(theme: Theme): void {
	document.documentElement.setAttribute('data-theme', themeName(theme));
}

/** Read the persisted choice and apply it. Browser only; call from onMount. */
export function initTheme(): Theme {
	const theme = resolveTheme(localStorage.getItem(STORAGE_KEY));
	applyTheme(theme);
	return theme;
}

export function getTheme(): Theme {
	return themeFromName(document.documentElement.getAttribute('data-theme'));
}

export function setTheme(theme: Theme): void {
	localStorage.setItem(STORAGE_KEY, theme);
	applyTheme(theme);
}
