# Testing Quickstart Guide

Complete guide to testing GUI and TUI interfaces in Core.

---

## 🎯 Quick Start

### Run All Tests

```bash
# Run GUI tests (Playwright)
go test -v ./pkg/runtime/ui -run TestCoreGUI

# Run TUI tests (Ultraviolet)
go test -v ./pkg/runtime/ui -run TestCoreTUI

# Run all UI tests
go test -v ./pkg/runtime/ui

# Watch tests run in browser
PLAYWRIGHT_HEADED=1 go test -v ./pkg/runtime/ui -run TestCoreGUI
```

### Run Example Tests

```bash
cd pkg/testing/playwright/example
go test -v -run TestPlaywrightSimple
```

---

## 📝 Writing Tests

### Simple Pattern (Recommended)

**File**: `my_test.go`

```go
package mypackage_test

import (
    "context"
    "path/filepath"
    "testing"
    "time"

    playwright "github.com/joeblew999/infra/core/pkg/testing/playwright"
)

func TestMyGUI(t *testing.T) {
    if testing.Short() {
        t.Skip("skipping playwright tests in short mode")
    }

    testsDir, _ := filepath.Abs("tests")

    // One-liner with all features included!
    cfg := playwright.SimpleConfig(testsDir, "go run . web --test-mode")

    ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
    defer cancel()

    if _, err := playwright.Run(ctx, cfg); err != nil {
        t.Fatalf("playwright tests failed: %v", err)
    }
}
```

**Features included in SimpleConfig**:
- ✅ Smart browser caching
- ✅ Auto dependency install
- ✅ Fast single browser (chromium)
- ✅ Verbose mode via `PLAYWRIGHT_VERBOSE=1`

---

## 🏗️ Test Structure

### Recommended Directory Layout

```
your-package/
├── gui_test.go              # Go test wrapper
├── tui_test.go              # TUI tests (if applicable)
├── testdata.go              # Test data (single source of truth)
├── testdata_export.go       # Test manifest API (optional)
└── tests/                   # Playwright tests
    ├── playwright.config.ts
    ├── package.json
    └── tests/
        ├── homepage.spec.ts
        ├── navigation.spec.ts
        └── form.spec.ts
```

---

## 🎨 GUI Testing Patterns

### Pattern 1: Simple (Convention over Configuration)

Best for: Quick tests, simple apps, getting started

```go
cfg := playwright.SimpleConfig(testsDir, "go run . web --test-mode")
```

### Pattern 2: Core Web GUI (Project Conventions)

Best for: Core web UIs with standard conventions

```go
testsDir, _ := filepath.Abs("tests")
coreRoot, _ := filepath.Abs("../../..")

cfg := playwright.DefaultWebGUIConfig(testsDir, coreRoot)

// Optional: override specific settings
if playwright.IsHeadedMode() {
    cfg.Headed = true
}
```

### Pattern 3: Full Control (Advanced)

Best for: Custom requirements, advanced features

```go
cfg := playwright.Config{
    SourceDir: "tests",
    BaseURL:   "http://localhost:8888",
    Workflow:  playwright.WorkflowBun,
    Timeout:   2 * time.Minute,

    ServerConfig: playwright.ServerConfig{
        Command:      []string{"go", "run", "./server"},
        StartTimeout: 30 * time.Second,
    },

    SkipBrowserInstall: true,
    AutoInstallDeps:    true,
    Browsers:           []string{"chromium"},
    Retries:            2,
    Reporter:           "list",
}
```

---

## 🖥️ TUI Testing Patterns

### Using Ultraviolet for TUI Tests

```go
package ui

import (
    "strings"
    "testing"

    "github.com/charmbracelet/ultraviolet"
)

func TestCoreTUI(t *testing.T) {
    if testing.Short() {
        t.Skip("skipping TUI tests in short mode")
    }

    // Load test snapshot
    snap := LoadTestSnapshot()

    // Render TUI with test data
    output := RenderTUI(snap)

    // Test with ultraviolet (ANSI-aware assertions)
    uv := ultraviolet.New(t)

    // Check expected text appears
    if !strings.Contains(output, "NATS") {
        t.Error("Expected 'NATS' in TUI output")
    }

    // Use ultraviolet for visual comparison
    uv.AssertMatchesGolden("tui_snapshot", output)
}
```

### Golden File Pattern

1. Generate golden files:
```bash
go test -update
```

2. Commit golden files to git:
```bash
git add testdata/*.golden
```

3. Tests compare against golden files automatically

---

## 🎬 Playwright Test Examples

### Example 1: Homepage Test

**File**: `tests/tests/homepage.spec.ts`

```typescript
import { test, expect } from '@playwright/test';

test.describe('Homepage', () => {
  test('should load and display title', async ({ page }) => {
    await page.goto('/');
    await expect(page).toHaveTitle(/Core UI/);
  });

  test('should have navigation links', async ({ page }) => {
    await page.goto('/');

    const nav = page.locator('nav');
    await expect(nav.getByRole('link', { name: 'Services' })).toBeVisible();
    await expect(nav.getByRole('link', { name: 'Metrics' })).toBeVisible();
  });
});
```

### Example 2: Test Data Mode

**File**: `tests/tests/test-mode.spec.ts`

```typescript
import { test, expect } from '@playwright/test';

test.describe('Test Data Mode', () => {
  // Fetch expected data from test manifest API
  let manifest: any;

  test.beforeAll(async ({ request }) => {
    const response = await request.get('/api/test-manifest');
    manifest = await response.json();
  });

  test('should display expected services', async ({ page }) => {
    await page.goto('/');

    // Use manifest expectations (prevents test drift!)
    for (const service of manifest.expected_services) {
      await expect(page.getByText(service.name)).toBeVisible();
    }
  });
});
```

---

## 🔧 Configuration Options

### Available Default Configs

| Function | Use Case | Example |
|----------|----------|---------|
| `SimpleConfig()` | Quick tests, minimal setup | Example apps |
| `DefaultWebGUIConfig()` | Core web GUI testing | Core UI tests |
| `DefaultTUIConfig()` | TUI with web interface | Core TUI tests |
| `DefaultToolingGUIConfig()` | Tooling web UI | Tooling GUI tests |
| `QuickGUITest()` | One-line test function | Simple wrappers |

### Common Overrides

```go
cfg := playwright.DefaultWebGUIConfig(testsDir, coreRoot)

// Watch tests run
cfg.Headed = true

// Enable verbose logging
cfg.Verbose = true

// Override port
cfg.BaseURL = "http://localhost:8080"

// Add retries for flaky tests
cfg.Retries = 3

// Custom timeout
cfg.Timeout = 5 * time.Minute
```

---

## 🚀 Running in CI/CD

### GitHub Actions Example

```yaml
name: GUI Tests

on: [push, pull_request]

jobs:
  test:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v3
      - uses: actions/setup-go@v4
        with:
          go-version: '1.21'

      - name: Install Playwright
        run: |
          cd pkg/runtime/ui/tests
          bun install
          bun x playwright install chromium

      - name: Run GUI Tests
        run: go test -v ./pkg/runtime/ui -run TestCoreGUI

      - name: Upload Artifacts
        if: failure()
        uses: actions/upload-artifact@v3
        with:
          name: test-artifacts
          path: |
            **/test-results/
            **/playwright-report/
```

---

## 🐛 Debugging Tests

### Watch Tests Run

```bash
PLAYWRIGHT_HEADED=1 go test -v ./pkg/runtime/ui -run TestCoreGUI
```

### Enable Verbose Logging

```bash
PLAYWRIGHT_VERBOSE=1 go test -v ./pkg/runtime/ui -run TestCoreGUI
```

### Run Specific Test

```bash
go test -v ./pkg/runtime/ui -run TestCoreGUI/should_load
```

### Generate Test Scaffolding

```bash
go run . playwright init my-tests --name=myapp
```

---

## 📚 Test Data Management

### Single Source of Truth Pattern

**File**: `testdata.go`

```go
package ui

// LoadTestSnapshot returns deterministic test data
func LoadTestSnapshot() *Snapshot {
    return &Snapshot{
        Services: []Service{
            {Name: "nats", Port: 4222, Status: "running"},
            {Name: "pocketbase", Port: 8090, Status: "running"},
        },
        Metrics: []Metric{
            {Name: "cpu_usage", Value: 45.2},
        },
    }
}
```

### Test Manifest API (Anti-Drift)

**File**: `testdata_export.go`

```go
package ui

type TestManifest struct {
    ExpectedServices []ExpectedService `json:"expected_services"`
    ExpectedMetrics  []ExpectedMetric  `json:"expected_metrics"`
}

func GetTestManifest() TestManifest {
    snap := LoadTestSnapshot()
    // Convert to structured expectations
    return manifest
}
```

**Expose in test mode**:

```go
if testMode {
    http.HandleFunc("/api/test-manifest", func(w http.ResponseWriter, r *http.Request) {
        json.NewEncoder(w).Encode(GetTestManifest())
    })
}
```

**Use in tests**:

```typescript
// Fetch expectations from API (prevents hardcoding!)
const response = await request.get('/api/test-manifest');
const manifest = await response.json();

// Assertions use manifest data
for (const service of manifest.expected_services) {
    await expect(page.getByText(service.name)).toBeVisible();
}
```

---

## 🎯 Best Practices

### ✅ DO

- Use `SimpleConfig()` for quick tests
- Use default configs for standard patterns
- Watch tests run during development (`PLAYWRIGHT_HEADED=1`)
- Use test manifest API to prevent drift
- Keep test data in `testdata.go`
- Generate golden files for TUI tests
- Run tests in short mode locally: `go test -short`

### ❌ DON'T

- Hardcode expected values in tests (use test manifest!)
- Copy-paste config boilerplate (use defaults!)
- Run all browsers locally (chromium is enough)
- Commit `node_modules/` (gitignored)
- Skip `testing.Short()` check
- Forget to update golden files when TUI changes

---

## 🔍 Troubleshooting

### Problem: Playwright not installed

**Solution**:
```bash
cd pkg/runtime/ui/tests
bun install
bun x playwright install chromium
```

### Problem: Tests timeout

**Solution**: Increase timeout in config:
```go
cfg.Timeout = 5 * time.Minute
```

### Problem: Tests flaky

**Solution**: Add retries:
```go
cfg.Retries = 3
```

### Problem: Can't see what's happening

**Solution**: Enable headed mode:
```bash
PLAYWRIGHT_HEADED=1 go test -v ./pkg/runtime/ui -run TestCoreGUI
```

### Problem: Test data drift

**Solution**: Use test manifest API instead of hardcoding expectations

---

## 📖 Related Documentation

- [pkg/testing/playwright/README.md](pkg/testing/playwright/README.md) - Playwright framework details
- [pkg/runtime/ui/TUI_TESTING_STRATEGY.md](pkg/runtime/ui/TUI_TESTING_STRATEGY.md) - TUI testing strategy
- [agents/AI_AGENT_TESTING.md](agents/AI_AGENT_TESTING.md) - AI agent testing guide
- [PLAYWRIGHT_COMPARISON.md](PLAYWRIGHT_COMPARISON.md) - DatastarUI vs Core comparison
- [TESTING_ARCHITECTURE_REVIEW.md](TESTING_ARCHITECTURE_REVIEW.md) - Architecture review

---

## 🆘 Getting Help

1. Check examples: `pkg/testing/playwright/example/`
2. Read framework docs: `pkg/testing/playwright/README.md`
3. Review test files: `pkg/runtime/ui/*_test.go`
4. Run with verbose: `PLAYWRIGHT_VERBOSE=1`
5. Watch in browser: `PLAYWRIGHT_HEADED=1`
