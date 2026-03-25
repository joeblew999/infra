# Tooling Playwright Tests

Browser automation tests for THREE critical purposes:

## What's This For?

### 1. **Test Tooling Auth Flows Work**
The tooling opens browsers for authentication (Fly login, Cloudflare token creation).
These tests verify those browser flows actually work for end users.

### 2. **Automate Token Acquisition (DRY Pattern)**
Using **browser-actions.json** generated from Go code, Playwright can:
- Use the SAME button selectors the Go code tells humans to click
- Automate the exact same workflows humans perform
- Enable Claude to autonomously get tokens without user intervention

### 3. **Test Deployed Apps Work**
After deploying to Fly.io or Cloudflare Workers, these tests verify the deployment actually works in a real browser.

## Quick Start

### 1. Install Dependencies

```bash
cd tooling/tests
bun install
```

### 2. Generate Browser Actions (DRY Pattern)

```bash
# This exports button selectors from Go code for Playwright to use
./generate-browser-actions.sh

# Or manually:
cd ../  # Go to tooling directory
go run . browser-actions > tests/browser-actions.json
```

**Why?** This ensures Go code and Playwright tests use the SAME selectors. When Fly's UI changes, update Go code ONCE, regenerate JSON, and both human instructions and automation stay in sync.

### 3. Run All Tests

```bash
# Comprehensive test suite (Go + Playwright)
./run-all-tests.sh

# Or run tests individually:
```

### 4. Test Tooling Auth Flows

```bash
# Test that auth pages load correctly
go test -v -run TestFlyAuthFlow ./tooling

# Test Fly auth URL validation
go test -v -run TestFlyAuthCodeGeneratesValidURL ./tooling/pkg/fly
```

### 5. Test a Fly Deployment

```bash
# After deploying, verify it works in browser
FLY_APP_URL=https://core-monolith.fly.dev go test -v -run TestFlyDeployment ./tooling
```

### 4. Test a Cloudflare Worker

```bash
CLOUDFLARE_WORKER_URL=https://worker.yourname.workers.dev go test -v -run TestCloudflareWorker ./tooling
```

## What Gets Tested

### Tooling Auth Flows (`tests/tooling-auth-flow.spec.ts`)
**Tests the tooling's browser automation works:**
- ✅ Fly auth page loads correctly
- ✅ Cloudflare token page loads correctly
- ✅ Login forms are present and functional
- ✅ No server errors on auth pages

### Fly Deployments (`tests/fly-deployment.spec.ts`)
**Tests deployed apps work:**
- ✅ Homepage loads successfully
- ✅ Health endpoint responds
- ✅ Navigation works without errors
- ✅ Assets (CSS/JS) load correctly
- ✅ Response times are acceptable

### Cloudflare Workers (`tests/cloudflare-worker.spec.ts`)
**Tests deployed workers work:**
- ✅ Worker responds to requests
- ✅ Cloudflare headers are present
- ✅ CORS is configured (if needed)
- ✅ Edge performance (fast response times)

## Workflow

### Complete Deployment + Test Cycle

```bash
# 1. Deploy to Fly
cd tooling
go run . workflow deploy --org personal --app core-monolith --region syd

# 2. Wait for deployment to complete (Fly gives you the URL)

# 3. Test the deployment
FLY_APP_URL=https://core-monolith.fly.dev go test -v -run TestFlyDeployment
```

### Or Use CLI Directly

```bash
# Run all tests against a URL
cd core
go run . playwright run tooling/tests \
  --base-url https://core-monolith.fly.dev \
  --skip-server \
  --retries=3 \
  --verbose

# Run only Fly tests
go run . playwright run tooling/tests \
  --base-url https://core-monolith.fly.dev \
  --skip-server \
  --grep="Fly Deployment"

# Run only Cloudflare tests
go run . playwright run tooling/tests \
  --base-url https://worker.dev \
  --skip-server \
  --grep="Cloudflare Worker"
```

## CI/CD Integration

### GitHub Actions

```yaml
- name: Test Fly Deployment
  run: |
    FLY_APP_URL=https://${{ secrets.FLY_APP_NAME }}.fly.dev \
    go test -v -run TestFlyDeployment ./tooling

- name: Generate JUnit Report
  if: always()
  run: |
    cd core
    go run . playwright run tooling/tests \
      --base-url https://core-monolith.fly.dev \
      --skip-server \
      --reporter=junit \
      --reporter-output=test-results/junit.xml
```

## Adding New Tests

1. Create new spec file in `tests/`:
   ```typescript
   // tests/my-feature.spec.ts
   import { test, expect } from '@playwright/test';

   test.describe('My Feature', () => {
     test('should work', async ({ page }) => {
       await page.goto('/my-feature');
       // ... assertions
     });
   });
   ```

2. Run the new tests:
   ```bash
   go run . playwright run tooling/tests --grep="My Feature"
   ```

## Debugging Failed Tests

### View Screenshots
```bash
ls -la tooling/tests/test-results/
```

### View Traces
```bash
# Traces are saved when tests fail (if --trace=retain-on-failure is set)
# Open with Playwright trace viewer:
bunx playwright show-trace tooling/tests/test-results/*/trace.zip
```

### Run in Headed Mode
```bash
# See the browser while tests run
go run . playwright run tooling/tests --headed --workers=1
```

## Configuration

Edit `playwright.config.ts` to adjust:
- Timeouts
- Retry logic
- Browser types
- Screenshot/video settings

## DRY Pattern: Browser Actions

### The Problem
**Before:** Button selectors hardcoded in two places:
1. Go code tells humans: "Click the Authorize button"
2. Playwright tests hardcode: `button:has-text('Authorize')`

When Fly changes their UI → Update TWO places → Easy to get out of sync

### The Solution
**Single source of truth in Go code:**

```go
// tooling/pkg/fly/browser_actions.go
func FlyAuthBrowserActions() BrowserActions {
    return BrowserActions{
        AuthorizeButtonSelectors: []string{
            "button:has-text('Authorize')",
            "button:has-text('Allow')",
            // ... fallback selectors
        },
        // ... login selectors, success indicators
    }
}
```

**Export to JSON:**
```bash
go run . browser-actions > tests/browser-actions.json
```

**Playwright imports and uses:**
```typescript
// tests/automated-auth.spec.ts
const browserActions = JSON.parse(fs.readFileSync('browser-actions.json'));
const flyActions = browserActions.fly;

// Use Go-defined selectors
await page.locator(flyActions.login_email_selector).fill(email);
await page.locator(flyActions.authorize_button_selectors[0]).click();
```

### Benefits
- ✅ Update Go code ONCE → Playwright auto-updates
- ✅ Humans and automation use EXACT same selectors
- ✅ Type-safe in Go, validated by Playwright
- ✅ Easy to extend to Cloudflare, GitHub, etc.

### Workflow
```bash
# 1. UI changes? Update Go code
# Edit: tooling/pkg/fly/browser_actions.go

# 2. Regenerate JSON
./generate-browser-actions.sh

# 3. Tests automatically use new selectors
go test -v ./tooling/...
```

## Why This Matters

**Manual testing is slow and error-prone.**

With these tests:
- ✅ Verify deployments automatically
- ✅ Catch regressions before users do
- ✅ Get visual proof when things fail (screenshots/traces)
- ✅ Integrate with CI/CD pipelines
- ✅ Test realistic user workflows
- ✅ Enable autonomous token acquisition (Claude gets tokens without user)
- ✅ Single source of truth for UI interactions (DRY pattern)
