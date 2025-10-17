# Session 2025-10-16: Log Location Investigation

## Summary

This session investigated adding `log_location` configuration to process-compose YAML to enable the `stack process logs` command to capture and display service logs.

## Current Status

**Result**: Partial implementation - code added but log capture not working yet

## Work Completed

###  1. Added log_location to Process YAML Generation

**Files Modified**:
- [pkg/runtime/process/processcompose.go](pkg/runtime/process/processcompose.go)

**Changes**:

1. **Create logs directory** (lines 48-52):
```go
// Create logs directory for process output
logsDir := filepath.Join(stateDir, "logs")
if err := os.MkdirAll(logsDir, 0o755); err != nil {
    return "", fmt.Errorf("create logs dir: %w", err)
}
```

2. **Add log_location to each process** (lines 270-274):
```go
// Add log_location if not already set via overrides
if _, hasLog := entry["log_location"]; !hasLog {
    // Use relative path from working_dir
    entry["log_location"] = ".core-stack/logs"
}
```

### 2. Generated YAML Verification

**Result**: ✅ log_location successfully added to YAML

Generated `.core-stack/process-compose.yaml`:
```yaml
processes:
    nats:
        command: .dep/nats
        log_location: .core-stack/logs  # ← Added successfully
        working_dir: .
    pocketbase:
        command: .dep/pocketbase
        log_location: .core-stack/logs  # ← Added successfully
        working_dir: .
    caddy:
        command: .dep/caddy
        log_location: .core-stack/logs  # ← Added successfully
        working_dir: .
```

### 3. Log Capture Testing

**Result**: ❌ Logs not being captured

**Test Results**:
```bash
# Command works but returns no logs
$ ./core stack process logs nats --lines 20
Logs for nats:
(no logs)

# API also returns empty
$ curl http://127.0.0.1:28081/process/logs/nats/0/20
{"logs":[]}

# Logs directory exists but is empty
$ ls -la .core-stack/logs/
total 0
drwxr-xr-x  2 apple  staff   64 16 Oct 15:04 .
drwxr-xr-x  4 apple  staff  128 16 Oct 15:06 ..
```

## Issues Encountered

### Issue 1: Stack Up Command Hangs

**Problem**: `go run . stack up` and `./core stack up` both hang indefinitely

**Symptoms**:
- Command starts but never completes
- No output or errors
- Must be killed with Ctrl+C or SIGKILL
- Happens with both `--detach` and foreground modes

**Workaround**: Start process-compose directly:
```bash
.dep/process-compose --config .core-stack/process-compose.yaml \
    --port 28081 up --keep-project --tui=false --detached
```

**Status**: ⚠️ Blocking issue - needs investigation

### Issue 2: Log Capture Not Working

**Problem**: Even with `log_location` configured, process-compose doesn't capture logs

**Investigation Findings**:

1. **Process-Compose Source Code Review**:
   - Checked `../.src/process-compose/src/types/process.go`
   - `LogLocation` is a valid field: `LogLocation string \`yaml:"log_location,omitempty"\``
   - Used by projectrunner to create per-process loggers

2. **Configuration Format**:
   - Test files show simple string: `LogLocation: "log"`
   - Our configuration: `log_location: .core-stack/logs`
   - Format appears correct

3. **Possible Causes**:
   - `log_location` might need a **filename** not a **directory**
   - May need additional `log_configuration` section
   - Process-compose version mismatch with upstream types
   - Logger initialization might require specific flags

4. **API Behavior**:
   - `/process/logs/{name}` endpoint exists and responds
   - Returns `{"logs":[]}` - API works but no logs stored
   - Suggests process-compose is running correctly but not capturing output

## Process-Compose Log Configuration

### From Source Code Analysis

Based on `../.src/process-compose/src/types/process.go`:

```go
type ProcessConfig struct {
    LogLocation  string        `yaml:"log_location,omitempty"`
    LoggerConfig *LoggerConfig `yaml:"log_configuration,omitempty"`
    // ... other fields
}

type LoggerConfig struct {
    AddTimestamp  bool   `yaml:"add_timestamp,omitempty"`
    NoMetadata    bool   `yaml:"no_metadata,omitempty"`
    FlushEachLine bool   `yaml:"flush_each_line,omitempty"`
    MaxSize       int    `yaml:"max_size_mb,omitempty"`
    MaxAge        int    `yaml:"max_age_days,omitempty"`
    Compress      bool   `yaml:"compress,omitempty"`
    NoColor       bool   `yaml:"no_color,omitempty"`
    NoFile        bool   `yaml:"no_file,omitempty"`
}
```

### Possible Solutions to Try

#### Option 1: Use Per-Process Filenames
```yaml
processes:
    nats:
        log_location: .core-stack/logs/nats.log
    pocketbase:
        log_location: .core-stack/logs/pocketbase.log
    caddy:
        log_location: .core-stack/logs/caddy.log
```

#### Option 2: Add Logger Configuration
```yaml
processes:
    nats:
        log_location: .core-stack/logs/nats.log
        log_configuration:
            add_timestamp: true
            flush_each_line: true
            max_size_mb: 10
```

#### Option 3: Project-Level Logging
```yaml
version: "0.5"
log_location: .core-stack/logs/processes.log
log_configuration:
    add_timestamp: true
processes:
    # ... processes
```

## Recommendations

### Immediate Next Steps

1. **Try Per-Process Filenames**:
   - Modify `composeProcessEntry()` to generate unique log file per process
   - Pattern: `.core-stack/logs/{process-name}.log`

2. **Add Logger Configuration**:
   - Add `log_configuration` section to each process
   - Enable `add_timestamp` and `flush_each_line`

3. **Test with Minimal Config**:
   - Create simple test YAML with one process
   - Verify log capture works standalone
   - Compare with our generated YAML

4. **Check Process-Compose Version**:
   - Verify version matches upstream types
   - Check if log capture changed between versions

### Debug Stack Up Hang

**Priority**: High - blocking all testing

**Approach**:
1. Add debug logging to `ExecuteCompose()` function
2. Check if hang is during config generation or process-compose startup
3. Test with minimal YAML (remove health probes, dependencies)
4. Compare with working devbox implementation

### Alternative Approach: In-Memory Logs

**If file logging continues to fail**:

Process-compose may store logs in memory by default and serve them via API. The `/process/logs` endpoint works - it just returns empty because:
- Processes might not be outputting to stdout/stderr
- Process-compose might need `--no-server` flag disabled
- TUI mode might capture logs differently than API mode

**Test**: Run services with explicit stdout output and check API again.

## Files Modified

### pkg/runtime/process/processcompose.go
- **Lines 48-52**: Create `.core-stack/logs` directory
- **Lines 270-274**: Add `log_location` to process entries

## Testing Commands

### Manual Process-Compose Start
```bash
# Stop any running stack
./core stack down

# Start process-compose directly (workaround for hang)
.dep/process-compose --config .core-stack/process-compose.yaml \
    --port 28081 up --keep-project --tui=false --detached
```

### Check Logs
```bash
# Via CLI
./core stack process logs nats --lines 20

# Via API
curl http://127.0.0.1:28081/process/logs/nats/0/20

# Check log files
ls -la .core-stack/logs/
```

### Check Process Status
```bash
./core stack status
```

## Related Issues

### Stack Up Hang

**Symptoms**:
- Both `go run .` and compiled binary hang
- Happens after code changes to add log_location
- No error output or indication of problem

**Possible Causes**:
- Infinite loop in config generation
- Deadlock in process startup
- Issue with new log directory creation
- Context cancellation problem

**Investigation Needed**:
- Add instrumentation/logging to trace execution
- Use debugger to find hang location
- Test with reverted changes

## Future Work

### When Log Capture Works:

1. **Add to Watch Mode**: Show recent logs in `--watch` output
2. **Log Streaming**: Add `--follow` flag like `tail -f`
3. **Log Filtering**: Add `--grep` pattern matching
4. **Multi-Service Logs**: Interleave logs from multiple services
5. **Log Rotation**: Configure max size and compression

### Documentation to Add:

1. How to configure per-service log files
2. Log rotation best practices
3. Debugging service issues using logs
4. Log aggregation strategies

## References

- Process-Compose Types: `../.src/process-compose/src/types/process.go`
- Project Runner: `../.src/process-compose/src/app/project_runner.go`
- Devbox Integration: `../.src/devbox/internal/services/`
- Previous Session: [SESSION_2025-10-16_TODO_IMPROVEMENTS.md](SESSION_2025-10-16_TODO_IMPROVEMENTS.md)

---

**Session Date**: 2025-10-16
**Status**: In Progress - Partial Implementation
**Blocking Issue**: Stack up command hangs
**Next Session**: Fix stack up hang, then test per-process log files
