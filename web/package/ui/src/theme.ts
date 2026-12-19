/**
 * Theme handling for the daisyUI light/dark pair.
 * Design decision (doc/architecture.md): light default, dark as an option.
 */
export type Theme = 'light' | 'dark';

const STORAGE_KEY = 'goose-theme';

export function resolveTheme(stored: string | null): Theme {
	return stored === 'dark' ? 'dark' : 'light';
}

function applyTheme(theme: Theme): void {
	document.documentElement.setAttribute('data-theme', theme);
}

/** Read the persisted choice and apply it. Browser only; call from onMount. */
export function initTheme(): Theme {
	const theme = resolveTheme(localStorage.getItem(STORAGE_KEY));
	applyTheme(theme);
	return theme;
}

export function getTheme(): Theme {
	return resolveTheme(document.documentElement.getAttribute('data-theme'));
}

export function setTheme(theme: Theme): void {
	localStorage.setItem(STORAGE_KEY, theme);
	applyTheme(theme);
}
