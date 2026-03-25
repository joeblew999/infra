# Playwright Quickstart: Testing Core's GUI

## TL;DR: What We Have vs What We Need

### ✅ Already Built (Don't Rebuild)
- Playwright framework (`pkg/testing/playwright/`)
- CLI commands (`go run . playwright run`)
- Test scaffold generator (`go run . playwright init`)
- Deterministic test data (`pkg/runtime/ui/testdata.go`)
- Working example test (`pkg/testing/playwright/example/`)

### ❌ Missing (What to Build)
- Actual GUI tests in `pkg/runtime/ui/tests/`
- TypeScript specs for Core's GUI
- Test mode flag to use `LoadTestSnapshot()`

## Step-by-Step: Add GUI Tests to Core

### 1. Initialize Playwright Test Project

```bash
cd /Users/apple/workspace/go/src/github.com/joeblew999/infra/core

# Generate test scaffold in pkg/runtime/ui/
go run . playwright init pkg/runtime/ui --name core-gui --workflow bun

# This creates:
# pkg/runtime/ui/
# ├── playwright.config.ts
# ├── package.json
# ├── tests/
# │   └── homepage.spec.ts  (example)
# └── .gitignore
```

### 2. Add Test Mode to GUI Server

Edit `pkg/runtime/cli/gui.go` (or wherever GUI server is started):

```go
// Add flag
var testMode bool
guiCmd.Flags().BoolVar(&testMode, "test-mode", false, "Use LoadTestSnapshot() instead of live state")

// In RunE:
var snapshot ui.Snapshot
if testMode {
    snapshot = ui.LoadTestSnapshot()  // Fake data
} else {
    snapshot = getLiveSnapshot()  // Real processes
}
```

### 3. Write Actual GUI Tests

Edit `pkg/runtime/ui/tests/homepage.spec.ts`:

```typescript
import { test, expect } from '@playwright/test';

test.describe('Core GUI', () => {
  test('renders services from test snapshot', async ({ page }) => {
    await page.goto('/');

    // Test data from LoadTestSnapshot() has pocketbase, nats, caddy
    await expect(page.locator('article:has-text("pocketbase")')).toBeVisible();
    await expect(page.locator('article:has-text("nats")')).toBeVisible();
    await expect(page.locator('article:has-text("caddy")')).toBeVisible();
  });

  test('shows service status correctly', async ({ page }) => {
    await page.goto('/');

    // PocketBase should be "running"
    const pbCard = page.locator('article:has-text("pocketbase")');
    await expect(pbCard.locator('.badge:has-text("running")')).toBeVisible();
  });

  test('navigation works', async ({ page }) => {
    await page.goto('/');

    // Click navigation link
    await page.click('a:has-text("NATS")');

    // Should show NATS detail page
    await expect(page).toHaveURL(/service\/nats/);
    await expect(page.locator('h1')).toContainText('NATS');
  });

  test('metrics display correctly', async ({ page }) => {
    await page.goto('/');

    // Test data has "4 streams"
    await expect(page.locator('text=JetStream Streams')).toBeVisible();
    await expect(page.locator('text=4')).toBeVisible();
  });

  test('event log shows events', async ({ page }) => {
    await page.goto('/');

    // Test data has events
    await expect(page.locator('text=nats: pillow auto-scaling initialized')).toBeVisible();
  });
});
```

### 4. Install Dependencies

```bash
cd pkg/runtime/ui
bun install
```

### 5. Run Tests

```bash
# From core root
go run . playwright run pkg/runtime/ui \
  --server-command "go run ./cmd/core gui --test-mode" \
  --base-url "http://localhost:4242" \
  --verbose

# Or with more options
go run . playwright run pkg/runtime/ui \
  --server-command "go run ./cmd/core gui --test-mode" \
  --headed \          # Show browser
  --workers 1 \       # Serial execution
  --retries 2 \       # Retry flaky tests
  --screenshot only-on-failure
```

## For Tooling (After Core Works)

Once Core's tests pass, tooling can reuse the same pattern:

```bash
cd /Users/apple/workspace/go/src/github.com/joeblew999/infra/core/tooling

# Initialize tests
go run ../cmd/core playwright init pkg/ui --name tooling-gui --workflow bun

# Write tests in pkg/ui/tests/auth.spec.ts
# Start server: go run . server
# Run tests: go run ../cmd/core playwright run pkg/ui --skip-server
```

## Why This Works

**Core's Test Data**:
```go
// pkg/runtime/ui/testdata.go
fallbackServices = []ServiceCard{
    {ID: "pocketbase", Status: "running", ...},
    {ID: "nats", Status: "running", ...},
    {ID: "core.caddy", Status: "ready", ...},
}
```

**Benefits**:
- Fast (no real process startup)
- Deterministic (same data every time)
- Comprehensive (all UI states covered)

**Playwright + Test Data = ❤️**:
```
LoadTestSnapshot() → GUI Server → Browser → Assertions
      (fake data)     (renders)  (checks)   (pass/fail)
```

## Common Issues

### "Module not found" when running tests
```bash
cd pkg/runtime/ui
bun install
```

### Server doesn't start
```bash
# Make sure --test-mode flag exists
go run ./cmd/core gui --help | grep test-mode

# Or test directly
go run ./cmd/core gui --test-mode
# Should start on port 4242
```

### Tests timeout
```bash
# Increase timeout
go run . playwright run pkg/runtime/ui --timeout 5m
```

### Want to see browser
```bash
# Add --headed flag
go run . playwright run pkg/runtime/ui --headed
```

## Next Steps

1. **Add test mode to GUI** - So it uses `LoadTestSnapshot()`
2. **Initialize test project** - Run `playwright init`
3. **Write actual tests** - Test services, navigation, metrics
4. **Run tests** - Verify they pass
5. **Repeat for tooling** - Same pattern, different data

## Summary

**You were right to be cautious!** We have:
- ✅ Playwright framework (don't rebuild)
- ✅ CLI commands (use them)
- ✅ Test data (use `LoadTestSnapshot()`)
- ❌ Actual GUI tests (this is what's missing)

**The fix is simple**: Just write TypeScript tests that check the DOM after `LoadTestSnapshot()` renders.

**Start with Core**, because tooling reuses Core's templates. If Core's GUI tests pass, tooling's should be straightforward!
