# Session 2025-10-16: Color Coding for Stack Status

## Summary

Added ANSI color coding to `stack status` output to improve readability and quickly identify service health states.

## Implementation

### Color Scheme

**Health Status Colors**:
- 🟢 **Green** (`Ready`) - Service is healthy and ready
- 🟡 **Yellow** (`Starting`, `Pending`) - Service is initializing
- 🔴 **Red** (Failed states) - Service has issues
- ⚪ **Gray** (No health probe) - Health monitoring not configured

**Process Status Colors**:
- 🟢 **Green** (`Running`) - Process is active
- 🟡 **Yellow** (`Pending`, `Launching`, `Restarting`) - Process is transitioning
- 🔵 **Blue** (`Completed`) - Process finished successfully
- 🔴 **Red** (Failed/Error states) - Process has problems

**Service State Colors**:
- 🟢 **Green** (`running`) - Service operational
- 🟡 **Yellow** (`starting`) - Service initializing
- 🔴 **Red** (`orphaned`) - Service running without manager
- ⚪ **Gray** (`stopped`) - Service not running

**Stack Status Colors**:
- 🟢 **Green** - Stack is running
- ⚪ **Gray** - Stack is stopped

### Code Changes

**File**: `pkg/runtime/cli/stack.go`

**1. Color Constants** (lines 31-40):
```go
// ANSI color codes for terminal output
const (
    colorReset  = "\033[0m"
    colorRed    = "\033[31m"
    colorGreen  = "\033[32m"
    colorYellow = "\033[33m"
    colorBlue   = "\033[34m"
    colorGray   = "\033[90m"
    colorBold   = "\033[1m"
)
```

**2. Colorize Helper** (lines 42-45):
```go
// colorize wraps text in ANSI color codes
func colorize(text, color string) string {
    return color + text + colorReset
}
```

**3. Process Compose States** (updated printComposeStates):
- Health status colored by state
- Process status colored by state
- Exit codes shown in red

**4. Service Expectations** (updated printServiceExpectationsWith):
- Service states colored appropriately
- Maintains alignment with color codes

**5. Stack Status Line** (updated statusComposeStack):
- "running" shown in green
- "stopped" shown in gray

## Example Output

### Before (No Colors):
```
Stack status: running (process-compose)
Process Compose:
• nats       status: Running      health: Ready    restarts: 0
• pocketbase status: Pending      health: Starting restarts: 0
• caddy      status: Failed       health: -        restarts: 3 exit=1
Services:
• nats       port 4222  status: running     client → 4222
• pocketbase port 8090  status: starting    primary → 8090
• caddy      port 2015  status: stopped     http → 2015
```

### After (With Colors):
```
Stack status: running (process-compose)    # "running" in green
Process Compose:
• nats       status: Running      health: Ready      restarts: 0    # Green/Green
• pocketbase status: Pending      health: Starting   restarts: 0    # Yellow/Yellow
• caddy      status: Failed       health: -          restarts: 3 exit=1  # Red/Gray, exit in red
Services:
• nats       port 4222  status: running     client → 4222    # Green
• pocketbase port 8090  status: starting    primary → 8090   # Yellow
• caddy      port 2015  status: stopped     http → 2015      # Gray
```

## Benefits

1. **Quick Visual Scanning**: Instantly identify problem services (red)
2. **Status Awareness**: Yellow indicates transient states
3. **Consistent Color Language**: Same colors mean same things across output
4. **Watch Mode Enhancement**: Colors make live monitoring much more effective
5. **Professional Appearance**: Modern terminal UI aesthetics

## Compatibility

**Terminal Support**:
- ✅ macOS Terminal
- ✅ iTerm2
- ✅ Linux terminals (xterm, gnome-terminal, etc.)
- ✅ Windows Terminal
- ✅ VS Code integrated terminal
- ⚠️ Windows CMD (limited support, degrades gracefully)

**Graceful Degradation**:
- Color codes are standard ANSI sequences
- Non-color terminals will show escape codes (rare)
- JSON output mode (`--json`) bypasses colors entirely

## Testing

**Test Commands**:
```bash
# View colored status
./core stack status

# Watch mode with colors (even better!)
./core stack status --watch

# JSON mode (no colors)
./core stack status --json
```

**Expected Behavior**:
- Running services: Green text
- Starting services: Yellow text
- Failed services: Red text
- Stopped services: Gray text
- Exit codes: Always red

## Future Enhancements

### Potential Improvements:

1. **Bold for Critical Info**:
   ```go
   colorize("FAILED", colorBold + colorRed)
   ```

2. **Background Colors for Alerts**:
   ```go
   "\033[41m" // Red background
   ```

3. **Environment Variable Control**:
   ```go
   if os.Getenv("NO_COLOR") != "" {
       // Disable colors
   }
   ```

4. **Color Themes**:
   - Light theme (different color palette)
   - High contrast mode
   - Colorblind-friendly schemes

5. **Unicode Symbols**:
   ```
   ✓ nats       Running  Ready
   ⚠ pocketbase Pending  Starting
   ✗ caddy      Failed   -
   ```

6. **Progress Indicators**:
   ```
   ⣾ pocketbase Starting...
   ```

## Implementation Notes

### Why ANSI Codes?

- **Standard**: Supported by all modern terminals
- **Lightweight**: No dependencies required
- **Fast**: Direct terminal control
- **Cross-platform**: Works on Unix, macOS, Windows 10+

### Color Selection Rationale:

- **Green**: Universal "good" signal
- **Yellow**: Warning/transitional (not urgent)
- **Red**: Error/problem (requires attention)
- **Gray**: Neutral/inactive
- **Blue**: Informational (completed but not active)

### Padding Considerations:

ANSI codes don't count toward string length, so formatting strings need adjustment:
```go
// Correct: Format before colorizing
colorize(fmt.Sprintf("%-12s", status), color)

// Wrong: Would break alignment
fmt.Sprintf("%-12s", colorize(status, color))
```

## Related Work

- Watch Mode: [SESSION_2025-10-16_TODO_IMPROVEMENTS.md](SESSION_2025-10-16_TODO_IMPROVEMENTS.md)
- Stack Status: [pkg/runtime/cli/stack.go](../../pkg/runtime/cli/stack.go)
- ANSI Standard: [ECMA-48](https://www.ecma-international.org/publications-and-standards/standards/ecma-48/)

## Testing Status

- ✅ Code complete
- ⏳ Build pending (dependency downloads)
- ⏳ Visual testing pending
- ⏳ Watch mode color testing pending

## Files Modified

- `pkg/runtime/cli/stack.go`:
  - Lines 31-45: Color constants and helper
  - Lines 619-675: printComposeStates with colors
  - Lines 562-586: printServiceExpectationsWith with colors  
  - Lines 1173-1178: Stack status line colors

---

**Date**: 2025-10-16
**Status**: Code Complete, Testing Pending
**Impact**: High - Significantly improves UX
