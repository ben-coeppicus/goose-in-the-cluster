import { expect, test } from '@playwright/test';

test('doc shows its name beside the rail, without status', async ({ page }) => {
	await page.goto('/');
	await expect(page.getByRole('heading', { level: 1 })).toHaveText('GOOSE — Docs');
	const rail = page.getByTestId('nav-rail');
	await expect(rail).toBeVisible();
	await expect(rail.locator('[data-status]')).toHaveCount(0);
	await expect(rail.getByRole('link', { name: 'Home', exact: true })).toHaveAttribute(
		'aria-current',
		'page'
	);
});

test('language switcher in the rail navigates to the localized URL', async ({ page }) => {
	await page.goto('/');
	await page.getByTestId('nav-rail').getByRole('button', { name: 'Language' }).click();
	await page.getByRole('menuitem', { name: 'Deutsch' }).click();
	await expect(page).toHaveURL(/\/de\/?$/);
});
