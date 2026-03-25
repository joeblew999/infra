import { test, expect } from '@playwright/test';

test.describe('Homepage', () => {
  test('should load and display title', async ({ page }) => {
    await page.goto('/');

    // Add your assertions here
    await expect(page).toHaveTitle(/Home/);
  });

  test('should have navigation', async ({ page }) => {
    await page.goto('/');

    // Check navigation exists
    const nav = page.locator('nav');
    await expect(nav).toBeVisible();
  });
});
