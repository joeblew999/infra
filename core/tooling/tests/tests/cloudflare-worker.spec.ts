import { test, expect } from '@playwright/test';

// These tests verify Cloudflare Worker deployments
// Set PLAYWRIGHT_BASE_URL to your worker URL when running

test.describe('Cloudflare Worker Deployment', () => {
  test('should respond to basic requests', async ({ page }) => {
    const response = await page.goto('/');

    expect(response?.status()).toBeLessThan(400);
  });

  test('should have cloudflare headers', async ({ page }) => {
    const response = await page.goto('/');

    const headers = response?.headers() || {};

    // Cloudflare typically adds these headers
    const hasCloudflareHeader =
      'cf-ray' in headers ||
      'cf-cache-status' in headers ||
      'server' in headers && headers['server'].includes('cloudflare');

    expect(hasCloudflareHeader).toBeTruthy();
  });

  test('should handle CORS if configured', async ({ page }) => {
    const response = await page.goto('/');

    const headers = response?.headers() || {};

    // If worker has CORS, verify headers
    if ('access-control-allow-origin' in headers) {
      expect(headers['access-control-allow-origin']).toBeTruthy();
    }
  });

  test('should respond quickly (edge performance)', async ({ page }) => {
    const startTime = Date.now();

    await page.goto('/');

    const responseTime = Date.now() - startTime;

    // Workers should be fast - adjust threshold based on your needs
    expect(responseTime).toBeLessThan(2000); // 2 seconds
  });
});
