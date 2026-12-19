import { expect, test } from '@playwright/test';

test('doc home renders', async ({ page }) => {
	await page.goto('/');
	await expect(page.getByRole('heading', { level: 1 })).toHaveText(
		'Learn Kubernetes by living the incident'
	);
});

test('locale switcher navigates to localized URLs', async ({ page }) => {
	await page.goto('/');
	await page.getByRole('button', { name: 'Language' }).click();
	await page.getByRole('menuitem', { name: 'Deutsch' }).click();
	await expect(page).toHaveURL(/\/de\/?$/);
	await expect(page.getByRole('heading', { level: 1 })).toHaveText(
		'Kubernetes lernen, indem man den Vorfall erlebt'
	);
});
