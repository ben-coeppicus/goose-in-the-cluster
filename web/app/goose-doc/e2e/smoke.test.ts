import { expect, test } from '@playwright/test';

test('doc shows its name', async ({ page }) => {
	await page.goto('/');
	await expect(page.getByRole('heading', { level: 1 })).toHaveText('GOOSE — Docs');
});
