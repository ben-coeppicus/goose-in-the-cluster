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

test('rail items are icons only, named by aria-label and tooltip', async ({ page }) => {
	await page.goto('/');
	const links = page.getByTestId('nav-rail').locator('nav a');
	await expect(links).toHaveCount(2);
	for (const link of await links.all()) {
		await expect(link).toHaveText('');
		expect(await link.getAttribute('aria-label')).toBeTruthy();
		await expect(link.locator('svg')).toHaveCount(1);
	}
});

test('every rail element carries a tooltip', async ({ page }) => {
	await page.goto('/');
	const rail = page.getByTestId('nav-rail');
	// brand, Home, Dashboard, connection, health, theme, language
	await expect(rail.locator('.tooltip[data-tip]')).toHaveCount(7);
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

test('home shows the newest cluster event under the beat', async ({ page }) => {
	await gameRoutes(page);
	await page.route('**/api/v1/cluster/vitals', (route) =>
		route.fulfill({
			json: {
				overall: 'critical',
				collectedAt: 'x',
				nodes: [],
				workloads: [],
				recentEvents: [
					{
						type: 'warning',
						reason: 'BackOff',
						message: 'Back-off restarting failed container',
						objectRef: 'onboarding/Pod/hello-goose',
						at: new Date(Date.now() - 300_000).toISOString()
					},
					{
						type: 'normal',
						reason: 'Pulled',
						message: 'Image already present',
						objectRef: 'onboarding/Pod/hello-goose',
						at: new Date(Date.now() - 3_600_000).toISOString()
					}
				]
			}
		})
	);
	await page.goto('/');
	const event = page.getByTestId('event');
	await expect(event).toHaveAttribute('data-tone', 'warning');
	await expect(event.getByTestId('event-label')).toContainText('Latest cluster event');
	await expect(event.getByTestId('event-text')).toHaveText(
		'BackOff: Back-off restarting failed container'
	);
	await expect(event.getByTestId('event-meta')).toHaveText(
		'onboarding/Pod/hello-goose · 5 minutes ago'
	);
	await expect(page.getByTestId('beat')).toHaveText('Logs and Events');
});

test('home shows no event strip when the cluster has no events', async ({ page }) => {
	await gameRoutes(page);
	await page.route('**/api/v1/cluster/vitals', (route) =>
		route.fulfill({
			json: { overall: 'healthy', collectedAt: 'x', nodes: [], workloads: [], recentEvents: [] }
		})
	);
	await page.goto('/');
	await expect(page.getByTestId('beat')).toBeVisible();
	await expect(page.getByTestId('event')).toHaveCount(0);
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

const score = (name: string, rank: number, total: number) => ({
	playerId: name,
	displayName: name,
	role: 'sre',
	rank,
	total,
	dimensions: []
});

async function dashboardRoutes(
	page: import('@playwright/test').Page,
	opts: { run?: boolean; vitals?: boolean } = {}
) {
	const { run = true, vitals = true } = opts;
	await page.route('**/api/v1/session', (route) =>
		route.fulfill({ json: { id: 'S1', phase: 'brief', ...(run ? { activeRunId: 'R1' } : {}) } })
	);
	await page.route('**/api/v1/runs/R1', (route) =>
		route.fulfill({
			json: {
				id: 'R1',
				phase: 'adventure',
				paused: false,
				moduleTitle: 'First Day on the Job',
				chaos: { tier: 2, budgetRemaining: 80, directorMode: 'adaptive' },
				objectives: [
					{ id: 'a', title: 'Diagnose the Crash Loop', state: 'active', progress: 25 },
					{ id: 'b', title: 'Apply the Fix', state: 'verified', progress: 100 }
				],
				scoreboard: {
					runId: 'R1',
					updatedAt: 'x',
					flock: {
						total: 0.6,
						dimensions: [
							{ dimension: 'speed', raw: 6, weight: 0.1, weighted: 0.6 },
							{ dimension: 'learning', raw: 0, weight: 0.35, weighted: 0 }
						]
					},
					players: [score('dev-01', 1, 0.6), score('dev-02', 2, 0.2)]
				}
			}
		})
	);
	await page.route('**/api/v1/runs/R1/story', (route) =>
		route.fulfill({
			json: { currentBeat: { id: 'x', title: 'Logs and Events', kind: 'scripted' } }
		})
	);
	await page.route('**/api/v1/cluster/vitals', (route) =>
		vitals
			? route.fulfill({
					json: {
						overall: 'critical',
						collectedAt: 'x',
						nodes: [
							{ name: 'n1', health: 'healthy', cpuPercent: 1, memoryPercent: 1 },
							{ name: 'n2', health: 'critical', cpuPercent: 1, memoryPercent: 1 }
						],
						workloads: [
							{
								namespace: 'onboarding',
								kind: 'Pod',
								name: 'hello-goose',
								health: 'critical',
								readyReplicas: 0,
								desiredReplicas: 1,
								restarts: 41,
								issues: ['CrashLoopBackOff']
							},
							{
								namespace: 'onboarding',
								kind: 'Deployment',
								name: 'fine',
								health: 'healthy',
								readyReplicas: 1,
								desiredReplicas: 1,
								restarts: 0
							}
						],
						recentEvents: [
							{
								type: 'warning',
								reason: 'BackOff',
								message: 'Back-off restarting failed container',
								objectRef: 'onboarding/Pod/hello-goose',
								at: '2026-12-22T01:00:00Z'
							}
						]
					}
				})
			: route.fulfill({ status: 503, json: { code: 'x', message: 'x' } })
	);
	await page.route('**/api/v1/local/readiness', (route) =>
		route.fulfill({
			json: {
				ready: false,
				checkedAt: 'x',
				checks: [
					{ name: 'kubeconfig', passed: true, required: true },
					{ name: 'operator-healthy', passed: false, required: true, detail: 'forbidden' }
				]
			}
		})
	);
}

test('rail links to the dashboard', async ({ page }) => {
	await dashboardRoutes(page);
	await page.goto('/');
	await page.getByTestId('nav-rail').getByRole('link', { name: 'Dashboard', exact: true }).click();
	await expect(page).toHaveURL(/\/dashboard$/);
	await expect(
		page.getByTestId('nav-rail').getByRole('link', { name: 'Dashboard', exact: true })
	).toHaveAttribute('aria-current', 'page');
});

test('dashboard shows the run, its objectives and the scores', async ({ page }) => {
	await dashboardRoutes(page);
	await page.goto('/dashboard');
	const run = page.getByTestId('dash-run');
	await expect(run).toContainText('First Day on the Job');
	await expect(run).toContainText('Logs and Events');
	await expect(run).toContainText('tier 2 · Adaptive · budget 80%');
	const objectives = page.getByTestId('dash-objectives');
	await expect(objectives.locator('[data-objective="a"]')).toContainText('Diagnose the Crash Loop');
	await expect(objectives.locator('[data-objective="a"]')).toContainText('Active');
	await expect(objectives.locator('[data-objective="a"]')).toContainText('25%');
	await expect(objectives.locator('[data-objective="b"]')).toContainText('Verified');
	const scores = page.getByTestId('dash-scores');
	await expect(scores).toContainText('0.6');
	await expect(scores).toContainText('Speed');
	await expect(scores.locator('tbody tr')).toHaveCount(2);
	await expect(scores.locator('tbody tr').first()).toContainText('dev-01');
});

test('dashboard shows cluster health, what needs attention and readiness', async ({ page }) => {
	await dashboardRoutes(page);
	await page.goto('/dashboard');
	const cluster = page.getByTestId('dash-cluster');
	await expect(cluster).toContainText('Critical');
	await expect(cluster).toContainText('1 of 2 nodes healthy');
	await expect(cluster).toContainText('hello-goose');
	await expect(cluster).toContainText('CrashLoopBackOff');
	await expect(cluster).toContainText('41 restarts');
	await expect(cluster).not.toContainText('fine');
	await expect(cluster).toContainText('Back-off restarting failed container');
	const readiness = page.getByTestId('dash-readiness');
	await expect(readiness).toContainText('1 of 2 checks pass');
	await expect(readiness).toContainText('operator-healthy');
	await expect(readiness).toContainText('forbidden');
});

test('a failing section says unavailable and leaves the others alone', async ({ page }) => {
	await dashboardRoutes(page, { vitals: false });
	await page.goto('/dashboard');
	await expect(page.getByTestId('dash-cluster')).toHaveAttribute('data-state', 'unavailable');
	await expect(page.getByTestId('dash-cluster')).toContainText('Unavailable');
	await expect(page.getByTestId('dash-run')).toContainText('First Day on the Job');
});

test('with no active run the run sections say so and the cluster still shows', async ({ page }) => {
	await dashboardRoutes(page, { run: false });
	await page.goto('/dashboard');
	await expect(page.getByTestId('dash-run')).toContainText('No active run');
	await expect(page.getByTestId('dash-scores')).toContainText('No active run');
	await expect(page.getByTestId('dash-cluster')).toContainText('hello-goose');
});
