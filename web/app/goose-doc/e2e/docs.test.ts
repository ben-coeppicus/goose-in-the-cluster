import { expect, test } from '@playwright/test';

test.describe('docs shell (dev server)', () => {
	test('home leads with the pitch and a way into the docs', async ({ page }) => {
		await page.goto('/');
		await expect(page.getByRole('heading', { level: 1 })).toHaveText('Fix what the goose broke.');
		await page.getByRole('link', { name: 'Get started', exact: true }).first().click();
		await expect(page).toHaveURL(/\/get-started$/);
		await expect(page.getByRole('heading', { level: 1 })).toHaveText('Get started');
	});

	test('sidebar navigates, marks the current page and offers prev/next', async ({ page }) => {
		await page.goto('/get-started/install');
		const nav = page.getByRole('navigation', { name: 'Documentation' });
		await expect(nav.getByRole('link', { name: 'Install goose' })).toHaveAttribute(
			'aria-current',
			'page'
		);
		await expect(page.getByRole('navigation', { name: 'On this page' })).toBeVisible();
		await page.getByRole('link', { name: /Next/ }).click();
		await expect(page).toHaveURL(/\/get-started\/first-game$/);
	});

	test('tabs switch their panel', async ({ page }) => {
		await page.goto('/get-started/install');
		await page.getByRole('tab', { name: 'From source' }).check();
		await expect(page.getByText('task build').first()).toBeVisible();
	});

	test('code blocks get a copy button', async ({ page }) => {
		await page.goto('/get-started/install');
		await expect(page.getByRole('button', { name: 'Copy code' }).first()).toBeAttached();
	});

	test('language switcher keeps the page and falls back to English with a notice', async ({
		page
	}) => {
		await page.goto('/get-started/install');
		await page.getByRole('button', { name: 'Language' }).click();
		await page.getByRole('menuitem', { name: 'Deutsch' }).click();
		await expect(page).toHaveURL(/\/de\/get-started\/install$/);
		await expect(page.getByRole('status')).toContainText(/English/);
	});

	test('mobile: the menu opens a drawer that closes after navigating', async ({ page }) => {
		await page.setViewportSize({ width: 390, height: 800 });
		await page.goto('/get-started');
		await page.getByLabel('Open navigation').first().click();
		await page
			.getByRole('navigation', { name: 'Documentation' })
			.getByRole('link', { name: 'Install goose' })
			.click();
		await expect(page).toHaveURL(/\/get-started\/install$/);
		await expect(
			page
				.getByRole('navigation', { name: 'Documentation' })
				.getByRole('link', { name: 'Install goose' })
		).not.toBeInViewport();
	});

	test('search opens with the keyboard', async ({ page }) => {
		await page.goto('/');
		await page
			.getByRole('button', { name: /Search the docs/ })
			.first()
			.click();
		await expect(page.getByRole('searchbox', { name: 'Search the docs' })).toBeVisible();
	});
});

test.describe('catalog (dev server)', () => {
	test('module filters narrow the list and reset', async ({ page }) => {
		await page.goto('/world/modules');
		await expect(page.getByText('5 of 5 modules')).toBeVisible();
		await page.getByLabel('Difficulty').selectOption('spicy');
		await expect(page.getByText('2 of 5 modules')).toBeVisible();
		await page.getByRole('button', { name: 'Reset filters' }).click();
		await expect(page.getByText('5 of 5 modules')).toBeVisible();
	});

	test('a module page shows facts and links its concepts to the badge map', async ({ page }) => {
		await page.goto('/world/modules/first-day-on-the-job');
		await expect(page.getByRole('heading', { level: 1 })).toHaveText('First Day on the Job');
		await page.getByRole('link', { name: 'Pods', exact: true }).first().click();
		await expect(page).toHaveURL(/\/world\/badges#pods$/);
	});

	test('module pages carry no story spoilers', async ({ page }) => {
		await page.goto('/world/modules/the-night-outage');
		const text = (await page.locator('main').innerText()).toLowerCase();
		for (const word of ['honkifer', 'culprit', 'tampered', 'trickster', 'prank']) {
			expect(text, word).not.toContain(word);
		}
	});
});
