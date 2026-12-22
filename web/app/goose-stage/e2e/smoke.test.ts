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
			json: { id: 'R1', phase: 'adventure', paused, moduleTitle: 'First Day on the Job' }
		})
	);
	await page.route('**/api/v1/runs/R1/story', (route) =>
		route.fulfill({
			json: { currentBeat: { id: 'x', title: 'Logs and Events', kind: 'scripted' } }
		})
	);
};

test('home highlights the current beat with module and phase as a quiet line', async ({ page }) => {
	await gameRoutes(page);
	await page.goto('/');
	const panel = page.getByTestId('game-status');
	await expect(panel).toHaveAttribute('data-state', 'run');
	await expect(panel.getByTestId('beat')).toHaveText('Logs and Events');
	await expect(panel.getByTestId('beat-kind')).toHaveText('Scripted');
	await expect(panel.getByTestId('module-title')).toHaveText('First Day on the Job');
	await expect(panel.getByTestId('run-phase')).toContainText('Adventure');
	await expect(panel.getByTestId('paused')).toHaveCount(0);
});

test('home keeps to the highlight: no tasks, chaos or overview widgets', async ({ page }) => {
	await gameRoutes(page);
	await page.goto('/');
	const panel = page.getByTestId('game-status');
	await expect(panel.getByTestId('beat')).toBeVisible();
	await expect(
		panel.locator('progress, ul, [data-testid="tasks"], [data-testid="chaos"]')
	).toHaveCount(0);
});

test('home marks a paused run', async ({ page }) => {
	await gameRoutes(page, true);
	await page.goto('/');
	await expect(page.getByTestId('paused')).toHaveText('Paused');
});

test('home falls back to the run phase when there is no beat yet', async ({ page }) => {
	await gameRoutes(page);
	await page.route('**/api/v1/runs/R1/story', (route) => route.fulfill({ status: 404, json: {} }));
	await page.goto('/');
	await expect(page.getByTestId('beat')).toHaveText('Adventure');
});

test('home shows the session phase when there is no run', async ({ page }) => {
	await page.route('**/api/v1/session', (route) =>
		route.fulfill({ json: { id: 'S1', phase: 'lobby' } })
	);
	await page.goto('/');
	const panel = page.getByTestId('game-status');
	await expect(panel).toHaveAttribute('data-state', 'no-run');
	await expect(panel.getByTestId('beat')).toHaveText('Lobby');
	await expect(panel.getByTestId('module-title')).toHaveText('No active run');
});

test('home says the operator is unreachable when the session call fails', async ({ page }) => {
	await page.route('**/api/v1/session', (route) => route.abort());
	await page.goto('/');
	await expect(page.getByTestId('game-status')).toHaveAttribute('data-state', 'offline');
});

test('home shows the latest narrator line under the beat', async ({ page }) => {
	await gameRoutes(page);
	await page.route('**/api/v1/runs/R1/story', (route) =>
		route.fulfill({
			json: {
				currentBeat: { id: 'x', title: 'Logs and Events', kind: 'scripted' },
				narration: [
					{
						id: '1',
						speaker: 'honkbert',
						text: 'Older line.',
						at: new Date(Date.now() - 3_600_000).toISOString()
					},
					{
						id: '2',
						speaker: 'chaos-goose',
						text: 'Two places tell the **truth**.\n\n```\nkubectl logs x\n```\n\nMore.',
						at: new Date(Date.now() - 120_000).toISOString()
					}
				]
			}
		})
	);
	await page.goto('/');
	const event = page.getByTestId('event');
	await expect(event.getByTestId('event-label')).toContainText('Chaos goose');
	await expect(event.getByTestId('event-text')).toHaveText('Two places tell the truth.');
	await expect(event.getByTestId('event-meta')).toHaveText('2 minutes ago');
	await expect(page.getByTestId('beat')).toHaveText('Logs and Events');
});

test('home shows no event strip when the story has no narration', async ({ page }) => {
	await gameRoutes(page);
	await page.goto('/');
	await expect(page.getByTestId('beat')).toBeVisible();
	await expect(page.getByTestId('event')).toHaveCount(0);
});
