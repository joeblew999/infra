import { test, expect } from '@playwright/test';
import * as fs from 'fs';
import * as path from 'path';

/**
 * AUTOMATED AUTH FLOWS
 *
 * These tests perform ACTUAL authentication, not just validation.
 * They are used by Claude to autonomously get tokens without human intervention.
 *
 * Browser actions are loaded from browser-actions.json which is generated from Go code.
 * This ensures the Playwright tests use the SAME selectors as the Go code tells humans to use.
 *
 * Environment variables:
 *   AUTH_PROVIDER - "fly" or "cloudflare"
 *   AUTH_URL - The authentication URL to open
 *   AUTH_EMAIL - Email for login (if needed)
 *   AUTH_PASSWORD - Password for login (if needed)
 */

// Load browser actions from Go-generated JSON
const browserActionsPath = path.join(__dirname, '..', 'browser-actions.json');
let browserActions: any = {};

if (fs.existsSync(browserActionsPath)) {
  const content = fs.readFileSync(browserActionsPath, 'utf-8');
  browserActions = JSON.parse(content);
  console.log('✅ Loaded browser-actions.json from Go code');
} else {
  console.warn('⚠️  browser-actions.json not found. Run generate-browser-actions.sh first.');
}

test.describe('Automated Fly Auth', () => {
  test('should complete Fly authentication flow', async ({ page }) => {
    const authURL = process.env.AUTH_URL;
    const email = process.env.AUTH_EMAIL;
    const password = process.env.AUTH_PASSWORD;

    if (!authURL) {
      test.skip();
      return;
    }

    // Get Fly browser actions from Go-generated JSON
    const flyActions = browserActions.fly;
    if (!flyActions) {
      console.warn('⚠️  Fly browser actions not found in browser-actions.json');
      test.skip();
      return;
    }

    console.log('🔐 Starting Fly authentication flow...');
    console.log('   Using selectors from Go code (DRY pattern)');

    // Go to Fly auth URL (from flyapi.StartCLISessionWebAuth)
    await page.goto(authURL);

    // Wait for page to load
    await page.waitForLoadState('networkidle');

    // Check if already authenticated
    const successSelectors = flyActions.success_indicators || [];
    let alreadyAuthed = false;
    for (const selector of successSelectors) {
      if (await page.locator(selector).count() > 0) {
        alreadyAuthed = true;
        break;
      }
    }

    if (alreadyAuthed) {
      console.log('✅ Already authenticated');
      return;
    }

    // If credentials provided, attempt login
    if (email && password) {
      // Look for email input (using Go-defined selector)
      const emailInput = page.locator(flyActions.login_email_selector);
      if (await emailInput.count() > 0) {
        console.log('📧 Filling email...');
        await emailInput.fill(email);

        // Look for password input (using Go-defined selector)
        const passwordInput = page.locator(flyActions.login_password_selector);
        if (await passwordInput.count() > 0) {
          console.log('🔑 Filling password...');
          await passwordInput.fill(password);

          // Click submit (using Go-defined selector)
          const submitButton = page.locator(flyActions.login_submit_selector);
          if (await submitButton.count() > 0) {
            console.log('👆 Clicking submit...');
            await submitButton.click();

            // Wait for redirect or success message
            await page.waitForLoadState('networkidle');

            // Verify success (using Go-defined selectors)
            let foundSuccess = false;
            for (const selector of successSelectors) {
              try {
                await expect(page.locator(selector)).toBeVisible({ timeout: 30000 });
                foundSuccess = true;
                break;
              } catch {
                // Try next selector
              }
            }

            if (foundSuccess) {
              console.log('✅ Fly authentication completed');
            } else {
              console.log('⚠️  Could not verify success with defined selectors');
            }
          }
        }
      }
    } else {
      // No credentials - just verify the page loaded correctly
      const authForm = page.locator('form, input[type="email"]');
      await expect(authForm).toBeVisible();
      console.log('⚠️  Auth page loaded but no credentials provided');
    }

    // TODO: Extract token from page/cookies/localStorage
    // For Fly, the token might be in a callback or the page content
  });
});

test.describe('Automated Cloudflare Auth', () => {
  test('should create Cloudflare API token', async ({ page }) => {
    const email = process.env.AUTH_EMAIL;
    const password = process.env.AUTH_PASSWORD;

    if (!email || !password) {
      test.skip();
      return;
    }

    console.log('🔐 Starting Cloudflare token creation...');

    // Go to Cloudflare token page
    await page.goto('https://dash.cloudflare.com/profile/api-tokens');

    // May redirect to login
    await page.waitForLoadState('networkidle');

    // Check if on login page
    const onLoginPage = await page.locator('input[type="email"]').count() > 0;

    if (onLoginPage) {
      console.log('📧 Logging into Cloudflare...');

      // Fill login form
      await page.fill('input[type="email"]', email);

      // Click continue/next if it's a multi-step form
      const continueButton = page.locator('button:has-text("Continue"), button:has-text("Next")');
      if (await continueButton.count() > 0) {
        await continueButton.click();
        await page.waitForLoadState('networkidle');
      }

      // Fill password
      await page.fill('input[type="password"]', password);

      // Submit
      await page.click('button[type="submit"]');

      // Wait for redirect to tokens page
      await page.waitForURL(/profile\/api-tokens/, { timeout: 30000 });
      console.log('✅ Logged into Cloudflare');
    }

    // Now on tokens page - click "Create Token"
    const createButton = page.locator('button:has-text("Create Token"), a:has-text("Create Token")');
    await expect(createButton).toBeVisible();
    await createButton.click();

    // Wait for token creation form
    await page.waitForLoadState('networkidle');

    // Select "Create Custom Token" or use template
    // (This depends on Cloudflare's UI - may need adjustment)

    // TODO: Complete token creation flow
    // 1. Set permissions (Zone:DNS:Edit, Zone:Zone:Read)
    // 2. Set token name
    // 3. Create token
    // 4. Copy token value

    console.log('⚠️  Cloudflare token creation flow started but not completed');
    console.log('   Manual steps still required - full automation TBD');
  });
});

test.describe('Token Extraction', () => {
  test('should extract token from page', async ({ page }) => {
    // This is a template for token extraction
    // Actual implementation depends on how the auth provider returns tokens

    // Example for a page that displays the token:
    // const tokenElement = page.locator('[data-token], .token-value, #api-token');
    // const token = await tokenElement.textContent();
    // console.log('Extracted token:', token);

    // Example for a token in localStorage:
    // const token = await page.evaluate(() => localStorage.getItem('auth_token'));

    // Example for a token in cookies:
    // const cookies = await page.context().cookies();
    // const tokenCookie = cookies.find(c => c.name === 'auth_token');

    test.skip(); // Template only
  });
});
