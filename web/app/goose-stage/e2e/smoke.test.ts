import { expect, test } from '@playwright/test';

test('stage scaffold renders the flock view', async ({ page }) => {
	await page.goto('/');
	await expect(page.getByRole('heading', { level: 1 })).toHaveText('🪿 GOOSE — Stage');
});
