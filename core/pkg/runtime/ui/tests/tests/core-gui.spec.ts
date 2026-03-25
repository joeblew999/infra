import { test, expect } from '@playwright/test';

// Anti-drift strategy: Tests fetch expectations from /api/test-manifest
// This endpoint returns structured data from testdata.go, ensuring tests
// stay in sync with the actual test data without hardcoding assumptions.

interface TestManifest {
  expected_services: Array<{
    id: string;
    status: string;
    health: string;
    ports: string[];
    description: string;
  }>;
  expected_metrics: Array<{
    label: string;
    value: string;
  }>;
  expected_nav: string[];
}

test.describe('Core GUI - Test Data Mode', () => {
  let manifest: TestManifest;

  test.beforeAll(async ({ request }) => {
    // Fetch test expectations from the server
    const response = await request.get('/api/test-manifest');
    expect(response.ok()).toBeTruthy();
    manifest = await response.json();
  });

  test('should load with test snapshot data', async ({ page }) => {
    await page.goto('/');

    // Check page title
    await expect(page).toHaveTitle(/Core Runtime/);

    // Check that services are displayed (from LoadTestSnapshot)
    // Services are rendered as article.service-card elements
    const services = page.locator('article.service-card');
    await expect(services).toHaveCount(manifest.expected_services.length);

    // Check specific services exist by text content
    for (const expectedService of manifest.expected_services) {
      await expect(page.locator(`article.service-card:has-text("${expectedService.id}")`)).toBeVisible();
    }
  });

  test('should display service status correctly', async ({ page }) => {
    await page.goto('/');

    // Verify each service shows correct status and health
    for (const expectedService of manifest.expected_services) {
      const serviceCard = page.locator(`article.service-card:has-text("${expectedService.id}")`);
      await expect(serviceCard).toContainText(expectedService.status);
      await expect(serviceCard).toContainText(expectedService.health);
    }
  });

  test('should display service ports', async ({ page }) => {
    await page.goto('/');

    // Check that first service shows its port information
    const firstService = manifest.expected_services[0];
    if (firstService.ports.length > 0) {
      const serviceCard = page.locator(`article.service-card:has-text("${firstService.id}")`);
      // Extract port number from "primary → 8090/http" format
      const portMatch = firstService.ports[0].match(/(\d+)/);
      if (portMatch) {
        await expect(serviceCard).toContainText(portMatch[1]);
      }
    }
  });

  test('should have navigation links', async ({ page }) => {
    await page.goto('/');

    // Check navigation exists (core-nav class)
    const nav = page.locator('.core-nav');
    await expect(nav).toBeVisible();

    // Verify navigation items match manifest
    for (const navTitle of manifest.expected_nav) {
      await expect(nav.locator(`a:has-text("${navTitle}")`)).toBeVisible();
    }
  });

  test('should render metrics section', async ({ page }) => {
    await page.goto('/');

    // Check metrics section exists (class="metrics panel")
    const metrics = page.locator('section.metrics');
    await expect(metrics).toBeVisible();

    // Verify it contains actual metrics from manifest
    for (const expectedMetric of manifest.expected_metrics) {
      await expect(metrics).toContainText(expectedMetric.label);
    }
  });

  test('should render process list', async ({ page }) => {
    await page.goto('/');

    // Check process list exists
    const processList = page.locator('ul.process-list');
    await expect(processList).toBeVisible();

    // Check we have process items matching service count
    const processItems = page.locator('li.process-list-item');
    await expect(processItems).toHaveCount(manifest.expected_services.length);
  });
});
