import { expect, test } from '@playwright/test';

test('player scaffold renders the current point', async ({ page }) => {
	await page.goto('/');
	await expect(page.getByRole('heading', { level: 1 })).toHaveText(
		'Your first mission is being written'
	);
});
