# Secrets Management Architecture

## Problem Statement

Currently, secrets (Fly/Cloudflare tokens) are stored on the filesystem in `.data/core/secrets/`:

```
.data/core/secrets/
├── fly/
│   └── access_token          ← Fly API token (0600)
└── cloudflare/
    └── api_token             ← Cloudflare API token (0600)
```

**Current implementation** (in `tooling/`):
- `tooling/pkg/fly/storage.go` - SaveToken/LoadToken (filesystem only)
- `tooling/pkg/cloudflare/storage.go` - SaveToken/LoadToken (filesystem only)

**Future requirement**: When `core-tool` runs as a service in process-compose, it needs to support **multi-user** secrets stored in PocketBase.

## Proposed Solution

### Move Secrets Abstraction to Core

Create `pkg/shared/secrets/` that supports **both filesystem and PocketBase backends**:

```
pkg/shared/secrets/
├── backend.go           ← Interface + factory
├── filesystem.go        ← Filesystem backend (CLI mode)
├── pocketbase.go        ← PocketBase backend (service mode)
└── types.go             ← Shared types
```

### Backend Interface

```go
package secrets

import "context"

// Credentials holds provider tokens for a user
type Credentials struct {
    UserID          string    // "local" for CLI mode, actual userID for service mode
    FlyToken        string    // Fly API token
    CloudflareToken string    // Cloudflare API token
}

// Settings holds provider preferences
type Settings struct {
    // Fly settings
    FlyOrgSlug    string
    FlyRegionCode string
    FlyRegionName string

    // Cloudflare settings
    CloudflareZoneName  string
    CloudflareZoneID    string
    CloudflareAccountID string
    CloudflareR2Bucket  string
    CloudflareAppDomain string
}

// Backend abstracts credential storage
type Backend interface {
    // SaveCredentials stores tokens for a user
    SaveCredentials(ctx context.Context, creds Credentials) error

    // LoadCredentials retrieves tokens for a user
    LoadCredentials(ctx context.Context, userID string) (Credentials, error)

    // SaveSettings stores provider preferences for a user
    SaveSettings(ctx context.Context, userID string, settings Settings) error

    // LoadSettings retrieves provider preferences for a user
    LoadSettings(ctx context.Context, userID string) (Settings, error)
}

// NewBackend creates the appropriate backend based on environment
func NewBackend(ctx context.Context) (Backend, error) {
    if pbURL := os.Getenv("POCKETBASE_URL"); pbURL != "" {
        // Service mode - multi-user with PocketBase
        return NewPocketBaseBackend(ctx, pbURL)
    }
    // CLI mode - single-user with filesystem
    return NewFilesystemBackend(config.GetDataPath())
}
```

### Filesystem Backend (CLI Mode)

```go
package secrets

import (
    "context"
    "encoding/json"
    "errors"
    "os"
    "path/filepath"
    "strings"
)

// FilesystemBackend stores secrets in .data/core/secrets/
type FilesystemBackend struct {
    basePath string
}

func NewFilesystemBackend(basePath string) (*FilesystemBackend, error) {
    return &FilesystemBackend{basePath: basePath}, nil
}

func (b *FilesystemBackend) SaveCredentials(ctx context.Context, creds Credentials) error {
    // Save Fly token
    flyPath := filepath.Join(b.basePath, "core", "secrets", "fly", "access_token")
    if err := b.writeSecret(flyPath, creds.FlyToken); err != nil {
        return err
    }

    // Save Cloudflare token
    cfPath := filepath.Join(b.basePath, "core", "secrets", "cloudflare", "api_token")
    return b.writeSecret(cfPath, creds.CloudflareToken)
}

func (b *FilesystemBackend) LoadCredentials(ctx context.Context, userID string) (Credentials, error) {
    // userID is ignored in filesystem backend (single-user)
    var creds Credentials

    // Load Fly token
    flyPath := filepath.Join(b.basePath, "core", "secrets", "fly", "access_token")
    flyToken, err := b.readSecret(flyPath)
    if err != nil && !errors.Is(err, os.ErrNotExist) {
        return creds, err
    }
    creds.FlyToken = flyToken

    // Load Cloudflare token
    cfPath := filepath.Join(b.basePath, "core", "secrets", "cloudflare", "api_token")
    cfToken, err := b.readSecret(cfPath)
    if err != nil && !errors.Is(err, os.ErrNotExist) {
        return creds, err
    }
    creds.CloudflareToken = cfToken
    creds.UserID = "local"

    return creds, nil
}

func (b *FilesystemBackend) SaveSettings(ctx context.Context, userID string, settings Settings) error {
    // Save to .data/core/fly/settings.json and .data/core/cloudflare/settings.json
    // (existing behavior from tooling/pkg/fly/storage.go)
    // ...
}

func (b *FilesystemBackend) LoadSettings(ctx context.Context, userID string) (Settings, error) {
    // Load from .data/core/fly/settings.json and .data/core/cloudflare/settings.json
    // (existing behavior from tooling/pkg/fly/storage.go)
    // ...
}

func (b *FilesystemBackend) writeSecret(path, value string) error {
    if strings.TrimSpace(value) == "" {
        return nil // Don't write empty secrets
    }
    dir := filepath.Dir(path)
    if err := os.MkdirAll(dir, 0700); err != nil {
        return err
    }
    return os.WriteFile(path, []byte(value), 0600)
}

func (b *FilesystemBackend) readSecret(path string) (string, error) {
    data, err := os.ReadFile(path)
    if err != nil {
        return "", err
    }
    return strings.TrimSpace(string(data)), nil
}
```

### PocketBase Backend (Service Mode)

```go
package secrets

import (
    "context"
    "github.com/pocketbase/pocketbase/client"
)

// PocketBaseBackend stores secrets in PocketBase collections
type PocketBaseBackend struct {
    client *client.Client
}

func NewPocketBaseBackend(ctx context.Context, url string) (*PocketBaseBackend, error) {
    pb := client.New(url)
    return &PocketBaseBackend{client: pb}, nil
}

func (b *PocketBaseBackend) SaveCredentials(ctx context.Context, creds Credentials) error {
    // Store in user_credentials collection (encrypted by PocketBase)
    record := map[string]interface{}{
        "user_id":          creds.UserID,
        "fly_token":        creds.FlyToken,
        "cloudflare_token": creds.CloudflareToken,
    }

    // Upsert: update if exists, create if not
    existing, err := b.client.Collection("user_credentials").
        GetFirstListItem("user_id", creds.UserID)

    if err != nil {
        // Create new record
        _, err = b.client.Collection("user_credentials").Create(record)
        return err
    }

    // Update existing record
    _, err = b.client.Collection("user_credentials").Update(existing.ID, record)
    return err
}

func (b *PocketBaseBackend) LoadCredentials(ctx context.Context, userID string) (Credentials, error) {
    record, err := b.client.Collection("user_credentials").
        GetFirstListItem("user_id", userID)

    if err != nil {
        return Credentials{}, err
    }

    return Credentials{
        UserID:          userID,
        FlyToken:        record.GetString("fly_token"),
        CloudflareToken: record.GetString("cloudflare_token"),
    }, nil
}

func (b *PocketBaseBackend) SaveSettings(ctx context.Context, userID string, settings Settings) error {
    // Store in user_settings collection
    // ...
}

func (b *PocketBaseBackend) LoadSettings(ctx context.Context, userID string) (Settings, error) {
    // Load from user_settings collection
    // ...
}
```

## PocketBase Collections

### user_credentials
```javascript
{
  "name": "user_credentials",
  "type": "base",
  "schema": [
    {
      "name": "user_id",
      "type": "relation",
      "required": true,
      "options": {
        "collectionId": "_pb_users_auth_",
        "maxSelect": 1
      }
    },
    {
      "name": "fly_token",
      "type": "text",
      "required": false,
      "options": {
        "encrypted": true  // ← PocketBase encrypts this field
      }
    },
    {
      "name": "cloudflare_token",
      "type": "text",
      "required": false,
      "options": {
        "encrypted": true  // ← PocketBase encrypts this field
      }
    }
  ],
  "indexes": [
    "CREATE UNIQUE INDEX idx_user_id ON user_credentials (user_id)"
  ],
  "listRule": "@request.auth.id = user_id",
  "viewRule": "@request.auth.id = user_id",
  "createRule": "@request.auth.id = user_id",
  "updateRule": "@request.auth.id = user_id",
  "deleteRule": "@request.auth.id = user_id"
}
```

### user_settings
```javascript
{
  "name": "user_settings",
  "type": "base",
  "schema": [
    {
      "name": "user_id",
      "type": "relation",
      "required": true,
      "options": {
        "collectionId": "_pb_users_auth_",
        "maxSelect": 1
      }
    },
    {
      "name": "fly_org_slug",
      "type": "text"
    },
    {
      "name": "fly_region_code",
      "type": "text"
    },
    {
      "name": "cloudflare_zone_name",
      "type": "text"
    },
    {
      "name": "cloudflare_zone_id",
      "type": "text"
    },
    {
      "name": "cloudflare_account_id",
      "type": "text"
    }
  ],
  "indexes": [
    "CREATE UNIQUE INDEX idx_user_id ON user_settings (user_id)"
  ],
  "listRule": "@request.auth.id = user_id",
  "viewRule": "@request.auth.id = user_id",
  "createRule": "@request.auth.id = user_id",
  "updateRule": "@request.auth.id = user_id",
  "deleteRule": "@request.auth.id = user_id"
}
```

## Migration Plan

### Phase 1: Create Core Secrets Package

1. Create `pkg/shared/secrets/` with:
   - `backend.go` - Interface definition
   - `filesystem.go` - Move logic from `tooling/pkg/fly/storage.go` and `tooling/pkg/cloudflare/storage.go`
   - `types.go` - Shared types

2. Keep PocketBase backend as placeholder:
   ```go
   // pocketbase.go
   func NewPocketBaseBackend(...) (*PocketBaseBackend, error) {
       return nil, errors.New("PocketBase backend not implemented yet")
   }
   ```

### Phase 2: Update Tooling to Use Core Secrets

1. Update `tooling/pkg/fly/` to use `pkg/shared/secrets.Backend`:
   ```go
   // OLD
   import "github.com/joeblew999/infra/core/tooling/pkg/fly"
   fly.SaveToken(path, token)

   // NEW
   import "github.com/joeblew999/infra/core/pkg/shared/secrets"
   backend, _ := secrets.NewBackend(ctx)
   backend.SaveCredentials(ctx, secrets.Credentials{
       UserID:   "local",
       FlyToken: token,
   })
   ```

2. Update `tooling/pkg/cloudflare/` similarly

3. Delete old storage.go files from tooling

### Phase 3: Implement PocketBase Backend (Future)

When we're ready for service mode:

1. Implement `pkg/shared/secrets/pocketbase.go`
2. Create PocketBase migrations for collections
3. Update `core-tool serve` to set `POCKETBASE_URL` env var
4. Test multi-user flow

## Benefits

### For CLI Mode (Current)
- ✅ Works exactly as before (filesystem backend)
- ✅ Secrets in `.data/core/secrets/` (0600 permissions)
- ✅ No breaking changes
- ✅ Code moved to `pkg/shared/` (better organization)

### For Service Mode (Future)
- ✅ Multi-user support (each user has their own credentials)
- ✅ Encrypted at rest (PocketBase field encryption)
- ✅ Authorization (PocketBase rules ensure users can only access their own secrets)
- ✅ Audit trail (PocketBase tracks created/updated timestamps)
- ✅ Web GUI friendly (REST API for credential management)

### For Both Modes
- ✅ Same interface (`Backend`)
- ✅ Provider code (`pkg/shared/providers/`) works with both backends
- ✅ Easy testing (mock backend)
- ✅ Future-proof (can add Vault, AWS Secrets Manager, etc.)

## Decision

**Move secrets management to `pkg/shared/secrets/`** with filesystem backend initially, PocketBase backend later.

This allows:
1. Consolidate controller + tooling (both use same secrets interface)
2. Keep current filesystem behavior for CLI
3. Add multi-user PocketBase support when ready for service mode
4. No breaking changes to existing tooling
