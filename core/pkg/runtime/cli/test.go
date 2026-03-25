package cli

import (
	"context"
	"fmt"
	"time"

	testtui "github.com/joeblew999/infra/core/pkg/test/tui"
	testweb "github.com/joeblew999/infra/core/pkg/test/web"
	"github.com/spf13/cobra"
)

// NewTestCommand returns the test command group for testing Core UI components.
func NewTestCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "test",
		Short: "Test Core UI components (TUI and Web)",
		Long: `Test the Core UI components using their test data snapshots.

This command provides automated testing for:
- TUI (Terminal UI) output validation
- Web UI with Playwright browser automation

Tests use the same LoadTestSnapshot() that the UIs use for development,
ensuring consistent test data.`,
		RunE: func(cmd *cobra.Command, args []string) error {
			// When no subcommand, run all tests
			return runAllTests(cmd.Context(), cmd)
		},
	}

	cmd.AddCommand(newTestTUICommand())
	cmd.AddCommand(newTestWebCommand())

	return cmd
}

func newTestTUICommand() *cobra.Command {
	var showOutput bool

	cmd := &cobra.Command{
		Use:   "tui",
		Short: "Test TUI rendering and output",
		Long: `Test the Terminal UI by rendering with test snapshot data.

Validates that:
- TUI renders without errors
- Output contains expected services (nats, pocketbase, caddy)
- Rendering completes within timeout`,
		RunE: func(cmd *cobra.Command, args []string) error {
			return runTUITest(cmd.Context(), cmd, showOutput)
		},
	}

	cmd.Flags().BoolVar(&showOutput, "show-output", false, "Display captured TUI output")

	return cmd
}

func newTestWebCommand() *cobra.Command {
	var (
		headed bool
		port   string
	)

	cmd := &cobra.Command{
		Use:   "web",
		Short: "Test web UI with Playwright",
		Long: `Test the Web UI by starting a server and running Playwright tests.

Validates that:
- Web server starts successfully
- Pages render with test snapshot data
- Playwright browser tests pass
- All expected services appear in UI`,
		RunE: func(cmd *cobra.Command, args []string) error {
			return runWebTest(cmd.Context(), cmd, headed, port)
		},
	}

	cmd.Flags().BoolVar(&headed, "headed", false, "Show browser during tests (visible mode)")
	cmd.Flags().StringVar(&port, "port", "3400", "Port for test web server")

	return cmd
}

// runAllTests runs both TUI and Web tests
func runAllTests(ctx context.Context, cmd *cobra.Command) error {
	out := cmd.OutOrStdout()

	fmt.Fprintln(out, "🧪 Running Core UI Tests...\n")

	// Run TUI test
	start := time.Now()
	fmt.Fprint(out, "🖥️  Testing TUI... ")
	if err := runTUITest(ctx, cmd, false); err != nil {
		fmt.Fprintf(out, "❌ FAILED\n   Error: %v\n", err)
		return err
	}
	tuiDuration := time.Since(start)
	fmt.Fprintf(out, "✅ PASSED (%v)\n", tuiDuration)

	// Run Web test
	start = time.Now()
	fmt.Fprint(out, "🌐 Testing Web... ")
	if err := runWebTest(ctx, cmd, false, "3400"); err != nil {
		fmt.Fprintf(out, "❌ FAILED\n   Error: %v\n", err)
		return err
	}
	webDuration := time.Since(start)
	fmt.Fprintf(out, "✅ PASSED (%v)\n", webDuration)

	// Summary
	totalDuration := tuiDuration + webDuration
	fmt.Fprintf(out, "\n✅ All tests passed in %v\n", totalDuration)

	return nil
}

// runTUITest executes TUI testing - REAL implementation
func runTUITest(ctx context.Context, cmd *cobra.Command, showOutput bool) error {
	out := cmd.OutOrStdout()

	// Run REAL TUI test
	cfg := testtui.DefaultConfig()
	result := testtui.Run(ctx, cfg)

	// Check result
	if result.Error != nil {
		return fmt.Errorf("TUI test failed: %w", result.Error)
	}

	if !result.Passed {
		return fmt.Errorf("TUI test failed validation")
	}

	// Show output if requested
	if showOutput {
		fmt.Fprintln(out, "\n📝 TUI Output:")
		fmt.Fprintln(out, result.Output)
	}

	return nil
}

// runWebTest executes Web UI testing with Playwright - REAL implementation
func runWebTest(ctx context.Context, cmd *cobra.Command, headed bool, port string) error {
	// Run REAL web test
	cfg := testweb.DefaultConfig()
	cfg.Port = port
	cfg.Headed = headed

	result := testweb.Run(ctx, cfg)

	// Check result
	if result.Error != nil {
		return fmt.Errorf("Web test failed: %w", result.Error)
	}

	if !result.Passed {
		return fmt.Errorf("Web test failed validation")
	}

	return nil
}
