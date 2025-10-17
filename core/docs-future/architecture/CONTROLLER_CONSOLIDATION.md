# Controller Systems Consolidation

## Problem Statement

We currently have THREE different systems all called "controller", causing massive confusion:

1. **`pkg/shared/controller/registry.go`** - Service registry (data structure)
2. **`pkg/runtime/controller/load.go`** - Service loading/registration
3. **`controller/`** - Infrastructure reconciliation service (separate Go module)

The naming collision makes it impossible to understand which "controller" is being referenced in documentation, imports, or discussions.

## Current State Analysis

### System 1: Service Registry (`pkg/shared/controller/`)

**Purpose**: In-memory registry of process-compose services

**Key Types**:
- `ServiceSpec` - Contract for runtime service supervision
- `Registry` - Thread-safe service registry with Register/List/Get

**Dependencies**: Only `pkg/shared/process`

**Used By**: `pkg/runtime/controller/load.go`, runtime CLI, UI

**Pattern Compliance**: ✅ Follows shared/runtime pattern correctly

### System 2: Service Loader (`pkg/runtime/controller/`)

**Purpose**: Loads built-in services (NATS, PocketBase) into the registry

**Key Functions**:
- `LoadBuiltIn()` - Initializes registry with core services
- `registerPocketBase()`, `registerNATS()` - Service registration helpers

**Dependencies**:
- `pkg/shared/controller` (registry)
- `core/services/nats`, `core/services/pocketbase`

**Pattern Compliance**: ✅ Follows shared/runtime pattern correctly (runtime wraps shared)

### System 3: Infrastructure Reconciler (`controller/`)

**Purpose**: Reconcile desired infrastructure state (Fly.io machines, Cloudflare DNS) with reality

**Architecture**:
- Separate Go module (`github.com/joeblew99/infra/core/controller`)
- HTTP API server with SSE event stream
- Reconciliation loop (30s tick + update triggers)
- Provider interfaces for Machines (Fly) and Routing (Cloudflare)

**Key Components**:
- `pkg/spec/` - Desired state spec (`DesiredState`, `Service`, `ScaleSpec`, `RoutingSpec`)
- `pkg/reconcile/` - Reconciliation loop and provider interfaces
- `pkg/apiserver/` - HTTP API + SSE events
- `pkg/providers/cloudflare/` - Cloudflare DNS reconciliation

**Current Dependencies**:
```go
require (
    github.com/cloudflare/cloudflare-go v0.116.0
    gopkg.in/yaml.v3 v3.0.1
)
```

**Pattern Compliance**: ❌ Does NOT follow shared/runtime pattern (separate module)

**Ethos**: Like process-compose but for cloud infrastructure - observe and mutate Fly/Cloudflare state to match desired spec.

## Naming Confusion Impact

### Developer Experience Issues

1. **Import Ambiguity**: `import "controller"` - which controller?
2. **Documentation Confusion**: "the controller does X" - which system?
3. **Architectural Understanding**: New developers can't distinguish service registry from infrastructure reconciliation
4. **Code Navigation**: Three separate `controller/` paths in IDE

### Specific Collisions

- Both have "Service" types (`ServiceSpec` vs `Service`)
- Both manage "desired state" (local services vs infrastructure)
- Both use provider patterns (local registry vs cloud providers)

## Recommended Solution

### 1. Rename Infrastructure Reconciler

**Move**: `controller/` → `services/infra-reconciler/`

**Rationale**:
- Clearly indicates it's a **service** (like NATS, PocketBase)
- Descriptive name: "infrastructure reconciler" vs generic "controller"
- Follows existing `services/` pattern
- Eliminates naming collision

**Module Path**: Keep as separate module `github.com/joeblew999/infra/core/services/infra-reconciler`

### 2. Keep Service Registry As-Is

**Location**: `pkg/shared/controller/` and `pkg/runtime/controller/`

**Rationale**:
- Correctly follows shared/runtime pattern
- Not a standalone service - it's a library
- Used throughout runtime code
- Renaming would break existing imports

**Alternative Consideration**: Could rename to `pkg/shared/registry/` + `pkg/runtime/registry/` but:
- "Registry" is too generic (registry of what?)
- Breaking change across many files
- "controller" makes sense in process-compose context (controller for local services)

### 3. Integrate Infra Reconciler with Observability

Currently the infrastructure reconciler:
- ❌ Does NOT publish events to NATS
- ❌ Does NOT use `pkg/shared/observability`
- ✅ DOES emit SSE events (but separate from process-compose events)

**Recommendation**: Integrate with observability system

```go
// services/infra-reconciler/pkg/reconcile/reconciler.go
import (
    "github.com/joeblew999/infra/core/pkg/shared/observability"
)

func (r *Reconciler) reconcileService(ctx context.Context, svc spec.Service) error {
    // Publish reconciliation events to NATS
    r.adapter.Publish(observability.Event{
        Type: "infra.reconcile.started",
        ProcessID: svc.ID,
        Severity: observability.SeverityInfo,
        Message: fmt.Sprintf("Reconciling service %s", svc.ID),
    })

    runtime, err := r.machines.EnsureMachines(ctx, svc)
    if err != nil {
        r.adapter.Publish(observability.Event{
            Type: "infra.reconcile.failed",
            ProcessID: svc.ID,
            Severity: observability.SeverityError,
            Message: err.Error(),
        })
        return err
    }

    // ... rest of reconciliation
}
```

**Benefits**:
- Unified observability: process-compose + infrastructure events in same stream
- TUI/CLI can display both local and remote service state
- Consistent event patterns across the platform

## Migration Plan

### Phase 1: Move and Rename (Breaking Change)

1. Create `services/infra-reconciler/` directory
2. Move all `controller/` contents to new location
3. Update module path in go.mod
4. Update all imports (should only be in `main.go`)
5. Update process-compose.yaml if controller is managed there
6. Update documentation references

**Estimated Impact**: Low (separate module, minimal external usage)

### Phase 2: Integrate Observability (Enhancement)

1. Add `pkg/shared/observability` dependency to infra-reconciler
2. Create adapter in reconciler initialization
3. Publish events for:
   - Reconciliation cycles (start/complete/fail)
   - Machine changes (created/updated/destroyed)
   - DNS changes (created/updated/deleted)
   - Provider errors
4. Update API to stream observability events via SSE

**Estimated Impact**: Medium (API changes, new NATS dependency)

### Phase 3: Runtime Integration (Optional)

Consider whether infrastructure reconciler should be:
- **Option A**: Standalone service (current) - separate binary, opt-in
- **Option B**: Built-in service - integrated into `services/` and loaded by default
- **Option C**: CLI subcommand - `go run . infra reconcile`

**Recommendation**: Start with Option A (standalone), evaluate Option B later

## Critical Discovery: Code Sharing Needed

### Current State - Duplication Problem

**Controller** (`controller/`):
- ✅ Has Cloudflare provider (reconciles DNS)
- ❌ **NO Fly provider** - `MachinesProvider` is stubbed with `NullMachines{}`
- ❌ Missing `fly-go` dependency
- Uses: `github.com/cloudflare/cloudflare-go v0.116.0`

**Tooling** (`tooling/`):
- ✅ Has Fly deployment (`pkg/fly/deploy.go`)
- ✅ Has Cloudflare DNS (`pkg/cloudflare/dns.go`)
- ✅ Uses `fly-go` client
- Uses: Both `github.com/superfly/fly-go v0.1.55` AND `github.com/cloudflare/cloudflare-go v0.116.0`

### The Real Problem

**Controller was built but never finished** - it's missing the Fly provider! This is why:

1. Controller only reconciles Cloudflare (routing)
2. Controller can't manage Fly machines (capacity)
3. Tooling has working Fly code that controller needs
4. Both have Cloudflare code doing similar things

### Solution Options Reconsidered

#### Option A: Extract Shared Providers (RECOMMENDED)

Create `pkg/shared/providers/` with Fly and Cloudflare clients:

```
pkg/shared/providers/
├── fly/
│   ├── client.go         ← From tooling/pkg/fly/
│   ├── machines.go       ← New: EnsureMachines for controller
│   └── deploy.go         ← From tooling/pkg/fly/deploy.go
└── cloudflare/
    ├── client.go         ← From tooling/pkg/cloudflare/
    ├── dns.go            ← Merge controller + tooling DNS logic
    └── routing.go        ← New: EnsureRouting for controller
```

Then:
- **Controller** imports `pkg/shared/providers/fly` and implements `MachinesProvider`
- **Controller** imports `pkg/shared/providers/cloudflare` and implements `RoutingProvider`
- **Tooling CLI** imports same providers for one-shot operations
- **No duplication**, shared client code, both systems work

**Benefits**:
- Single source of truth for Fly/Cloudflare operations
- Controller finally gets Fly provider
- Tooling CLI becomes thinner (uses shared code)
- Follows existing `pkg/shared/` pattern
- Both systems can evolve together

#### Option B: Keep Separate (REJECTED)

**Problem**: Controller will never be complete without duplicating all of tooling's Fly code.

#### Option C: Merge into Tooling (RECONSIDERED - NOW RECOMMENDED)

**Original concern**: The infrastructure reconciler is fundamentally different from tooling.

**However**: Many tools support both modes in a single binary:

| Tool | One-shot Commands | Long-running Server |
|------|------------------|-------------------|
| **kubectl** | `apply`, `get`, `delete` | `proxy` (API server) |
| **docker** | `run`, `build`, `push` | `daemon` |
| **terraform** | `apply`, `plan` | Enterprise runs as service |
| **Our tool** | `auth`, `workflow deploy` | `reconcile` (NEW) |

**Tooling already has server mode**: `pkg/server/sse/manager.go` runs SSE server for deployment progress!

**Proposed consolidated structure**:
```bash
# Existing commands (imperative)
./core-tool auth fly
./core-tool auth cloudflare
./core-tool workflow deploy --app myapp

# New command (declarative reconciliation)
./core-tool reconcile --spec infra.yaml --addr :4400
```

**Benefits**:
- Single binary deployment
- Shared provider code (already using same cloudflare-go, fly-go)
- Unified tooling experience
- Simpler module structure (no separate controller module)
- Easier to maintain (one codebase, one go.mod)

**Implementation**:
1. Move `controller/pkg/{reconcile,spec}/` → `tooling/pkg/`
2. Merge `controller/pkg/apiserver/` → `tooling/pkg/apiserver/` (tooling already has one!)
3. Add `internal/cli/reconcile.go` - new subcommand
4. Single binary with multiple modes

### Why This Matters

As you said: **"The ethos is a lot like how we manage process compose, but we manage fly and cloudflare too. We need to observe and mutate fly and cloudflare."**

Right now:
- ✅ Process-compose: Observes + mutates local processes
- ⚠️ Controller: Only observes + mutates Cloudflare (missing Fly!)
- ⚠️ Tooling: Can mutate Fly + Cloudflare but doesn't observe or heal drift

**Full solution requires**:
1. Shared provider code (`pkg/shared/providers/`)
2. Controller uses providers for continuous reconciliation
3. Tooling uses providers for one-shot operations
4. Controller integrated with observability (publishes to NATS like process-compose)

## Decision

### RECOMMENDED: Consolidate Controller into Tooling

**Move all controller functionality into tooling as a new `reconcile` subcommand.**

**CRITICAL FUTURE USE CASE**: Tooling will become a **service running in process-compose** that exposes a web GUI for provisioning. This is a **self-similar, fractal architecture**:

1. **Initial bootstrap**: User runs `./core-tool workflow deploy` locally (CLI mode)
2. **First deployment**: Deploys core platform to Fly.io
3. **Self-hosting**: Tooling runs as a service in process-compose on Fly
4. **Web GUI**: Users access tooling GUI (running on Fly) to provision new systems
5. **Reconciliation**: Same tooling instance continuously reconciles infrastructure

This means **tooling MUST support both CLI and server modes** - consolidation is essential!

### The Self-Similar Pattern

**Like a fractal**: The system provisions itself using the same tools it provides to users.

```
┌─────────────────────────────────────────────────────────────┐
│ Developer Laptop (Initial Bootstrap)                        │
├─────────────────────────────────────────────────────────────┤
│ ./core-tool workflow deploy --app my-platform               │
│   ↓ Builds container (ko)                                   │
│   ↓ Deploys to Fly.io                                       │
│   ↓ Configures Cloudflare DNS                               │
└─────────────────────────────────────────────────────────────┘
                          ↓
┌─────────────────────────────────────────────────────────────┐
│ Fly.io (First Deployment)                                   │
├─────────────────────────────────────────────────────────────┤
│ process-compose manages:                                    │
│   • NATS (messaging)                                        │
│   • PocketBase (data)                                       │
│   • Caddy (proxy)                                           │
│   • core-tool serve (BECOMES A SERVICE) ← NEW!             │
│     - Web GUI (Datastar)                                    │
│     - Reconciliation loop                                   │
│     - API for provisioning                                  │
└─────────────────────────────────────────────────────────────┘
                          ↓
┌─────────────────────────────────────────────────────────────┐
│ User accesses Web GUI on Fly                                │
├─────────────────────────────────────────────────────────────┤
│ https://my-platform.fly.dev/provision                       │
│                                                              │
│ User provisions NEW platform via GUI:                       │
│   • Fills form (org, region, domain)                        │
│   • core-tool serve handles request                         │
│   • Deploys another instance to Fly                         │
│   • That instance ALSO runs core-tool serve                 │
│                                                              │
│ ∞ Self-similar: Each platform can provision more platforms  │
└─────────────────────────────────────────────────────────────┘
```

**Key Insight**: The `core-tool` binary is **both the provisioner AND the provisioned service**.

This is why consolidation is perfect:
- CLI mode: Bootstrap first deployment from laptop
- Server mode: Run as service to provision more deployments
- Same code, same logic, different invocation

### Integration with Core Platform

When running as a service, `core-tool serve` becomes a **first-class citizen** of the core platform:

```yaml
# process-compose.yaml (on Fly.io)
services:
  nats:
    command: nats-server --config nats.conf

  pocketbase:
    command: pocketbase serve
    depends_on:
      - nats

  provisioner:  # ← core-tool running as a service
    command: core-tool serve --addr :8080 --enable-gui --enable-reconcile
    depends_on:
      - nats
      - pocketbase
    environment:
      - NATS_URL=nats://localhost:4222
      - POCKETBASE_URL=http://localhost:8090
    # Uses core platform capabilities:
    # - Publishes events to NATS (via pkg/shared/observability)
    # - Stores state in PocketBase (deployment history, credentials)
    # - Reads desired state from PocketBase (infra specs)

  caddy:
    command: caddy run
    depends_on:
      - provisioner
    # Routes:
    # /api/pb/*    → PocketBase
    # /provision/* → provisioner GUI
    # /events      → provisioner SSE
```

**This means**:
1. Provisioner **reads infrastructure specs** from PocketBase
2. Provisioner **publishes deployment events** to NATS (like process-compose does)
3. Provisioner **stores results** in PocketBase
4. UI **subscribes to NATS events** for real-time updates
5. Reconciliation loop **watches PocketBase** for spec changes

**Full circle**: The platform provisions itself and provides provisioning as a service!

### Secrets Management for Self-Provisioning

**Current state** (CLI mode - filesystem):
```
~/.local/share/core/secrets/
├── fly/
│   └── access_token          ← Fly API token (0600)
└── cloudflare/
    └── api_token             ← Cloudflare API token (0600)
```

**Future state** (Service mode - PocketBase):

When running as a service, secrets MUST be stored in PocketBase instead of filesystem:

```go
// PocketBase collections for secrets management
type UserCredentials struct {
    ID              string    // PocketBase record ID
    UserID          string    // User who owns these credentials
    FlyToken        string    // Encrypted Fly API token
    CloudflareToken string    // Encrypted Cloudflare API token
    CreatedAt       time.Time
    UpdatedAt       time.Time
}

type DeploymentSpec struct {
    ID          string    // PocketBase record ID
    UserID      string    // User who created this deployment
    OrgSlug     string    // Fly org slug
    AppName     string    // Fly app name
    Region      string    // Fly region
    Domain      string    // Cloudflare domain
    ZoneName    string    // Cloudflare zone
    Status      string    // pending, deploying, running, failed
    CreatedAt   time.Time
    UpdatedAt   time.Time
}
```

**Secrets flow for web GUI provisioning**:

1. **User authenticates** to web GUI (OAuth via PocketBase)
2. **User provides credentials** via web form:
   - Fly API token (from https://fly.io/user/personal_access_tokens)
   - Cloudflare API token (from https://dash.cloudflare.com/profile/api-tokens)
3. **core-tool serve encrypts and stores** credentials in PocketBase:
   ```go
   // Store in user_credentials collection
   pb.Collection("user_credentials").Create(UserCredentials{
       UserID:          currentUser.ID,
       FlyToken:        encrypt(flyToken),      // Encrypted at rest
       CloudflareToken: encrypt(cfToken),       // Encrypted at rest
   })
   ```
4. **User submits deployment spec** via web form:
   - Org, app name, region, domain
5. **core-tool serve retrieves credentials** from PocketBase:
   ```go
   creds := pb.Collection("user_credentials").
       Filter("user_id", userID).First()

   flyToken := decrypt(creds.FlyToken)
   cfToken := decrypt(creds.CloudflareToken)
   ```
6. **core-tool serve provisions** new platform using user's credentials
7. **core-tool publishes events** to NATS (deployment progress)
8. **Web GUI subscribes** to NATS events (real-time updates via Datastar)

**Security considerations**:
- Tokens encrypted at rest in PocketBase (using PocketBase's built-in encryption)
- Tokens decrypted only when needed for provisioning
- Each user can only access their own credentials
- PocketBase handles authentication/authorization
- Audit trail in PocketBase (who deployed what, when)

**Why PocketBase is perfect for this**:
- ✅ Built-in authentication (OAuth providers)
- ✅ Built-in authorization (record-level rules)
- ✅ Built-in encryption (field-level encryption)
- ✅ Real-time subscriptions (for deployment status updates)
- ✅ REST + Realtime API (Datastar can use both)
- ✅ Admin UI (for debugging)

### Dual-Mode Architecture

The consolidated `core-tool` must support **two execution modes**:

#### CLI Mode (Bootstrap - Local Filesystem)
```bash
# Developer's laptop
./core-tool auth fly
# → Stores token in ~/.local/share/core/secrets/fly/access_token

./core-tool auth cloudflare
# → Stores token in ~/.local/share/core/secrets/cloudflare/api_token

./core-tool workflow deploy --app my-platform
# → Reads tokens from filesystem
# → Deploys to Fly.io (including core-tool as a service)
```

**Token storage**: Filesystem (`~/.local/share/core/secrets/`)

#### Service Mode (Self-Provisioning - PocketBase)
```bash
# Running in process-compose on Fly.io
./core-tool serve \
  --addr :8080 \
  --enable-gui \
  --enable-reconcile \
  --pocketbase-url http://localhost:8090

# Web GUI at https://my-platform.fly.dev/provision
# User flow:
# 1. Login with OAuth (Google, GitHub, etc.)
# 2. Enter Fly + Cloudflare tokens
# 3. Fill deployment form (org, region, domain)
# 4. Submit → core-tool deploys new platform
```

**Token storage**: PocketBase (`user_credentials` collection, encrypted)

#### Abstraction Layer for Secrets

Create `pkg/shared/secrets/` to abstract storage backend:

```go
package secrets

// Backend abstracts credential storage
type Backend interface {
    // SaveFlyToken stores a Fly API token for a user
    SaveFlyToken(ctx context.Context, userID, token string) error

    // LoadFlyToken retrieves a Fly API token for a user
    LoadFlyToken(ctx context.Context, userID string) (string, error)

    // SaveCloudflareToken stores a Cloudflare API token for a user
    SaveCloudflareToken(ctx context.Context, userID, token string) error

    // LoadCloudflareToken retrieves a Cloudflare API token for a user
    LoadCloudflareToken(ctx context.Context, userID string) (string, error)
}

// FilesystemBackend stores secrets in local files (CLI mode)
type FilesystemBackend struct {
    basePath string
}

// PocketBaseBackend stores secrets in PocketBase (service mode)
type PocketBaseBackend struct {
    client *pocketbase.Client
}

// Factory creates the appropriate backend based on environment
func NewBackend(ctx context.Context) (Backend, error) {
    if pbURL := os.Getenv("POCKETBASE_URL"); pbURL != "" {
        // Service mode - use PocketBase
        return NewPocketBaseBackend(pbURL)
    }
    // CLI mode - use filesystem
    return NewFilesystemBackend(sharedcfg.GetDataPath())
}
```

**This abstraction allows**:
- Same provider code (`pkg/shared/providers/`) works in both modes
- CLI mode: Reads tokens from filesystem
- Service mode: Reads tokens from PocketBase
- Easy testing: Mock backend for tests
- Future backends: Vault, AWS Secrets Manager, etc.

### Phase 1: Move Provider Code to Core Shared

**CRITICAL INSIGHT**: Tooling already depends on core!

```go
// tooling/go.mod
require (
    github.com/joeblew999/infra/core v0.0.0
    ...
)

// Tooling already imports:
import sharedcfg "github.com/joeblew999/infra/core/pkg/shared/config"
import sharedlog "github.com/joeblew999/infra/core/pkg/shared/log"
import sharedcli "github.com/joeblew999/infra/core/pkg/shared/cli"
```

**Steps**:
1. Move `tooling/pkg/fly/` → `pkg/shared/providers/fly/`
2. Move `tooling/pkg/cloudflare/` → `pkg/shared/providers/cloudflare/`
3. Merge `controller/pkg/providers/cloudflare/` into `pkg/shared/providers/cloudflare/`
4. Implement `MachinesProvider` interface in `pkg/shared/providers/fly/`
5. Update tooling imports to use `pkg/shared/providers/`

### Phase 2: Merge Controller into Tooling

**Steps**:
1. Move `controller/pkg/reconcile/` → `tooling/pkg/reconcile/`
2. Move `controller/pkg/spec/` → `tooling/pkg/spec/`
3. Merge `controller/pkg/apiserver/` into `tooling/pkg/apiserver/` (tooling already has one!)
4. Create `tooling/internal/cli/reconcile.go` - new subcommand that:
   - Accepts `--spec` and `--addr` flags
   - Starts HTTP API server
   - Runs reconciliation loop
5. Delete `controller/` directory
6. Update tooling to use `pkg/shared/providers/` for all Fly/Cloudflare operations

**Result**:
```bash
# Local usage (CLI mode)
./core-tool auth fly                          # Authenticate locally
./core-tool workflow deploy --app myapp       # Deploy from laptop

# Service mode (running in process-compose on Fly)
./core-tool serve \
  --addr :8080 \
  --enable-gui \
  --enable-reconcile \
  --spec infra.yaml

# This single command:
# - Serves web GUI for provisioning (Datastar UI)
# - Runs reconciliation loop for infrastructure
# - Exposes HTTP API for deployment workflows
# - Publishes events to NATS (via observability)
```

**Benefits**:
- ✅ Single binary, simpler deployment
- ✅ No naming collision (controller/ deleted)
- ✅ Shared provider code in `pkg/shared/providers/`
- ✅ No module confusion (one go.mod in tooling)
- ✅ **Self-hosting**: Same binary runs locally AND as a service
- ✅ **Fractal architecture**: Uses core platform (NATS, PocketBase) to provision more core platforms
- ✅ **Web GUI + CLI**: Same code powers both interfaces
- ✅ Easier to maintain and evolve

### Alternative: Keep Separate (NOT RECOMMENDED)

If you prefer to keep controller as a separate service:

**Rename `controller/` → `services/infra-reconciler/`**

This:
- Eliminates naming collision with `pkg/{shared,runtime}/controller/`
- Clarifies purpose (infrastructure reconciliation service)
- Follows existing `services/` pattern
- Enables future observability integration
- Still requires Phase 1 (shared providers)

## Files Affected

### To Move
```
controller/                           → services/infra-reconciler/
├── main.go                           → services/infra-reconciler/main.go
├── go.mod                            → services/infra-reconciler/go.mod
├── README.md                         → services/infra-reconciler/README.md
├── spec.yaml                         → services/infra-reconciler/spec.yaml
└── pkg/                              → services/infra-reconciler/pkg/
    ├── apiserver/                    → services/infra-reconciler/pkg/apiserver/
    ├── reconcile/                    → services/infra-reconciler/pkg/reconcile/
    ├── providers/                    → services/infra-reconciler/pkg/providers/
    └── spec/                         → services/infra-reconciler/pkg/spec/
```

### To Update (Imports)
- `controller/main.go` - Update module path in imports
- `controller/go.mod` - Change module declaration
- Process-compose.yaml (if controller runs there)
- Documentation in `docs/` and `docs-future/`

### Unchanged (Correct)
- `pkg/shared/controller/` - Service registry (shared)
- `pkg/runtime/controller/` - Service loader (runtime)
