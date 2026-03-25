# TUI Testing Strategy (Charm/Bubbletea)

## Problem

TUIs built with Charm/Bubbletea run in the terminal, not a browser. Playwright doesn't work here.

**Current TUI**: Uses `github.com/charmbracelet/bubbletea` + `ultraviolet` for rendering

## Approaches for TUI Testing

### Approach 1: Unit Test the Model (Recommended)

Bubbletea follows the **Elm Architecture**:
```
Model → Update → View
  ↑________________|
```

**Test the Update logic**, not the rendered output.

#### Example

```go
// pkg/runtime/ui/tui/model_test.go
func TestServiceSelection(t *testing.T) {
    // Create initial model with test snapshot
    snap := ui.LoadTestSnapshot()
    model := NewModel(snap)

    // Simulate key press: j (down)
    newModel, cmd := model.Update(tea.KeyMsg{Type: tea.KeyDown})

    // Assert model state changed
    assert.Equal(t, 1, newModel.selectedIndex)

    // Simulate key press: enter (select)
    newModel, cmd = newModel.Update(tea.KeyMsg{Type: tea.KeyEnter})

    // Assert action triggered
    assert.NotNil(t, cmd)
}
```

**Benefits**:
- ✅ Fast (no rendering)
- ✅ Deterministic (pure functions)
- ✅ Easy to write
- ✅ Tests business logic

**Limitations**:
- ❌ Doesn't test rendering
- ❌ Doesn't test visual layout

### Approach 2: Snapshot Testing with VHS

Charm provides `vhs` (Video Home System) to record terminal sessions.

#### Install VHS

```bash
brew install vhs
```

#### Create Test Script

```vhs
# tests/tui/basic.tape
Output tests/tui/basic.gif

Set Shell bash
Set FontSize 14
Set Width 1200
Set Height 600

Type "go run . tui"
Enter
Sleep 2s

# Navigate down
Type "j"
Sleep 500ms

# Select service
Type "Enter"
Sleep 2s

# Take screenshot
Screenshot tests/tui/service-selected.png

# Quit
Type "q"
```

#### Run VHS

```bash
vhs tests/tui/basic.tape
```

**Output**: GIF and screenshots showing TUI interaction

**Benefits**:
- ✅ Visual documentation (GIF)
- ✅ Can be part of README
- ✅ Tests actual rendering

**Limitations**:
- ❌ Slow (runs full program)
- ❌ Hard to assert programmatically
- ❌ Brittle (breaks on visual changes)

### Approach 3: Golden File Testing

Capture ANSI output and compare to saved "golden" files.

#### Example

```go
// pkg/runtime/ui/tui/render_test.go
func TestServiceListRender(t *testing.T) {
    snap := ui.LoadTestSnapshot()
    model := NewModel(snap)

    // Render to string
    output := model.View()

    // Strip ANSI codes for comparison
    cleaned := stripANSI(output)

    // Compare to golden file
    goldenPath := "testdata/service-list.golden"
    if *update {
        // Update golden file
        os.WriteFile(goldenPath, []byte(cleaned), 0644)
        return
    }

    expected, _ := os.ReadFile(goldenPath)
    assert.Equal(t, string(expected), cleaned)
}
```

**Run with update flag** to regenerate:
```bash
go test -v -update
```

**Benefits**:
- ✅ Tests actual output
- ✅ Catches unexpected changes
- ✅ Fast (no real terminal)

**Limitations**:
- ❌ Brittle (whitespace matters)
- ❌ Hard to review diffs
- ❌ Golden files need maintenance

### Approach 4: Programmatic Bubbletea Testing

Bubbletea provides `tea.NewProgram()` with test mode.

#### Example

```go
// pkg/runtime/ui/tui/integration_test.go
func TestTUINavigation(t *testing.T) {
    snap := ui.LoadTestSnapshot()
    model := NewModel(snap)

    // Create program in test mode
    program := tea.NewProgram(model, tea.WithInput(nil))

    // Send messages programmatically
    program.Send(tea.KeyMsg{Type: tea.KeyDown}) // j
    time.Sleep(100 * time.Millisecond)

    program.Send(tea.KeyMsg{Type: tea.KeyEnter}) // select
    time.Sleep(100 * time.Millisecond)

    program.Send(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'q'}}) // quit

    // Run program (blocks until quit)
    finalModel, err := program.Run()
    assert.NoError(t, err)

    // Assert final state
    assert.Equal(t, "service-detail", finalModel.currentView)
}
```

**Benefits**:
- ✅ Tests full program flow
- ✅ Can send key sequences
- ✅ Checks final state

**Limitations**:
- ❌ Still doesn't test rendering
- ❌ Timing issues (need sleep)
- ❌ Complex setup

## Recommended Strategy for Core

### Priority 1: Model Unit Tests (Now)

Test the Update logic with fake data:

```go
// pkg/runtime/ui/tui/model_test.go
func TestNavigationKeys(t *testing.T) {
    tests := []struct {
        name     string
        key      tea.KeyType
        initial  int
        expected int
    }{
        {"down increases selection", tea.KeyDown, 0, 1},
        {"up decreases selection", tea.KeyUp, 1, 0},
        {"down at end wraps", tea.KeyDown, 2, 0},
    }

    snap := ui.LoadTestSnapshot()

    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            model := NewModel(snap)
            model.selectedIndex = tt.initial

            newModel, _ := model.Update(tea.KeyMsg{Type: tt.key})

            assert.Equal(t, tt.expected, newModel.selectedIndex)
        })
    }
}
```

### Priority 2: VHS for Documentation (Later)

Create a `demo.tape` that shows TUI usage:

```vhs
# demos/tui.tape
Output demos/tui.gif

Set Shell bash
Set FontSize 16
Set Width 1400
Set Height 800

Type "# Core TUI Demo"
Enter
Sleep 1s

Type "go run . tui"
Enter
Sleep 3s

Type "j"
Sleep 500ms
Type "j"
Sleep 500ms

Type "Enter"
Sleep 2s

Type "q"
```

**Run**: `vhs demos/tui.tape`

**Result**: Put GIF in README for visual docs

### Priority 3: Golden Files (Maybe)

Only if you want to catch unexpected rendering changes:

```bash
# Create golden files
go test -v -update ./pkg/runtime/ui/tui/...

# Run tests (compare to golden)
go test -v ./pkg/runtime/ui/tui/...
```

## TUI vs Web GUI Testing Comparison

| Aspect | Web GUI (Playwright) | TUI (Bubbletea) |
|--------|----------------------|-----------------|
| **Tool** | Playwright | Model unit tests |
| **Test** | DOM assertions | State assertions |
| **Speed** | Slow (browser) | Fast (pure Go) |
| **Visual** | Screenshots | VHS recordings |
| **CI/CD** | Needs browser install | No dependencies |
| **Deterministic** | Yes | Yes |
| **Difficulty** | Medium | Easy |

## Practical Example: Testing Core's TUI

### Test 1: Service Selection

```go
func TestServiceSelectionChangesView(t *testing.T) {
    snap := ui.LoadTestSnapshot()
    model := NewModel(snap)

    // Initial state: overview
    assert.Equal(t, "overview", model.currentView)

    // Press j (down) to second service
    model, _ = model.Update(tea.KeyMsg{Type: tea.KeyDown})

    // Press enter to select
    model, _ = model.Update(tea.KeyMsg{Type: tea.KeyEnter})

    // Should navigate to service detail view
    assert.Equal(t, "service-detail", model.currentView)
    assert.Equal(t, "nats", model.selectedService)
}
```

### Test 2: Quit Command

```go
func TestQuitKey(t *testing.T) {
    model := NewModel(ui.LoadTestSnapshot())

    // Press q
    _, cmd := model.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'q'}})

    // Should return Quit command
    assert.IsType(t, tea.Quit(), cmd)
}
```

### Test 3: Data Updates via SSE

```go
func TestLiveDataUpdate(t *testing.T) {
    snap := ui.LoadTestSnapshot()
    model := NewModel(snap)

    // Initial service count
    initial := len(model.snapshot.Services)

    // Simulate SSE update (new snapshot)
    newSnap := snap
    newSnap.Services = append(newSnap.Services, ui.ServiceCard{
        ID:     "test-service",
        Status: "running",
    })

    // Send update message
    model, _ = model.Update(SnapshotUpdateMsg{Snapshot: newSnap})

    // Should have one more service
    assert.Equal(t, initial+1, len(model.snapshot.Services))
}
```

## Tools Reference

### For Bubbletea Testing

- **tea.NewProgram()** - Create testable program
- **model.Update()** - Send messages programmatically
- **model.View()** - Get rendered output (string)
- **tea.Quit()** - Check for quit command

### For VHS

- **vhs** - Record terminal sessions
- **Output file.gif** - Generate animation
- **Screenshot file.png** - Capture frame
- **Type, Enter, Sleep** - Simulate input

### For Golden Files

- **testdata/*.golden** - Store expected output
- **-update flag** - Regenerate golden files
- **stripANSI()** - Remove color codes

## Summary

**For TUI Testing**:
1. ✅ **Start with model unit tests** (fast, easy)
2. ✅ **Use VHS for docs** (visual proof it works)
3. ⚠️ **Golden files if needed** (catch regressions)
4. ❌ **Don't use Playwright** (wrong tool)

**Current Focus**:
- Test Core's **Web GUI** with Playwright (it exists, needs tests)
- Test Core's **TUI** with model unit tests (simpler approach)

**Order of Operations**:
1. Web GUI Playwright tests (higher priority, user-facing)
2. TUI model tests (internal tool, lower priority)
3. VHS demos (documentation, nice-to-have)

**Don't block on TUI testing!** The web GUI is more important for users and deployment workflows. TUI is for dev experience.
