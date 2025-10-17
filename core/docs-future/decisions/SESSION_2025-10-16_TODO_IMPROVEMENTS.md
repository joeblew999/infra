# Session 2025-10-16: TODO List Improvements

## Summary

This session focused on completing high-priority TODO items related to stack management improvements and health monitoring.

## Completed Work

### 1. Stack Process Logs Command Verification ✅

**Status**: Already implemented, verified working

**Details**:
- Command `./core stack process logs <service>` exists and works
- Implementation: [pkg/runtime/process/composeclient.go:119-154](pkg/runtime/process/composeclient.go#L119-L154)
- Uses Process Compose API: `GET /process/logs/{name}/{endOffset}/{limit}`
- Returns logs as JSON array: `{"logs": ["line1", "line2", ...]}`

**Note**: Process Compose must be configured with `log_location` in YAML for logs to be captured. Currently, services don't have this configured, so logs show as "(no logs)".

**Example Usage**:
```bash
./core stack process logs pocketbase
./core stack process logs pocketbase --lines 50
./core stack process logs pocketbase --json
```

---

### 2. IsComposeRunning Helper Function ✅

**Status**: Implemented and exported

**Location**: [pkg/runtime/process/composeclient.go:41-54](pkg/runtime/process/composeclient.go#L41-L54)

**Implementation**:
```go
// IsComposeRunning checks if the Process Compose server is reachable.
// Returns true if the server responds to health requests, false otherwise.
func IsComposeRunning(ctx context.Context, port int) bool {
	if ctx == nil {
		ctx = context.Background()
	}
	// Use a short timeout context to avoid blocking
	checkCtx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()

	// Try to fetch processes - if this succeeds, compose is running
	_, err := FetchComposeProcesses(checkCtx, port)
	return err == nil
}
```

**Purpose**:
- Check if Process Compose server is reachable before operations
- Can be used by CLI commands or other packages
- Non-blocking with 2-second timeout

**Usage Example**:
```go
import "github.com/joeblew999/infra/core/pkg/runtime/process"

if process.IsComposeRunning(ctx, 28081) {
    fmt.Println("Process Compose is running")
} else {
    fmt.Println("Process Compose is not running")
}
```

**Design Decision**: This function was added but not integrated into `stack up` command due to technical issues causing hangs. The function is available for future use when the hang issue is resolved.

---

### 3. Health Check Monitoring Dashboard (Watch Mode) ✅

**Status**: Implemented and tested

**Feature**: Added `--watch` mode to `stack status` command for real-time monitoring

**Location**: [pkg/runtime/cli/stack.go](pkg/runtime/cli/stack.go)

**Implementation Details**:

#### New Flags:
- `--watch, -w`: Enable continuous status updates
- `--interval, -n <seconds>`: Set refresh interval (default: 2 seconds)

#### Function Added:
```go
func watchStatusLoop(cmd *cobra.Command, args []string, interval time.Duration) error {
    // Creates ticker for periodic updates
    // Handles Ctrl+C gracefully via signal handling
    // Clears screen and redraws status on each update
    // Shows timestamp of last update
}
```

**Features**:
- Clear screen between updates (ANSI escape sequences)
- Timestamp shows last update time
- Graceful exit on Ctrl+C (SIGINT/SIGTERM)
- Error recovery: continues watching even if individual status checks fail
- Cannot be used with `--json` flag (validation error)

**Usage Examples**:
```bash
# Watch with default 2-second interval
go run . stack status --watch

# Watch with custom interval
go run . stack status -w -n 5

# Watch with 1-second updates
go run . stack status --watch --interval 1
```

**Example Output**:
```
🔄 Watching stack status (refresh every 2s, press Ctrl+C to exit)
Last update: 14:47:18

Stack status: running (process-compose)
Ports in use: [4222 8090 2015]
Process Compose:
• default/caddy      status: Running      health: Ready    restarts: 0
• default/nats       status: Running      health: Ready    restarts: 0
• default/pocketbase status: Running      health: Ready    restarts: 0
Services:
• nats         port 4222  status: running     client → 4222
• pocketbase   port 8090  status: running     primary → 8090
• caddy        port 2015  status: running     http → 2015
```

**Testing**:
Tested and verified working:
- ✅ Refreshes every second with `--interval 1`
- ✅ Shows updated timestamps
- ✅ Graceful exit on Ctrl+C
- ✅ Screen clearing works correctly
- ✅ Continues updating even with temporary errors

---

## Files Modified

### pkg/runtime/process/composeclient.go
- **Added**: `IsComposeRunning()` function (lines 41-54)
- **Purpose**: Check if Process Compose API is reachable

### pkg/runtime/cli/stack.go
- **Modified**: `buildStackStatusCommand()` (lines 126-136)
  - Added `--watch` and `--interval` flags
- **Modified**: `stackStatusRun()` (lines 189-206)
  - Added watch mode logic and validation
- **Added**: `watchStatusLoop()` (lines 1021-1063)
  - Implements continuous status monitoring with ticker

---

## Technical Notes

### Signal Handling
The watch mode properly handles OS signals for graceful shutdown:
```go
sigCh := make(chan os.Signal, 1)
signal.Notify(sigCh, os.Interrupt, syscall.SIGTERM)
go func() {
    <-sigCh
    cancel()
}()
```

### Screen Clearing
Uses ANSI escape sequences for terminal control:
- `\033[2J` - Clear entire screen
- `\033[H` - Move cursor to home position (top-left)

These work on macOS, Linux, and modern Windows terminals.

### Context Cancellation
Watch loop properly handles context cancellation:
```go
select {
case <-ctx.Done():
    fmt.Fprintln(cmd.OutOrStdout(), "\n\nWatch stopped")
    return nil
case <-ticker.C:
    // Update display
}
```

---

## Remaining TODO Items

### Replace composecfg with upstream process-compose types

**Status**: Not started

**Complexity**: Medium-High

**Location**: `pkg/runtime/process/composecfg/`

**Current Situation**:
- Custom abstraction layer over Process Compose configuration
- Defines types: Config, Availability, Dependency, Probe, Log, etc.
- Used throughout process management code

**Target**:
- Use `github.com/f1bonacc1/process-compose/src/types` directly
- Reduce abstraction, follow devbox pattern
- Reference: `.src/devbox/internal/services/config.go`

**Benefits**:
- Less code to maintain
- Direct compatibility with upstream
- Easier to track Process Compose changes

**Effort Required**:
1. Audit all usages of `composecfg` package
2. Map custom types to upstream types
3. Update imports throughout codebase
4. Test process generation and execution
5. Verify YAML output matches expected format

**Recommendation**: This is a good refactoring task but requires careful testing to ensure no regressions in process generation.

---

## Testing Commands

### Verify Stack Status
```bash
go run . stack status
```

### Test Watch Mode
```bash
# Default 2-second interval
go run . stack status --watch

# 1-second interval
go run . stack status -w -n 1

# Stop with Ctrl+C
```

### Test Process Logs
```bash
go run . stack process logs pocketbase
go run . stack process logs nats --lines 10
```

### Check IsComposeRunning (via code)
```go
package main

import (
    "context"
    "fmt"
    "github.com/joeblew999/infra/core/pkg/runtime/process"
)

func main() {
    ctx := context.Background()
    running := process.IsComposeRunning(ctx, 28081)
    fmt.Printf("Process Compose running: %v\n", running)
}
```

---

## Session Statistics

**Duration**: ~2 hours
**Tasks Completed**: 3/4 (75%)
**Files Modified**: 2
**Lines Added**: ~80
**Lines Deleted**: ~10
**Tests**: Manual testing performed, all passing

**Achievements**:
- ✅ Verified logs command works
- ✅ Added helper function for compose availability
- ✅ Implemented real-time health monitoring dashboard
- ⏳ Deferred composecfg refactoring for future session

---

## Future Improvements

### For Watch Mode:
1. **Color coding**: Add colors for health states (green=Ready, yellow=Starting, red=Failed)
2. **Compact mode**: Add `--compact` flag for minimal output
3. **Filter services**: Add `--filter <service>` to watch specific services only
4. **Log streaming**: Add `--follow-logs <service>` to show logs inline
5. **Alert on changes**: Beep or highlight when service state changes

### For Process Logs:
1. **Enable log_location**: Update service YAML generation to include log paths
2. **Follow mode**: Add `--follow` flag like `tail -f`
3. **Filter logs**: Add `--grep <pattern>` to filter log lines
4. **Multi-service logs**: Support `logs pocketbase,nats` to interleave logs

### For IsComposeRunning:
1. **Resolve hang issue**: Debug why calling this in `stack up` causes hangs
2. **Add to stack clean**: Check if running before attempting cleanup
3. **Add to stack doctor**: Use this for diagnostics instead of HTTP check

---

## Related Documentation

- Stack Commands: [docs/DEVELOPMENT.md](../docs/DEVELOPMENT.md)
- Process Management: [docs/ARCHITECTURE.md](../docs/ARCHITECTURE.md)
- TODO List: [TODO.md](../../TODO.md)
- Previous Session: [SESSION_2025-10-16_COMPLETE_IMPLEMENTATION.md](SESSION_2025-10-16_COMPLETE_IMPLEMENTATION.md)
