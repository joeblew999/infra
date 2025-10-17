# Tooling Module Separation Strategy

## Why Tooling Must Stay Separate

**Current dependency analysis**:

```bash
# Tooling dependencies
$ cd tooling && go list -m all | wc -l
963

# Cloud-specific dependencies
$ go list -m all | grep -E "cloudflare|google/ko|superfly|aws|azure|docker" | wc -l
64
```

**Heavy dependencies in tooling**:
- `github.com/google/ko v0.18.0` - Container image builder (includes all registry support)
- `github.com/cloudflare/cloudflare-go v0.116.0` - Cloudflare API SDK
- `github.com/superfly/fly-go v0.1.55` - Fly.io API SDK
- `github.com/aws/aws-sdk-go-v2` - AWS SDK (for ECR, S3, KMS)
- `github.com/Azure/azure-sdk-for-go` - Azure SDK (for ACR, Key Vault)
- Docker client libraries, container image manipulation, etc.

**Impact if merged into core**:
- ❌ Core binary size: ~50MB → ~200MB+
- ❌ Build time: Significantly slower
- ❌ Dependency bloat: 963 dependencies in core platform
- ❌ Security surface: Larger attack surface
- ❌ Cognitive load: Mixing platform concerns with cloud provisioning

## Correct Architecture

### Three Separate Modules

```
core/                           ← Lean platform (NATS, PocketBase, Caddy, process-compose)
├── go.mod                      ← Minimal dependencies
├── pkg/shared/                 ← Shared interfaces/types ONLY
│   ├── secrets/                ← NEW: Secrets backend interface
│   │   ├── backend.go          ← Interface only
│   │   ├── types.go            ← Credentials, Settings types
│   │   └── filesystem.go       ← Filesystem implementation (no cloud deps)
│   └── providers/              ← NEW: Provider interfaces ONLY
│       ├── types.go            ← Common types (Region, Service, etc.)
│       └── interfaces.go       ← MachinesProvider, RoutingProvider interfaces

tooling/                        ← Heavy cloud tooling (963 deps)
├── go.mod                      ← Depends on core for interfaces
├── pkg/
│   ├── providers/              ← Cloud provider implementations
│   │   ├── fly/                ← Implements MachinesProvider (uses fly-go)
│   │   └── cloudflare/         ← Implements RoutingProvider (uses cloudflare-go)
│   ├── secrets/
│   │   └── pocketbase.go       ← Implements secrets.Backend for PocketBase
│   ├── reconcile/              ← From controller/ (reconciliation logic)
│   ├── spec/                   ← From controller/ (desired state spec)
│   └── ko/                     ← Ko build integration

controller/                     ← DELETE (merge into tooling)
```

### What Moves Where

#### Move to `core/pkg/shared/` (Interfaces/Types ONLY)

```go
// pkg/shared/providers/interfaces.go
package providers

// MachinesProvider reconciles machine-level capacity
type MachinesProvider interface {
    EnsureMachines(ctx context.Context, svc Service) (RuntimeState, error)
}

// RoutingProvider reconciles routing/DNS
type RoutingProvider interface {
    EnsureRouting(ctx context.Context, svc Service, runtime RuntimeState) error
}

// No implementations here - just interfaces!
```

```go
// pkg/shared/secrets/backend.go
package secrets

// Backend abstracts credential storage
type Backend interface {
    SaveCredentials(ctx context.Context, creds Credentials) error
    LoadCredentials(ctx context.Context, userID string) (Credentials, error)
}

// Filesystem implementation goes here (no cloud deps)
// PocketBase implementation goes in tooling (has PocketBase client dep)
```

#### Stay in `tooling/pkg/` (Implementations with cloud deps)

```go
// tooling/pkg/providers/fly/machines.go
package fly

import (
    "github.com/superfly/fly-go"  // ← Heavy cloud dependency
    "github.com/joeblew999/infra/core/pkg/shared/providers"
)

type MachinesProvider struct {
    client *fly.Client
}

// Implements providers.MachinesProvider
func (p *MachinesProvider) EnsureMachines(...) { ... }
```

```go
// tooling/pkg/providers/cloudflare/routing.go
package cloudflare

import (
    cf "github.com/cloudflare/cloudflare-go"  // ← Heavy cloud dependency
    "github.com/joeblew999/infra/core/pkg/shared/providers"
)

type RoutingProvider struct {
    api *cf.API
}

// Implements providers.RoutingProvider
func (p *RoutingProvider) EnsureRouting(...) { ... }
```

## Module Dependency Graph

```
┌─────────────────────────────────────────────────────────────┐
│ core/                                                        │
│ - Lean platform (NATS, PocketBase, Caddy)                   │
│ - Defines interfaces in pkg/shared/                          │
│ - NO cloud dependencies                                      │
└─────────────────────────────────────────────────────────────┘
                          ↑
                          │ imports (interfaces only)
                          │
┌─────────────────────────────────────────────────────────────┐
│ tooling/                                                     │
│ - Implements cloud providers                                 │
│ - Heavy dependencies (ko, fly-go, cloudflare-go)            │
│ - CLI + serve modes                                          │
│ - Imports core/pkg/shared/* for interfaces                  │
└─────────────────────────────────────────────────────────────┘
```

## Execution Modes

### CLI Mode (Bootstrap)
```bash
# Runs locally on developer laptop
./core-tool auth fly
./core-tool auth cloudflare
./core-tool workflow deploy --app my-platform

# Uses:
# - Filesystem secrets backend (from core/pkg/shared/secrets)
# - Fly provider (from tooling/pkg/providers/fly)
# - Cloudflare provider (from tooling/pkg/providers/cloudflare)
```

### Service Mode (Self-Provisioning)
```bash
# Runs in process-compose on Fly.io
./core-tool serve \
  --addr :8080 \
  --enable-gui \
  --enable-reconcile \
  --pocketbase-url http://localhost:8090

# Uses:
# - PocketBase secrets backend (from tooling/pkg/secrets/pocketbase.go)
# - Same providers as CLI mode
# - Reconciliation loop (from tooling/pkg/reconcile)
```

## What About Controller?

**Decision**: Merge `controller/` into `tooling/` (NOT into core!)

**Steps**:
1. Move `controller/pkg/reconcile/` → `tooling/pkg/reconcile/`
2. Move `controller/pkg/spec/` → `tooling/pkg/spec/`
3. Move `controller/pkg/apiserver/` → `tooling/pkg/apiserver/`
4. Update `controller/pkg/providers/cloudflare/` to use `tooling/pkg/providers/cloudflare/`
5. Add `tooling/internal/cli/serve.go` - new subcommand
6. Delete `controller/` directory

**Result**: Single `core-tool` binary with:
- CLI commands (auth, workflow deploy)
- Server mode (serve --enable-reconcile)
- All cloud dependencies isolated in tooling module

## Benefits

### Core Module Stays Lean
- ✅ No cloud provider dependencies
- ✅ Fast builds
- ✅ Small binary (~50MB vs ~200MB+)
- ✅ Clear separation: platform vs provisioning

### Tooling Module Has Everything
- ✅ All cloud providers in one place
- ✅ CLI + service modes in same binary
- ✅ Can use heavy dependencies (ko, fly-go, etc.)
- ✅ Reconciliation + one-shot operations

### Shared Interfaces in Core
- ✅ Type safety across modules
- ✅ Core can define contracts without implementations
- ✅ Tooling implements contracts with cloud SDKs
- ✅ Future: Other modules can implement same interfaces

## Migration Plan

### Phase 1: Extract Interfaces to Core

1. Create `core/pkg/shared/providers/`:
   ```go
   // interfaces.go - Provider interfaces
   // types.go - Common types (Region, Service, etc.)
   ```

2. Create `core/pkg/shared/secrets/`:
   ```go
   // backend.go - Backend interface
   // types.go - Credentials, Settings
   // filesystem.go - Filesystem implementation (no cloud deps)
   ```

3. Core go.mod remains clean - no new cloud dependencies

### Phase 2: Implement in Tooling

1. Move `tooling/pkg/fly/` → `tooling/pkg/providers/fly/`
   - Implement `providers.MachinesProvider`
   - Keep fly-go dependency

2. Move `tooling/pkg/cloudflare/` → `tooling/pkg/providers/cloudflare/`
   - Implement `providers.RoutingProvider`
   - Keep cloudflare-go dependency

3. Implement `tooling/pkg/secrets/pocketbase.go`
   - Implement `secrets.Backend` for PocketBase
   - Add pocketbase client dependency

### Phase 3: Merge Controller into Tooling

1. Move reconciliation logic to tooling
2. Add `serve` subcommand
3. Delete controller directory
4. Update process-compose.yaml to use `core-tool serve`

## Final Structure

```
core/
├── main.go                     ← Platform entry point
├── pkg/shared/
│   ├── secrets/
│   │   ├── backend.go          ← Interface
│   │   ├── filesystem.go       ← CLI implementation
│   │   └── types.go
│   └── providers/
│       ├── interfaces.go       ← MachinesProvider, RoutingProvider
│       └── types.go

tooling/
├── main.go                     ← CLI + server entry point
├── internal/cli/
│   ├── auth.go                 ← Auth commands
│   ├── workflow.go             ← Deploy workflow
│   └── serve.go                ← NEW: Server mode
├── pkg/
│   ├── providers/
│   │   ├── fly/                ← Implements MachinesProvider
│   │   └── cloudflare/         ← Implements RoutingProvider
│   ├── secrets/
│   │   └── pocketbase.go       ← Implements secrets.Backend
│   ├── reconcile/              ← From controller
│   ├── spec/                   ← From controller
│   └── apiserver/              ← From controller
```

**Core stays lean. Tooling stays powerful. Interfaces keep them compatible.**
