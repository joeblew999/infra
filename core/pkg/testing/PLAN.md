# Testing Package Redesign Plan

## Goal
Create testing utilities aligned with Core UI structure (web/ and tui/), maximizing code reuse and providing consistent testing experience.

## Core UI Analysis

### pkg/runtime/ui/web/
```go
// web/server.go
func Run(ctx context.Context, listener net.Listener, out io.Writer, opts Options) error

type Options struct {
    Page  string
    Store *live.Store  // Optional: for live updates
}
```

**Features:**
- HTTP server serving HTML
- Uses `render.ViewModel` for data
- Static mode: `LoadTestSnapshot()`
- Live mode: `live.Store` with SSE updates
- Actions: start/stop/restart processes
- Datastar for reactivity

### pkg/runtime/ui/tui/
```go
// tui/run.go
func Run(ctx context.Context, out io.Writer, page string, store *live.Store) error
```

**Features:**
- Three modes: once, streaming, interactive
- Uses same `render.ViewModel` as web
- Static mode: `LoadTestSnapshot()`
- Live mode: `live.Store` with redraws
- Interactive: ultraviolet keyboard input
- ANSI terminal rendering

### Shared Components
Both web and tui use:
- `runtimeui.LoadTestSnapshot()` - test data
- `render.ViewModel` - data model
- `live.Store` - live updates
- Templates (web/ and tui/ versions)

## Testing Structure (Mirrors Core UI)

```
pkg/testing/
├── web/              ← package web (mirrors pkg/runtime/ui/web)
│   ├── config.go     - WebConfig struct
│   ├── runner.go     - Run(ctx, cfg) function
│   └── playwright.go - Playwright implementation details
│
├── tui/              ← package tui (mirrors pkg/runtime/ui/tui)
│   ├── config.go     - TUIConfig struct (parallel to web/config.go)
│   ├── runner.go     - Run(ctx, cfg) function (parallel to web/runner.go)
│   └── terminal.go   - Terminal capture implementation
│
├── fixtures/         ← package fixtures (shared test utilities)
│   ├── data.go       - Expected test data (services, metrics)
│   └── assertions.go - Common assertions (text contains, etc)
│
└── example/          ← Example tests using REAL Core UI
    ├── web_test.go   - Tests pkg/runtime/ui/web
    └── tui_test.go   - Tests pkg/runtime/ui/tui
```

## Naming Rules (CRITICAL)

**MUST follow Core UI naming exactly:**
- `pkg/testing/web/` uses `package web` (NOT webtest, playwright, guitest)
- `pkg/testing/tui/` uses `package tui` (NOT tuitest, termtest)
- File names mirror where possible (config.go, runner.go)

**NO creative names. Boring is good.**

## What Each Package Does

### web/ (Testing Web UI)

**Purpose:** Test `pkg/runtime/ui/web` using Playwright

**API:**
```go
package web

type Config struct {
    TestsDir    string        // Playwright test directory
    CoreRoot    string        // Path to core for server startup
    ServerAddr  string        // e.g., "127.0.0.1:3400"
    Timeout     time.Duration
    Headed      bool          // Show browser
}

type Result struct {
    Duration time.Duration
    Passed   bool
    Output   string
}

func Run(ctx context.Context, cfg Config) (*Result, error)
```

**Implementation:**
1. Start `pkg/runtime/ui/web.Run()` with test snapshot
2. Wait for HTTP ready
3. Execute Playwright tests via bun
4. Return results

**Files:**
- `config.go` - Config struct
- `runner.go` - Run() function, server startup
- `playwright.go` - Playwright execution details

### tui/ (Testing TUI)

**Purpose:** Test `pkg/runtime/ui/tui` by capturing output

**API:**
```go
package tui

type Config struct {
    CoreRoot string        // Path to core for TUI startup
    Page     string        // Which page to render
    Mode     string        // "once", "streaming", "interactive"
    Timeout  time.Duration
}

type Result struct {
    Duration time.Duration
    Passed   bool
    Output   string        // Captured terminal output
}

func Run(ctx context.Context, cfg Config) (*Result, error)
```

**Implementation:**
1. Call `pkg/runtime/ui/tui.Run()` with captured writer
2. Capture terminal output (ANSI and all)
3. Validate using fixtures assertions
4. Return results

**Files:**
- `config.go` - Config struct (parallel to web/config.go)
- `runner.go` - Run() function (parallel to web/runner.go)
- `terminal.go` - Output capture, ANSI parsing

### fixtures/ (Shared Test Utilities)

**Purpose:** Common test data and assertions (NO MOCKS)

**API:**
```go
package fixtures

// Expected test data
func ExpectedServices() []string          // ["nats", "pocketbase", "caddy"]
func ExpectedMetrics() []string           // ["CPU", "Memory", ...]

// Common assertions (work on any string output)
func AssertContains(output string, expected []string) error
func AssertServiceCount(output string, count int) error

// Test data (what LoadTestSnapshot() returns)
func TestServices() []string
func TestMetrics() map[string]float64
```

**Files:**
- `data.go` - Test data expectations
- `assertions.go` - Common validation functions

### example/ (Example Tests)

**Purpose:** Show how to test REAL Core UI (not mocks)

**Files:**
```go
// web_test.go
func TestCoreUIWeb(t *testing.T) {
    cfg := web.Config{
        TestsDir:   "playwright-tests",
        CoreRoot:   "../../..",
        ServerAddr: "127.0.0.1:3400",
    }

    result, err := web.Run(context.Background(), cfg)
    if err != nil {
        t.Fatal(err)
    }
}

// tui_test.go
func TestCoreUITUI(t *testing.T) {
    cfg := tui.Config{
        CoreRoot: "../../..",
        Mode:     "once",
    }

    result, err := tui.Run(context.Background(), cfg)
    if err != nil {
        t.Fatal(err)
    }

    // Use shared assertions
    if err := fixtures.AssertContains(result.Output, fixtures.ExpectedServices()); err != nil {
        t.Fatal(err)
    }
}
```

## API Alignment

Both web and tui follow same pattern:

```go
// Similar Config structure
type Config struct { ... }

// Same Run signature
func Run(ctx context.Context, cfg Config) (*Result, error)

// Same Result structure
type Result struct {
    Duration time.Duration
    Passed   bool
    Output   string
}
```

**Differences are implementation details, not API shape.**

## Implementation Steps (Always Runnable!)

**RULE: After each step, you MUST be able to run something and see it work.**

### Step 1: Create fixtures/ - Minimal Working Functions

**Create:** `pkg/testing/fixtures/data.go`

```go
package fixtures

// Expected test data - what we look for in outputs
func ExpectedServices() []string {
	return []string{"nats", "pocketbase", "caddy"}
}

func ExpectedMetrics() []string {
	return []string{"CPU", "Memory", "Disk"}
}
```

**RUN IT:**
```bash
cd /Users/apple/workspace/go/src/github.com/joeblew999/infra/core

# Must build without errors
go build ./pkg/testing/fixtures

# Run simple test
go test -v ./pkg/testing/fixtures -run=Example
```

**Create:** `pkg/testing/fixtures/data_test.go`

```go
package fixtures_test

import (
	"testing"
	"github.com/joeblew999/infra/core/pkg/testing/fixtures"
)

func TestExpectedServices(t *testing.T) {
	services := fixtures.ExpectedServices()
	if len(services) != 3 {
		t.Fatalf("expected 3 services, got %d", len(services))
	}
	t.Logf("✅ Expected services: %v", services)
}

func ExampleExpectedServices() {
	services := fixtures.ExpectedServices()
	for _, svc := range services {
		println(svc)
	}
	// Output:
	// nats
	// pocketbase
	// caddy
}
```

**VERIFY:** See output immediately:
```bash
go test -v ./pkg/testing/fixtures -run=TestExpectedServices
# You should see: ✅ Expected services: [nats pocketbase caddy]
```

---

### Step 2: Add assertions/ - Test Immediately

**Create:** `pkg/testing/fixtures/assertions.go`

```go
package fixtures

import (
	"fmt"
	"strings"
)

// AssertContains checks if output contains all expected strings
func AssertContains(output string, expected []string) error {
	var missing []string
	for _, exp := range expected {
		if !strings.Contains(output, exp) {
			missing = append(missing, exp)
		}
	}
	if len(missing) > 0 {
		return fmt.Errorf("output missing: %v", missing)
	}
	return nil
}
```

**RUN IT:** `pkg/testing/fixtures/assertions_test.go`

```go
package fixtures_test

import (
	"testing"
	"github.com/joeblew999/infra/core/pkg/testing/fixtures"
)

func TestAssertContains_Success(t *testing.T) {
	output := "Services: nats, pocketbase, caddy"
	err := fixtures.AssertContains(output, fixtures.ExpectedServices())
	if err != nil {
		t.Fatal(err)
	}
	t.Log("✅ All services found in output")
}

func TestAssertContains_Missing(t *testing.T) {
	output := "Services: nats, pocketbase"  // missing caddy
	err := fixtures.AssertContains(output, fixtures.ExpectedServices())
	if err == nil {
		t.Fatal("expected error for missing service")
	}
	t.Logf("✅ Correctly detected missing: %v", err)
}
```

**VERIFY:**
```bash
go test -v ./pkg/testing/fixtures -run=TestAssertContains
# Should see both tests pass with ✅ messages
```

---

### Step 3: Create tui/ - Simplest Possible Runner

**Why TUI first?** Web requires Playwright setup. TUI just captures output - simpler!

**Create:** `pkg/testing/tui/config.go`

```go
package tui

import "time"

type Config struct {
	Page    string        // Which page to render
	Timeout time.Duration // Max runtime
}

func DefaultConfig() Config {
	return Config{
		Page:    "index",
		Timeout: 5 * time.Second,
	}
}
```

**Create:** `pkg/testing/tui/result.go`

```go
package tui

import "time"

type Result struct {
	Duration time.Duration
	Output   string  // Captured terminal output
	Err      error
}
```

**RUN IT:** `pkg/testing/tui/config_test.go`

```go
package tui_test

import (
	"testing"
	"github.com/joeblew999/infra/core/pkg/testing/tui"
)

func TestDefaultConfig(t *testing.T) {
	cfg := tui.DefaultConfig()
	t.Logf("✅ Default config: page=%s timeout=%v", cfg.Page, cfg.Timeout)
}
```

**VERIFY:**
```bash
go build ./pkg/testing/tui
go test -v ./pkg/testing/tui
# Should see: ✅ Default config: page=index timeout=5s
```

---

### Step 4: TUI Runner - Call REAL pkg/runtime/ui/tui

**Create:** `pkg/testing/tui/runner.go`

```go
package tui

import (
	"bytes"
	"context"
	"time"

	runtimeui "github.com/joeblew999/infra/core/pkg/runtime/ui"
	"github.com/joeblew999/infra/core/pkg/runtime/ui/tui"
)

func Run(ctx context.Context, cfg Config) (*Result, error) {
	start := time.Now()

	// Create buffer to capture output
	var buf bytes.Buffer

	// Use test snapshot (no live store needed)
	if err := runtimeui.LoadTestSnapshot(); err != nil {
		return nil, err
	}

	// Run REAL TUI with captured output
	ctx, cancel := context.WithTimeout(ctx, cfg.Timeout)
	defer cancel()

	err := tui.Run(ctx, &buf, cfg.Page, nil) // nil = static mode

	return &Result{
		Duration: time.Since(start),
		Output:   buf.String(),
		Err:      err,
	}, nil
}
```

**RUN IT:** `pkg/testing/tui/runner_test.go`

```go
package tui_test

import (
	"context"
	"testing"

	"github.com/joeblew999/infra/core/pkg/testing/fixtures"
	"github.com/joeblew999/infra/core/pkg/testing/tui"
)

func TestRun_CapturesOutput(t *testing.T) {
	cfg := tui.DefaultConfig()

	result, err := tui.Run(context.Background(), cfg)
	if err != nil {
		t.Fatal(err)
	}

	t.Logf("✅ TUI ran in %v", result.Duration)
	t.Logf("📝 Output length: %d bytes", len(result.Output))

	// Verify we got SOMETHING
	if len(result.Output) == 0 {
		t.Fatal("expected output, got empty")
	}
}

func TestRun_ContainsServices(t *testing.T) {
	cfg := tui.DefaultConfig()

	result, err := tui.Run(context.Background(), cfg)
	if err != nil {
		t.Fatal(err)
	}

	// Use fixtures assertion!
	if err := fixtures.AssertContains(result.Output, fixtures.ExpectedServices()); err != nil {
		t.Logf("Output preview:\n%s", result.Output[:500])
		t.Fatal(err)
	}

	t.Log("✅ All expected services found in TUI output")
}
```

**VERIFY - SEE IT WORK:**
```bash
# Run the tests and see REAL output
go test -v ./pkg/testing/tui -run=TestRun

# You should see:
# ✅ TUI ran in 123ms
# 📝 Output length: 2048 bytes
# ✅ All expected services found in TUI output
```

---

### Step 5: Create web/ - Using Existing playwright/

**Reuse existing code!** Don't reinvent the wheel.

**Create:** `pkg/testing/web/config.go`

```go
package web

import "time"

type Config struct {
	TestsDir   string        // Playwright tests directory
	ServerAddr string        // e.g., "127.0.0.1:3400"
	Timeout    time.Duration
	Headed     bool          // Show browser
}

func DefaultConfig() Config {
	return Config{
		TestsDir:   "tests",
		ServerAddr: "127.0.0.1:3400",
		Timeout:    30 * time.Second,
		Headed:     false,
	}
}
```

**Create:** `pkg/testing/web/result.go`

```go
package web

import "time"

type Result struct {
	Duration time.Duration
	Passed   bool
	Output   string
}
```

**Create:** `pkg/testing/web/runner.go` - delegate to existing playwright package

```go
package web

import (
	"context"
	"fmt"
	"net"
	"time"

	runtimeui "github.com/joeblew999/infra/core/pkg/runtime/ui"
	"github.com/joeblew999/infra/core/pkg/runtime/ui/web"
	"github.com/joeblew999/infra/core/pkg/testing/playwright"
)

func Run(ctx context.Context, cfg Config) (*Result, error) {
	start := time.Now()

	// Start REAL web UI server
	listener, err := net.Listen("tcp", cfg.ServerAddr)
	if err != nil {
		return nil, fmt.Errorf("listen: %w", err)
	}
	defer listener.Close()

	// Load test snapshot
	if err := runtimeui.LoadTestSnapshot(); err != nil {
		return nil, err
	}

	// Start server in background
	serverCtx, cancel := context.WithCancel(ctx)
	defer cancel()

	go web.Run(serverCtx, listener, nil, web.Options{Page: "index"})

	// Wait for server ready
	time.Sleep(500 * time.Millisecond)

	// Run Playwright tests using existing package
	pwConfig := playwright.Config{
		TestsDir: cfg.TestsDir,
		BaseURL:  "http://" + cfg.ServerAddr,
		Headed:   cfg.Headed,
	}

	pwResult, err := playwright.Run(ctx, pwConfig)
	if err != nil {
		return nil, err
	}

	return &Result{
		Duration: time.Since(start),
		Passed:   pwResult.Passed,
		Output:   pwResult.Output,
	}, nil
}
```

**RUN IT:** First create a minimal Playwright test in `pkg/testing/web/testdata/basic.spec.ts`

```typescript
import { test, expect } from '@playwright/test';

test('homepage loads', async ({ page }) => {
  await page.goto('/');
  await expect(page).toHaveTitle(/Process/);
});
```

**Test file:** `pkg/testing/web/runner_test.go`

```go
package web_test

import (
	"context"
	"testing"

	"github.com/joeblew999/infra/core/pkg/testing/web"
)

func TestRun_BasicServer(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping integration test")
	}

	cfg := web.DefaultConfig()
	cfg.TestsDir = "testdata"

	result, err := web.Run(context.Background(), cfg)
	if err != nil {
		t.Fatal(err)
	}

	t.Logf("✅ Web server tested in %v", result.Duration)
	t.Logf("📊 Tests passed: %v", result.Passed)

	if !result.Passed {
		t.Fatalf("Playwright tests failed:\n%s", result.Output)
	}
}
```

**VERIFY:**
```bash
go test -v ./pkg/testing/web -run=TestRun
# Should see browser tests run and pass
```

---

### Step 6: Create example/ - Show Complete Usage

**Create:** `pkg/testing/example/tui_test.go`

```go
package example_test

import (
	"context"
	"testing"

	"github.com/joeblew999/infra/core/pkg/testing/fixtures"
	"github.com/joeblew999/infra/core/pkg/testing/tui"
)

func TestCoreUI_TUI_Index(t *testing.T) {
	cfg := tui.DefaultConfig()
	cfg.Page = "index"

	result, err := tui.Run(context.Background(), cfg)
	if err != nil {
		t.Fatal(err)
	}

	// Test using shared fixtures
	if err := fixtures.AssertContains(result.Output, fixtures.ExpectedServices()); err != nil {
		t.Fatal(err)
	}

	t.Logf("✅ TUI index page shows all services")
}
```

**RUN IT:**
```bash
go test -v ./pkg/testing/example -run=TUI
# Should see complete TUI test pass
```

---

### Step 7: Add Makefile for Convenience

**Create:** `pkg/testing/Makefile`

```makefile
.PHONY: test test-fixtures test-tui test-web test-example help

help:
	@echo "Testing package commands:"
	@echo "  make test          - Run all tests"
	@echo "  make test-fixtures - Test shared fixtures"
	@echo "  make test-tui      - Test TUI runner"
	@echo "  make test-web      - Test web runner"
	@echo "  make test-example  - Test example usage"

test: test-fixtures test-tui test-web test-example

test-fixtures:
	@echo "🧪 Testing fixtures..."
	cd ../.. && go test -v ./pkg/testing/fixtures/...

test-tui:
	@echo "🖥️  Testing TUI runner..."
	cd ../.. && go test -v ./pkg/testing/tui/...

test-web:
	@echo "🌐 Testing web runner..."
	cd ../.. && go test -v ./pkg/testing/web/...

test-example:
	@echo "📚 Testing examples..."
	cd ../.. && go test -v ./pkg/testing/example/...
```

**RUN IT:**
```bash
cd pkg/testing
make help
make test-fixtures
make test-tui
# etc.
```

---

## Running Summary

**At ANY point, you can run:**

```bash
# From core/ directory
cd /Users/apple/workspace/go/src/github.com/joeblew999/infra/core

# Test just fixtures
go test -v ./pkg/testing/fixtures

# Test just TUI
go test -v ./pkg/testing/tui

# Test just web
go test -v ./pkg/testing/web

# Test examples
go test -v ./pkg/testing/example

# Test everything
go test -v ./pkg/testing/...

# Or use Makefile
cd pkg/testing
make test
```

**Every step produces VISIBLE results you can see immediately.**

---

## Visual Verification - How to SEE It Working

**You want to see visual output at each step? Here's how:**

### Step 1-2: Fixtures - See Test Output

```bash
cd /Users/apple/workspace/go/src/github.com/joeblew999/infra/core

# Run tests with verbose output
go test -v ./pkg/testing/fixtures

# You'll see in your terminal:
# === RUN   TestExpectedServices
#     data_test.go:10: ✅ Expected services: [nats pocketbase caddy]
# --- PASS: TestExpectedServices (0.00s)
# === RUN   TestAssertContains_Success
#     assertions_test.go:11: ✅ All services found in output
# --- PASS: TestAssertContains_Success (0.00s)
```

**Visual proof:** Green PASS messages and checkmarks in terminal

---

### Step 3-4: TUI - See Terminal Output

```bash
go test -v ./pkg/testing/tui -run=TestRun_CapturesOutput

# You'll see:
# === RUN   TestRun_CapturesOutput
#     runner_test.go:14: ✅ TUI ran in 45ms
#     runner_test.go:15: 📝 Output length: 2048 bytes
# --- PASS: TestRun_CapturesOutput (0.05s)
```

**Want to SEE the actual TUI output?** Add this test:

```go
func TestRun_ShowOutput(t *testing.T) {
	cfg := tui.DefaultConfig()
	result, err := tui.Run(context.Background(), cfg)
	if err != nil {
		t.Fatal(err)
	}

	// Print first 1000 chars to terminal
	t.Logf("TUI Output:\n%s", result.Output[:min(1000, len(result.Output))])
}
```

Run it:
```bash
go test -v ./pkg/testing/tui -run=ShowOutput
```

**You'll see the ACTUAL TUI rendering in your terminal!** ANSI colors and all.

---

### Step 5: Web - See Browser Tests

```bash
# Run with headed mode to SEE the browser
go test -v ./pkg/testing/web -run=TestRun
```

**Want to watch the browser?** Modify the test temporarily:

```go
func TestRun_Headed(t *testing.T) {
	cfg := web.DefaultConfig()
	cfg.Headed = true  // ← Shows the browser!
	cfg.TestsDir = "testdata"

	result, err := web.Run(context.Background(), cfg)
	if err != nil {
		t.Fatal(err)
	}

	t.Logf("✅ Watched browser tests pass!")
}
```

Run it:
```bash
go test -v ./pkg/testing/web -run=Headed
```

**You'll see:**
1. Browser window opens
2. Navigates to localhost:3400
3. Runs tests visually
4. Closes when done

**Even better - use Playwright UI mode:**

```bash
cd pkg/testing/web/testdata
bunx playwright test --ui
```

**Opens interactive UI showing:**
- Test execution timeline
- Screenshots at each step
- Network requests
- Console logs
- Click to replay tests

---

### Visual Debugging Tools

**1. Print TUI output directly:**

```bash
# Run the TUI command directly to see output
go run . ui tui --page index --mode once

# Pipe to file to inspect
go run . ui tui --page index --mode once > tui_output.txt
cat tui_output.txt
```

**2. Run web server and browse manually:**

```bash
# Start web server
go run . ui web --port 3400

# Open in browser
open http://localhost:3400

# You see the actual UI!
```

**3. Watch Playwright tests with UI:**

```bash
cd pkg/testing/web/testdata
bunx playwright test --ui  # Interactive UI
bunx playwright test --headed  # Watch browser
bunx playwright test --debug  # Step through tests
```

**4. Capture screenshots in tests:**

Add to your Playwright tests:
```typescript
test('visual test', async ({ page }) => {
  await page.goto('/');
  await page.screenshot({ path: 'screenshots/homepage.png' });
  // Open screenshots/ folder to see images!
});
```

---

### Progressive Visual Feedback

**At each implementation step, you can:**

| Step | What You See | How to See It |
|------|-------------|---------------|
| 1. Fixtures | Test output with ✅ | `go test -v ./pkg/testing/fixtures` |
| 2. Assertions | Pass/fail with details | `go test -v ./pkg/testing/fixtures` |
| 3. TUI Config | Config values printed | `go test -v ./pkg/testing/tui` |
| 4. TUI Runner | Actual terminal output | Add `t.Logf()` with output preview |
| 5. Web Runner | Browser window opens | Use `cfg.Headed = true` |
| 6. Examples | Complete flow | `go test -v ./pkg/testing/example` |

---

### Quick Visual Test Script

Create `pkg/testing/visual_test.sh`:

```bash
#!/bin/bash
set -e

echo "🧪 Testing Fixtures..."
go test -v ./pkg/testing/fixtures | grep "✅"

echo ""
echo "🖥️  Testing TUI..."
go test -v ./pkg/testing/tui -run=CapturesOutput | grep "✅"

echo ""
echo "🌐 Testing Web (showing browser)..."
# Temporarily modify test to use Headed=true
go test -v ./pkg/testing/web -run=BasicServer

echo ""
echo "📊 All visual tests passed!"
```

Run it:
```bash
cd pkg/testing
chmod +x visual_test.sh
./visual_test.sh
```

**You see checkmarks and status messages fly by!**

---

### The "Show Me" Command

Add to your tests:

```go
// In pkg/testing/tui/demo_test.go
func TestDemo_ShowTUIOutput(t *testing.T) {
	cfg := DefaultConfig()
	result, _ := Run(context.Background(), cfg)

	// Show first 50 lines
	lines := strings.Split(result.Output, "\n")
	for i, line := range lines[:min(50, len(lines))] {
		fmt.Printf("%3d | %s\n", i+1, line)
	}
}
```

```bash
go test -v ./pkg/testing/tui -run=Demo
# Scroll through and SEE the actual output!
```

---

### Summary: CLI Wraps Everything

**You should NEVER type `go test -v ./pkg/testing/...` - the CLI does that.**

**Simple commands you'll use:**

```bash
# Test everything
go run . test

# Test specific component
go run . test tui
go run . test web
go run . test fixtures

# Visual mode - show browser
go run . test web --headed

# Show TUI output
go run . test tui --show-output

# Run examples
go run . test examples
```

**Behind the scenes, CLI calls:**
- `pkg/testing/tui.Run()` for TUI tests
- `pkg/testing/web.Run()` for web tests
- Shows progress, captures output, displays results

**You just type simple commands, CLI handles the complexity.**

---

### CLI Will Provide

**Once implemented, you'll have:**

```bash
# Run all tests with visual feedback
go run . test
# Output:
# 🧪 Testing fixtures... ✅ (4 tests passed)
# 🖥️  Testing TUI...      ✅ (3 tests passed)
# 🌐 Testing web...       ✅ (3 tests passed)
# 📚 Testing examples...  ✅ (2 tests passed)
#
# ✅ All 12 tests passed in 5.2s

# Test and watch browser
go run . test web --headed
# Output:
# 🌐 Starting web server on localhost:3400...
# 🎭 Opening browser...
# [Browser window appears]
# ✅ All browser tests passed

# See TUI output directly
go run . test tui --show-output
# Output:
# [Actual TUI rendering with ANSI colors displayed]

# Debug mode - verbose output
go run . test --debug
# Shows all go test output, timings, details
```

**The Makefile is just a backup - CLI is the primary interface.**

---

## Critical Rules

1. ✅ **One file at a time** - Build, test, commit
2. ✅ **Verify each step** - Must build and work before next step
3. ✅ **Keep web/ and tui/ parallel** - Same file names, similar APIs
4. ✅ **Start minimal** - Add features incrementally
5. ✅ **Test with REAL Core UI** - No mocks ever
6. ✅ **Only change pkg/testing/** - Never touch pkg/runtime/ui/

## What NOT to Do

- ❌ Don't create all files at once
- ❌ Don't invent new names (stick to web, tui, fixtures)
- ❌ Don't add features before basics work
- ❌ Don't mock Core UI (test the real thing)
- ❌ Don't touch pkg/runtime/ui/ (only import it)
- ❌ Don't over-abstract before discovering what's needed
- ❌ Don't make complex Makefiles

## Current State

```
pkg/testing/
├── playwright/  ← Has good stuff but only for web
└── webgui/      ← HTTP client utilities
```

**Questions:**
1. Keep playwright/ and refactor? Or start fresh?
2. Reuse playwright/ code in new web/ package?

## Success Criteria

1. ✅ `pkg/testing/web/` and `pkg/testing/tui/` have parallel structure
2. ✅ Both use same `fixtures/` for assertions
3. ✅ Example tests show testing REAL Core UI
4. ✅ Simple Makefile with working targets
5. ✅ Documentation is minimal and accurate
6. ✅ Easy to add new features to both web and tui

## Phased Implementation Plan

**Each phase is COMPLETE and RUNNABLE before moving to the next.**

---

### PHASE 1: Fixtures Foundation (30 minutes)
**Goal:** Create shared test data and assertions that work independently

**Deliverables:**
```
pkg/testing/fixtures/
├── data.go          - ExpectedServices(), ExpectedMetrics()
├── data_test.go     - Tests for data functions
├── assertions.go    - AssertContains()
└── assertions_test.go - Tests for assertions
```

**Success Criteria:**
```bash
go test -v ./pkg/testing/fixtures
# All tests pass ✅
# Can import and use in other packages
```

**What You'll See:**
- Test output showing expected services: [nats, pocketbase, caddy]
- Assertion tests passing/failing correctly

**Files Created:** 4 files
**Tests Added:** 4 tests
**Time Estimate:** 30 minutes

---

### PHASE 2: TUI Testing Package (45 minutes)
**Goal:** Test pkg/runtime/ui/tui by capturing output

**Deliverables:**
```
pkg/testing/tui/
├── config.go       - Config struct, DefaultConfig()
├── config_test.go  - Test config creation
├── result.go       - Result struct
├── runner.go       - Run() function calling REAL tui.Run()
└── runner_test.go  - Tests that capture and verify TUI output
```

**Success Criteria:**
```bash
go test -v ./pkg/testing/tui
# TestRun_CapturesOutput passes
# TestRun_ContainsServices passes
# Can see actual TUI output in logs
```

**What You'll See:**
- TUI rendering captured to buffer
- Fixture assertions validating service names appear
- Actual terminal output (with ANSI codes) in test logs

**Files Created:** 5 files
**Tests Added:** 3 tests
**Time Estimate:** 45 minutes
**Dependencies:** Phase 1 (fixtures)

---

### PHASE 3: Web Testing Package (60 minutes)
**Goal:** Test pkg/runtime/ui/web using Playwright

**Deliverables:**
```
pkg/testing/web/
├── config.go           - Config struct, DefaultConfig()
├── config_test.go      - Test config creation
├── result.go           - Result struct
├── runner.go           - Run() calls web.Run() + playwright.Run()
├── runner_test.go      - Integration tests
└── testdata/
    └── basic.spec.ts   - Minimal Playwright test
```

**Success Criteria:**
```bash
go test -v ./pkg/testing/web
# Web server starts on localhost:3400
# Playwright tests execute
# Browser tests pass
```

**What You'll See:**
- HTTP server starting
- Playwright running (headless or headed)
- Browser navigation to localhost:3400
- Tests passing/failing in browser

**Files Created:** 6 files (5 Go + 1 TypeScript)
**Tests Added:** 2 Go tests, 1 Playwright test
**Time Estimate:** 60 minutes
**Dependencies:** Phase 1 (fixtures), existing pkg/testing/playwright/

---

### PHASE 4: Example Integration Tests (30 minutes)
**Goal:** Show complete usage testing REAL Core UI

**Deliverables:**
```
pkg/testing/example/
├── tui_test.go  - Test TUI index page
├── web_test.go  - Test web UI homepage
└── README.md    - How to run examples
```

**Success Criteria:**
```bash
go test -v ./pkg/testing/example
# Both TUI and web tests pass
# Examples show how to use testing packages
```

**What You'll See:**
- Complete flow: start UI → capture/test → validate
- Both UIs tested end-to-end
- Clear example code for future tests

**Files Created:** 3 files
**Tests Added:** 2 example tests
**Time Estimate:** 30 minutes
**Dependencies:** Phase 2 (tui), Phase 3 (web)

---

### PHASE 5: CLI Integration (45 minutes)
**Goal:** Add `go run . test` command that wraps everything

**Deliverables:**
```
cmd/
└── test.go              - CLI command for testing

pkg/testing/
├── runner.go            - Orchestrates all test runners
├── result.go            - Unified result reporting
├── Makefile             - Backup commands
└── README.md            - Documentation
```

**Success Criteria:**
```bash
# Simple CLI commands work
go run . test                    # Runs all tests
go run . test tui                # Runs TUI tests
go run . test web                # Runs web tests
go run . test web --headed       # Shows browser
go run . test tui --show-output  # Shows TUI output

# Makefile backup still works
cd pkg/testing && make test
```

**What You'll See:**
```bash
$ go run . test
🧪 Testing fixtures... ✅ (4 tests passed in 0.1s)
🖥️  Testing TUI...      ✅ (3 tests passed in 0.5s)
🌐 Testing web...       ✅ (3 tests passed in 2.5s)
📚 Testing examples...  ✅ (2 tests passed in 1.0s)

✅ All 12 tests passed in 4.1s
```

**Files Created:** 4 files (1 CLI + 3 pkg/testing)
**Tests Added:** 0 (tooling only)
**Time Estimate:** 45 minutes (updated from 20)
**Dependencies:** All previous phases

---

## Phase Summary

| Phase | Duration | Files | Tests | Runnable? | Depends On |
|-------|----------|-------|-------|-----------|------------|
| 1. Fixtures | 30 min | 4 | 4 | ✅ Yes | None |
| 2. TUI | 45 min | 5 | 3 | ✅ Yes | Phase 1 |
| 3. Web | 60 min | 6 | 3 | ✅ Yes | Phase 1 |
| 4. Examples | 30 min | 3 | 2 | ✅ Yes | Phase 2, 3 |
| 5. CLI Integration | 45 min | 4 | 0 | ✅ Yes | All |
| **TOTAL** | **210 min** | **22** | **12** | | **(~3.5 hours)** |

---

## Implementation Schedule

### Session 1 (1 hour)
- **Phase 1: Fixtures** (30 min)
  - Create data.go with test data
  - Create assertions.go
  - Write tests for both
  - ✅ **Checkpoint:** `go test -v ./pkg/testing/fixtures` passes

- **Phase 2: TUI - Part 1** (30 min)
  - Create config.go and result.go
  - Create basic runner.go
  - ✅ **Checkpoint:** `go build ./pkg/testing/tui` succeeds

### Session 2 (1 hour)
- **Phase 2: TUI - Part 2** (30 min)
  - Complete runner.go with real TUI integration
  - Write runner_test.go
  - ✅ **Checkpoint:** `go test -v ./pkg/testing/tui` passes

- **Phase 3: Web - Part 1** (30 min)
  - Create config.go and result.go
  - Create basic runner.go structure
  - ✅ **Checkpoint:** `go build ./pkg/testing/web` succeeds

### Session 3 (1 hour)
- **Phase 3: Web - Part 2** (30 min)
  - Complete runner.go with web server + Playwright
  - Create testdata/basic.spec.ts
  - Write runner_test.go
  - ✅ **Checkpoint:** `go test -v ./pkg/testing/web` passes

- **Phase 4: Examples** (30 min)
  - Create example/tui_test.go
  - Create example/web_test.go
  - Write README.md
  - ✅ **Checkpoint:** `go test -v ./pkg/testing/example` passes

### Session 4 (45 minutes)
- **Phase 5: CLI Integration** (45 min)
  - Create cmd/test.go with CLI command
  - Create pkg/testing/runner.go orchestration
  - Create pkg/testing/result.go reporting
  - Create Makefile as backup
  - Update pkg/testing/README.md
  - ✅ **Checkpoint:** `go run . test` works and shows all tests passing

---

## Daily Checkpoints

**End of Each Session:**
```bash
# What works so far?
go test -v ./pkg/testing/...

# What can I see?
make help  # (once Makefile exists)

# What's left?
cat pkg/testing/TODO.md
```

---

## Verification Commands Per Phase

### After Phase 1:
```bash
go test -v ./pkg/testing/fixtures
# See: ✅ 4 tests passing
```

### After Phase 2:
```bash
go test -v ./pkg/testing/fixtures
go test -v ./pkg/testing/tui
# See: ✅ 7 tests passing total
# See: TUI output captured and validated
```

### After Phase 3:
```bash
go test -v ./pkg/testing/fixtures
go test -v ./pkg/testing/tui
go test -v ./pkg/testing/web
# See: ✅ 10 tests passing total
# See: Browser automation working
```

### After Phase 4:
```bash
go test -v ./pkg/testing/...
# See: ✅ 12 tests passing total
# See: Complete examples working
```

### After Phase 5:
```bash
cd pkg/testing
make test
./visual_test.sh
# See: ✅ All tests passing
# See: Clean output with progress indicators
```

---

## What Gets Done When

**Today (Session 1):**
- Fixtures package (complete)
- TUI package (structure)
- **You can run:** `go test -v ./pkg/testing/fixtures`

**Tomorrow (Session 2):**
- TUI package (complete)
- Web package (structure)
- **You can run:** `go test -v ./pkg/testing/tui`

**Day 3 (Session 3):**
- Web package (complete)
- Examples (complete)
- **You can run:** `go test -v ./pkg/testing/web` and `go test -v ./pkg/testing/example`

**Day 4 (Session 4):**
- CLI integration (complete)
- **You can run:** `go run . test` - Clean CLI wraps everything!

---

## Risk Mitigation

**Each phase can fail independently:**

| Risk | Mitigation |
|------|------------|
| TUI test fails | Fixtures still work, web can continue |
| Web/Playwright issues | TUI tests still work independently |
| Example tests fail | Core packages still functional |
| Tooling breaks | Tests still runnable via `go test` |

**Phases are isolated - failures don't cascade.**

---

## Success Definition

**Phase 1 Success:** Fixtures package exists, tests pass, can be imported
**Phase 2 Success:** Can capture TUI output and validate content
**Phase 3 Success:** Can start web server and run Playwright tests
**Phase 4 Success:** Examples demonstrate complete usage
**Phase 5 Success:** CLI provides `go run . test` command with clean output

**Overall Success:**
```bash
# Simple command runs everything
go run . test

# Output:
# 🧪 Testing fixtures... ✅ (4 tests passed in 0.1s)
# 🖥️  Testing TUI...      ✅ (3 tests passed in 0.5s)
# 🌐 Testing web...       ✅ (3 tests passed in 2.5s)
# 📚 Testing examples...  ✅ (2 tests passed in 1.0s)
#
# ✅ All 12 tests passed in 4.1s
```

---

## Next Steps

**READY TO START?**

Begin with **Phase 1 (Fixtures)** - will take ~30 minutes:
1. Create `pkg/testing/fixtures/data.go`
2. Create `pkg/testing/fixtures/data_test.go`
3. Create `pkg/testing/fixtures/assertions.go`
4. Create `pkg/testing/fixtures/assertions_test.go`
5. Run: `go test -v ./pkg/testing/fixtures`
6. See: ✅ All tests pass

**Say "start phase 1" when ready to begin implementation.**
