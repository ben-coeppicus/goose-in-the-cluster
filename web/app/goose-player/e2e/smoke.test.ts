import { expect, test } from '@playwright/test';

test('player shows its name beside the rail', async ({ page }) => {
	await page.goto('/');
	await expect(page.getByRole('heading', { level: 1 })).toHaveText('GOOSE — Player');
	await expect(page.getByTestId('nav-rail')).toBeVisible();
	await expect(page.getByRole('link', { name: 'Home', exact: true }).first()).toHaveAttribute(
		'aria-current',
		'page'
	);
});

test('rail reflects the daemon connection', async ({ page }) => {
	await page.route('**/api/v1/local/state', (route) =>
		route.fulfill({ json: { connection: 'reconnecting', gooseVersion: 'test' } })
	);
	await page.goto('/');
	await expect(page.getByTestId('nav-rail').locator('[data-status="connection"]')).toHaveAttribute(
		'data-value',
		'connecting'
	);
});

test('theme toggle and language switcher live in the rail', async ({ page }) => {
	await page.goto('/');
	const rail = page.getByTestId('nav-rail');
	await rail.getByRole('button', { name: 'Toggle theme' }).click();
	await expect(page.locator('html')).toHaveAttribute('data-theme', 'dim');
	await expect(rail.getByRole('button', { name: 'Language' })).toBeVisible();
});

test('rail items are square', async ({ page }) => {
	await page.goto('/');
	const box = await page
		.getByTestId('nav-rail')
		.getByRole('link', { name: 'Home', exact: true })
		.boundingBox();
	expect(box).not.toBeNull();
	expect(Math.abs(box!.width - box!.height)).toBeLessThan(1);
});

test('every rail element carries a tooltip', async ({ page }) => {
	await page.goto('/');
	const rail = page.getByTestId('nav-rail');
	// brand, Home, connection, health, theme, language
	await expect(rail.locator('.tooltip[data-tip]')).toHaveCount(6);
	for (const tip of await rail.locator('.tooltip[data-tip]').all()) {
		expect(((await tip.getAttribute('data-tip')) ?? '').length).toBeGreaterThan(0);
	}
});

const vitals = (overall: string) => ({
	collectedAt: new Date().toISOString(),
	overall,
	nodes: [],
	workloads: [],
	recentEvents: []
});

test('rail shows cluster health from the vitals', async ({ page }) => {
	await page.route('**/api/v1/cluster/vitals', (route) =>
		route.fulfill({ json: vitals('degraded') })
	);
	await page.goto('/');
	await expect(page.getByTestId('nav-rail').locator('[data-status="health"]')).toHaveAttribute(
		'data-value',
		'warn'
	);
});

test('rail health falls back to unknown when vitals are unavailable', async ({ page }) => {
	await page.route('**/api/v1/cluster/vitals', (route) =>
		route.fulfill({ status: 503, json: { title: 'unavailable' } })
	);
	await page.goto('/');
	const rail = page.getByTestId('nav-rail');
	await expect(rail.locator('[data-status="connection"]')).not.toHaveAttribute(
		'data-value',
		'connecting'
	);
	await expect(rail.locator('[data-status="health"]')).toHaveAttribute('data-value', 'unknown');
});
