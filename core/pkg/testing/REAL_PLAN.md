# REAL Testing Plan - Based on Actual Code

**Last fucked up because:** Made assumptions without reading code
**This time:** Start from OUTSIDE-IN, based on what ACTUALLY exists

---

## What ACTUALLY Exists Right Now

### 1. CLI Command Structure
**Location:** `pkg/runtime/cli/playwright.go`

**Already works:**
```bash
go run . playwright run tests/
go run . playwright init
```

**Uses:** `pkg/testing/playwright.Run(ctx, cfg)`

### 2. Playwright Package
**Location:** `pkg/testing/playwright/`

**What it has:**
- `config.go` - Full-featured config with server management, readiness checks
- `runner.go` - Actually runs Playwright via bun/node
- `server.go` - Starts/stops test servers
- `install.go` - Browser installation
- `result.go` - Test results with artifacts
- `cli.go` - CLI options adapter
- `workflow.go` - Manages test execution lifecycle
- `generator.go` - Test generation
- `example/` - Working example tests

**API that exists:**
```go
func Run(ctx context.Context, cfg Config) (*Result, error)
```

### 3. Core UI Structure
**Location:** `pkg/runtime/ui/`

**What exists:**
- `web/server.go` - `func Run(ctx, listener, out, opts) error`
- `tui/run.go` - `func Run(ctx, out, page, store) error`
- `testdata.go` - `func LoadTestSnapshot() Snapshot` - ACTUAL test data!
- `templates/` - Templates for web and tui

**Test data available:**
```go
snapshot := LoadTestSnapshot()
// Returns: Services, Metrics, Events, Tips, Navigation
// Services: [pocketbase, nats, caddy]
```

### 4. CLI Commands
**Location:** `pkg/runtime/cli/`

**What exists:**
```bash
go run . ui tui --page index     # TUI already has command!
go run . playwright run tests/   # Playwright already has command!
```

### 5. What's Missing

**No dedicated test command** that wraps TUI + Web testing like:
```bash
go run . test         # Doesn't exist
go run . test tui     # Doesn't exist
go run . test web     # Doesn't exist
```

**Current workaround:**
```bash
# You CAN manually test TUI
go run . ui tui --page index > output.txt

# You CAN manually test web + playwright
go run . playwright run tests/ --base-url http://localhost:3400
```

---

## The OUTSIDE-IN Plan

**Start from what the USER types, work backwards to implementation.**

### Phase 1: Design the CLI Interface (NO CODE YET!)

**What you WANT to type:**
```bash
# Test everything
go run . test

# Test specific UI
go run . test tui
go run . test web

# With options
go run . test web --headed
go run . test tui --show-output
```

**Questions to answer BEFORE coding:**
1. What does `go run . test` actually DO?
2. What output does it show?
3. How does it call existing `tui.Run()` and `playwright.Run()`?
4. Does it need new packages or just wire existing ones?

### Phase 2: Map to Existing Code

**For `go run . test tui`:**
```
User types → CLI command → What actually runs?

go run . test tui → pkg/runtime/cli/test.go (NEW)
                  → calls pkg/testing/tui.Run() (NEW - wraps existing)
                  → calls pkg/runtime/ui/tui.Run() (EXISTS)
                  → validates output contains expected services
                  → shows ✅ or ❌
```

**For `go run . test web`:**
```
User types → CLI command → What actually runs?

go run . test web → pkg/runtime/cli/test.go (NEW)
                  → calls pkg/testing/web.Run() (NEW - wraps existing)
                  → starts pkg/runtime/ui/web.Run() (EXISTS)
                  → calls pkg/testing/playwright.Run() (EXISTS!)
                  → shows ✅ or ❌
```

### Phase 3: What NEW Code is Actually Needed?

**Minimal new packages:**

```
pkg/testing/
├── playwright/    ← EXISTS - reuse as-is
├── webgui/        ← EXISTS - HTTP client utils
├── tui/           ← NEW - thin wrapper
│   ├── config.go
│   ├── runner.go  (calls pkg/runtime/ui/tui.Run())
│   └── result.go
├── web/           ← NEW - thin wrapper
│   ├── config.go
│   ├── runner.go  (starts web server + calls playwright.Run())
│   └── result.go
└── fixtures/      ← NEW - shared assertions
    ├── data.go
    └── assertions.go

pkg/runtime/cli/
└── test.go        ← NEW - CLI command
```

**That's it. 7 new files. Everything else EXISTS.**

---

## The REAL Implementation Steps

### Step 0: Prove It Works WITHOUT Writing Code

**Test TUI manually:**
```bash
go run . ui tui --page index | tee tui_output.txt
cat tui_output.txt | grep -E "(nats|pocketbase|caddy)"
# If you see all 3 services → TUI output is testable ✅
```

**Test Web + Playwright manually:**
```bash
# Terminal 1: Start web server
go run . ui web --port 3400

# Terminal 2: Run existing playwright tests
go run . playwright run pkg/runtime/ui/tests/
# If tests pass → Web UI is testable ✅
```

**If BOTH work → we can automate them. If not → fix THAT first.**

---

### Step 1: Create Fixtures (Shared Test Data)

**Purpose:** Know what to look for in outputs

**File:** `pkg/testing/fixtures/data.go`
```go
package fixtures

// What we expect to see in ANY UI output
func ExpectedServices() []string {
	return []string{"nats", "pocketbase", "caddy"}
}
```

**File:** `pkg/testing/fixtures/assertions.go`
```go
package fixtures

import (
	"fmt"
	"strings"
)

func AssertContains(output string, expected []string) error {
	for _, exp := range expected {
		if !strings.Contains(output, exp) {
			return fmt.Errorf("output missing: %s", exp)
		}
	}
	return nil
}
```

**Test it:**
```bash
cd pkg/testing/fixtures
cat > data_test.go <<'EOF'
package fixtures_test

import (
	"testing"
	"github.com/joeblew999/infra/core/pkg/testing/fixtures"
)

func TestAssertContains(t *testing.T) {
	output := "Services: nats, pocketbase, caddy"
	err := fixtures.AssertContains(output, fixtures.ExpectedServices())
	if err != nil {
		t.Fatal(err)
	}
}
EOF

go test -v .
# PASS → fixtures work ✅
```

---

### Step 2: Create TUI Testing Wrapper

**Purpose:** Call REAL `pkg/runtime/ui/tui.Run()`, capture output, validate

**File:** `pkg/testing/tui/runner.go`
```go
package tui

import (
	"bytes"
	"context"
	"time"

	runtimeui "github.com/joeblew999/infra/core/pkg/runtime/ui"
	"github.com/joeblew999/infra/core/pkg/runtime/ui/tui"
)

type Config struct {
	Page    string
	Timeout time.Duration
}

type Result struct {
	Output   string
	Duration time.Duration
	Error    error
}

func Run(ctx context.Context, cfg Config) *Result {
	start := time.Now()

	// Load test data (THIS EXISTS!)
	runtimeui.LoadTestSnapshot()

	// Capture output
	var buf bytes.Buffer

	// Call REAL TUI (THIS EXISTS!)
	err := tui.Run(ctx, &buf, cfg.Page, nil)

	return &Result{
		Output:   buf.String(),
		Duration: time.Since(start),
		Error:    err,
	}
}
```

**Test it:**
```go
// pkg/testing/tui/runner_test.go
func TestRun_CapturesOutput(t *testing.T) {
	result := Run(context.Background(), Config{Page: "index"})

	if result.Error != nil {
		t.Fatal(result.Error)
	}

	// Use fixtures!
	err := fixtures.AssertContains(result.Output, fixtures.ExpectedServices())
	if err != nil {
		t.Logf("Output preview:\n%s", result.Output[:500])
		t.Fatal(err)
	}

	t.Logf("✅ TUI test passed in %v", result.Duration)
}
```

**Run it:**
```bash
go test -v ./pkg/testing/tui
# If PASS → TUI testing works ✅
```

---

### Step 3: Create Web Testing Wrapper

**Purpose:** Start web server + run EXISTING playwright.Run()

**File:** `pkg/testing/web/runner.go`
```go
package web

import (
	"context"
	"net"
	"time"

	runtimeui "github.com/joeblew999/infra/core/pkg/runtime/ui"
	"github.com/joeblew999/infra/core/pkg/runtime/ui/web"
	"github.com/joeblew999/infra/core/pkg/testing/playwright"
)

type Config struct {
	TestsDir string
	Port     string
	Headed   bool
}

type Result struct {
	PlaywrightResult *playwright.Result
	Duration         time.Duration
}

func Run(ctx context.Context, cfg Config) (*Result, error) {
	start := time.Now()

	// Load test data
	runtimeui.LoadTestSnapshot()

	// Start REAL web server
	listener, _ := net.Listen("tcp", "127.0.0.1:"+cfg.Port)
	defer listener.Close()

	serverCtx, cancel := context.WithCancel(ctx)
	defer cancel()

	go web.Run(serverCtx, listener, nil, web.Options{Page: "index"})
	time.Sleep(500 * time.Millisecond) // Wait for ready

	// Run EXISTING Playwright package!
	pwCfg := playwright.DefaultConfig()
	pwCfg.SourceDir = cfg.TestsDir
	pwCfg.BaseURL = "http://127.0.0.1:" + cfg.Port
	pwCfg.Headed = cfg.Headed
	pwCfg.ServerConfig.SkipServer = true // We started it already

	pwResult, err := playwright.Run(ctx, pwCfg)

	return &Result{
		PlaywrightResult: pwResult,
		Duration:         time.Since(start),
	}, err
}
```

**Test it:**
```bash
go test -v ./pkg/testing/web
# If PASS → Web testing works ✅
```

---

### Step 4: Create CLI Command

**File:** `pkg/runtime/cli/test.go`
```go
package cli

import (
	"context"
	"fmt"

	"github.com/joeblew999/infra/core/pkg/testing/tui"
	"github.com/joeblew999/infra/core/pkg/testing/web"
	"github.com/spf13/cobra"
)

func NewTestCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "test",
		Short: "Test Core UI (TUI and Web)",
	}

	cmd.AddCommand(newTestTUICommand())
	cmd.AddCommand(newTestWebCommand())

	return cmd
}

func newTestTUICommand() *cobra.Command {
	return &cobra.Command{
		Use:   "tui",
		Short: "Test TUI rendering",
		RunE: func(cmd *cobra.Command, args []string) error {
			result := tui.Run(context.Background(), tui.Config{Page: "index"})

			if result.Error != nil {
				return result.Error
			}

			fmt.Printf("✅ TUI test passed in %v\n", result.Duration)
			return nil
		},
	}
}

func newTestWebCommand() *cobra.Command {
	headed := false

	cmd := &cobra.Command{
		Use:   "web",
		Short: "Test web UI with Playwright",
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg := web.Config{
				TestsDir: "pkg/runtime/ui/tests",
				Port:     "3400",
				Headed:   headed,
			}

			result, err := web.Run(context.Background(), cfg)
			if err != nil {
				return err
			}

			fmt.Printf("✅ Web tests passed in %v\n", result.Duration)
			return nil
		},
	}

	cmd.Flags().BoolVar(&headed, "headed", false, "Show browser")
	return cmd
}
```

**Register it:**
```go
// In pkg/runtime/cli/root.go or wherever commands are registered
rootCmd.AddCommand(NewTestCommand())
```

**Run it:**
```bash
go run . test tui
# ✅ TUI test passed in 45ms

go run . test web
# ✅ Web tests passed in 2.5s

go run . test web --headed
# [Browser window opens, you SEE the tests]
# ✅ Web tests passed in 2.5s
```

---

## Summary: What's NEW vs What EXISTS

### NEW Code (7 files):
1. `pkg/testing/fixtures/data.go`
2. `pkg/testing/fixtures/assertions.go`
3. `pkg/testing/tui/runner.go`
4. `pkg/testing/tui/config.go`
5. `pkg/testing/web/runner.go`
6. `pkg/testing/web/config.go`
7. `pkg/runtime/cli/test.go`

### EXISTING Code (REUSE):
- `pkg/testing/playwright/` - Already complete!
- `pkg/runtime/ui/tui.Run()` - Works!
- `pkg/runtime/ui/web.Run()` - Works!
- `pkg/runtime/ui.LoadTestSnapshot()` - Test data ready!

### Total Lines of NEW Code: ~300 lines

---

## Verification: Outside-In

**Before writing ANY code, verify each piece works:**

### Verify 1: TUI produces testable output
```bash
go run . ui tui --page index | grep -c "nats"
# If > 0 → testable ✅
```

### Verify 2: Web server serves pages
```bash
# Terminal 1
go run . ui web --port 3400

# Terminal 2
curl http://localhost:3400/ | grep -c "nats"
# If > 0 → testable ✅
```

### Verify 3: Playwright tests work standalone
```bash
go run . playwright run pkg/runtime/ui/tests/
# If PASS → playwright works ✅
```

**If ALL 3 verify → we just need to wrap them in a test CLI command.**

---

## Next Steps

**Say "verify step 1" and I'll:**
1. Run `go run . ui tui --page index`
2. Check if output contains service names
3. Show you the output so you can SEE it works

**Then we'll verify step 2, then step 3.**

**ONLY after all 3 verify will we write new code.**

**This is OUTSIDE-IN: Prove it works, THEN automate it.**
