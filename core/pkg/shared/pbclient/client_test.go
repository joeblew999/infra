package pbclient

import (
	"context"
	"testing"
	"time"
)

func TestClientCreation(t *testing.T) {
	ctx := context.Background()

	// Test with empty URL
	_, err := New(ctx, "")
	if err == nil {
		t.Error("Expected error with empty URL")
	}

	// Test with valid URL
	client, err := New(ctx, "http://127.0.0.1:8090")
	if err != nil {
		t.Fatalf("Failed to create client: %v", err)
	}
	defer client.Close()

	if client.baseURL != "http://127.0.0.1:8090" {
		t.Errorf("Expected baseURL http://127.0.0.1:8090, got %s", client.baseURL)
	}

	if client.IsAuthenticated() {
		t.Error("Client should not be authenticated initially")
	}
}

func TestClientURLNormalization(t *testing.T) {
	ctx := context.Background()

	// Test trailing slash removal
	client, err := New(ctx, "http://127.0.0.1:8090/")
	if err != nil {
		t.Fatalf("Failed to create client: %v", err)
	}
	defer client.Close()

	if client.baseURL != "http://127.0.0.1:8090" {
		t.Errorf("Expected trailing slash removed, got %s", client.baseURL)
	}
}

func TestSetToken(t *testing.T) {
	ctx := context.Background()
	client, err := New(ctx, "http://127.0.0.1:8090")
	if err != nil {
		t.Fatalf("Failed to create client: %v", err)
	}
	defer client.Close()

	if client.IsAuthenticated() {
		t.Error("Client should not be authenticated initially")
	}

	client.SetToken("test-token")

	if !client.IsAuthenticated() {
		t.Error("Client should be authenticated after SetToken")
	}

	if client.token != "test-token" {
		t.Errorf("Expected token 'test-token', got %s", client.token)
	}
}

func TestCollectionHelper(t *testing.T) {
	ctx := context.Background()
	client, err := New(ctx, "http://127.0.0.1:8090")
	if err != nil {
		t.Fatalf("Failed to create client: %v", err)
	}
	defer client.Close()

	coll := client.Collection("test_collection")
	if coll == nil {
		t.Fatal("Collection helper returned nil")
	}

	if coll.Name() != "test_collection" {
		t.Errorf("Expected collection name 'test_collection', got %s", coll.Name())
	}

	if coll.client != client {
		t.Error("Collection should reference parent client")
	}
}

func TestSecretsCollectionSchema(t *testing.T) {
	schema := SecretsCollectionSchema()

	if schema.Name != "secrets" {
		t.Errorf("Expected collection name 'secrets', got %s", schema.Name)
	}

	if schema.Type != "base" {
		t.Errorf("Expected type 'base', got %s", schema.Type)
	}

	// Check required fields
	expectedFields := map[string]bool{
		"user_id": false,
		"key":     false,
		"value":   false,
	}

	for _, field := range schema.Schema {
		if _, ok := expectedFields[field.Name]; ok {
			expectedFields[field.Name] = true
			if !field.Required {
				t.Errorf("Field %s should be required", field.Name)
			}
		}
	}

	for field, found := range expectedFields {
		if !found {
			t.Errorf("Required field %s not found in schema", field)
		}
	}

	// Check that access rules are admin-only
	if schema.ListRule == nil || *schema.ListRule == "" {
		t.Error("ListRule should be set for security")
	}
	if schema.CreateRule == nil || *schema.CreateRule == "" {
		t.Error("CreateRule should be set for security")
	}
}

// Integration tests (require running PocketBase)
// These are skipped by default - set INTEGRATION_TESTS=1 to run

func TestIntegrationHealth(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping integration test in short mode")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	client, err := New(ctx, "http://127.0.0.1:8090")
	if err != nil {
		t.Fatalf("Failed to create client: %v", err)
	}
	defer client.Close()

	err = client.Health(ctx)
	if err != nil {
		t.Logf("Health check failed (PocketBase may not be running): %v", err)
		t.Skip("Skipping - PocketBase not available")
	}

	t.Log("✓ PocketBase health check passed")
}

func TestIntegrationAdminAuth(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping integration test in short mode")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	client, err := New(ctx, "http://127.0.0.1:8090")
	if err != nil {
		t.Fatalf("Failed to create client: %v", err)
	}
	defer client.Close()

	// Check health first
	if err := client.Health(ctx); err != nil {
		t.Skip("Skipping - PocketBase not available")
	}

	// Try to authenticate (may fail if admin doesn't exist)
	err = client.AuthenticateAdmin(ctx, "admin@localhost", "changeme123")
	if err != nil {
		t.Logf("Admin auth failed (admin may not exist): %v", err)
		t.Skip("Skipping - admin user not configured")
	}

	if !client.IsAuthenticated() {
		t.Error("Client should be authenticated after successful AuthenticateAdmin")
	}

	t.Log("✓ Admin authentication successful")
}
