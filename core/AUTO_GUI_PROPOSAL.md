# Proposal: Auto-Start Web GUI with Stack

## Problem

Currently in Core:
- `go run . up` → Starts services (NATS, PocketBase, Caddy)
- `go run . tui` → Starts TUI (separate command)
- Web GUI → **No command!** Or requires separate invocation

For testing, we want:
```
go run . up
  ↓
Everything starts: Services + TUI + Web GUI
  ↓
Tests can interact with CLI and GUI simultaneously
```

## Proposed Solution

### Option 1: Auto-Start GUI with `up` (Recommended)

Make `go run . up` launch the web GUI automatically.

**Changes**:
```go
// pkg/runtime/cli/up.go (or wherever)
func init() {
    upCmd.Flags().Int("gui-port", 4242, "Port for web GUI (0 to disable)")
    upCmd.Flags().Bool("no-gui", false, "Don't start web GUI")
}

func runUp(cmd *cobra.Command, args []string) error {
    guiPort, _ := cmd.Flags().GetInt("gui-port")
    noGUI, _ := cmd.Flags().GetBoolFlag("no-gui")

    // Start services as usual
    startServices()

    // Also start web GUI
    if !noGUI && guiPort > 0 {
        go startWebGUI(guiPort)
    }

    // Block until interrupted
    <-ctx.Done()
}
```

**Usage**:
```bash
# Start everything (services + GUI)
go run . up

# Start without GUI
go run . up --no-gui

# Custom GUI port
go run . up --gui-port 8080
```

**For Tests**:
```go
// Start Core with GUI
cmd := exec.Command("go", "run", "./cmd/core", "up")
cmd.Start()

// Wait for GUI ready
waitForHTTP("http://localhost:4242")

// Run Playwright tests
playwright.Run(cfg)
```

### Option 2: Separate `gui` Command (Current Approach)

Add a new `gui` command to start just the web GUI.

**Changes**:
```go
// pkg/runtime/cli/gui.go (new file)
func NewGUICommand() *cobra.Command {
    var testMode bool
    var port int

    cmd := &cobra.Command{
        Use:   "gui",
        Short: "Start the web GUI server",
        RunE: func(cmd *cobra.Command, args []string) error {
            var snapshot ui.Snapshot
            if testMode {
                snapshot = ui.LoadTestSnapshot()
            } else {
                snapshot = getLiveSnapshot()
            }

            return ui.RunWebServer(port, snapshot)
        },
    }

    cmd.Flags().IntVar(&port, "port", 4242, "Port to listen on")
    cmd.Flags().BoolVar(&testMode, "test-mode", false, "Use LoadTestSnapshot()")

    return cmd
}
```

**Usage**:
```bash
# Start just GUI (test mode)
go run . gui --test-mode

# Start just GUI (live mode)
go run . gui

# For tests - start separately
go run . up &
go run . gui --test-mode &
playwright tests...
```

**For Tests**:
```go
// Start services
servicesCmd := exec.Command("go", "run", "./cmd/core", "up", "--detach")
servicesCmd.Start()

// Start GUI
guiCmd := exec.Command("go", "run", "./cmd/core", "gui", "--test-mode")
guiCmd.Start()

// Run tests
playwright.Run(cfg)
```

### Option 3: Unified Server (Advanced)

Make `up` support both TUI and web GUI modes.

**Changes**:
```go
func init() {
    upCmd.Flags().String("ui", "tui", "UI mode: tui, gui, both, none")
}

func runUp(cmd *cobra.Command, args []string) error {
    uiMode, _ := cmd.Flags().GetString("ui")

    startServices()

    switch uiMode {
    case "tui":
        return runTUI()
    case "gui":
        return runGUI(4242)
    case "both":
        go runGUI(4242)
        return runTUI()
    case "none":
        <-ctx.Done()
    }
}
```

**Usage**:
```bash
# TUI (default)
go run . up

# GUI only
go run . up --ui gui

# Both TUI and GUI
go run . up --ui both

# Headless (services only)
go run . up --ui none
```

## Recommendation: Option 1 (Auto-Start GUI)

**Why**:
- **Simple**: Just `go run . up` for everything
- **Testing-friendly**: Single command starts everything
- **Discoverable**: Users don't need to know about `gui` command
- **Flexible**: Can disable with `--no-gui`

**Benefits for Testing**:
```typescript
// Playwright test can assume GUI is running
test('CLI changes reflected in GUI', async ({ page, exec }) => {
    // GUI already running from `up` command

    // Execute CLI command
    await exec.run('go run . nats restart');

    // Check GUI shows it
    await page.goto('/');
    await expect(page.locator('text=nats')).toContainText('restarting');
});
```

**Implementation Steps**:
1. Add `--gui-port` and `--no-gui` flags to `up` command
2. Start web GUI goroutine in `runUp()`
3. Ensure GUI shuts down gracefully with services
4. Update docs and help text

## Testing Integration

### Before (Without Auto-GUI)

```go
func TestGUIShowsCLIChanges(t *testing.T) {
    // Start services
    servicesCmd := exec.Command("go", "run", "./cmd/core", "up", "--detach")
    servicesCmd.Start()
    defer servicesCmd.Process.Kill()

    // Start GUI separately
    guiCmd := exec.Command("go", "run", "./cmd/core", "gui", "--test-mode")
    guiCmd.Start()
    defer guiCmd.Process.Kill()

    // Wait for both
    waitForServices()
    waitForGUI()

    // Run tests
    playwright.Run(cfg)
}
```

### After (With Auto-GUI)

```go
func TestGUIShowsCLIChanges(t *testing.T) {
    // Start everything (services + GUI)
    cmd := exec.Command("go", "run", "./cmd/core", "up")
    cmd.Start()
    defer cmd.Process.Kill()

    // Wait once
    waitForHTTP("http://localhost:4242")

    // Run tests
    playwright.Run(cfg)
}
```

**Much simpler!**

## Example Test Scenario

With auto-started GUI, tests can verify the **full integration**:

```typescript
// tests/integration.spec.ts
import { test, expect } from '@playwright/test';
import { exec } from 'child_process';
import { promisify } from 'util';

const execAsync = promisify(exec);

test('NATS restart reflected in GUI', async ({ page }) => {
    // Open GUI
    await page.goto('/');

    // Check initial status
    const natsCard = page.locator('article:has-text("nats")');
    await expect(natsCard.locator('.badge')).toContainText('running');

    // Execute CLI command
    await execAsync('go run . nats restart');

    // Wait for GUI to update (via SSE)
    await expect(natsCard.locator('.badge')).toContainText('restarting', { timeout: 5000 });

    // Wait for completion
    await expect(natsCard.locator('.badge')).toContainText('running', { timeout: 10000 });
});
```

**This tests**:
- ✅ CLI commands work
- ✅ GUI receives updates via SSE
- ✅ Datastar morphing works
- ✅ Full integration (CLI ↔ GUI)

## Configuration

### Default Behavior

```bash
go run . up
# Starts:
# - NATS on 4222
# - PocketBase on 8090
# - Caddy on 80/443
# - Web GUI on 4242
```

### Disable GUI

```bash
go run . up --no-gui
# Starts:
# - NATS, PocketBase, Caddy only
# - No web GUI
```

### Custom Port

```bash
go run . up --gui-port 8080
# GUI available at http://localhost:8080
```

### Test Mode

```bash
# Option A: Flag on `up`
go run . up --test-mode

# Option B: Separate command (if we keep Option 2)
go run . gui --test-mode
```

## Migration Path

If we want to keep backward compatibility:

```go
// Phase 1: Add `gui` command (Option 2)
go run . gui --test-mode

// Phase 2: Auto-start GUI in `up` with flag
go run . up  # GUI enabled by default
go run . up --no-gui  # Disable if needed

// Phase 3: Remove standalone `gui` command (or keep for manual use)
```

## Summary

**Problem**: Testing needs GUI and services running together

**Solution**: Make `go run . up` auto-start web GUI

**Benefits**:
- Simpler for users
- Easier for testing
- Full integration testing (CLI + GUI)

**Implementation**:
- Add `--gui-port` and `--no-gui` flags
- Launch GUI goroutine in `runUp()`
- Ensure graceful shutdown

**Next Step**: Implement Option 1 in Core's `up` command
