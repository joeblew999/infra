# Hardcoded URL Cleanup

**Date**: 2025-10-16 (continued session)

## What Was Done

After implementing the config consolidation architecture, we replaced hardcoded service URLs with runtime config throughout the CLI.

### Files Modified

#### 1. `pkg/runtime/cli/execute.go`

**Before**:
```go
// Hardcoded NATS URL
store.StartEventStream(cmd.Context(), "nats://127.0.0.1:4222")
```

**After**:
```go
// From runtime config
cfg := runtimeconfig.Load()
store.StartEventStream(cmd.Context(), cfg.Services.NATS)
```

**Locations**: Two places - TUI command (line 132) and Web command (line 180)

#### 2. `pkg/runtime/cli/stack.go`

**Health Check Updates** (line 320):
```go
// Before: Hardcoded URLs
healthChecks := []struct{}{
    {"NATS", "http://127.0.0.1:8222/healthz", 8222},
    {"PocketBase", "http://127.0.0.1:8090/api/health", 8090},
    {"Caddy", "http://127.0.0.1:2015/api/health", 2015},
}

// After: From runtime config
cfg := runtimecfg.Load()
healthChecks := []struct{}{
    {"NATS", cfg.Services.NATSHTtp + "/healthz", 8222},
    {"PocketBase", cfg.Services.PocketBase + "/api/health", 8090},
    {"Caddy", cfg.Services.Caddy + "/api/health", 2015},
}
```

**Flag Default Updates** (lines 1244 and 1340):
```go
// Before: Hardcoded default
cmd.Flags().StringVar(&natsURL, "nats-url", "nats://127.0.0.1:4222", "NATS server URL")

// After: From runtime config
cmd.Flags().StringVar(&natsURL, "nats-url", runtimecfg.Load().Services.NATS, "NATS server URL")
```

### Files NOT Modified (Intentionally)

#### `pkg/shared/observability/consumer.go` and `adapter.go`

These files are in `pkg/shared/` layer and have hardcoded defaults like:
```go
if natsURL == "" {
    natsURL = "nats://127.0.0.1:4222"  // Fallback default
}
```

**Why NOT changed**:
- `pkg/shared/` packages cannot import `pkg/runtime/config` (breaks layering)
- These are fallback defaults when no URL is provided
- Callers from `pkg/runtime/` pass the URL from config

**Correct pattern**:
```go
// Caller in pkg/runtime/ provides URL from config
cfg := config.Load()
consumer, _ := events.NewConsumer(cfg.Services.NATS)

// Consumer uses provided URL, or falls back to default if empty
```

#### Test files and documentation

- `pkg/testing/webgui/client_test.go` - Test files can have hardcoded URLs
- `pkg/testing/webgui/README.md` - Documentation examples
- `pkg/shared/secrets/doc.go` - Example code in comments

### Benefits

1. **Single source of truth**: Service URLs come from `config.Load().Services`
2. **Environment variable support**: URLs can be overridden via `POCKETBASE_URL`, `NATS_URL`
3. **Easier testing**: Can inject custom URLs for integration tests
4. **Self-documenting**: `cfg.Services.PocketBase` is clearer than magic strings
5. **Future-proof**: When we derive URLs from service registry, changes propagate automatically

### Verification

All builds pass:
- ✅ `go build ./pkg/runtime/cli/...`
- ✅ `go build ./...`

## Summary

Replaced 6 hardcoded URL references with runtime config access:
- 2 in `execute.go` (NATS event stream)
- 4 in `stack.go` (health checks + flag defaults)

Remaining hardcoded URLs are in:
- `pkg/shared/` (fallback defaults - correct)
- Test files (acceptable)
- Documentation (acceptable)

The runtime now consistently uses `config.Load().Services.*` for service URLs!
