import { expect, test } from '@playwright/test';

test('player shows its name', async ({ page }) => {
	await page.goto('/');
	await expect(page.getByRole('heading', { level: 1 })).toHaveText('GOOSE — Player');
});
