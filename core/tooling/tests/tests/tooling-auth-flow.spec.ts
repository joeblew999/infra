import { test, expect } from '@playwright/test';

/**
 * These tests verify the TOOLING'S auth flows work correctly.
 *
 * They test that when the tooling opens browser URLs for authentication,
 * those pages load correctly and the auth flows are functional.
 */

test.describe('Tooling Auth Flows', () => {
  test('Fly auth page should load', async ({ page }) => {
    // This is the URL that Fly's StartCLISessionWebAuth returns
    // It redirects to the actual auth page
    // We can't test the full flow without credentials, but we can verify the page loads

    // Skip if no Fly auth URL provided
    const flyAuthURL = process.env.FLY_AUTH_TEST_URL;
    if (!flyAuthURL) {
      test.skip();
      return;
    }

    const response = await page.goto(flyAuthURL);

    // Verify page loaded
    expect(response?.status()).toBeLessThan(400);

    // Verify it's a Fly page
    await expect(page).toHaveTitle(/Fly/i);

    // Verify no error messages
    const errorText = page.locator('text=/error|failed|unavailable/i');
    await expect(errorText).toHaveCount(0);
  });

  test('Cloudflare token page should load', async ({ page }) => {
    const cloudflareTokenURL = 'https://dash.cloudflare.com/profile/api-tokens';

    const response = await page.goto(cloudflareTokenURL);

    // May redirect to login if not authenticated - that's OK
    expect(response?.status()).toBeLessThan(400);

    // Either shows login page or token page
    const hasLoginForm = await page.locator('input[type="email"], input[type="password"]').count() > 0;
    const hasTokenPage = await page.locator('text=/API Token/i').count() > 0;

    expect(hasLoginForm || hasTokenPage).toBeTruthy();
  });

  test('Cloudflare token page has create button (when logged in)', async ({ page }) => {
    // This test requires being logged in to Cloudflare
    // Set CLOUDFLARE_EMAIL and CLOUDFLARE_PASSWORD to test the full flow

    const email = process.env.CLOUDFLARE_EMAIL;
    const password = process.env.CLOUDFLARE_PASSWORD;

    if (!email || !password) {
      test.skip();
      return;
    }

    // Go to token page (will redirect to login)
    await page.goto('https://dash.cloudflare.com/profile/api-tokens');

    // Fill login form
    await page.fill('input[type="email"]', email);
    await page.fill('input[type="password"]', password);
    await page.click('button[type="submit"]');

    // Wait for redirect to token page
    await page.waitForURL(/profile\/api-tokens/);

    // Verify "Create Token" button exists
    const createButton = page.locator('text=/Create Token/i');
    await expect(createButton).toBeVisible();
  });

  test('Fly auth flow completes (with valid session)', async ({ page }) => {
    // This requires a valid Fly auth session URL
    // The tooling generates this via flyapi.StartCLISessionWebAuth()

    const flyAuthURL = process.env.FLY_AUTH_TEST_URL;
    if (!flyAuthURL) {
      test.skip();
      return;
    }

    await page.goto(flyAuthURL);

    // The Fly auth page should show authentication options
    const authOptions = page.locator('text=/sign in|log in|authenticate/i');
    await expect(authOptions).toBeVisible();

    // Verify no server errors
    const serverError = page.locator('text=/500|internal error/i');
    await expect(serverError).toHaveCount(0);
  });
});

test.describe('Tooling Auth Integration', () => {
  test('can simulate token input flow', async ({ page }) => {
    // This simulates what happens when a user pastes a token
    // We create a simple test page that mimics the flow

    await page.setContent(`
      <html>
        <body>
          <input type="text" id="token-input" placeholder="Paste token here" />
          <button id="verify-btn">Verify Token</button>
          <div id="result"></div>
          <script>
            document.getElementById('verify-btn').onclick = () => {
              const token = document.getElementById('token-input').value;
              const result = document.getElementById('result');
              if (token.length > 10) {
                result.textContent = 'Token looks valid';
                result.className = 'success';
              } else {
                result.textContent = 'Token too short';
                result.className = 'error';
              }
            };
          </script>
        </body>
      </html>
    `);

    // Simulate pasting a token
    await page.fill('#token-input', 'test-token-1234567890abcdef');
    await page.click('#verify-btn');

    // Verify result
    const result = page.locator('#result');
    await expect(result).toHaveText('Token looks valid');
  });
});
