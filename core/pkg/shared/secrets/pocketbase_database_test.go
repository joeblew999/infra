package secrets

import (
	"testing"
)

// testKey is exactly 32 bytes for AES-256
var testKey = []byte("12345678901234567890123456789012")

func TestEncryptDecrypt(t *testing.T) {
	backend := &PocketBaseDatabaseBackend{
		encryptionKey: testKey,
	}

	plaintext := []byte("secret value")

	// Encrypt
	encrypted, err := backend.encrypt(plaintext)
	if err != nil {
		t.Fatalf("Encryption failed: %v", err)
	}

	if encrypted == "" {
		t.Error("Encrypted value should not be empty")
	}

	// Decrypt
	decrypted, err := backend.decrypt(encrypted)
	if err != nil {
		t.Fatalf("Decryption failed: %v", err)
	}

	if string(decrypted) != string(plaintext) {
		t.Errorf("Decrypted value %q != original %q", decrypted, plaintext)
	}
}

func TestEncryptDecryptEmpty(t *testing.T) {
	backend := &PocketBaseDatabaseBackend{
		encryptionKey: testKey,
	}

	plaintext := []byte("")

	// Encrypt empty value
	encrypted, err := backend.encrypt(plaintext)
	if err != nil {
		t.Fatalf("Encryption of empty value failed: %v", err)
	}

	// Decrypt
	decrypted, err := backend.decrypt(encrypted)
	if err != nil {
		t.Fatalf("Decryption failed: %v", err)
	}

	if len(decrypted) != 0 {
		t.Errorf("Decrypted empty value should be empty, got %q", decrypted)
	}
}

func TestEncryptDecryptLarge(t *testing.T) {
	backend := &PocketBaseDatabaseBackend{
		encryptionKey: testKey,
	}

	// Large plaintext (10KB)
	plaintext := make([]byte, 10240)
	for i := range plaintext {
		plaintext[i] = byte(i % 256)
	}

	// Encrypt
	encrypted, err := backend.encrypt(plaintext)
	if err != nil {
		t.Fatalf("Encryption of large value failed: %v", err)
	}

	// Decrypt
	decrypted, err := backend.decrypt(encrypted)
	if err != nil {
		t.Fatalf("Decryption of large value failed: %v", err)
	}

	if len(decrypted) != len(plaintext) {
		t.Errorf("Decrypted length %d != original length %d", len(decrypted), len(plaintext))
	}

	// Compare bytes
	for i := range plaintext {
		if decrypted[i] != plaintext[i] {
			t.Errorf("Byte mismatch at position %d: got %d, want %d", i, decrypted[i], plaintext[i])
			break
		}
	}
}

func TestEncryptionNonDeterministic(t *testing.T) {
	backend := &PocketBaseDatabaseBackend{
		encryptionKey: testKey,
	}

	plaintext := []byte("same value")

	// Encrypt twice
	encrypted1, err := backend.encrypt(plaintext)
	if err != nil {
		t.Fatalf("First encryption failed: %v", err)
	}

	encrypted2, err := backend.encrypt(plaintext)
	if err != nil {
		t.Fatalf("Second encryption failed: %v", err)
	}

	// Encrypted values should be different (different nonces)
	if encrypted1 == encrypted2 {
		t.Error("Encrypted values should be different (random nonces)")
	}

	// But both should decrypt to the same value
	decrypted1, err := backend.decrypt(encrypted1)
	if err != nil {
		t.Fatalf("First decryption failed: %v", err)
	}

	decrypted2, err := backend.decrypt(encrypted2)
	if err != nil {
		t.Fatalf("Second decryption failed: %v", err)
	}

	if string(decrypted1) != string(plaintext) {
		t.Errorf("First decrypt mismatch: %q != %q", decrypted1, plaintext)
	}

	if string(decrypted2) != string(plaintext) {
		t.Errorf("Second decrypt mismatch: %q != %q", decrypted2, plaintext)
	}
}

func TestDecryptInvalidData(t *testing.T) {
	backend := &PocketBaseDatabaseBackend{
		encryptionKey: testKey,
	}

	// Invalid base64
	_, err := backend.decrypt("not-valid-base64!")
	if err == nil {
		t.Error("Expected error for invalid base64")
	}

	// Valid base64 but too short
	_, err = backend.decrypt("YWJj") // "abc" in base64 (3 bytes, less than nonce size)
	if err == nil {
		t.Error("Expected error for ciphertext too short")
	}

	// Valid base64 but corrupted data
	encrypted, _ := backend.encrypt([]byte("test"))
	// Corrupt by replacing last character
	if len(encrypted) > 0 {
		corrupted := encrypted[:len(encrypted)-1] + "X"
		_, err = backend.decrypt(corrupted)
		if err == nil {
			t.Error("Expected error for corrupted ciphertext")
		}
	}
}

func TestEscapeFilter(t *testing.T) {
	tests := []struct {
		input    string
		expected string
	}{
		{"simple", "simple"},
		{"with'quote", "with\\'quote"},
		{"multiple'quotes'here", "multiple\\'quotes\\'here"},
		{"no quotes", "no quotes"},
		{"'start", "\\'start"},
		{"end'", "end\\'"},
	}

	for _, tt := range tests {
		result := escapeFilter(tt.input)
		if result != tt.expected {
			t.Errorf("escapeFilter(%q) = %q, want %q", tt.input, result, tt.expected)
		}
	}
}

// Note: Integration tests with actual PocketBase would go here
// These would require a running PocketBase instance and are typically
// run separately with build tags or environment variables
