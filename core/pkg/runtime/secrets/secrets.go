// Package secrets re-exports github.com/joeblew999/infra/core/pkg/shared/secrets
// following the shared/runtime pattern used throughout core.
//
// This package also provides a convenience wrapper that integrates with runtime config.
package secrets

import (
	"context"

	shared "github.com/joeblew999/infra/core/pkg/shared/secrets"
	"github.com/joeblew999/infra/core/pkg/runtime/config"
)

// Backend provides generic key-value secret storage.
// Re-exported from pkg/shared/secrets.
type Backend = shared.Backend

// OSFilesystemBackend stores secrets on the OS filesystem.
// Re-exported from pkg/shared/secrets.
type OSFilesystemBackend = shared.OSFilesystemBackend

// PocketBaseDatabaseBackend stores secrets in PocketBase database collections.
// Re-exported from pkg/shared/secrets.
type PocketBaseDatabaseBackend = shared.PocketBaseDatabaseBackend

// NewBackend creates the appropriate backend using runtime configuration.
// This is a convenience wrapper around shared.NewBackend that automatically
// provides the PocketBase URL from runtime config.
func NewBackend(ctx context.Context) (Backend, error) {
	cfg := config.Load()
	return shared.NewBackend(ctx, cfg.Services.PocketBase)
}

// NewOSFilesystemBackend creates an OS filesystem-based secrets backend.
// Re-exported from pkg/shared/secrets.
var NewOSFilesystemBackend = shared.NewOSFilesystemBackend

// NewPocketBaseDatabaseBackend creates a PocketBase database-based secrets backend.
// Re-exported from pkg/shared/secrets.
var NewPocketBaseDatabaseBackend = shared.NewPocketBaseDatabaseBackend
