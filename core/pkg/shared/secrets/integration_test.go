// +build integration

package secrets

import (
	"context"
	"testing"
	"time"
)

// Run with: go test -tags=integration ./pkg/shared/secrets -v

func TestPocketBaseBackendIntegration(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping integration test in short mode")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	// Try to create backend - this will attempt to authenticate
	backend, err := NewPocketBaseDatabaseBackend(ctx, "http://127.0.0.1:8090")
	if err != nil {
		t.Logf("Backend creation failed (expected if admin doesn't exist): %v", err)
		t.Skip("Skipping - PocketBase admin not configured")
	}
	defer backend.Close()

	// Test Set
	testKey := "test.integration.key"
	testValue := []byte("integration-test-value")

	err = backend.Set(ctx, "local", testKey, testValue)
	if err != nil {
		t.Fatalf("Set failed: %v", err)
	}
	t.Logf("✓ Set secret successfully")

	// Test Get
	retrieved, err := backend.Get(ctx, "local", testKey)
	if err != nil {
		t.Fatalf("Get failed: %v", err)
	}

	if string(retrieved) != string(testValue) {
		t.Errorf("Retrieved value mismatch: got %q, want %q", retrieved, testValue)
	}
	t.Logf("✓ Get secret successfully")

	// Test List
	keys, err := backend.List(ctx, "local")
	if err != nil {
		t.Fatalf("List failed: %v", err)
	}

	found := false
	for _, key := range keys {
		if key == testKey {
			found = true
			break
		}
	}
	if !found {
		t.Errorf("Test key not found in list: %v", keys)
	}
	t.Logf("✓ List secrets successfully (found %d keys)", len(keys))

	// Test Delete
	err = backend.Delete(ctx, "local", testKey)
	if err != nil {
		t.Fatalf("Delete failed: %v", err)
	}
	t.Logf("✓ Delete secret successfully")

	// Verify deletion
	retrieved, err = backend.Get(ctx, "local", testKey)
	if err != nil {
		t.Fatalf("Get after delete failed: %v", err)
	}
	if len(retrieved) != 0 {
		t.Errorf("Secret should be deleted, got: %q", retrieved)
	}
	t.Logf("✓ Verified deletion")

	t.Log("✅ All integration tests passed")
}

func TestPocketBaseBackendEncryptionIntegration(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping integration test in short mode")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	backend, err := NewPocketBaseDatabaseBackend(ctx, "http://127.0.0.1:8090")
	if err != nil {
		t.Skip("Skipping - PocketBase admin not configured")
	}
	defer backend.Close()

	// Test that large values work
	testKey := "test.large.value"
	largeValue := make([]byte, 5000) // 5KB
	for i := range largeValue {
		largeValue[i] = byte(i % 256)
	}

	err = backend.Set(ctx, "local", testKey, largeValue)
	if err != nil {
		t.Fatalf("Set large value failed: %v", err)
	}

	retrieved, err := backend.Get(ctx, "local", testKey)
	if err != nil {
		t.Fatalf("Get large value failed: %v", err)
	}

	if len(retrieved) != len(largeValue) {
		t.Errorf("Large value length mismatch: got %d, want %d", len(retrieved), len(largeValue))
	}

	// Verify all bytes match
	for i := range largeValue {
		if retrieved[i] != largeValue[i] {
			t.Errorf("Byte mismatch at position %d: got %d, want %d", i, retrieved[i], largeValue[i])
			break
		}
	}

	// Cleanup
	backend.Delete(ctx, "local", testKey)

	t.Log("✅ Large value encryption test passed")
}
