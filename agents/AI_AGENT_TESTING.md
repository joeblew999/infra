# 🧠 AI Agent Testing Guide for Ultraviolet TUIs

## Overview

Ultraviolet (by Charmbracelet) is a modern terminal rendering engine.
Unlike Playwright (for browsers), Ultraviolet outputs ANSI streams to the terminal.
To test it deterministically, you simulate a terminal and capture its output — no GUI, no timing.

---

## 1️⃣ General Principles

**DO**:
- Use Go tests with deterministic sizes and buffers
- Capture ANSI output from TerminalRenderer
- Parse ANSI to grids for snapshot testing
- Use golden files (`testdata/*.golden`) for visual regression
- Use `go-expect` + `pty` only for full interactive integration tests

**DON'T**:
- Use Playwright, Selenium, or HTML-based automation
- Depend on sleeps, delays, or external terminals

---

## 2️⃣ Minimal Test Flow (Unit Tests)

```go
package main

import (
	"bytes"
	"os"
	"strings"
	"testing"

	uv "github.com/charmbracelet/ultraviolet"
)

func TestRenderHello(t *testing.T) {
	var buf bytes.Buffer
	r := uv.NewTerminalRenderer(&buf, os.Environ())
	term := uv.NewTerminal(r)
	term.SetSize(10, 3)
	term.WriteString("Hello Ultraviolet")
	term.Display()
	_ = r.Flush()

	out := buf.String()
	if !strings.Contains(out, "Hello Ultraviolet") {
		t.Fatalf("unexpected output: %q", out)
	}
}
```

---

## 3️⃣ Snapshot Testing (ANSI → Grid)

```go
grid := ParseANSIToGrid(buf.Bytes(), 20, 5)
golden := readFile("testdata/hello.grid")
cmpGrid(t, golden, grid)
```

Use `github.com/charmbracelet/x/ansi` to parse ANSI escapes and build a deterministic 2D grid of runes + styles.
Store expected grids in `testdata/*.grid`.

---

## 4️⃣ Full TUI Integration Test (PTY-driven)

```go
import (
	"os/exec"
	"testing"
	"time"

	expect "github.com/Netflix/go-expect"
	"github.com/creack/pty"
)

func TestFlow(t *testing.T) {
	c, _ := expect.NewConsole(expect.WithDefaultTimeout(2*time.Second))
	defer c.Close()

	cmd := exec.Command("go", "run", ".")
	ptmx, tty, _ := pty.Open()
	cmd.Stdin, cmd.Stdout, cmd.Stderr = tty, tty, tty
	_ = cmd.Start()

	c.ExpectString("Choose an option")
	c.Send("2\r")
	c.ExpectString("You selected: item 2")
	c.Send("q\r")
	c.ExpectString("Bye!")

	_ = cmd.Process.Kill()
}
```

This mimics Playwright for the terminal: sends keys, reads screen text, and asserts deterministically.

---

## 5️⃣ Reference Test Files in Ultraviolet Repo

These are official examples from Charmbracelet:

| Purpose | GitHub URL |
|---------|------------|
| Terminal renderer tests | [🔗 terminal_renderer_test.go](https://github.com/charmbracelet/ultraviolet/blob/main/terminal_renderer_test.go) |
| Renderer output golden tests | [🔗 terminal_renderer_output_test.go](https://github.com/charmbracelet/ultraviolet/blob/main/terminal_renderer_output_test.go) |
| Terminal behavior tests | [🔗 terminal_test.go](https://github.com/charmbracelet/ultraviolet/blob/main/terminal_test.go) |
| Buffer logic tests | [🔗 buffer_test.go](https://github.com/charmbracelet/ultraviolet/blob/main/buffer_test.go) |
| Cell grid tests | [🔗 cell_test.go](https://github.com/charmbracelet/ultraviolet/blob/main/cell_test.go) |
| Layout engine tests | [🔗 layout_test.go](https://github.com/charmbracelet/ultraviolet/blob/main/layout_test.go) |
| Styled text tests | [🔗 styled_test.go](https://github.com/charmbracelet/ultraviolet/blob/main/styled_test.go) |
| ANSI sequence parser tests | [🔗 decoder_test.go](https://github.com/charmbracelet/ultraviolet/blob/main/decoder_test.go) |
| Example demos directory | [🔗 examples/](https://github.com/charmbracelet/ultraviolet/tree/main/examples) |
| Hello world example | [🔗 examples/helloworld/main.go](https://github.com/charmbracelet/ultraviolet/blob/main/examples/helloworld/main.go) |

---

## 6️⃣ Core TUI Testing Strategy

For our Core TUI ([pkg/runtime/ui/tui/](../core/pkg/runtime/ui/tui/)), we use **Bubbletea v2** which is built on Ultraviolet.

### Approach: Model-Level Testing (Not Renderer-Level)

Since we use Bubbletea, we test at the **model layer** rather than raw ANSI:

```go
// File: core/pkg/runtime/ui/tui_test.go
package ui_test

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	runtimeui "github.com/joeblew999/infra/core/pkg/runtime/ui"
	"github.com/joeblew999/infra/core/pkg/runtime/ui/tui"
)

func TestTUILoadsTestData(t *testing.T) {
	// Use deterministic test data (same pattern as GUI tests)
	snapshot := runtimeui.LoadTestSnapshot()
	model := tui.NewModel(snapshot, false)

	// Verify model state
	if len(model.Services()) != 3 {
		t.Errorf("expected 3 services, got %d", len(model.Services()))
	}
}

func TestTUINavigation(t *testing.T) {
	snapshot := runtimeui.LoadTestSnapshot()
	model := tui.NewModel(snapshot, false)

	// Simulate key presses (no real terminal needed!)
	model, _ = model.Update(tea.KeyMsg{Type: tea.KeyDown})
	if model.SelectedIndex() != 1 {
		t.Errorf("expected index 1 after down key, got %d", model.SelectedIndex())
	}

	model, _ = model.Update(tea.KeyMsg{Type: tea.KeyUp})
	if model.SelectedIndex() != 0 {
		t.Errorf("expected index 0 after up key, got %d", model.SelectedIndex())
	}
}

func TestTUIRendering(t *testing.T) {
	snapshot := runtimeui.LoadTestSnapshot()
	model := tui.NewModel(snapshot, false)

	// Render to string (no ANSI parsing needed - Bubbletea handles it)
	output := model.View()

	// Assert on content (semantic, not ANSI sequences)
	for _, svc := range snapshot.Services {
		if !strings.Contains(output, svc.ID) {
			t.Errorf("expected output to contain service %q", svc.ID)
		}
	}
}
```

### Why This Works

**Bubbletea abstracts the rendering**:
- `Model.Update()` handles state changes
- `Model.View()` returns styled strings
- Tests verify **logic** not **ANSI escape sequences**

**Benefits**:
- ✅ Fast (no PTY, no real terminal)
- ✅ Deterministic (same input = same output)
- ✅ Maintainable (tests intent, not implementation)
- ✅ Anti-drift (uses `LoadTestSnapshot()`)

---

## 7️⃣ When to Use Each Testing Level

| Level | Use Case | Tools | Example |
|-------|----------|-------|---------|
| **Unit (Model)** | State logic, navigation | Bubbletea `Update()` | Key presses → model changes |
| **Integration (Rendering)** | Output verification | `Model.View()` string checks | Services appear in output |
| **End-to-End (PTY)** | Full workflows, shell integration | `go-expect` + `pty` | Launch TUI, send keys, exit |

**For Core, we focus on Level 1 & 2** (fast, deterministic) and skip Level 3 (slow, brittle).

---

## 8️⃣ Summary for the AI Agent

**If you are generating or maintaining TUI tests**:
- ✅ Use `ultraviolet.NewTerminalRenderer()` with `bytes.Buffer` (low-level)
- ✅ Use Bubbletea `Model.Update()` + `Model.View()` (high-level) ← **Prefer this for Core**
- ✅ Call `Display()` and `Flush()` for renderer tests
- ✅ Parse or diff ANSI streams deterministically
- ✅ Reference the official test files above
- ✅ For full UI workflows, use `go-expect` and `pty` to simulate keypresses
- ✅ Share test data with GUI tests via `LoadTestSnapshot()` (anti-drift)

---

## 9️⃣ Core-Specific Test Data Strategy

**Single Source of Truth**: [core/pkg/runtime/ui/testdata.go](../core/pkg/runtime/ui/testdata.go)

```go
// Both GUI and TUI tests use the same data
snapshot := runtimeui.LoadTestSnapshot()

// GUI: Renders HTML with Datastar
web.Run(ctx, listener, os.Stdout, web.Options{})

// TUI: Renders terminal with Bubbletea
tui.Run(snapshot, false)
```

**Test Manifest API** (GUI only):
- GET `/api/test-manifest` returns structured expectations
- Playwright tests fetch manifest to stay in sync
- TUI tests directly access `LoadTestSnapshot()` (no API needed)

---

## 🎯 Quick Commands

```bash
# Run TUI tests (once implemented)
cd core/pkg/runtime/ui
go test -v -run TestTUI

# Run GUI tests (Playwright)
cd core/pkg/runtime/ui
go test -v -run TestCoreGUI

# Run GUI tests with visible browser
PLAYWRIGHT_HEADED=1 go test -v -run TestCoreGUI

# Run all UI tests
go test -v ./pkg/runtime/ui/...
```

---

## 📚 Related Documentation

- [TUI_TESTING_STRATEGY.md](../core/pkg/runtime/ui/TUI_TESTING_STRATEGY.md) - Detailed TUI testing plan
- [Ultraviolet GitHub](https://github.com/charmbracelet/ultraviolet) - Official repo
- [Bubbletea v2](https://github.com/charmbracelet/bubbletea) - TUI framework
- [Core testdata.go](../core/pkg/runtime/ui/testdata.go) - Test data source

---

✅ This file provides everything needed to implement proper Ultraviolet/Bubbletea tests with deterministic, drift-free patterns.
