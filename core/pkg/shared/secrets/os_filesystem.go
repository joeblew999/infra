package secrets

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/joeblew999/infra/core/pkg/shared/config"
)

// OSFilesystemBackend stores secrets on the OS filesystem using a key-value layout.
// This backend writes secrets to the local disk (NOT PocketBase filesystem).
// Layout: .data/core/secrets/{userID}/{key-as-path}
// Example key "fly.token" becomes: .data/core/secrets/local/fly/token
type OSFilesystemBackend struct {
	basePath string
}

// NewOSFilesystemBackend creates an OS filesystem-based secrets backend.
// Uses local disk storage (.data/core/secrets/), not PocketBase.
func NewOSFilesystemBackend() (*OSFilesystemBackend, error) {
	return &OSFilesystemBackend{
		basePath: filepath.Join(config.GetDataPath(), "core", "secrets"),
	}, nil
}

// Get retrieves a secret value for a user by key.
func (b *OSFilesystemBackend) Get(ctx context.Context, userID, key string) ([]byte, error) {
	if err := validateKey(key); err != nil {
		return nil, err
	}
	if err := validateUserID(userID); err != nil {
		return nil, err
	}

	path := b.keyToPath(userID, key)
	data, err := os.ReadFile(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return []byte{}, nil // Key doesn't exist - return empty, not error
		}
		return nil, fmt.Errorf("read secret %s: %w", key, err)
	}
	return data, nil
}

// Set stores a secret value for a user by key.
func (b *OSFilesystemBackend) Set(ctx context.Context, userID, key string, value []byte) error {
	if err := validateKey(key); err != nil {
		return err
	}
	if err := validateUserID(userID); err != nil {
		return err
	}

	path := b.keyToPath(userID, key)
	dir := filepath.Dir(path)

	if err := os.MkdirAll(dir, 0700); err != nil {
		return fmt.Errorf("create directory for %s: %w", key, err)
	}

	if err := os.WriteFile(path, value, 0600); err != nil {
		return fmt.Errorf("write secret %s: %w", key, err)
	}
	return nil
}

// Delete removes a secret for a user by key.
func (b *OSFilesystemBackend) Delete(ctx context.Context, userID, key string) error {
	if err := validateKey(key); err != nil {
		return err
	}
	if err := validateUserID(userID); err != nil {
		return err
	}

	path := b.keyToPath(userID, key)
	if err := os.Remove(path); err != nil && !errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("delete secret %s: %w", key, err)
	}
	return nil
}

// List returns all keys for a user.
func (b *OSFilesystemBackend) List(ctx context.Context, userID string) ([]string, error) {
	if err := validateUserID(userID); err != nil {
		return nil, err
	}

	userDir := filepath.Join(b.basePath, userID)
	if _, err := os.Stat(userDir); errors.Is(err, os.ErrNotExist) {
		return []string{}, nil // No secrets for this user
	}

	var keys []string
	err := filepath.Walk(userDir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		if !info.IsDir() {
			relPath, _ := filepath.Rel(userDir, path)
			key := strings.ReplaceAll(relPath, string(filepath.Separator), ".")
			keys = append(keys, key)
		}
		return nil
	})
	return keys, err
}

// keyToPath converts a dotted key to an OS filesystem path.
// "fly.token" -> .data/core/secrets/{userID}/fly/token
func (b *OSFilesystemBackend) keyToPath(userID, key string) string {
	parts := strings.Split(key, ".")
	pathParts := append([]string{b.basePath, userID}, parts...)
	return filepath.Join(pathParts...)
}

// validateKey ensures the key is safe for filesystem use.
func validateKey(key string) error {
	if key == "" {
		return errors.New("key cannot be empty")
	}
	if strings.Contains(key, "..") || strings.Contains(key, "/") || strings.Contains(key, "\\") {
		return fmt.Errorf("invalid key %q: cannot contain path separators", key)
	}
	return nil
}

// validateUserID ensures the userID is safe for filesystem use.
func validateUserID(userID string) error {
	if userID == "" {
		return errors.New("userID cannot be empty")
	}
	if strings.Contains(userID, "..") || strings.Contains(userID, "/") || strings.Contains(userID, "\\") {
		return fmt.Errorf("invalid userID %q: cannot contain path separators", userID)
	}
	return nil
}
