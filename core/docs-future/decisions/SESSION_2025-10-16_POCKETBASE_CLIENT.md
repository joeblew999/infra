# Session 2025-10-16: PocketBase Client Implementation

## Summary

Implemented a centralized PocketBase HTTP client and completed the PocketBase database backend for secrets storage. This prevents PocketBase SDK code from spreading throughout the codebase while enabling service-mode secrets storage.

## Problem

User concern: "for 1 - but we already have pocketbase code too. i dont want to make a mess of PB code everywhere"

The user wanted to implement PocketBase database backend for secrets (#1 priority from TODO) but was concerned about:
- PocketBase code scattered throughout the codebase
- Confusion between PocketBase service runner vs. PocketBase client
- Need for a clean, centralized approach

## Architecture Clarification

The codebase has three distinct PocketBase-related components:

### 1. `services/pocketbase/` - Service Runner (Embedded)
- **Purpose**: Runs PocketBase as an embedded service
- **Type**: Service implementation (like `services/nats`, `services/caddy`)
- **Code**: Uses `github.com/pocketbase/pocketbase` to create embedded app
- **Files**: `service.go`, `bootstrap.go`, `auth.go`
- **Example**:
  ```go
  app := pocketbase.NewWithConfig(pocketbase.Config{
      DefaultDataDir: dataDir,
  })
  app.Start()
  ```

### 2. `pkg/shared/pbclient/` - HTTP Client (NEW)
- **Purpose**: Connect TO PocketBase via REST API
- **Type**: Client library (prevents SDK code duplication)
- **Code**: Uses standard `net/http` to call PocketBase REST API
- **Files**: `client.go`, `doc.go`
- **Example**:
  ```go
  client, err := pbclient.New(ctx, "http://127.0.0.1:8090")
  records, err := client.Collection("users").List(ctx, "", 1, 100)
  ```

### 3. `pkg/runtime/pbclient/` - Runtime Wrapper (NEW)
- **Purpose**: Convenience wrapper with config integration
- **Type**: Runtime layer re-export
- **Code**: Wraps `pkg/shared/pbclient` with auto-config loading
- **Example**:
  ```go
  client, err := pbclient.New(ctx) // Auto-loads config
  ```

## Implementation

### Created Files

#### 1. `pkg/shared/pbclient/doc.go`
Package documentation explaining:
- Single source of truth for PocketBase client creation
- Configuration integration
- Common operations (CRUD, auth, files)
- Testing support

#### 2. `pkg/shared/pbclient/client.go`
HTTP client with fluent API:

**Client**:
- `New(ctx, baseURL)` - Create HTTP client
- `Collection(name)` - Get collection helper
- `Health(ctx)` - Health check
- `SetToken(token)` - Set auth token
- `Close()` - Cleanup

**Collection**:
- `Get(ctx, id)` - Get single record
- `Create(ctx, data)` - Create new record
- `Update(ctx, id, data)` - Update record
- `Delete(ctx, id)` - Delete record
- `List(ctx, filter, page, perPage)` - List records with filtering
- `GetFirstListItem(ctx, filter)` - Helper for single result

**Key Features**:
- Uses PocketBase REST API (not embedded)
- Standard HTTP client (`net/http`)
- PocketBase filter syntax support
- Pagination support
- Error handling with context

#### 3. `pkg/runtime/pbclient/client.go`
Runtime convenience wrapper:
```go
func New(ctx context.Context) (*Client, error) {
    cfg := config.Load()
    return shared.New(ctx, cfg.Services.PocketBase)
}
```

#### 4. Updated `pkg/shared/secrets/pocketbase_database.go`
Complete implementation with:

**Features**:
- Uses centralized `pbclient` package
- AES-256-GCM encryption for secret values
- Implements Backend interface (Get/Set/Delete/List)
- PocketBase collection: "secrets"

**Collection Schema**:
```javascript
{
  "user_id": "text (indexed)",      // "local", "admin", service ID
  "key": "text (indexed)",           // "fly.token", "cloudflare.settings"
  "value": "text",                   // Base64-encoded encrypted data
  "created": "datetime (auto)",
  "updated": "datetime (auto)"
}
// Unique Index: (user_id, key)
```

**Encryption**:
- AES-256-GCM (authenticated encryption)
- 32-byte key from `SECRETS_ENCRYPTION_KEY` env var
- Default dev key: `"dev-encryption-key-32-bytes!!"` (insecure, for dev only)
- Nonce prepended to ciphertext
- Base64 encoding for storage

**Methods Implemented**:
- `Get(ctx, userID, key)` - Query + decrypt
- `Set(ctx, userID, key, value)` - Encrypt + create/update
- `Delete(ctx, userID, key)` - Find + delete
- `List(ctx, userID)` - List all keys for user
- `encrypt(plaintext)` - AES-256-GCM encryption
- `decrypt(encoded)` - AES-256-GCM decryption
- `escapeFilter(s)` - PocketBase filter escaping

## Benefits

### 1. Centralized PocketBase Access
- **Before**: Would need to duplicate PocketBase SDK usage everywhere
- **After**: Single `pbclient` package for all PocketBase access
- **Result**: No PocketBase code scattered in tooling, services, etc.

### 2. Clear Architecture
- Service runner: `services/pocketbase/` (runs PocketBase)
- Client library: `pkg/shared/pbclient/` (connects to PocketBase)
- Clear separation of concerns

### 3. Testability
- HTTP client is easy to mock
- Can test without running PocketBase
- Standard patterns for testing

### 4. Consistent Patterns
- All code uses same client
- Same error handling
- Same authentication approach
- Same query patterns

## Testing

All packages build successfully:
```bash
$ go build ./pkg/shared/pbclient
$ go build ./pkg/runtime/pbclient
$ go build ./pkg/shared/secrets
$ go build ./pkg/runtime/secrets
$ go build ./...  # Entire project builds
```

## Next Steps

### High Priority

1. **Add Tests** (from TODO item #3)
   - `pkg/shared/pbclient/client_test.go` - HTTP client tests
   - `pkg/shared/secrets/pocketbase_database_test.go` - Backend tests
   - Mock PocketBase responses
   - Test encryption/decryption

2. **Create PocketBase Collection** (manual step)
   - Access PocketBase Admin UI: http://localhost:8090/_/
   - Create "secrets" collection with schema above
   - Add unique index on (user_id, key)
   - Set collection rules (users can only access their own secrets)

3. **Test Integration** (end-to-end)
   - Start PocketBase service
   - Test secrets backend with running instance
   - Verify encryption works
   - Test multi-user isolation

### Medium Priority

4. **Admin Authentication** (TODO in client.go)
   - Add `AuthenticateAdmin(email, password)` method
   - Store token in client
   - Auto-authenticate on client creation if env vars set

5. **Migration Tooling** (from TODO item #4)
   - CLI command: `go run . secrets migrate --to-pocketbase`
   - Read from OS filesystem backend
   - Write to PocketBase database backend
   - Verify migration success

## Code Statistics

- **Files Created**: 3 new files
- **Files Modified**: 1 file (pocketbase_database.go)
- **Lines Added**: ~450 lines
- **Lines Removed**: ~20 lines (removed stub/TODO comments)
- **New Packages**: 2 (pkg/shared/pbclient, pkg/runtime/pbclient)

## References

- PocketBase REST API: https://pocketbase.io/docs/api-records/
- PocketBase Filter Syntax: https://pocketbase.io/docs/api-rules-and-filters/
- Previous Session: SESSION_2025-10-16_SECRETS_AND_CONFIG.md
- Architecture Doc: docs-future/architecture/SECRETS_MANAGEMENT.md
- Client Pattern Doc: docs-future/architecture/SERVICE_CLIENT_PATTERN.md

## Decision Log

### Why HTTP Client vs Embedded App?

**Decision**: Use HTTP client in `pkg/shared/pbclient`

**Reasoning**:
1. `services/pocketbase/` already runs embedded app
2. Other services/tooling need to CONNECT to PocketBase, not run it
3. HTTP client works from any process (CLI, services, tests)
4. Clearer separation: service runner vs. client library
5. Easier to test and mock

### Why Centralized Client Package?

**Decision**: Create single `pkg/shared/pbclient` for all PocketBase access

**Reasoning**:
1. Prevents PocketBase SDK code duplication
2. Consistent patterns across codebase
3. Single place to update if PocketBase API changes
4. Easier to add features (auth, caching, retry logic)
5. Better testability with unified mocking

### Why AES-256-GCM for Encryption?

**Decision**: Use AES-256-GCM with base64 encoding

**Reasoning**:
1. Authenticated encryption (prevents tampering)
2. Standard Go crypto library
3. 256-bit key provides strong security
4. GCM mode is fast and secure
5. Base64 encoding works with PocketBase text fields

## Notes

- All builds passing
- No breaking changes to existing code
- Architecture patterns documented
- Ready for testing once PocketBase collection is created
- Encryption key should be rotated in production
- Default dev key is intentionally insecure for local development
