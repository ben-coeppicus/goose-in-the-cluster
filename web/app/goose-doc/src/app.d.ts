// See https://svelte.dev/docs/kit/types#app.d.ts
declare global {
	namespace App {
		// interface Error {}
		// interface Locals {}
		// interface PageData {}
		// interface PageState {}
		// interface Platform {}
	}
}

declare global {
	/** Injected by vite.config.ts. */
	const __DOC_VERSION__: string;
	/** Injected by vite.config.ts; '' when no public URL is configured. */
	const __SITE_URL__: string;
}

export {};
