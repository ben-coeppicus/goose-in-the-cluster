import { defineConfig } from 'vitest/config';

export default defineConfig({
	test: {
		// Unit tests live in the shared packages and in goose-doc's content pipeline;
		// the rest of the apps is covered by Playwright.
		include: [
			'package/*/src/**/*.test.ts',
			'app/goose-doc/src/**/*.test.ts',
			'app/goose-doc/build-tools/**/*.test.ts'
		],
		environment: 'node'
	}
});
