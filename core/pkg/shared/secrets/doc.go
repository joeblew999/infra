// Package secrets provides generic key-value secret storage with multiple backends.
//
// # Three Storage Systems
//
// 1. OS Filesystem (OSFilesystemBackend) - Local disk at .data/core/secrets/
//   - Used in CLI mode for local development
//   - Files stored with 0600 permissions
//
// 2. PocketBase Database (PocketBaseDatabaseBackend) - PocketBase database collections
//   - Used in service mode for multi-user web GUI
//   - Stores in "secrets" collection with encrypted values
//   - NOT PocketBase filesystem storage (that's for file attachments)
//
// 3. PocketBase Filesystem - NOT USED for secrets
//   - File storage API for large attachments (like S3)
//   - Future use for backups/exports, not tokens/settings
//
// # Usage
//
// Backend selection based on pocketbaseURL parameter:
//
//	// Option 1: Use runtime config (recommended for core services)
//	cfg := runtimeconfig.Load()
//	backend, _ := secrets.NewBackend(ctx, cfg.Services.PocketBase)
//
//	// Option 2: Explicit URL
//	backend, _ := secrets.NewBackend(ctx, "http://127.0.0.1:8090")
//
//	// Option 3: Empty string uses env var or defaults to filesystem
//	backend, _ := secrets.NewBackend(ctx, "")
//	// If POCKETBASE_URL env var set → PocketBaseDatabaseBackend
//	// Otherwise → OSFilesystemBackend
//
// Keys use dotted notation:
//
//	"fly.token"                  → Fly access token
//	"fly.settings"               → Fly settings JSON
//	"cloudflare.token"           → Cloudflare active token
//	"cloudflare.token.manual"    → Manually entered token
//	"cloudflare.settings"        → Cloudflare settings JSON
//	"deck.api_key"               → Future: Deck service API key
//
// # Example: Store and Retrieve
//
//	ctx := context.Background()
//	backend, _ := secrets.NewBackend(ctx)
//
//	// Store
//	backend.Set(ctx, "local", "fly.token", []byte("token_value"))
//
//	// Retrieve
//	data, _ := backend.Get(ctx, "local", "fly.token")
//	token := string(data)
//
// # OS Filesystem Layout
//
//	.data/core/secrets/
//	└── local/                    # userID = "local" for CLI mode
//	    ├── fly/
//	    │   ├── token             # fly.token
//	    │   └── settings          # fly.settings (JSON)
//	    └── cloudflare/
//	        ├── token             # cloudflare.token
//	        └── settings          # cloudflare.settings (JSON)
//
// # Design Principles
//
//   - Provider-agnostic: Core doesn't know about Fly/Cloudflare
//   - Service-reusable: Deck, bento, future services use same backend
//   - Dual-mode: Auto-selects OS filesystem (CLI) or PocketBase (service)
//   - Secure: Path validation, file permissions, encrypted PB fields
package secrets
