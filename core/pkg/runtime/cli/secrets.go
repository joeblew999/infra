package cli

import (
	"context"
	"fmt"
	"os"
	"strings"

	"github.com/spf13/cobra"

	"github.com/joeblew999/infra/core/pkg/runtime/secrets"
)

func newSecretsCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "secrets",
		Short: "Manage secrets",
		Long:  "Manage secrets stored in the secrets backend (filesystem or PocketBase database)",
	}

	cmd.AddCommand(
		newSecretsListCommand(),
		newSecretsGetCommand(),
		newSecretsSetCommand(),
		newSecretsDeleteCommand(),
		newSecretsMigrateCommand(),
	)

	return cmd
}

func newSecretsListCommand() *cobra.Command {
	return &cobra.Command{
		Use:   "list [USER_ID]",
		Short: "List all secret keys for a user",
		Args:  cobra.MaximumNArgs(1),
		RunE:  secretsListRun,
	}
}

func secretsListRun(cmd *cobra.Command, args []string) error {
	userID := "local"
	if len(args) > 0 {
		userID = args[0]
	}

	ctx := context.Background()
	// Use filesystem backend for CLI operations
	backend, err := secrets.NewOSFilesystemBackend()
	if err != nil {
		return fmt.Errorf("create secrets backend: %w", err)
	}

	keys, err := backend.List(ctx, userID)
	if err != nil {
		return fmt.Errorf("list secrets: %w", err)
	}

	if len(keys) == 0 {
		fmt.Fprintf(cmd.OutOrStdout(), "No secrets found for user %q\n", userID)
		return nil
	}

	fmt.Fprintf(cmd.OutOrStdout(), "Secrets for user %q:\n", userID)
	for _, key := range keys {
		fmt.Fprintf(cmd.OutOrStdout(), "  - %s\n", key)
	}

	return nil
}

func newSecretsGetCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "get KEY [USER_ID]",
		Short: "Get a secret value",
		Args:  cobra.RangeArgs(1, 2),
		RunE:  secretsGetRun,
	}

	cmd.Flags().Bool("show", false, "Show the secret value (default: show length only)")

	return cmd
}

func secretsGetRun(cmd *cobra.Command, args []string) error {
	key := args[0]
	userID := "local"
	if len(args) > 1 {
		userID = args[1]
	}

	show, _ := cmd.Flags().GetBool("show")

	ctx := context.Background()
	backend, err := secrets.NewOSFilesystemBackend()
	if err != nil {
		return fmt.Errorf("create secrets backend: %w", err)
	}

	value, err := backend.Get(ctx, userID, key)
	if err != nil {
		return fmt.Errorf("get secret: %w", err)
	}

	if len(value) == 0 {
		fmt.Fprintf(cmd.OutOrStdout(), "Secret %q not found for user %q\n", key, userID)
		return nil
	}

	if show {
		fmt.Fprintf(cmd.OutOrStdout(), "%s\n", string(value))
	} else {
		fmt.Fprintf(cmd.OutOrStdout(), "Secret %q exists (%d bytes)\n", key, len(value))
		fmt.Fprintf(cmd.OutOrStdout(), "Use --show to display the value\n")
	}

	return nil
}

func newSecretsSetCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "set KEY VALUE [USER_ID]",
		Short: "Set a secret value",
		Args:  cobra.RangeArgs(2, 3),
		RunE:  secretsSetRun,
	}

	cmd.Flags().Bool("stdin", false, "Read value from stdin instead of command line")

	return cmd
}

func secretsSetRun(cmd *cobra.Command, args []string) error {
	key := args[0]
	var value string
	userID := "local"

	useStdin, _ := cmd.Flags().GetBool("stdin")

	if useStdin {
		// Read from stdin
		data, err := os.ReadFile("/dev/stdin")
		if err != nil {
			return fmt.Errorf("read stdin: %w", err)
		}
		value = string(data)
		if len(args) > 1 {
			userID = args[1]
		}
	} else {
		value = args[1]
		if len(args) > 2 {
			userID = args[2]
		}
	}

	ctx := context.Background()
	backend, err := secrets.NewOSFilesystemBackend()
	if err != nil {
		return fmt.Errorf("create secrets backend: %w", err)
	}

	err = backend.Set(ctx, userID, key, []byte(value))
	if err != nil {
		return fmt.Errorf("set secret: %w", err)
	}

	fmt.Fprintf(cmd.OutOrStdout(), "✅ Secret %q set for user %q (%d bytes)\n", key, userID, len(value))

	return nil
}

func newSecretsDeleteCommand() *cobra.Command{
	cmd := &cobra.Command{
		Use:   "delete KEY [USER_ID]",
		Short: "Delete a secret",
		Args:  cobra.RangeArgs(1, 2),
		RunE:  secretsDeleteRun,
	}

	cmd.Flags().BoolP("yes", "y", false, "Skip confirmation prompt")

	return cmd
}

func secretsDeleteRun(cmd *cobra.Command, args []string) error {
	key := args[0]
	userID := "local"
	if len(args) > 1 {
		userID = args[1]
	}

	skipConfirm, _ := cmd.Flags().GetBool("yes")

	if !skipConfirm {
		fmt.Fprintf(cmd.OutOrStdout(), "Delete secret %q for user %q? [y/N] ", key, userID)
		var response string
		fmt.Scanln(&response)
		response = strings.ToLower(strings.TrimSpace(response))
		if response != "y" && response != "yes" {
			fmt.Fprintln(cmd.OutOrStdout(), "Cancelled")
			return nil
		}
	}

	ctx := context.Background()
	backend, err := secrets.NewOSFilesystemBackend()
	if err != nil {
		return fmt.Errorf("create secrets backend: %w", err)
	}

	err = backend.Delete(ctx, userID, key)
	if err != nil {
		return fmt.Errorf("delete secret: %w", err)
	}

	fmt.Fprintf(cmd.OutOrStdout(), "✅ Secret %q deleted for user %q\n", key, userID)

	return nil
}

func newSecretsMigrateCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "migrate",
		Short: "Migrate secrets between backends",
		Long:  "Migrate secrets from filesystem to PocketBase database",
		RunE:  secretsMigrateRun,
	}

	cmd.Flags().String("from", "filesystem", "Source backend (filesystem)")
	cmd.Flags().String("to", "pocketbase", "Target backend (pocketbase)")
	cmd.Flags().String("user", "local", "User ID to migrate")
	cmd.Flags().Bool("delete-source", false, "Delete secrets from source after migration")
	cmd.Flags().BoolP("yes", "y", false, "Skip confirmation prompts")

	return cmd
}

func secretsMigrateRun(cmd *cobra.Command, args []string) error {
	from, _ := cmd.Flags().GetString("from")
	to, _ := cmd.Flags().GetString("to")
	userID, _ := cmd.Flags().GetString("user")
	_ , _ = cmd.Flags().GetBool("delete-source") // TODO: implement delete-source
	skipConfirm, _ := cmd.Flags().GetBool("yes")

	if from != "filesystem" || to != "pocketbase" {
		return fmt.Errorf("only filesystem -> pocketbase migration is currently supported")
	}

	ctx := context.Background()

	// Create source backend (filesystem)
	srcBackend, err := secrets.NewBackend(ctx)
	if err != nil {
		return fmt.Errorf("create source backend: %w", err)
	}

	// List all keys from source
	keys, err := srcBackend.List(ctx, userID)
	if err != nil {
		return fmt.Errorf("list source secrets: %w", err)
	}

	if len(keys) == 0 {
		fmt.Fprintf(cmd.OutOrStdout(), "No secrets found for user %q in source backend\n", userID)
		return nil
	}

	fmt.Fprintf(cmd.OutOrStdout(), "Found %d secrets to migrate for user %q:\n", len(keys), userID)
	for _, key := range keys {
		fmt.Fprintf(cmd.OutOrStdout(), "  - %s\n", key)
	}

	if !skipConfirm {
		fmt.Fprintf(cmd.OutOrStdout(), "\nProceed with migration? [y/N] ")
		var response string
		fmt.Scanln(&response)
		response = strings.ToLower(strings.TrimSpace(response))
		if response != "y" && response != "yes" {
			fmt.Fprintln(cmd.OutOrStdout(), "Cancelled")
			return nil
		}
	}

	// TODO: Create destination backend (PocketBase)
	// For now, just simulate the migration
	fmt.Fprintln(cmd.OutOrStdout(), "\n🚧 Migration to PocketBase not yet implemented")
	fmt.Fprintln(cmd.OutOrStdout(), "This feature requires:")
	fmt.Fprintln(cmd.OutOrStdout(), "  1. Running PocketBase instance")
	fmt.Fprintln(cmd.OutOrStdout(), "  2. Admin credentials configured")
	fmt.Fprintln(cmd.OutOrStdout(), "  3. Secrets collection created")

	return fmt.Errorf("migration not yet implemented")
}
