# Service Integration Architecture

> **Status**: Future work - planning for how runtime services (Bento, Deck, Mox, etc.) will integrate with core platform

## Overview

This document consolidates the service integration architecture, defining:
- **Core vs Runtime Services** - What runs as part of the platform vs what gets added at runtime
- **Integration Patterns** - How services tap into NATS, PocketBase, and Caddy
- **Implementation Strategy** - Practical patterns for building integrated services

## The Three-Layer Architecture

### Layer 1: Core Platform (Always Running)

**Core Services** - Embedded in the runtime binary, always present:

| Service | Role | Why Core? |
|---------|------|-----------|
| **NATS** | Message bus | Event backbone - all services use for pub/sub coordination |
| **PocketBase** | Database/backend | Data foundation - all services use for storage, auth, APIs |
| **Caddy** | HTTP gateway | Reverse proxy - all web UIs proxy through it |
| **Event Adapter** | Observability | Makes all services observable without code changes |

**Location**: `core/pkg/runtime/services/{nats,pocketbase,caddy,event-adapter}/`

**Characteristics**:
- ✅ Compiled into binary via Go library embedding
- ✅ Registered in `LoadBuiltIn()` - always loaded
- ✅ Cannot be removed (other services depend on them)
- ✅ Version-locked to binary (stable platform)

### Layer 2: Runtime Services (Dynamically Addable)

**Runtime Services** - Application services that use the platform:

**Examples**:
- **Bento** - Data transformation/validation pipelines
- **Deck** - SVG visualization from `.dsh` files
- **Mox** - Email server
- **Litestream** - SQLite replication
- **Redis, PostgreSQL** - External databases
- **Custom services** - User-defined

**Location**:
- Service definitions: `/infra/services/{bento,deck,mox}/`
- Manifests: Each service has `service.json` for process-compose integration

**Characteristics**:
- ✅ Filesystem-based discovery via `service.json`
- ✅ Auto-registered by `LoadFromFilesystem()`
- ✅ Can be added/removed without recompiling core
- ✅ Process-compose supervised (health checks, restart policies)
- ✅ Use core platform via `core/pkg/shared` SDK

### Layer 3: Shared Platform SDK

**pkg/shared** - The SDK that runtime services import to access the platform:

```
pkg/shared/
├── bus/          → NATS client helpers (Connect, Publish, Subscribe)
├── pocketbase/   → PocketBase client API (Query, Create, Update)
├── caddy/        → Caddy route registration (RegisterRoute)
├── ui/web/       → Datastar UI integration helpers
├── ui/tui/       → Bubble Tea TUI components
├── config/       → Configuration primitives
├── log/          → Structured logging
└── events/       → Event types
```

**Why separate from pkg/runtime?**
- Runtime services shouldn't import the orchestrator itself (circular dependency)
- `pkg/shared` is the **SDK** - clean interface to platform capabilities
- `pkg/runtime` is the **orchestrator** - composes shared into running system

## Service Integration Patterns

### Pattern A: Custom Go Build (For Go Services We Control)

**Use when**: You control the service source code and it's written in Go (Bento, Deck, Mox)

**Example**: Bento Service

```
/infra/services/bento/
├── service.json          # Process-compose manifest
├── go.mod                # Go module
├── main.go               # Entry point
├── bento/
│   ├── service.go        # Core integration logic
│   ├── nats_components.go # Custom Bento NATS input/output
│   ├── pb_components.go   # Custom Bento PocketBase output
│   └── admin_ui.go        # Admin UI using pkg/shared/ui/web
└── config/
    └── pipeline.yaml     # Default Bento pipeline config
```

**Integration Code**:

```go
// /infra/services/bento/main.go
package main

import (
    "context"
    "github.com/warpstreamlabs/bento/public/service"
    "github.com/joeblew999/infra/core/pkg/shared/bus"
    "github.com/joeblew999/infra/core/pkg/shared/pocketbase"
    "github.com/joeblew999/infra/core/pkg/shared/caddy"
)

func main() {
    ctx := context.Background()

    // Connect to core platform
    nats, _ := bus.Connect("nats://127.0.0.1:4222")
    defer nats.Close()

    pb := pocketbase.Connect("http://127.0.0.1:8090")
    caddy := caddy.Connect("http://127.0.0.1:2019")

    // Register admin UI with Caddy
    caddy.RegisterRoute("bento.localhost", "127.0.0.1:4195")

    // Create custom Bento environment with core-integrated components
    env := service.NewEnvironment()
    env.RegisterInput("core_nats", newNATSInput(nats))
    env.RegisterOutput("core_nats", newNATSOutput(nats))
    env.RegisterOutput("core_pocketbase", newPocketBaseOutput(pb))

    // Run Bento with custom environment
    service.RunCLI(ctx, env)
}
```

**User's Pipeline** (`config/pipeline.yaml`):

```yaml
input:
  core_nats:
    subject: "orders.>"

pipeline:
  processors:
    - mapping: |
        root.processed_at = now()
        root.total = this.items.sum()

output:
  core_pocketbase:
    collection: "processed_orders"
```

**Process Manifest** (`service.json`):

```json
{
  "name": "bento",
  "version": "1.0.0",
  "build": {
    "command": "go build -o bento .",
    "output": "bento"
  },
  "process": {
    "command": "${service_dir}/bento",
    "args": ["run", "${service_dir}/config/pipeline.yaml"],
    "env": {
      "NATS_URL": "nats://127.0.0.1:4222",
      "POCKETBASE_URL": "http://127.0.0.1:8090"
    },
    "compose": {
      "is_daemon": true,
      "depends_on": {
        "nats": {"condition": "process_healthy"},
        "pocketbase": {"condition": "process_healthy"}
      },
      "readiness_probe": {
        "http_get": {"url": "http://127.0.0.1:4195/ready"},
        "period_seconds": 10
      }
    }
  }
}
```

**Build Process**:

```bash
# Core discovers service during `stack up`
cd /infra/services/bento
go build -o bento .

# Binary is self-contained, imports from core/pkg/shared
# Process-compose supervises execution
```

### Pattern B: External Binary (For Services We Don't Control)

**Use when**: Official binaries from upstream projects (Redis, PostgreSQL, external tools)

**Example**: Redis Service

```
/infra/services/redis/
├── service.json          # Process-compose manifest only
└── config/
    └── redis.conf        # Redis configuration
```

**Process Manifest** (`service.json`):

```json
{
  "name": "redis",
  "version": "7.2.0",
  "binaries": [{
    "name": "redis-server",
    "source": "download",
    "url": "https://download.redis.io/releases/redis-7.2.0.tar.gz",
    "extract": {"type": "tar.gz", "build": "make"},
    "binary_path": "src/redis-server"
  }],
  "process": {
    "command": "${dep.redis-server}",
    "args": ["${service_dir}/config/redis.conf"],
    "compose": {
      "is_daemon": true,
      "readiness_probe": {
        "exec": {"command": "redis-cli ping"},
        "period_seconds": 5
      }
    }
  }
}
```

**No Go code required** - just manifest + config files.

## Shared Platform APIs

Runtime services access the platform through `pkg/shared`:

### NATS Client API

```go
package bus

type Client struct {
    conn *nats.Conn
    js   nats.JetStreamContext
}

func Connect(url string) (*Client, error)
func (c *Client) Publish(subject string, data []byte) error
func (c *Client) Subscribe(subject string, handler nats.MsgHandler) (*nats.Subscription, error)
func (c *Client) JetStream() nats.JetStreamContext
func (c *Client) Close()
```

### PocketBase Client API

```go
package pocketbase

type Client struct {
    baseURL string
    http    *http.Client
}

func Connect(baseURL string) *Client
func (c *Client) Query(collection string, filter string) (*Result, error)
func (c *Client) Create(collection string, data map[string]interface{}) (*Record, error)
func (c *Client) Update(collection, id string, data map[string]interface{}) (*Record, error)
func (c *Client) Realtime(collection string) (*RealtimeSubscription, error)
```

### Caddy Client API

```go
package caddy

type Client struct {
    adminURL string
    http     *http.Client
}

func Connect(adminURL string) *Client
func (c *Client) RegisterRoute(pattern, upstream string) error
func (c *Client) RemoveRoute(pattern string) error
func (c *Client) ReverseProxy(pattern, upstream string, opts *ProxyOptions) error
```

### UI Integration Helpers

```go
package web

// SSE streaming from NATS to Datastar
func StreamNATSToSSE(w http.ResponseWriter, nats *bus.Client, subject string)

// HTTP handler registration
func RegisterDatastarRoutes(mux *http.ServeMux, handlers map[string]http.HandlerFunc)

// Common Datastar fragments
func RenderFragment(name string, data interface{}) template.HTML
```

## Service Directory Structure

Services are organized in `/infra/services/` (mirrors `core/services/` structure):

```
/infra/services/
├── bento/                  # Custom Go build
│   ├── service.json
│   ├── go.mod
│   ├── main.go
│   └── config/
├── deck/                   # Custom Go build
│   ├── service.json
│   ├── go.mod
│   ├── main.go
│   └── config/
├── redis/                  # External binary
│   ├── service.json
│   └── config/
└── postgres/               # External binary
    ├── service.json
    └── config/
```

**Why `/infra/services/` instead of `core/services/`?**

- `core/services/` = Core platform services (NATS, PocketBase, Caddy, EventAdapter) - part of the binary
- `/infra/services/` = Runtime-addable services (Bento, Deck, Redis, etc.) - discovered at runtime
- Mirrors the Core vs Runtime distinction
- Keeps core binary lean - runtime services are optional

## Complete User Flow: Adding Bento

### 1. User Creates Bento Service

```bash
cd /infra/services
mkdir -p bento
cd bento

# Initialize Go module
go mod init github.com/joeblew999/infra/services/bento

# Add dependencies
go get github.com/warpstreamlabs/bento/public/service@latest
go get github.com/joeblew999/infra/core/pkg/shared@latest

# Create main.go (see Pattern A above)
# Create service.json (see Pattern A above)
```

### 2. User Starts Stack

```bash
cd /infra/core
go run . stack up
```

**What happens**:

1. `LoadBuiltIn()` registers core services (NATS, PocketBase, Caddy, EventAdapter)
2. `LoadFromFilesystem("/infra/services")` discovers `/infra/services/bento/service.json`
3. `BuildService("bento")` runs `go build` if needed
4. `GenerateComposeConfig()` creates process-compose.yaml with all services
5. `ExecuteCompose()` starts process-compose with dependency-aware ordering:
   - NATS starts first
   - PocketBase waits for NATS
   - Caddy waits for PocketBase
   - EventAdapter waits for NATS
   - **Bento waits for NATS + PocketBase** (per service.json depends_on)

### 3. Bento Runs with Full Integration

```
Bento binary starts
  ↓
Imports core/pkg/shared/bus, pocketbase, caddy
  ↓
Connects to NATS (127.0.0.1:4222)
Connects to PocketBase (127.0.0.1:8090)
Connects to Caddy admin (127.0.0.1:2019)
  ↓
Registers route: bento.localhost → 127.0.0.1:4195
  ↓
Loads custom components (core_nats input, core_pocketbase output)
  ↓
Reads pipeline: /infra/services/bento/config/pipeline.yaml
  ↓
Starts processing:
  - Subscribes to NATS "orders.>"
  - Transforms data
  - Writes to PocketBase "processed_orders"
  - Admin UI available at http://bento.localhost
```

### 4. User Accesses Bento

```bash
# View Bento admin UI
open http://bento.localhost

# Bento UI served at :4195, proxied by Caddy
```

## Migration Path

For existing services in old architecture that need migration:

### Step 1: Create Service Directory

```bash
mkdir -p /infra/services/myservice
cd /infra/services/myservice
```

### Step 2: Choose Pattern

- **Go service you control?** → Use Pattern A (custom build with core/pkg/shared imports)
- **External binary?** → Use Pattern B (download + manifest)

### Step 3: Create Manifest

Create `service.json` with process-compose configuration (see examples above).

### Step 4: Add Core Integration (if Pattern A)

```go
import (
    "github.com/joeblew999/infra/core/pkg/shared/bus"
    "github.com/joeblew999/infra/core/pkg/shared/pocketbase"
    "github.com/joeblew999/infra/core/pkg/shared/caddy"
)

// Connect to platform
nats, _ := bus.Connect("")
pb := pocketbase.Connect("")
caddy := caddy.Connect("")

// Use platform APIs
nats.Publish("events.myservice.started", []byte("{}"))
pb.Create("myservice_data", data)
caddy.RegisterRoute("myservice.localhost", "127.0.0.1:8080")
```

### Step 5: Test

```bash
cd /infra/core
go run . stack up

# Verify service appears in process list
go run . stack process list

# Check health
go run . stack process status myservice
```

## Implementation Status

**Currently Exists**:
- ✅ Core services (NATS, PocketBase, Caddy) - running in core
- ✅ `pkg/shared` infrastructure (config, log, events, controller)
- ✅ Service registry and manifest loading
- ✅ Process-compose generation

**Not Yet Implemented** (docs-future):
- ❌ `pkg/shared/bus` - NATS client helpers
- ❌ `pkg/shared/pocketbase` - PocketBase client API
- ❌ `pkg/shared/caddy` - Caddy route registration API
- ❌ `pkg/shared/ui/web` - Datastar SSE/fragment helpers
- ❌ Bento service implementation
- ❌ Deck service implementation
- ❌ Event adapter observability service

## Next Steps

See [/infra/services/](../../services/) for Deck and Bento implementation planning.

See [../features/observability/](../features/observability/) for Event Adapter planning.

See `TODO.md` for prioritized implementation tasks.
