package secrets

import (
	"context"
	"os"
	"path/filepath"
	"testing"
)

func TestOSFilesystemBackend_SetGet(t *testing.T) {
	// Create temp directory for test
	tmpDir := t.TempDir()
	backend := &OSFilesystemBackend{basePath: tmpDir}
	ctx := context.Background()

	// Test Set
	testValue := []byte("secret-value-123")
	err := backend.Set(ctx, "user1", "mykey", testValue)
	if err != nil {
		t.Fatalf("Set failed: %v", err)
	}

	// Test Get
	retrieved, err := backend.Get(ctx, "user1", "mykey")
	if err != nil {
		t.Fatalf("Get failed: %v", err)
	}

	if string(retrieved) != string(testValue) {
		t.Errorf("Expected %q, got %q", testValue, retrieved)
	}
}

func TestOSFilesystemBackend_GetNonExistent(t *testing.T) {
	tmpDir := t.TempDir()
	backend := &OSFilesystemBackend{basePath: tmpDir}
	ctx := context.Background()

	// Get non-existent key should return empty, not error
	retrieved, err := backend.Get(ctx, "user1", "nonexistent")
	if err != nil {
		t.Fatalf("Get non-existent failed: %v", err)
	}

	if len(retrieved) != 0 {
		t.Errorf("Expected empty result, got %q", retrieved)
	}
}

func TestOSFilesystemBackend_List(t *testing.T) {
	tmpDir := t.TempDir()
	backend := &OSFilesystemBackend{basePath: tmpDir}
	ctx := context.Background()

	// Set multiple keys
	keys := []string{"key1", "key2", "key3"}
	for _, key := range keys {
		err := backend.Set(ctx, "user1", key, []byte("value"))
		if err != nil {
			t.Fatalf("Set failed for key %s: %v", key, err)
		}
	}

	// List keys
	retrieved, err := backend.List(ctx, "user1")
	if err != nil {
		t.Fatalf("List failed: %v", err)
	}

	if len(retrieved) != len(keys) {
		t.Errorf("Expected %d keys, got %d", len(keys), len(retrieved))
	}

	// Check all keys present
	keyMap := make(map[string]bool)
	for _, key := range retrieved {
		keyMap[key] = true
	}
	for _, key := range keys {
		if !keyMap[key] {
			t.Errorf("Expected key %q not found in list", key)
		}
	}
}

func TestOSFilesystemBackend_Delete(t *testing.T) {
	tmpDir := t.TempDir()
	backend := &OSFilesystemBackend{basePath: tmpDir}
	ctx := context.Background()

	// Set a key
	err := backend.Set(ctx, "user1", "mykey", []byte("value"))
	if err != nil {
		t.Fatalf("Set failed: %v", err)
	}

	// Verify it exists
	retrieved, err := backend.Get(ctx, "user1", "mykey")
	if err != nil {
		t.Fatalf("Get failed: %v", err)
	}
	if len(retrieved) == 0 {
		t.Fatal("Key should exist before delete")
	}

	// Delete it
	err = backend.Delete(ctx, "user1", "mykey")
	if err != nil {
		t.Fatalf("Delete failed: %v", err)
	}

	// Verify it's gone
	retrieved, err = backend.Get(ctx, "user1", "mykey")
	if err != nil {
		t.Fatalf("Get after delete failed: %v", err)
	}
	if len(retrieved) != 0 {
		t.Errorf("Key should not exist after delete, got %q", retrieved)
	}
}

func TestOSFilesystemBackend_DeleteNonExistent(t *testing.T) {
	tmpDir := t.TempDir()
	backend := &OSFilesystemBackend{basePath: tmpDir}
	ctx := context.Background()

	// Deleting non-existent key should not error
	err := backend.Delete(ctx, "user1", "nonexistent")
	if err != nil {
		t.Errorf("Delete non-existent should not error: %v", err)
	}
}

func TestOSFilesystemBackend_MultipleUsers(t *testing.T) {
	tmpDir := t.TempDir()
	backend := &OSFilesystemBackend{basePath: tmpDir}
	ctx := context.Background()

	// Set keys for different users
	err := backend.Set(ctx, "user1", "key1", []byte("value1"))
	if err != nil {
		t.Fatalf("Set user1 failed: %v", err)
	}

	err = backend.Set(ctx, "user2", "key2", []byte("value2"))
	if err != nil {
		t.Fatalf("Set user2 failed: %v", err)
	}

	// List for user1 should only see user1's keys
	keys1, err := backend.List(ctx, "user1")
	if err != nil {
		t.Fatalf("List user1 failed: %v", err)
	}
	if len(keys1) != 1 || keys1[0] != "key1" {
		t.Errorf("User1 list wrong: %v", keys1)
	}

	// List for user2 should only see user2's keys
	keys2, err := backend.List(ctx, "user2")
	if err != nil {
		t.Fatalf("List user2 failed: %v", err)
	}
	if len(keys2) != 1 || keys2[0] != "key2" {
		t.Errorf("User2 list wrong: %v", keys2)
	}
}

func TestOSFilesystemBackend_FilePermissions(t *testing.T) {
	tmpDir := t.TempDir()
	backend := &OSFilesystemBackend{basePath: tmpDir}
	ctx := context.Background()

	// Set a key
	err := backend.Set(ctx, "user1", "mykey", []byte("secret"))
	if err != nil {
		t.Fatalf("Set failed: %v", err)
	}

	// Check file permissions (should be 0600 - owner read/write only)
	secretPath := filepath.Join(tmpDir, "user1", "mykey")
	info, err := os.Stat(secretPath)
	if err != nil {
		t.Fatalf("Stat failed: %v", err)
	}

	mode := info.Mode()
	if mode&0077 != 0 {
		t.Errorf("File permissions too permissive: %o (expected 0600)", mode)
	}
}

func TestOSFilesystemBackend_KeyToPath(t *testing.T) {
	backend := &OSFilesystemBackend{basePath: "/base"}

	tests := []struct {
		userID   string
		key      string
		expected string
	}{
		{"user1", "simple", "/base/user1/simple"},
		{"user1", "with.dots", "/base/user1/with/dots"},     // dots become path separators
		{"user1", "with/slashes", "/base/user1/with/slashes"},
		{"admin", "fly.token", "/base/admin/fly/token"},    // dots become path separators
	}

	for _, tt := range tests {
		result := backend.keyToPath(tt.userID, tt.key)
		if result != tt.expected {
			t.Errorf("keyToPath(%q, %q) = %q, expected %q",
				tt.userID, tt.key, result, tt.expected)
		}
	}
}

func TestNewOSFilesystemBackend(t *testing.T) {
	// Should create backend without error
	backend, err := NewOSFilesystemBackend()
	if err != nil {
		t.Fatalf("NewOSFilesystemBackend failed: %v", err)
	}

	if backend == nil {
		t.Fatal("Expected non-nil backend")
	}

	if backend.basePath == "" {
		t.Error("Expected non-empty basePath")
	}
}
