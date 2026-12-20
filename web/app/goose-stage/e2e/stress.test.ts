import { expect, test } from '@playwright/test';

test('default stage shows the curated flock', async ({ page }) => {
	await page.goto('/');
	await expect(page.locator('svg.goose-svg')).toHaveCount(10);
});

test('a gathering of 36 geese renders cheaply with shared CSS animation', async ({ page }) => {
	await page.goto('/?count=36');
	await expect(page.locator('svg.goose-svg')).toHaveCount(36);

	// One shared stylesheet for the whole flock (not per goose).
	await expect(page.locator('style#goose-rig-css')).toHaveCount(1);

	// Mood loops are CSS-driven: an idle goose's body has a running animation.
	const animated = await page
		.locator('svg.goose-svg[data-mood="idle"] [data-part="body"]')
		.first()
		.evaluate((el) => getComputedStyle(el).animationName);
	expect(animated).toContain('gg-idle-body');
});
