import { defineConfig, devices } from '@playwright/test';

/**
 * E2e smoke tests for the three apps — and the seed of the marketing
 * recording pipeline (doc/architecture.md): video is always on, so every
 * run produces footage of the web apps in `test-results/`.
 */
export default defineConfig({
	reporter: [['list'], ['html', { open: 'never' }]],
	use: {
		video: 'on',
		trace: 'on-first-retry'
	},
	projects: [
		{
			name: 'goose-player',
			testDir: './app/goose-player/e2e',
			use: { ...devices['Desktop Chrome'], baseURL: 'http://localhost:5173' }
		},
		{
			name: 'goose-stage',
			testDir: './app/goose-stage/e2e',
			use: { ...devices['Desktop Chrome'], baseURL: 'http://localhost:5174' }
		},
		{
			name: 'goose-doc',
			testDir: './app/goose-doc/e2e',
			testIgnore: /built\.test\.ts/,
			use: { ...devices['Desktop Chrome'], baseURL: 'http://localhost:5175' }
		},
		{
			// Production build served under /doc like the operator does (needs `pnpm --filter @goose/doc build`).
			name: 'goose-doc-built',
			testDir: './app/goose-doc/e2e',
			testMatch: /built\.test\.ts/,
			use: { ...devices['Desktop Chrome'], baseURL: 'http://localhost:5176' }
		}
	],
	webServer: [
		{
			command: 'pnpm --filter @goose/player dev',
			url: 'http://localhost:5173',
			reuseExistingServer: !process.env.CI
		},
		{
			command: 'pnpm --filter @goose/stage dev',
			url: 'http://localhost:5174',
			reuseExistingServer: !process.env.CI
		},
		{
			command: 'pnpm --filter @goose/doc dev',
			url: 'http://localhost:5175',
			reuseExistingServer: !process.env.CI
		},
		{
			command: 'node app/goose-doc/build-tools/serve-build.mjs 5176',
			url: 'http://localhost:5176/doc/',
			reuseExistingServer: !process.env.CI
		}
	]
});
