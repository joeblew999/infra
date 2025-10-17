import { test, expect } from '@playwright/test';

test.describe('Contact Form', () => {
  test('should display contact form', async ({ page }) => {
    await page.goto('/contact');

    // Check form elements are present
    await expect(page.locator('#contact-form')).toBeVisible();
    await expect(page.locator('#name')).toBeVisible();
    await expect(page.locator('#email')).toBeVisible();
    await expect(page.locator('#message')).toBeVisible();
    await expect(page.locator('#submit-btn')).toBeVisible();
  });

  test('should submit form successfully', async ({ page }) => {
    await page.goto('/contact');

    // Fill out form
    await page.fill('#name', 'Test User');
    await page.fill('#email', 'test@example.com');
    await page.fill('#message', 'This is a test message from Playwright.');

    // Submit form
    await page.click('#submit-btn');

    // Verify success page
    await expect(page).toHaveURL(/.*\/submit/);
    await expect(page.locator('#success-message')).toBeVisible();
    await expect(page.locator('#success-message')).toContainText('Success!');

    // Verify submitted data is displayed
    await expect(page.locator('#submitted-name')).toHaveText('Test User');
    await expect(page.locator('#submitted-email')).toHaveText('test@example.com');
    await expect(page.locator('#submitted-message')).toHaveText('This is a test message from Playwright.');
  });

  test('should require all fields', async ({ page }) => {
    await page.goto('/contact');

    // Try to submit without filling form
    await page.click('#submit-btn');

    // Form should not submit (HTML5 validation)
    await expect(page).toHaveURL(/.*\/contact/);
  });
});
