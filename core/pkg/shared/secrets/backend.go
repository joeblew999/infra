package secrets

import (
	"context"
	"os"
)

// Backend provides generic key-value secret storage.
// Keys use dotted notation: "fly.token", "cloudflare.settings", etc.
type Backend interface {
	// Get retrieves a secret value for a user by key.
	// Returns empty byte slice if key doesn't exist (not an error).
	Get(ctx context.Context, userID, key string) ([]byte, error)

	// Set stores a secret value for a user by key.
	Set(ctx context.Context, userID, key string, value []byte) error

	// Delete removes a secret for a user by key.
	Delete(ctx context.Context, userID, key string) error

	// List returns all keys for a user (optional, for enumeration).
	// Returns empty slice if no keys exist (not an error).
	List(ctx context.Context, userID string) ([]string, error)
}

// NewBackend creates the appropriate backend based on pocketbaseURL parameter.
// - If pocketbaseURL is non-empty: uses PocketBase database backend (service mode)
// - Otherwise: uses OS filesystem backend (CLI mode)
//
// The pocketbaseURL should come from runtime config (config.Load().Services.PocketBase).
// For backward compatibility, also checks POCKETBASE_URL env var if pocketbaseURL is empty.
func NewBackend(ctx context.Context, pocketbaseURL string) (Backend, error) {
	// Use provided URL first
	if pocketbaseURL != "" {
		return NewPocketBaseDatabaseBackend(ctx, pocketbaseURL)
	}

	// Fallback to env var for backward compatibility
	if pbURL := os.Getenv("POCKETBASE_URL"); pbURL != "" {
		return NewPocketBaseDatabaseBackend(ctx, pbURL)
	}

	// Default: OS filesystem backend (CLI mode)
	return NewOSFilesystemBackend()
}
