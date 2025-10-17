# Service Client Pattern - How Tooling & Services Access Core Services

## The Question

> "core/pkg/runtime/cli exists and has stuff for nats, pb and caddy. But i think its generic for service aspects? i wonder what is the right way to expose nats, caddy and pb then for tooling and other services in the future that will use this?"

## Current Structure

### 1. Service Implementation
**Location**: `services/{service}/`
- `service.go` - Service runner, spec loader, binary management
- `service.json` - Service manifest (ports, env, process config)
- Service-specific files (e.g., `auth.go` for PocketBase)

**Purpose**: Runs the actual service as a process

### 2. CLI Commands
**Location**: `pkg/runtime/cli/{service}.go`
- `newPocketBaseCommand()` - CLI commands: `run`, `ensure`, `spec`
- `newNATSCommand()` - CLI commands
- `newCaddyCommand()` - CLI commands

**Purpose**: CLI for operators (manual service management)

### 3. Runtime Config
**Location**: `pkg/runtime/config/config.go`
- `Services.PocketBase` - Service URL
- `Services.NATS` - Service URL
- `Services.Caddy` - Service URL

**Purpose**: Central source of truth for service URLs

## The Right Pattern for Client Access

### Three Access Levels

```
Level 1: URL Access (Read-only)
├─ pkg/runtime/config.Load().Services.PocketBase
├─ "What URL is PocketBase running on?"
└─ Used by: Any code that needs to know service locations

Level 2: Client Libraries (Official SDKs)
├─ github.com/nats-io/nats.go
├─ github.com/pocketbase/pocketbase SDK
├─ github.com/caddyserver/caddy v2 client (if exists)
└─ Used by: Code that needs to interact with services

Level 3: Core Service Helpers (Convenience wrappers)
├─ pkg/shared/{service}client/ (if needed)
├─ Wraps official SDK with config integration
└─ Used by: Core services that need common patterns
```

### Level 1: URL Access (Already Done!)

**Current Implementation**:
```go
// Any service or tooling code
cfg := config.Load()
pbURL := cfg.Services.PocketBase  // "http://127.0.0.1:8090"
natsURL := cfg.Services.NATS       // "nats://127.0.0.1:4222"
```

**This is correct and sufficient for**:
- Getting service URLs
- Health checks
- HTTP requests
- Passing URLs to official SDKs

### Level 2: Official SDKs (Use Directly)

**NATS Client**:
```go
import "github.com/nats-io/nats.go"

cfg := config.Load()
nc, err := nats.Connect(cfg.Services.NATS)
// Use official NATS client
```

**PocketBase Client**:
```go
import "github.com/pocketbase/pocketbase"

cfg := config.Load()
client := pocketbase.NewClient(cfg.Services.PocketBase)
// Use official PocketBase SDK
```

**Caddy Client** (if admin API needed):
```go
import "net/http"

cfg := config.Load()
resp, err := http.Post(cfg.Services.Caddy + "/config/...", ...)
// Use Caddy's HTTP admin API
```

**Recommendation**: Services should **use official SDKs directly** with URLs from runtime config.

### Level 3: Core Helpers (Only If Common Patterns Emerge)

**When to create `pkg/shared/{service}client/`**:
- Multiple services need the same setup pattern
- Complex authentication/connection logic
- Retry/reconnection logic
- Service-specific error handling

**Example: IF we had repetitive NATS setup**:
```go
// pkg/shared/natsclient/client.go
package natsclient

import (
    "github.com/nats-io/nats.go"
    "github.com/joeblew999/infra/core/pkg/runtime/config"
)

// Connect creates a NATS connection with core defaults
func Connect(cfg config.Settings) (*nats.Conn, error) {
    return nats.Connect(cfg.Services.NATS,
        nats.Name("core-service"),
        nats.MaxReconnects(-1),
        nats.ReconnectWait(1*time.Second),
    )
}

// ConnectJetStream connects and sets up JetStream
func ConnectJetStream(cfg config.Settings) (nats.JetStreamContext, error) {
    nc, err := Connect(cfg)
    if err != nil {
        return nil, err
    }
    return nc.JetStream()
}
```

**But this might be overkill!** Only create if we see the pattern repeated 3+ times.

## Recommended Approach

### For Tooling (tooling/pkg/*)

**Direct SDK usage with runtime config**:
```go
// tooling/pkg/deploy/deploy.go
import (
    "github.com/pocketbase/pocketbase"
    runtimeconfig "github.com/joeblew999/infra/core/pkg/runtime/config"
)

func DeployToPocketBase() error {
    cfg := runtimeconfig.Load()
    client := pocketbase.NewClient(cfg.Services.PocketBase)

    // Use client...
    return nil
}
```

### For Core Services (services/deck, services/bento, etc.)

**Same pattern - direct SDK usage**:
```go
// services/deck/service.go
import (
    "github.com/nats-io/nats.go"
    runtimeconfig "github.com/joeblew999/infra/core/pkg/runtime/config"
)

func Run(ctx context.Context) error {
    cfg := runtimeconfig.Load()
    nc, err := nats.Connect(cfg.Services.NATS)
    if err != nil {
        return err
    }
    defer nc.Close()

    // Service implementation...
}
```

### For Core Internal Code (pkg/runtime/*)

**Already using this pattern**:
```go
// pkg/runtime/cli/execute.go
cfg := runtimeconfig.Load()
store.StartEventStream(cmd.Context(), cfg.Services.NATS)
```

## What About pkg/runtime/cli/{service}.go Files?

These are **CLI commands for operators**, not client access!

**Purpose**:
- `go run . pocketbase run` - Run PocketBase standalone
- `go run . nats ensure` - Ensure NATS binary installed
- `go run . caddy spec` - Show Caddy service spec

**Not for**:
- Programmatic access by other services
- Client library wrappers
- Service-to-service communication

**Keep them as they are** - they serve a different purpose (operator tools).

## Decision Matrix

| Use Case | Solution | Location |
|----------|----------|----------|
| Get service URL | `config.Load().Services.*` | `pkg/runtime/config` |
| Connect to NATS | `nats.Connect(cfg.Services.NATS)` | Official SDK |
| PocketBase client | `pocketbase.NewClient(cfg.Services.PocketBase)` | Official SDK |
| HTTP to Caddy | `http.Post(cfg.Services.Caddy + "/...")` | net/http |
| Repeated pattern (3+ places) | Create `pkg/shared/{service}client/` | Only if needed |
| Operator commands | Keep `pkg/runtime/cli/{service}.go` | Already correct |

## Conclusion

**No new abstraction needed!**

The current architecture is correct:
1. ✅ `pkg/runtime/config` provides service URLs
2. ✅ Services use official SDKs directly
3. ✅ `pkg/runtime/cli/` provides operator commands

**Future**: Only create `pkg/shared/{service}client/` if we see the same connection pattern repeated 3+ times across different services.

## Examples

### Example 1: Tooling Using PocketBase

```go
// tooling/pkg/workflow/deploy.go
package workflow

import (
    "github.com/pocketbase/pocketbase"
    "github.com/joeblew999/infra/core/pkg/runtime/config"
)

func StoreDeploymentMetadata(app string, version string) error {
    cfg := config.Load()
    client := pocketbase.NewClient(cfg.Services.PocketBase)

    // Use PocketBase SDK
    record := map[string]any{
        "app": app,
        "version": version,
        "deployed_at": time.Now(),
    }

    _, err := client.Collection("deployments").Create(record)
    return err
}
```

### Example 2: Deck Service Using NATS

```go
// services/deck/service.go
package deck

import (
    "context"
    "github.com/nats-io/nats.go"
    "github.com/joeblew999/infra/core/pkg/runtime/config"
)

func Run(ctx context.Context) error {
    cfg := config.Load()

    // Connect to NATS
    nc, err := nats.Connect(cfg.Services.NATS)
    if err != nil {
        return err
    }
    defer nc.Close()

    // Subscribe to events
    nc.Subscribe("deck.>", func(msg *nats.Msg) {
        // Handle message
    })

    <-ctx.Done()
    return nil
}
```

### Example 3: Bento Service Using Both

```go
// services/bento/service.go
package bento

import (
    "context"
    "github.com/nats-io/nats.go"
    "github.com/pocketbase/pocketbase"
    "github.com/joeblew999/infra/core/pkg/runtime/config"
)

func Run(ctx context.Context) error {
    cfg := config.Load()

    // Connect to both services
    nc, _ := nats.Connect(cfg.Services.NATS)
    defer nc.Close()

    pb := pocketbase.NewClient(cfg.Services.PocketBase)

    // Use both
    nc.Subscribe("bento.requests", func(msg *nats.Msg) {
        // Process with PocketBase
        pb.Collection("requests").Create(...)
    })

    <-ctx.Done()
    return nil
}
```

## Summary

**Answer to your question**:
- `pkg/runtime/cli/{service}.go` files are for **CLI commands** (operators)
- **Tooling and services** should use:
  1. `config.Load().Services.*` to get URLs
  2. Official SDKs directly (nats.go, pocketbase SDK, etc.)
- **No new abstraction needed** unless we see repeated patterns 3+ times

The architecture is already correct! 🎯
