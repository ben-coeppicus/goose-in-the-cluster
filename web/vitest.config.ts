import { defineConfig } from 'vitest/config';

export default defineConfig({
	test: {
		// Unit tests live in the shared packages; apps are covered by Playwright.
		include: ['package/*/src/**/*.test.ts'],
		environment: 'node'
	}
});
