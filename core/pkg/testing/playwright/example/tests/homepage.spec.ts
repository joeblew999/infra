import { test, expect } from '@playwright/test';

test.describe('Homepage', () => {
  test('should load and display title', async ({ page }) => {
    await page.goto('/');

    // Check title is visible
    const title = page.locator('#title');
    await expect(title).toBeVisible();
    await expect(title).toHaveText('Welcome to Playwright Testing Example');
  });

  test('should have navigation links', async ({ page }) => {
    await page.goto('/');

    // Check all nav links are present
    await expect(page.locator('nav a[href="/"]')).toBeVisible();
    await expect(page.locator('nav a[href="/about"]')).toBeVisible();
    await expect(page.locator('nav a[href="/contact"]')).toBeVisible();
  });

  test('should have correct page title', async ({ page }) => {
    await page.goto('/');
    await expect(page).toHaveTitle('Playwright Example - Home');
  });
});
