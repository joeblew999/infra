import { test, expect } from '@playwright/test';

test.describe('Navigation', () => {
  test('should navigate to About page', async ({ page }) => {
    await page.goto('/');

    // Click About link
    await page.click('nav a[href="/about"]');

    // Verify we're on About page
    await expect(page).toHaveURL(/.*\/about/);
    await expect(page).toHaveTitle('Playwright Example - About');
    await expect(page.locator('#about-title')).toBeVisible();
  });

  test('should navigate to Contact page', async ({ page }) => {
    await page.goto('/');

    // Click Contact link
    await page.click('nav a[href="/contact"]');

    // Verify we're on Contact page
    await expect(page).toHaveURL(/.*\/contact/);
    await expect(page).toHaveTitle('Playwright Example - Contact');
    await expect(page.locator('h1')).toHaveText('Contact Form');
  });

  test('should navigate back to Home from About', async ({ page }) => {
    await page.goto('/about');

    // Click Home link
    await page.click('nav a[href="/"]');

    // Verify we're back on Home
    await expect(page).toHaveURL(/.*\//);
    await expect(page.locator('#title')).toBeVisible();
  });
});
