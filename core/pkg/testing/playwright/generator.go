package playwright

import (
	"fmt"
	"os"
	"path/filepath"
)

// GenerateTestScaffold creates a complete Playwright test project structure.
func GenerateTestScaffold(targetDir, projectName, workflow string) error {
	// Create directory structure
	dirs := []string{
		targetDir,
		filepath.Join(targetDir, "tests"),
		filepath.Join(targetDir, "pages"),
	}

	for _, dir := range dirs {
		if err := os.MkdirAll(dir, 0755); err != nil {
			return fmt.Errorf("create directory %s: %w", dir, err)
		}
	}

	// Generate files
	files := map[string]string{
		"playwright.config.ts":     playwrightConfigTemplate(projectName),
		"package.json":              packageJSONTemplate(projectName, workflow),
		"tests/homepage.spec.ts":    homepageTestTemplate(),
		"tests/navigation.spec.ts":  navigationTestTemplate(),
		"pages/base.ts":             basePageTemplate(),
		"README.md":                 readmeTemplate(projectName, workflow),
		".gitignore":                gitignoreTemplate(),
	}

	for filename, content := range files {
		path := filepath.Join(targetDir, filename)
		if err := os.WriteFile(path, []byte(content), 0644); err != nil {
			return fmt.Errorf("write %s: %w", path, err)
		}
	}

	return nil
}

func playwrightConfigTemplate(projectName string) string {
	return fmt.Sprintf(`import { defineConfig, devices } from '@playwright/test';

export default defineConfig({
  testDir: './tests',
  fullyParallel: true,
  forbidOnly: !!process.env.CI,
  retries: process.env.CI ? 2 : 0,
  workers: process.env.CI ? 1 : undefined,
  reporter: 'html',
  use: {
    baseURL: process.env.PLAYWRIGHT_BASE_URL || 'http://localhost:4242',
    trace: 'on-first-retry',
    screenshot: 'only-on-failure',
  },

  projects: [
    {
      name: 'chromium',
      use: { ...devices['Desktop Chrome'] },
    },
  ],

  webServer: process.env.PLAYWRIGHT_SKIP_SERVER ? undefined : {
    command: 'go run .',
    url: process.env.PLAYWRIGHT_BASE_URL || 'http://localhost:4242',
    reuseExistingServer: !process.env.CI,
    timeout: 30 * 1000,
  },
});
`)
}

func packageJSONTemplate(projectName, workflow string) string {
	if workflow == "node" {
		return fmt.Sprintf(`{
  "name": "%s-tests",
  "version": "1.0.0",
  "private": true,
  "devDependencies": {
    "@playwright/test": "^1.40.0"
  },
  "scripts": {
    "test": "playwright test",
    "test:headed": "playwright test --headed",
    "test:debug": "playwright test --debug"
  }
}
`, projectName)
	}

	// Bun workflow
	return fmt.Sprintf(`{
  "name": "%s-tests",
  "version": "1.0.0",
  "private": true,
  "devDependencies": {
    "@playwright/test": "^1.40.0"
  }
}
`, projectName)
}

func homepageTestTemplate() string {
	return `import { test, expect } from '@playwright/test';

test.describe('Homepage', () => {
  test('should load and display title', async ({ page }) => {
    await page.goto('/');

    // Check that the page loads
    await expect(page).toHaveTitle(/Home/);
  });

  test('should have navigation links', async ({ page }) => {
    await page.goto('/');

    // Check nav links exist
    const nav = page.locator('nav');
    await expect(nav).toBeVisible();
  });

  test('should be responsive', async ({ page }) => {
    // Desktop
    await page.setViewportSize({ width: 1920, height: 1080 });
    await page.goto('/');
    await expect(page.locator('body')).toBeVisible();

    // Mobile
    await page.setViewportSize({ width: 375, height: 667 });
    await expect(page.locator('body')).toBeVisible();
  });
});
`
}

func navigationTestTemplate() string {
	return `import { test, expect } from '@playwright/test';

test.describe('Navigation', () => {
  test('should navigate between pages', async ({ page }) => {
    await page.goto('/');

    // Click a link (update selector based on your app)
    const link = page.locator('a').first();
    await link.click();

    // Verify navigation happened
    await page.waitForLoadState('networkidle');
  });

  test('should maintain state during navigation', async ({ page }) => {
    await page.goto('/');

    // Perform some action that sets state
    // Then navigate and verify state is maintained
    // (Update based on your app's behavior)
  });
});
`
}

func basePageTemplate() string {
	return `import { Page } from '@playwright/test';

export class BasePage {
  constructor(public page: Page) {}

  async goto(path: string) {
    await this.page.goto(path);
    await this.page.waitForLoadState('networkidle');
  }

  async waitForElement(selector: string) {
    await this.page.locator(selector).waitFor({ state: 'visible' });
  }
}
`
}

func readmeTemplate(projectName, workflow string) string {
	runner := "bun"
	installCmd := "bun install"
	if workflow == "node" {
		runner = "pnpm"
		installCmd = "pnpm install"
	}

	backtick := "`"
	return fmt.Sprintf(`# %s - Playwright Tests

End-to-end tests using Playwright.

## Quick Start

### Install Dependencies
%sbash
%s
%s

### Run Tests (via Go CLI)
%sbash
# Run all tests
go run . playwright run

# Run with options
go run . playwright run --workers=4 --retries=2 --verbose

# Run specific tests
go run . playwright run --grep="Homepage"

# CI/CD mode
go run . playwright run --workers=2 --retries=3 --reporter=junit --reporter-output=junit.xml
%s

### Run Tests (via %s)
%sbash
%s test
%s test --headed
%s test --debug
%s

## Configuration

See [playwright.config.ts](playwright.config.ts) for test configuration.

## Test Structure

- tests/ - Test specs
- pages/ - Page object models

## CI/CD

The framework supports JUnit XML for CI/CD integration:

%sbash
go run . playwright run \
  --workers=2 \
  --retries=3 \
  --reporter=junit \
  --reporter-output=test-results/junit.xml \
  --trace=on-first-retry \
  --collect-artifacts
%s

## Debugging

### Headed Mode
%sbash
go run . playwright run --headed
%s

### Debug Mode (Playwright Inspector)
%sbash
go run . playwright run --debug
%s

### Traces
Traces are automatically collected on first retry. View them at https://trace.playwright.dev/

## Features

- ✅ Automatic server startup
- ✅ Smart browser caching
- ✅ Retry logic for flaky tests
- ✅ Artifact collection (screenshots, videos, traces)
- ✅ Multiple reporters (JUnit, HTML, GitHub Actions)
- ✅ Parallel execution
- ✅ CI/CD ready
`, projectName,
		backtick, installCmd, backtick,
		backtick, backtick,
		runner, backtick, runner, runner, runner, backtick,
		backtick, backtick,
		backtick, backtick,
		backtick, backtick)
}

func gitignoreTemplate() string {
	return `# Playwright
/test-results/
/playwright-report/
/playwright/.cache/

# Dependencies
node_modules/
.pnpm-store/

# Logs
*.log
`
}
