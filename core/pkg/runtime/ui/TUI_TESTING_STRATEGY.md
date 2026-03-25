# TUI Testing Strategy with Ultraviolet

## Overview

Ultraviolet provides **cell-based testing** for terminal UI applications. Tests render to a buffer, send input events, and verify the rendered output.

## Ultraviolet Testing Pattern

Based on [ultraviolet tests](https://github.com/charmbracelet/ultraviolet/blob/main/terminal_renderer_test.go), the pattern is:

```go
func TestTUIOutput(t *testing.T) {
    // 1. Create a buffer to capture output
    var buf bytes.Buffer

    // 2. Create a renderer writing to buffer
    r := uv.NewTerminalRenderer(&buf, []string{
        "TERM=xterm-256color",
        "COLORTERM=truecolor",
    })

    // 3. Configure renderer
    r.Resize(width, height)
    r.EnterAltScreen() // or SetRelativeCursor(true) for inline

    // 4. Create cell buffer and draw content
    cellbuf := uv.NewBuffer(width, height)
    cell := uv.Cell{Content: "X", Width: 1}
    cellbuf.SetCell(0, 0, &cell)

    // 5. Render to buffer
    r.Render(cellbuf)

    // 6. Assert on ANSI escape sequences
    expected := "\x1b[?25l\x1b[?1049hX\x1b[?1049l\x1b[?25h"
    if buf.String() != expected {
        t.Errorf("expected %q, got %q", expected, buf.String())
    }
}
```

## Core TUI Testing Approach

Our Core TUI uses [Bubbletea v2](https://github.com/charmbracelet/bubbletea) which is built on ultraviolet. We can test at two levels:

### Level 1: Ultraviolet Renderer Tests (Low-Level)
Test the **raw rendering output** without running the full Bubbletea program.

**Pros**:
- ✅ Fast (no event loop)
- ✅ Deterministic (no timing issues)
- ✅ Tests specific rendering logic

**Cons**:
- ❌ Doesn't test full application flow
- ❌ Doesn't test input handling
- ❌ Requires understanding ANSI escape sequences

### Level 2: Bubbletea Program Tests (High-Level)
Test the **full TUI application** with input events and state updates.

**Pattern**:
```go
func TestTUIProgram(t *testing.T) {
    // 1. Create test data
    snapshot := ui.LoadTestSnapshot()

    // 2. Create model with test data
    m := tui.NewModel(snapshot)

    // 3. Send input events
    m, cmd := m.Update(tea.KeyMsg{Type: tea.KeyDown})
    m, cmd = m.Update(tea.KeyMsg{Type: tea.KeyEnter})

    // 4. Verify model state
    if m.selectedIndex != 1 {
        t.Errorf("expected selectedIndex=1, got %d", m.selectedIndex)
    }

    // 5. Render to string
    output := m.View()

    // 6. Assert on visible content
    if !strings.Contains(output, "NATS") {
        t.Error("expected output to contain 'NATS'")
    }
}
```

## Recommended Approach for Core

**Use Level 2 (Bubbletea Program Tests)** because:
- ✅ Tests actual user workflows
- ✅ Verifies navigation works
- ✅ Checks state management
- ✅ Easier to maintain (no ANSI sequences)

**Test Strategy**:
1. **Unit tests** for TUI model updates (key presses, navigation)
2. **Integration tests** for rendering with test data
3. **Snapshot tests** for verifying UI output hasn't regressed

## Implementation Plan

### 1. Create Test Infrastructure

```go
// File: pkg/runtime/ui/tui_test.go
package ui_test

import (
    "strings"
    "testing"

    tea "github.com/charmbracelet/bubbletea"
    runtimeui "github.com/joeblew999/infra/core/pkg/runtime/ui"
    "github.com/joeblew999/infra/core/pkg/runtime/ui/tui"
)

// TestTUILoadsTestData verifies TUI initializes with test snapshot
func TestTUILoadsTestData(t *testing.T) {
    snapshot := runtimeui.LoadTestSnapshot()
    model := tui.NewModel(snapshot, false)

    // Verify services loaded
    if len(model.Services()) != 3 {
        t.Errorf("expected 3 services, got %d", len(model.Services()))
    }
}

// TestTUINavigation verifies keyboard navigation
func TestTUINavigation(t *testing.T) {
    snapshot := runtimeui.LoadTestSnapshot()
    model := tui.NewModel(snapshot, false)

    // Initial state
    if model.SelectedIndex() != 0 {
        t.Errorf("expected index 0, got %d", model.SelectedIndex())
    }

    // Navigate down
    model, _ = model.Update(tea.KeyMsg{Type: tea.KeyDown})
    if model.SelectedIndex() != 1 {
        t.Errorf("expected index 1 after KeyDown, got %d", model.SelectedIndex())
    }

    // Navigate up
    model, _ = model.Update(tea.KeyMsg{Type: tea.KeyUp})
    if model.SelectedIndex() != 0 {
        t.Errorf("expected index 0 after KeyUp, got %d", model.SelectedIndex())
    }
}

// TestTUIRendering verifies output contains expected content
func TestTUIRendering(t *testing.T) {
    snapshot := runtimeui.LoadTestSnapshot()
    model := tui.NewModel(snapshot, false)

    output := model.View()

    // Check services appear in output
    for _, svc := range snapshot.Services {
        if !strings.Contains(output, svc.ID) {
            t.Errorf("expected output to contain service %q", svc.ID)
        }
    }

    // Check status indicators
    if !strings.Contains(output, "RUNNING") {
        t.Error("expected output to contain 'RUNNING' status")
    }
}
```

### 2. Add Test Helpers

```go
// File: pkg/runtime/ui/tui/testing.go
package tui

// For testing: expose internal state
func (m Model) Services() []ServiceCard {
    return m.services
}

func (m Model) SelectedIndex() int {
    return m.selectedIndex
}

// SendKeys simulates multiple key presses
func SendKeys(m Model, keys ...tea.KeyMsg) (Model, tea.Cmd) {
    var cmd tea.Cmd
    for _, key := range keys {
        m, cmd = m.Update(key)
    }
    return m, cmd
}
```

### 3. Golden File Testing (Optional)

For regression testing, save rendered output and compare:

```go
func TestTUISnapshot(t *testing.T) {
    snapshot := runtimeui.LoadTestSnapshot()
    model := tui.NewModel(snapshot, false)

    output := model.View()

    golden := filepath.Join("testdata", "golden", "overview.txt")

    if *update {
        os.WriteFile(golden, []byte(output), 0644)
    }

    expected, _ := os.ReadFile(golden)
    if output != string(expected) {
        t.Errorf("output differs from golden file")
    }
}
```

## Benefits of This Approach

1. **Fast**: No real terminal needed, runs in CI
2. **Deterministic**: Same test data = same output
3. **Anti-Drift**: Uses `LoadTestSnapshot()` (single source of truth)
4. **Maintainable**: Tests logic, not ANSI sequences
5. **Coverage**: Can test all navigation paths

## Integration with Existing Tests

- **GUI Tests**: Playwright (browser automation)
- **TUI Tests**: Bubbletea model tests (this document)
- **Both share**: `LoadTestSnapshot()` for deterministic data

## References

- [Ultraviolet GitHub](https://github.com/charmbracelet/ultraviolet)
- [Ultraviolet Tests](https://github.com/charmbracelet/ultraviolet/blob/main/terminal_renderer_test.go)
- [Bubbletea v2](https://github.com/charmbracelet/bubbletea)
- [Core testdata.go](../testdata.go) - Single source of truth

## Next Steps

1. ✅ Research ultraviolet patterns (this document)
2. ⏳ Implement TUI model tests in `pkg/runtime/ui/tui_test.go`
3. ⏳ Add test helpers to expose model state
4. ⏳ Create golden files for snapshot testing
5. ⏳ Document TUI testing in main README
