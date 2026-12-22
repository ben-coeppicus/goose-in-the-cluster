import { expect, test } from '@playwright/test';

const dashboard = (overall: string) => ({
	vitals: {
		overall,
		collectedAt: new Date().toISOString(),
		nodes: [],
		workloads: [],
		recentEvents: []
	}
});

test('stage shows its name beside the rail', async ({ page }) => {
	await page.goto('/');
	await expect(page.getByRole('heading', { level: 1 })).toHaveText('GOOSE — Stage');
	await expect(page.getByTestId('nav-rail')).toBeVisible();
	await expect(page.getByRole('link', { name: 'Home', exact: true }).first()).toHaveAttribute(
		'aria-current',
		'page'
	);
});

test('rail shows live connection and cluster health from the dashboard', async ({ page }) => {
	await page.route('**/api/v1/stage/dashboard', (route) =>
		route.fulfill({ json: dashboard('degraded') })
	);
	await page.goto('/');
	const rail = page.getByTestId('nav-rail');
	await expect(rail.locator('[data-status="connection"]')).toHaveAttribute('data-value', 'live');
	await expect(rail.locator('[data-status="health"]')).toHaveAttribute('data-value', 'warn');
});

test('rail reports offline when the dashboard is unreachable', async ({ page }) => {
	await page.route('**/api/v1/stage/dashboard', (route) => route.abort());
	await page.goto('/');
	await expect(page.getByTestId('nav-rail').locator('[data-status="connection"]')).toHaveAttribute(
		'data-value',
		'offline'
	);
});

test('rail fades after idling and returns on input', async ({ page }) => {
	await page.clock.install();
	await page.goto('/');
	const rail = page.getByTestId('nav-rail');
	await expect(rail).toHaveCSS('opacity', '1');
	await page.clock.fastForward(5500);
	await expect(rail).toHaveCSS('opacity', '0');
	await page.mouse.move(300, 300);
	await page.mouse.move(320, 320);
	await expect(rail).toHaveCSS('opacity', '1');
});

test('on a narrow screen the rail becomes a bottom dock', async ({ page }) => {
	await page.setViewportSize({ width: 390, height: 800 });
	await page.goto('/');
	await expect(page.getByTestId('nav-rail')).toBeHidden();
	await expect(page.locator('nav.dock')).toBeVisible();
});
