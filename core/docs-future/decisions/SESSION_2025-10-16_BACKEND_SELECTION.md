# Backend Selection: CLI vs Service Mode

## Summary

The secrets backend automatically selects between OS filesystem and PocketBase database based on context:

- **CLI Mode** (tooling): Uses OS filesystem (`.data/core/secrets/`)
- **Service Mode** (deck, bento): Uses PocketBase database (encrypted, admin-only)

## How Selection Works

### Shared Layer (`pkg/shared/secrets/`)

```go
// Backend selection logic
func NewBackend(ctx context.Context, pocketbaseURL string) (Backend, error) {
    if pocketbaseURL != "" {
        return NewPocketBaseDatabaseBackend(ctx, pocketbaseURL)
    }
    if pbURL := os.Getenv("POCKETBASE_URL"); pbURL != "" {
        return NewPocketBaseDatabaseBackend(ctx, pbURL)
    }
    return NewOSFilesystemBackend() // Default: CLI mode
}
```

### Runtime Layer (`pkg/runtime/secrets/`)

```go
// Auto-loads from config (always has PocketBase URL)
func NewBackend(ctx context.Context) (Backend, error) {
    cfg := config.Load()
    return shared.NewBackend(ctx, cfg.Services.PocketBase)
}
```

## Usage Patterns

### For CLI/Tooling (Filesystem Backend)

```go
import "github.com/joeblew999/infra/core/pkg/shared/secrets"

// Pass empty string to force filesystem backend
backend, err := secrets.NewBackend(ctx, "")

// Or use explicit filesystem backend
backend, err := secrets.NewOSFilesystemBackend()
```

**Example** (tooling/pkg/cloudflare/storage.go):
```go
func SaveToken(path, token string) error {
    ctx := context.Background()
    backend, err := secrets.NewBackend(ctx, "") // Empty = filesystem
    if err != nil {
        return fmt.Errorf("create secrets backend: %w", err)
    }
    return backend.Set(ctx, userID, tokenKey, []byte(token))
}
```

### For Services (PocketBase Backend)

```go
import "github.com/joeblew999/infra/core/pkg/runtime/secrets"

// Auto-loads PocketBase URL from config
backend, err := secrets.NewBackend(ctx)

// Or explicit PocketBase backend
backend, err := secrets.NewPocketBaseDatabaseBackend(ctx, "http://pocketbase:8090")
```

**Example** (future deck service):
```go
func (s *Service) loadAPIKey(ctx context.Context) (string, error) {
    backend, err := secrets.NewBackend(ctx) // Uses PocketBase
    if err != nil {
        return "", err
    }
    data, err := backend.Get(ctx, "deck-service", "api.key")
    return string(data), err
}
```

## Current Behavior

### Tooling (CLI)
- ✅ Uses OS filesystem backend
- ✅ Stores in `.data/core/secrets/{userID}/{key-path}/`
- ✅ No authentication required
- ✅ Works without PocketBase running

### Services (Future)
- ⏳ Will use PocketBase database backend
- ⏳ Stores in PocketBase "secrets" collection
- ⏳ Requires admin authentication
- ⏳ Encrypted with AES-256-GCM

## Why This Design?

### Flexibility
- CLI tools work without PocketBase
- Services can share secrets via database
- Easy migration path (filesystem → PocketBase)

### Security
- Filesystem: OS file permissions (0600)
- PocketBase: Encrypted + admin-only + audit trail

### Simplicity
- Tooling doesn't need database connection
- Services get centralized secret management
- Single API for both backends

## Migration Path

When ready to migrate tooling to PocketBase:

1. **Keep OS filesystem backend** for local development
2. **Add PocketBase backend** for production deployments
3. **Migration tool** to copy secrets:
   ```bash
   go run . secrets migrate --from filesystem --to pocketbase
   ```

## Testing

### Filesystem Backend
```bash
$ go test ./pkg/shared/secrets -v
✓ TestEncryptDecrypt
✓ TestEncryptDecryptEmpty
✓ TestEncryptDecryptLarge
```

### PocketBase Backend
```bash
$ go test -tags=integration ./pkg/shared/secrets -v
✓ TestPocketBaseBackendIntegration (requires running PocketBase)
```

### Tooling Integration
```bash
$ go test ./tooling/pkg/cloudflare -v
✓ TestSaveAndLoadToken
✓ TestSaveAndLoadSettings
```

## Recommendations

### For New CLI Tools
Use shared backend with empty URL:
```go
backend, err := secrets.NewBackend(ctx, "")
```

### For New Services
Use runtime backend (auto-config):
```go
backend, err := secrets.NewBackend(ctx)
```

### For Tests
Use shared backend with temp directory:
```go
t.Setenv("CORE_DATA_PATH", t.TempDir())
backend, err := secrets.NewBackend(ctx, "")
```

## Current Status

- ✅ OS filesystem backend: **Complete and tested**
- ✅ PocketBase backend: **Complete but needs admin user**
- ✅ Tooling migration: **Complete and tested**
- ⏳ Service integration: **Ready for deck/bento**
- ⏳ Migration tooling: **Not yet implemented**

## Related Documentation

- Architecture: `docs-future/architecture/SECRETS_MANAGEMENT.md`
- Implementation: `docs-future/decisions/SESSION_2025-10-16_COMPLETE_IMPLEMENTATION.md`
- Client Pattern: `docs-future/architecture/SERVICE_CLIENT_PATTERN.md`
