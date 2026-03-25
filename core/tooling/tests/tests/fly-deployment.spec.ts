import { test, expect } from '@playwright/test';

test.describe('Fly Deployment - Core Monolith', () => {
  test('should load homepage successfully', async ({ page }) => {
    await page.goto('/');

    // Wait for page to be interactive
    await page.waitForLoadState('networkidle');

    // Verify page loaded (basic check - adjust based on your app)
    await expect(page).toHaveTitle(/.+/); // Has some title

    // Verify no critical errors
    const errorElements = page.locator('text=/error|exception|failed/i');
    await expect(errorElements).toHaveCount(0);
  });

  test('should have working health endpoint', async ({ page }) => {
    const response = await page.goto('/health');

    expect(response?.status()).toBe(200);

    // Verify health response is JSON (if applicable)
    const contentType = response?.headers()['content-type'];
    if (contentType && contentType.includes('application/json')) {
      const body = await response?.json();
      expect(body).toHaveProperty('status');
    }
  });

  test('should handle navigation without errors', async ({ page }) => {
    await page.goto('/');

    // Click any internal link
    const internalLinks = page.locator('a[href^="/"]');
    const linkCount = await internalLinks.count();

    if (linkCount > 0) {
      const firstLink = internalLinks.first();
      await firstLink.click();

      // Verify navigation succeeded
      await page.waitForLoadState('networkidle');
      expect(page.url()).not.toBe('/');
    }
  });

  test('should load assets correctly', async ({ page }) => {
    const response = await page.goto('/');

    // Check for failed resources
    const failedRequests: string[] = [];

    page.on('requestfailed', request => {
      failedRequests.push(request.url());
    });

    await page.waitForLoadState('networkidle');

    // Verify no critical assets failed
    const criticalFailures = failedRequests.filter(url =>
      url.endsWith('.css') || url.endsWith('.js') || url.endsWith('.wasm')
    );

    expect(criticalFailures).toHaveLength(0);
  });

  test('should respond within acceptable time', async ({ page }) => {
    const startTime = Date.now();

    await page.goto('/');
    await page.waitForLoadState('domcontentloaded');

    const loadTime = Date.now() - startTime;

    // Verify reasonable load time (adjust threshold as needed)
    expect(loadTime).toBeLessThan(5000); // 5 seconds
  });
});
