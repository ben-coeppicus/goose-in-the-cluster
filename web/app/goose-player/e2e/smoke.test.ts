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

const gameRoutes = async (page: import('@playwright/test').Page, paused = false) => {
	await page.route('**/api/v1/session', (route) =>
		route.fulfill({ json: { id: 'S1', phase: 'brief', activeRunId: 'R1' } })
	);
	await page.route('**/api/v1/runs/R1', (route) =>
		route.fulfill({
			json: {
				id: 'R1',
				phase: 'adventure',
				paused,
				moduleTitle: 'First Day on the Job',
				chaos: { tier: 2, budgetRemaining: 80, directorMode: 'adaptive' },
				objectives: [
					{ id: 'a', title: 'Diagnose the Crash Loop', state: 'pending', progress: 25 },
					{ id: 'b', title: 'Apply the Fix', state: 'verified', progress: 100 }
				]
			}
		})
	);
	await page.route('**/api/v1/runs/R1/story', (route) =>
		route.fulfill({
			json: { currentBeat: { id: 'x', title: 'Logs and Events', kind: 'scripted' } }
		})
	);
};

test('home shows session and run phase, module, beat, chaos and tasks', async ({ page }) => {
	await gameRoutes(page);
	await page.goto('/');
	const panel = page.getByTestId('game-status');
	await expect(panel).toHaveAttribute('data-state', 'run');
	await expect(panel.getByTestId('session-phase')).toHaveText('Session: Brief');
	await expect(panel.getByTestId('run-phase')).toContainText('Adventure');
	await expect(panel.getByTestId('paused')).toHaveCount(0);
	await expect(panel.getByTestId('module-title')).toHaveText('First Day on the Job');
	await expect(panel.getByTestId('beat')).toHaveText('Logs and Events');
	await expect(panel.getByTestId('beat-kind')).toHaveText('Scripted');
	await expect(panel.getByTestId('chaos')).toHaveAttribute(
		'aria-label',
		'tier 2 · Adaptive · budget 80%'
	);

	await expect(panel.locator('[data-task="a"]')).toContainText('Diagnose the Crash Loop');
	await expect(panel.locator('[data-task="a"] [data-testid="task-state"]')).toHaveText('Pending');
	await expect(panel.locator('[data-task="a"] [data-testid="task-progress"]')).toHaveText('25%');
	await expect(panel.locator('[data-task="b"]')).toHaveAttribute('data-state', 'verified');
	await expect(panel.locator('[data-task="b"] [data-testid="task-state"]')).toHaveText('Verified');
});

test('journey track puts the goose at the current phase', async ({ page }) => {
	await gameRoutes(page);
	await page.goto('/');
	const journey = page.getByTestId('journey');
	await expect(journey.locator('[data-current="true"]')).toHaveAttribute('data-stop', 'adventure');
	await expect(journey.locator('[data-current="true"]')).toHaveCount(1);
});

test('home marks a paused run', async ({ page }) => {
	await gameRoutes(page, true);
	await page.goto('/');
	await expect(page.getByTestId('paused')).toHaveText('Paused');
});

test('home says there is no run when the session has none', async ({ page }) => {
	await page.route('**/api/v1/session', (route) =>
		route.fulfill({ json: { id: 'S1', phase: 'lobby' } })
	);
	await page.goto('/');
	const panel = page.getByTestId('game-status');
	await expect(panel).toHaveAttribute('data-state', 'no-run');
	await expect(panel.getByTestId('session-phase')).toHaveText('Session: Lobby');
	await expect(panel).toContainText('No active run');
});

test('home says the operator is unreachable when the session call fails', async ({ page }) => {
	await page.route('**/api/v1/session', (route) => route.abort());
	await page.goto('/');
	await expect(page.getByTestId('game-status')).toHaveAttribute('data-state', 'offline');
});
