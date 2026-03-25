# Playwright Testing: DatastarUI vs Core

## 🔍 Comparison Analysis

You're absolutely right - the DatastarUI package has **much less boilerplate**. Let's compare the two approaches.

---

## 📊 Side-by-Side Comparison

### DatastarUI Approach (Simpler)

**Test File**: `pkg/datastarui/sampleapp/playwright_go_test.go` (36 lines)

```go
func TestPlaywrightSuite(t *testing.T) {
    if testing.Short() {
        t.Skip("playwright suite skipped in short mode")
    }

    srcDir, _ := filepath.Abs(".")
    cfg := wf.DefaultConfig()

    ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
    defer cancel()

    if err := wf.Run(ctx, srcDir, cfg); err != nil {
        t.Fatalf("playwright suite failed: %v", err)
    }
}
```

**That's it!** Just 11 lines of actual code.

---

### Core Approach (More Verbose)

**Test File**: `core/pkg/runtime/ui/gui_test.go` (85 lines)

```go
func TestCoreGUI(t *testing.T) {
    if testing.Short() {
        t.Skip("skipping playwright tests in short mode")
    }

    testsDir, err := filepath.Abs("tests")
    if err != nil {
        t.Fatalf("failed to get tests directory: %v", err)
    }

    coreRoot, err := filepath.Abs("../../..")
    if err != nil {
        t.Fatalf("failed to get core root: %v", err)
    }

    cfg := playwright.Config{
        SourceDir: testsDir,
        BaseURL:   "http://localhost:3400",
        Workflow:  playwright.WorkflowBun,
        Timeout:   2 * time.Minute,

        ServerConfig: playwright.ServerConfig{
            Command: []string{
                "go", "run", filepath.Join(coreRoot, "cmd/core"),
                "web",
                "--test-mode",
                "--addr", "127.0.0.1:3400",
            },
            StartTimeout: 30 * time.Second,
        },

        SkipBrowserInstall: true,
        AutoInstallDeps: true,
        Browsers: []string{"chromium"},
        Verbose: os.Getenv("PLAYWRIGHT_VERBOSE") == "1",
    }

    ctx, cancel := context.WithTimeout(context.Background(), cfg.Timeout)
    defer cancel()

    result, err := playwright.Run(ctx, cfg)
    if err != nil {
        t.Logf("Playwright execution result:\n%s", result.String())
        t.Fatalf("playwright tests failed: %v", err)
    }

    t.Logf("Playwright execution result:\n%s", result.String())
    t.Log("✅ All Core GUI Playwright tests passed!")
}
```

**~40 lines of config** vs 11 lines total.

---

## 🎯 Key Differences

### 1. **Configuration Complexity**

**DatastarUI**:
```go
cfg := wf.DefaultConfig()  // Single line, all defaults
```

**Core**:
```go
cfg := playwright.Config{
    SourceDir: testsDir,
    BaseURL: "http://localhost:3400",
    Workflow: playwright.WorkflowBun,
    Timeout: 2 * time.Minute,
    ServerConfig: playwright.ServerConfig{
        Command: []string{...},  // 5+ lines
        StartTimeout: 30 * time.Second,
    },
    SkipBrowserInstall: true,
    AutoInstallDeps: true,
    Browsers: []string{"chromium"},
    Verbose: os.Getenv("PLAYWRIGHT_VERBOSE") == "1",
}
```

**Why More Complex?**
- Core uses a CLI command (`go run . web --test-mode`)
- DatastarUI builds a binary (`datastarui-sample`) and runs it
- Core has more configuration options exposed

---

### 2. **Server Management**

**DatastarUI**:
```go
// In workflow/suite.go (lines 211-240)
func startServer(ctx context.Context, sourceDir string, cfg Config) (*exec.Cmd, error) {
    // Auto-detects binary or falls back to `go run .`
    if cfg.Binary != "" && fileExists(cfg.Binary) {
        cmd = exec.CommandContext(ctx, binaryPath)
    } else {
        cmd = exec.CommandContext(ctx, "go", "run", ".")
    }
    cmd.Start()
    return cmd, nil
}
```

**Core**:
```go
// In pkg/testing/playwright/server.go (lines 30-80)
func StartServer(ctx context.Context, cfg ServerConfig) (*Server, error) {
    // More explicit control, structured lifecycle
    cmd := exec.CommandContext(ctx, cfg.Command[0], cfg.Command[1:]...)
    // ... setup stdout/stderr capture
    // ... start process
    // ... wait for readiness
    return &Server{cmd: cmd, ...}, nil
}
```

**DatastarUI is simpler** because it uses conventions.

---

### 3. **Error Reporting**

**DatastarUI**:
```go
if err := wf.Run(ctx, srcDir, cfg); err != nil {
    t.Fatalf("playwright suite failed: %v", err)
}
```

Simple pass/fail.

**Core**:
```go
result, err := playwright.Run(ctx, cfg)
if err != nil {
    t.Logf("Playwright execution result:\n%s", result.String())
    t.Fatalf("playwright tests failed: %v", err)
}
```

Structured result reporting with stage breakdown.

---

## 🤔 Why is Core More Verbose?

### 1. **More Features**
Core's Playwright package has more capabilities:
- ✅ Detailed result tracking (stage-by-stage)
- ✅ Browser caching control
- ✅ Verbose mode toggle
- ✅ CLI integration (`playwright init`)
- ✅ Test generation
- ✅ Multiple browser support

### 2. **More Flexibility**
Core's approach allows:
- Running arbitrary commands (not just binaries)
- Custom server configurations
- Fine-grained timeout control
- Result inspection

### 3. **Framework vs Library**
- **DatastarUI**: Opinionated workflow (bun/pnpm, templ, tailwind)
- **Core**: Generic Playwright wrapper (works with any Go app)

---

## 💡 What We Can Learn from DatastarUI

### 1. **Convention Over Configuration**

**DatastarUI Pattern**:
```go
func DefaultConfig() Config {
    return Config{
        Binary:   "datastarui-sample",
        BaseURL:  "http://localhost:4242",
        Workflow: WorkflowBun,
        Headed:   false,
        // Conventions baked in
    }
}
```

**Could Apply to Core**:
```go
// In pkg/testing/playwright/config.go
func DefaultGUIConfig(testDir string) Config {
    return Config{
        SourceDir: testDir,
        BaseURL:   "http://localhost:3400",
        Workflow:  WorkflowBun,
        Timeout:   2 * time.Minute,
        ServerConfig: ServerConfig{
            Command:      []string{"go", "run", ".", "web", "--test-mode"},
            StartTimeout: 30 * time.Second,
        },
        SkipBrowserInstall: true,
        AutoInstallDeps:    true,
        Browsers:           []string{"chromium"},
    }
}
```

**Simplifies Test to**:
```go
func TestCoreGUI(t *testing.T) {
    testsDir, _ := filepath.Abs("tests")
    cfg := playwright.DefaultGUIConfig(testsDir)

    ctx, cancel := context.WithTimeout(context.Background(), cfg.Timeout)
    defer cancel()

    if err := playwright.Run(ctx, cfg); err != nil {
        t.Fatalf("playwright tests failed: %v", err)
    }
}
```

**Reduced from 85 → 15 lines!**

---

### 2. **Auto-Detection**

**DatastarUI**:
```go
// Automatically finds binary or falls back to `go run .`
if cfg.Binary != "" && fileExists(cfg.Binary) {
    cmd = exec.CommandContext(ctx, binaryPath)
} else {
    cmd = exec.CommandContext(ctx, "go", "run", ".")
}
```

**Could Apply to Core**:
```go
// Auto-detect test mode flag
if isGUITest(cfg.SourceDir) {
    cfg.ServerConfig.Command = append(cfg.ServerConfig.Command, "--test-mode")
}
```

---

### 3. **Less Error Handling Noise**

**DatastarUI**:
```go
// Simple error propagation
if err := wf.Run(ctx, srcDir, cfg); err != nil {
    t.Fatalf("failed: %v", err)
}
```

**Core**:
```go
// Verbose result inspection
result, err := playwright.Run(ctx, cfg)
if err != nil {
    t.Logf("Result:\n%s", result.String())  // Extra logging
    t.Fatalf("failed: %v", err)
}
t.Logf("Result:\n%s", result.String())  // Duplicate
```

**Could Simplify**: Only log results on failure.

---

## 🎯 Refactoring Recommendations

### Option 1: Add Default Config Helper

**File**: `pkg/testing/playwright/defaults.go` (NEW)

```go
package playwright

import (
    "path/filepath"
    "time"
)

// DefaultWebGUIConfig returns conventions for testing Go web UIs.
// Projects can customize by modifying fields before calling Run().
func DefaultWebGUIConfig(testsDir, coreRoot string) Config {
    return Config{
        SourceDir: testsDir,
        BaseURL:   "http://localhost:3400",
        Workflow:  WorkflowBun,
        Timeout:   2 * time.Minute,

        ServerConfig: ServerConfig{
            Command: []string{
                "go", "run", filepath.Join(coreRoot, "cmd/core"),
                "web", "--test-mode", "--addr", "127.0.0.1:3400",
            },
            StartTimeout: 30 * time.Second,
        },

        SkipBrowserInstall: true,
        AutoInstallDeps:    true,
        Browsers:           []string{"chromium"},
    }
}

// DefaultTUIConfig returns conventions for testing TUI apps.
func DefaultTUIConfig(testsDir, coreRoot string) Config {
    return Config{
        SourceDir: testsDir,
        BaseURL:   "http://localhost:3401",
        Workflow:  WorkflowBun,
        Timeout:   2 * time.Minute,

        ServerConfig: ServerConfig{
            Command: []string{
                "go", "run", filepath.Join(coreRoot, "cmd/core"),
                "tui", "--web", "--addr", "127.0.0.1:3401",
            },
            StartTimeout: 30 * time.Second,
        },

        SkipBrowserInstall: true,
        AutoInstallDeps:    true,
        Browsers:           []string{"chromium"},
    }
}
```

---

### Option 2: Simplify gui_test.go

**Before** (85 lines):
```go
func TestCoreGUI(t *testing.T) {
    if testing.Short() { t.Skip(...) }

    testsDir, err := filepath.Abs("tests")
    if err != nil { t.Fatalf(...) }

    coreRoot, err := filepath.Abs("../../..")
    if err != nil { t.Fatalf(...) }

    cfg := playwright.Config{
        SourceDir: testsDir,
        BaseURL: "http://localhost:3400",
        // ... 20 more lines of config
    }

    ctx, cancel := context.WithTimeout(context.Background(), cfg.Timeout)
    defer cancel()

    result, err := playwright.Run(ctx, cfg)
    if err != nil {
        t.Logf("Playwright execution result:\n%s", result.String())
        t.Fatalf("playwright tests failed: %v", err)
    }

    t.Logf("Playwright execution result:\n%s", result.String())
    t.Log("✅ All Core GUI Playwright tests passed!")
}
```

**After** (20 lines):
```go
func TestCoreGUI(t *testing.T) {
    if testing.Short() {
        t.Skip("skipping playwright tests in short mode")
    }

    testsDir, _ := filepath.Abs("tests")
    coreRoot, _ := filepath.Abs("../../..")

    cfg := playwright.DefaultWebGUIConfig(testsDir, coreRoot)

    ctx, cancel := context.WithTimeout(context.Background(), cfg.Timeout)
    defer cancel()

    if _, err := playwright.Run(ctx, cfg); err != nil {
        t.Fatalf("playwright tests failed: %v", err)
    }
}
```

**Savings**: 65 lines removed (76% reduction)

---

### Option 3: Adopt DatastarUI's Run Pattern

Create a simpler wrapper that matches DatastarUI's API:

**File**: `pkg/testing/playwright/simple.go` (NEW)

```go
package playwright

import (
    "context"
    "path/filepath"
)

// RunGUITests executes Playwright tests for a GUI with sensible defaults.
// Similar to datastarui's wf.Run() pattern.
func RunGUITests(ctx context.Context, testsDir, serverCommand string) error {
    coreRoot := filepath.Dir(filepath.Dir(filepath.Dir(testsDir)))

    cfg := DefaultWebGUIConfig(testsDir, coreRoot)
    if serverCommand != "" {
        cfg.ServerConfig.Command = []string{"sh", "-c", serverCommand}
    }

    _, err := Run(ctx, cfg)
    return err
}
```

**Then gui_test.go becomes**:
```go
func TestCoreGUI(t *testing.T) {
    if testing.Short() {
        t.Skip("skipping playwright tests in short mode")
    }

    testsDir, _ := filepath.Abs("tests")
    ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
    defer cancel()

    if err := playwright.RunGUITests(ctx, testsDir, ""); err != nil {
        t.Fatalf("playwright tests failed: %v", err)
    }
}
```

**Matches DatastarUI's simplicity!**

---

## 📊 Summary

| Metric | DatastarUI | Core (Current) | Core (Proposed) |
|--------|------------|----------------|-----------------|
| **Test Lines** | 11 | 40 | 10 |
| **Config Lines** | 1 (default) | 25 | 1 (default helper) |
| **Boilerplate** | Minimal | High | Minimal |
| **Flexibility** | Low (opinionated) | High (configurable) | Medium (smart defaults) |
| **Ease of Use** | ⭐⭐⭐⭐⭐ | ⭐⭐ | ⭐⭐⭐⭐⭐ |

---

## 🎯 Recommendations

### Immediate Actions

1. **Add DefaultWebGUIConfig()** helper
   - Reduces boilerplate in tests
   - Maintains flexibility (can override)
   - **Effort**: 30 minutes

2. **Simplify gui_test.go** using defaults
   - Apply new helper
   - Remove redundant result logging
   - **Effort**: 15 minutes

3. **Optional: Add RunGUITests()** simple wrapper
   - For projects that don't need configuration
   - Matches DatastarUI's API style
   - **Effort**: 20 minutes

---

## 💡 Key Takeaway

**DatastarUI shows us**: Convention over configuration reduces boilerplate by **70-80%** without sacrificing functionality.

**Core's Playwright package** is powerful but could benefit from:
- Smart defaults (`DefaultWebGUIConfig`)
- Less verbose error handling
- Optional simple API (`RunGUITests`)

**Both approaches are valid**:
- Use **Core's** when you need flexibility
- Use **DatastarUI's pattern** when you want simplicity

---

## 🚀 Next Steps

1. Review this comparison with user
2. Decide which approach to adopt
3. Implement chosen simplifications
4. Update documentation

**Estimated total effort**: 1-2 hours for full refactor.
