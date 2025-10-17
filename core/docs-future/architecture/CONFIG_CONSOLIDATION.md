# Config Consolidation Architecture

## Current Problem

Config is scattered everywhere:
- Hardcoded URLs: `"http://127.0.0.1:8090"`, `"nats://127.0.0.1:4222"`
- Direct env var checks: `os.Getenv("POCKETBASE_URL")`
- Per-service config files: `pkg/shared/bus/config.go`, `tooling/pkg/fly/config.go`
- Service registry has port info but no central URL access

## The Correct Architecture

### Layer 1: Shared Config (Low-level primitives)
**`pkg/shared/config/`** - Path utilities and environment detection
```go
GetDataPath() → ".data"
GetAppRoot() → "."
Environment() → "development"
IsProduction() → false
```

### Layer 2: Service Registry (Service metadata)
**`pkg/shared/controller/`** - Service specs with ports
```go
type ServiceSpec struct {
    ID    string
    Ports []Port  // Port info from service.json
}
```

**`services/*/service.go`** - Service loaders
```go
func LoadSpec() (*Spec, error)  // Reads embedded service.json
```

### Layer 3: Runtime Config (Bundled settings)
**`pkg/runtime/config/`** - Central configuration for runtime
```go
type Settings struct {
    Environment  string
    Paths        Paths
    Services     ServiceURLs  // NEW!
}

type ServiceURLs struct {
    PocketBase string  // "http://127.0.0.1:8090"
    NATS       string  // "nats://127.0.0.1:4222"
}

func Load() Settings {
    // Load service registry
    // Derive URLs from service ports
    // Return bundled settings
}
```

## Proposed Changes

### 1. Add Service URLs to Runtime Config

**pkg/runtime/config/config.go**:
```go
type Settings struct {
    Environment       string
    Paths             Paths
    Services          ServiceURLs  // NEW
    EnsureBusCluster  bool
    IsTestEnvironment bool
    IsProduction      bool
}

type ServiceURLs struct {
    PocketBase string // http://127.0.0.1:8090
    NATS       string // nats://127.0.0.1:4222
    Caddy      string // http://127.0.0.1:2015
}

func Load() Settings {
    registry, _ := controller.LoadBuiltIn()

    return Settings{
        // ... existing fields ...
        Services: loadServiceURLs(registry),
    }
}

func loadServiceURLs(registry *controller.Registry) ServiceURLs {
    urls := ServiceURLs{}

    // Get PocketBase URL
    if pb, ok := registry.Get("pocketbase"); ok {
        port := pb.Ports[0].Port // 8090
        urls.PocketBase = fmt.Sprintf("http://127.0.0.1:%d", port)
    }

    // Get NATS URL
    if nats, ok := registry.Get("nats"); ok {
        // Find "client" port
        for _, p := range nats.Ports {
            if p.Name == "client" {
                urls.NATS = fmt.Sprintf("nats://127.0.0.1:%d", p.Port)
                break
            }
        }
    }

    return urls
}
```

### 2. Update Secrets Backend to Use Runtime Config

**pkg/shared/secrets/backend.go**:
```go
// BEFORE (bad - hardcoded env var):
func NewBackend(ctx context.Context) (Backend, error) {
    if pbURL := os.Getenv("POCKETBASE_URL"); pbURL != "" {
        return NewPocketBaseDatabaseBackend(ctx, pbURL)
    }
    return NewOSFilesystemBackend()
}

// AFTER (good - uses runtime config):
func NewBackend(ctx context.Context) (Backend, error) {
    cfg := runtimeconfig.Load()
    if cfg.Services.PocketBase != "" {
        return NewPocketBaseDatabaseBackend(ctx, cfg.Services.PocketBase)
    }
    return NewOSFilesystemBackend()
}
```

### 3. Remove Hardcoded URLs Everywhere

**pkg/runtime/cli/execute.go**:
```go
// BEFORE:
store.StartEventStream(cmd.Context(), "nats://127.0.0.1:4222")

// AFTER:
cfg := config.Load()
store.StartEventStream(cmd.Context(), cfg.Services.NATS)
```

**pkg/testing/webgui/client_test.go**:
```go
// BEFORE:
client := webgui.NewClient("http://127.0.0.1:8090")

// AFTER:
cfg := config.Load()
client := webgui.NewClient(cfg.Services.PocketBase)
```

## Benefits

1. **Single source of truth**: Service URLs derived from service.json via registry
2. **No hardcoded URLs**: All URLs come from runtime config
3. **Environment aware**: Can override via env vars if needed (production)
4. **Testable**: Can inject different URLs for testing
5. **Self-documenting**: `cfg.Services.PocketBase` is clearer than `"http://127.0.0.1:8090"`

## Migration Plan

1. Add `ServiceURLs` to `pkg/runtime/config.Settings`
2. Update `config.Load()` to populate from service registry
3. Update secrets backend to use `config.Load().Services.PocketBase`
4. Search and replace hardcoded URLs throughout codebase
5. Add environment variable overrides for production (optional)

## Open Questions

1. Should service URLs support overrides via env vars?
   - `POCKETBASE_URL` env var overrides registry-derived URL?
   - Useful for production/testing with external services

2. Should we cache the registry in runtime config?
   - `config.Load()` called frequently - should it reload registry each time?
   - Or cache in a singleton?

3. How to handle services not yet started?
   - If PocketBase not in registry, should `cfg.Services.PocketBase` be empty?
   - Or should it fail fast?
