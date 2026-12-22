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
