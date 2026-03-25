package testing

import (
	"fmt"

	"os"
	"path/filepath"
	"testing"
	"time"
)

// TestIsolation provides clean test environment setup and teardown.
type TestIsolation struct {
	t              *testing.T
	backupDir      string
	deletedFly     bool
	deletedCF      bool
	flySettings    string
	cfSettings     string
	flyTokenBackup string
	cfTokenBackup  string
}

// NewTestIsolation creates test isolation for provider auth tests.
//
// This ensures tests run from a clean state by:
// - Backing up and deleting ephemeral tokens (Fly, Cloudflare)
// - Backing up and deleting provider settings
// - PRESERVING secrets (email, passwords) - these are irreplaceable
func NewTestIsolation(t *testing.T, dataDir string) (*TestIsolation, error) {
	if dataDir == "" {
		dataDir = ".data/core"
	}

	// Create timestamped backup directory
	backupDir := filepath.Join(dataDir, "..", fmt.Sprintf(".TEST_BACKUP_%s", time.Now().Format("20060102_150405")))
	if err := os.MkdirAll(backupDir, 0700); err != nil {
		return nil, fmt.Errorf("create backup dir: %w", err)
	}

	iso := &TestIsolation{
		t:              t,
		backupDir:      backupDir,
		flySettings:    filepath.Join(dataDir, "fly", "settings.json"),
		cfSettings:     filepath.Join(dataDir, "cloudflare", "settings.json"),
		flyTokenBackup: filepath.Join(dataDir, "cloudflare", "active_token.backup"),
		cfTokenBackup:  filepath.Join(dataDir, "cloudflare", "tokens", "bootstrap.backup"),
	}

	t.Logf("🧹 Test isolation: backing up to %s", backupDir)

	return iso, nil
}

// Setup prepares clean test environment.
//
// DELETES (after backup):
// - .data/core/fly/settings.json (ephemeral config)
// - .data/core/cloudflare/settings.json (ephemeral config)
// - .data/core/cloudflare/active_token.backup (ephemeral token)
// - .data/core/cloudflare/tokens/bootstrap.backup (ephemeral token)
//
// PRESERVES:
// - .data/core/secrets/fly/access_token (user's actual token - irreplaceable!)
// - .data/core/secrets/cloudflare/api_token (user's actual token - irreplaceable!)
// - Any email/password secrets
func (iso *TestIsolation) Setup() error {
	// Backup and delete Fly settings
	if err := iso.backupAndDelete(iso.flySettings, "fly-settings.json"); err != nil {
		return err
	}
	iso.deletedFly = true

	// Backup and delete Cloudflare settings
	if err := iso.backupAndDelete(iso.cfSettings, "cloudflare-settings.json"); err != nil {
		return err
	}
	iso.deletedCF = true

	// Backup and delete ephemeral Cloudflare token backups
	if err := iso.backupAndDelete(iso.flyTokenBackup, "cloudflare-active-token.backup"); err != nil {
		// Not fatal if these don't exist
		iso.t.Logf("⚠️  Cloudflare active_token.backup not found (ok)")
	}

	if err := iso.backupAndDelete(iso.cfTokenBackup, "cloudflare-bootstrap.backup"); err != nil {
		iso.t.Logf("⚠️  Cloudflare bootstrap token not found (ok)")
	}

	iso.t.Log("✅ Test isolation setup complete - running from clean state")
	return nil
}

// Teardown restores original state.
func (iso *TestIsolation) Teardown() error {
	// Restore Fly settings
	if iso.deletedFly {
		if err := iso.restore(filepath.Join(iso.backupDir, "fly-settings.json"), iso.flySettings); err != nil {
			iso.t.Errorf("Failed to restore Fly settings: %v", err)
		}
	}

	// Restore Cloudflare settings
	if iso.deletedCF {
		if err := iso.restore(filepath.Join(iso.backupDir, "cloudflare-settings.json"), iso.cfSettings); err != nil {
			iso.t.Errorf("Failed to restore Cloudflare settings: %v", err)
		}
	}

	// Restore token backups if they existed
	iso.restore(filepath.Join(iso.backupDir, "cloudflare-active-token.backup"), iso.flyTokenBackup)
	iso.restore(filepath.Join(iso.backupDir, "cloudflare-bootstrap.backup"), iso.cfTokenBackup)

	iso.t.Logf("✅ Test isolation teardown complete - state restored")
	return nil
}

// backupAndDelete backs up a file then deletes it.
func (iso *TestIsolation) backupAndDelete(src, backupName string) error {
	// Check if file exists
	if _, err := os.Stat(src); os.IsNotExist(err) {
		return fmt.Errorf("file not found: %s", src)
	}

	// Backup
	dest := filepath.Join(iso.backupDir, backupName)
	data, err := os.ReadFile(src)
	if err != nil {
		return fmt.Errorf("read %s: %w", src, err)
	}

	if err := os.WriteFile(dest, data, 0600); err != nil {
		return fmt.Errorf("backup to %s: %w", dest, err)
	}

	iso.t.Logf("📦 Backed up: %s → %s", src, backupName)

	// Delete original
	if err := os.Remove(src); err != nil {
		return fmt.Errorf("delete %s: %w", src, err)
	}

	iso.t.Logf("🗑️  Deleted: %s", src)
	return nil
}

// restore restores a file from backup.
func (iso *TestIsolation) restore(src, dest string) error {
	if _, err := os.Stat(src); os.IsNotExist(err) {
		return nil // Backup doesn't exist, nothing to restore
	}

	data, err := os.ReadFile(src)
	if err != nil {
		return fmt.Errorf("read backup %s: %w", src, err)
	}

	// Ensure parent directory exists
	if err := os.MkdirAll(filepath.Dir(dest), 0700); err != nil {
		return fmt.Errorf("create parent dir for %s: %w", dest, err)
	}

	if err := os.WriteFile(dest, data, 0600); err != nil {
		return fmt.Errorf("restore to %s: %w", dest, err)
	}

	iso.t.Logf("♻️  Restored: %s", dest)
	return nil
}
