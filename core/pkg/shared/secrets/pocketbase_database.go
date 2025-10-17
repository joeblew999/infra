package secrets

import (
	"context"
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/base64"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/joeblew999/infra/core/pkg/shared/pbclient"
)

// PocketBaseDatabaseBackend stores secrets in PocketBase database collections.
// This uses PocketBase's database (NOT PocketBase filesystem storage).
// Secrets are stored in a "secrets" collection with encrypted values.
type PocketBaseDatabaseBackend struct {
	client        *pbclient.Client
	collectionName string
	encryptionKey  []byte // 32 bytes for AES-256
}

// NewPocketBaseDatabaseBackend creates a PocketBase database-based secrets backend.
// This uses PocketBase's database collections (NOT PocketBase filesystem API).
//
// Collection Schema (must be created in PocketBase):
//
//	{
//	  "user_id": text (indexed),        // "local", "admin", service account ID
//	  "key": text (indexed),             // "fly.token", "cloudflare.settings", etc.
//	  "value": text,                     // Base64-encoded encrypted data
//	  "created": datetime (auto),
//	  "updated": datetime (auto)
//	}
//	Unique Index: (user_id, key) for fast lookups and preventing duplicates
//
// Encryption:
// Values are encrypted using AES-256-GCM before storage. The encryption key
// is derived from SECRETS_ENCRYPTION_KEY environment variable (must be 32 bytes).
// If not set, a default key is used (INSECURE - for development only).
func NewPocketBaseDatabaseBackend(ctx context.Context, url string) (*PocketBaseDatabaseBackend, error) {
	if url == "" {
		return nil, errors.New("pocketbase URL cannot be empty")
	}

	// Create PocketBase client using centralized client package
	client, err := pbclient.New(ctx, url)
	if err != nil {
		return nil, fmt.Errorf("create pocketbase client: %w", err)
	}

	// Authenticate as admin to access protected collections
	adminEmail := os.Getenv("CORE_POCKETBASE_ADMIN_EMAIL")
	adminPassword := os.Getenv("CORE_POCKETBASE_ADMIN_PASSWORD")
	if adminEmail == "" {
		adminEmail = "admin@localhost" // Default for local dev
	}
	if adminPassword == "" {
		adminPassword = "changeme123" // Default for local dev
	}

	if err := client.AuthenticateAdmin(ctx, adminEmail, adminPassword); err != nil {
		return nil, fmt.Errorf("authenticate admin: %w", err)
	}

	// Ensure the "secrets" collection exists with proper schema
	created, err := client.EnsureCollection(ctx, pbclient.SecretsCollectionSchema())
	if err != nil {
		return nil, fmt.Errorf("ensure secrets collection: %w", err)
	}
	if created {
		// Collection was just created
		fmt.Fprintf(os.Stderr, "[secrets] Created 'secrets' collection in PocketBase\n")
	}

	// Get encryption key from environment
	encKeyStr := os.Getenv("SECRETS_ENCRYPTION_KEY")
	if encKeyStr == "" {
		// For development, use a default key (INSECURE)
		encKeyStr = "dev-encryption-key-32-bytes!!" // 32 bytes for AES-256
	}

	// Ensure key is exactly 32 bytes for AES-256
	encKey := []byte(encKeyStr)
	if len(encKey) != 32 {
		return nil, fmt.Errorf("SECRETS_ENCRYPTION_KEY must be exactly 32 bytes, got %d", len(encKey))
	}

	backend := &PocketBaseDatabaseBackend{
		client:         client,
		collectionName: "secrets",
		encryptionKey:  encKey,
	}

	return backend, nil
}

// Close closes the PocketBase client and releases resources.
func (b *PocketBaseDatabaseBackend) Close() error {
	if b.client != nil {
		return b.client.Close()
	}
	return nil
}

// Get retrieves a secret value for a user by key from PocketBase database.
func (b *PocketBaseDatabaseBackend) Get(ctx context.Context, userID, key string) ([]byte, error) {
	// Query for the record with matching user_id and key
	filter := fmt.Sprintf("user_id='%s' && key='%s'", escapeFilter(userID), escapeFilter(key))
	record, err := b.client.Collection(b.collectionName).GetFirstListItem(ctx, filter)
	if err != nil {
		return nil, fmt.Errorf("query secret: %w", err)
	}

	// If no record found, return empty (not an error)
	if record == nil {
		return []byte{}, nil
	}

	// Extract encrypted value
	encryptedValue, ok := record["value"].(string)
	if !ok || encryptedValue == "" {
		return []byte{}, nil
	}

	// Decrypt the value
	decrypted, err := b.decrypt(encryptedValue)
	if err != nil {
		return nil, fmt.Errorf("decrypt secret: %w", err)
	}

	return decrypted, nil
}

// Set stores a secret value for a user by key in PocketBase database.
func (b *PocketBaseDatabaseBackend) Set(ctx context.Context, userID, key string, value []byte) error {
	// Encrypt the value
	encrypted, err := b.encrypt(value)
	if err != nil {
		return fmt.Errorf("encrypt secret: %w", err)
	}

	// Check if record already exists
	filter := fmt.Sprintf("user_id='%s' && key='%s'", escapeFilter(userID), escapeFilter(key))
	existing, err := b.client.Collection(b.collectionName).GetFirstListItem(ctx, filter)
	if err != nil {
		return fmt.Errorf("check existing secret: %w", err)
	}

	data := map[string]interface{}{
		"user_id": userID,
		"key":     key,
		"value":   encrypted,
	}

	if existing != nil {
		// Update existing record
		id, ok := existing["id"].(string)
		if !ok {
			return fmt.Errorf("existing record missing 'id' field")
		}
		return b.client.Collection(b.collectionName).Update(ctx, id, data)
	}

	// Create new record
	_, err = b.client.Collection(b.collectionName).Create(ctx, data)
	return err
}

// Delete removes a secret for a user by key from PocketBase database.
func (b *PocketBaseDatabaseBackend) Delete(ctx context.Context, userID, key string) error {
	// Find the record
	filter := fmt.Sprintf("user_id='%s' && key='%s'", escapeFilter(userID), escapeFilter(key))
	record, err := b.client.Collection(b.collectionName).GetFirstListItem(ctx, filter)
	if err != nil {
		return fmt.Errorf("find secret to delete: %w", err)
	}

	// If no record found, that's fine (already deleted)
	if record == nil {
		return nil
	}

	// Delete the record
	id, ok := record["id"].(string)
	if !ok {
		return fmt.Errorf("record missing 'id' field")
	}

	return b.client.Collection(b.collectionName).Delete(ctx, id)
}

// List returns all keys for a user from PocketBase database.
func (b *PocketBaseDatabaseBackend) List(ctx context.Context, userID string) ([]string, error) {
	// Query all records for this user
	filter := fmt.Sprintf("user_id='%s'", escapeFilter(userID))
	result, err := b.client.Collection(b.collectionName).List(ctx, filter, 1, 500)
	if err != nil {
		return nil, fmt.Errorf("list secrets: %w", err)
	}

	// Extract keys
	keys := make([]string, 0, len(result.Items))
	for _, item := range result.Items {
		if key, ok := item["key"].(string); ok {
			keys = append(keys, key)
		}
	}

	return keys, nil
}

// encrypt encrypts data using AES-256-GCM and returns base64-encoded ciphertext.
func (b *PocketBaseDatabaseBackend) encrypt(plaintext []byte) (string, error) {
	block, err := aes.NewCipher(b.encryptionKey)
	if err != nil {
		return "", fmt.Errorf("create cipher: %w", err)
	}

	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return "", fmt.Errorf("create GCM: %w", err)
	}

	// Generate a random nonce
	nonce := make([]byte, gcm.NonceSize())
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return "", fmt.Errorf("generate nonce: %w", err)
	}

	// Encrypt: nonce + ciphertext
	ciphertext := gcm.Seal(nonce, nonce, plaintext, nil)

	// Encode as base64
	return base64.StdEncoding.EncodeToString(ciphertext), nil
}

// decrypt decrypts base64-encoded ciphertext using AES-256-GCM.
func (b *PocketBaseDatabaseBackend) decrypt(encoded string) ([]byte, error) {
	// Decode from base64
	ciphertext, err := base64.StdEncoding.DecodeString(encoded)
	if err != nil {
		return nil, fmt.Errorf("decode base64: %w", err)
	}

	block, err := aes.NewCipher(b.encryptionKey)
	if err != nil {
		return nil, fmt.Errorf("create cipher: %w", err)
	}

	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, fmt.Errorf("create GCM: %w", err)
	}

	nonceSize := gcm.NonceSize()
	if len(ciphertext) < nonceSize {
		return nil, errors.New("ciphertext too short")
	}

	// Extract nonce and ciphertext
	nonce, ciphertext := ciphertext[:nonceSize], ciphertext[nonceSize:]

	// Decrypt
	plaintext, err := gcm.Open(nil, nonce, ciphertext, nil)
	if err != nil {
		return nil, fmt.Errorf("decrypt: %w", err)
	}

	return plaintext, nil
}

// escapeFilter escapes single quotes in PocketBase filter strings.
func escapeFilter(s string) string {
	return strings.ReplaceAll(s, "'", "\\'")
}
