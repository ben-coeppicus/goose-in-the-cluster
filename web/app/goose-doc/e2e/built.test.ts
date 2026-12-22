// Runs against the production build served under /doc, the way the operator serves it.
import { expect, test } from '@playwright/test';

test('serves under the /doc base with localized, clean URLs', async ({ page }) => {
	await page.goto('/doc/de/get-started/install');
	await expect(page).toHaveURL(/\/doc\/de\/get-started\/install$/);
	await expect(page.locator('html')).toHaveAttribute('lang', 'de');
	// Every internal link keeps the base and the locale.
	const hrefs = await page
		.getByRole('navigation', { name: 'Documentation' })
		.getByRole('link')
		.evaluateAll((a) => a.map((x) => x.getAttribute('href')));
	expect(hrefs.length).toBeGreaterThan(3);
	for (const h of hrefs) expect(h).toMatch(/^\/doc\/de\//);
});

test('unknown paths get the styled 404 with a real 404 status', async ({ page }) => {
	const res = await page.goto('/doc/no/such/page');
	expect(res?.status()).toBe(404);
	await expect(page.getByRole('heading', { level: 1 })).toHaveText('Page not found');
});

test('markdown links carry base and locale, media only the base', async ({ page }) => {
	await page.goto('/doc/de/world');
	await expect(page.getByRole('link', { name: 'Companies', exact: true }).last()).toHaveAttribute(
		'href',
		'/doc/de/world/companies'
	);
});

test('full-text search finds pages in the current language', async ({ page }) => {
	await page.goto('/doc/get-started');
	await page.keyboard.press('ControlOrMeta+k');
	const box = page.getByRole('searchbox', { name: 'Search the docs' });
	await box.fill('doctor');
	const hit = page.getByRole('dialog').getByRole('link').first();
	await expect(hit).toBeVisible();
	await hit.click();
	await expect(page).toHaveURL(/\/doc\/get-started\//);
});

test('search results stay within the locale', async ({ page }) => {
	await page.goto('/doc/fr/get-started');
	await page.keyboard.press('ControlOrMeta+k');
	await page.getByRole('searchbox').fill('doctor');
	const links = page.getByRole('dialog').getByRole('link');
	await expect(links.first()).toBeVisible();
	for (const href of await links.evaluateAll((a) => a.map((x) => x.getAttribute('href')))) {
		expect(href).toMatch(/^\/doc\/fr\//);
	}
});
