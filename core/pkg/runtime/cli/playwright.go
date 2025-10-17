package cli

import (
	"context"
	"fmt"
	"log"
	"os"
	"os/signal"
	"time"

	"github.com/joeblew999/infra/core/pkg/testing/playwright"
	"github.com/spf13/cobra"
)

const playwrightVersion = "v1.0.0"

// NewPlaywrightCommand returns the playwright testing command group.
func NewPlaywrightCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "playwright",
		Short: "Run Playwright end-to-end tests",
		Long: `Playwright testing framework with full production features:
- Automatic dependency installation
- Browser caching
- Server lifecycle management
- CI/CD integration (JUnit, GitHub Actions reporters)
- Retry logic for flaky tests
- Artifact collection (screenshots, videos, traces)
- Debug mode with Playwright Inspector`,
	}

	cmd.AddCommand(newPlaywrightRunCommand())
	cmd.AddCommand(newPlaywrightInitCommand())

	return cmd
}

func newPlaywrightRunCommand() *cobra.Command {
	opts := playwright.DefaultCLIOptions()

	cmd := &cobra.Command{
		Use:   "run [directory]",
		Short: "Run Playwright tests in the specified directory",
		Args:  cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			sourceDir := "."
			if len(args) > 0 {
				sourceDir = args[0]
			}

			// Build config
			cfg := playwright.DefaultConfig()
			cfg.SourceDir = sourceDir
			opts.Apply(&cfg)

			// Show configuration
			if opts.Verbose || cmd.Flag("version").Changed {
				fmt.Println(opts.Report(playwrightVersion, sourceDir, cfg))
				if cmd.Flag("version").Changed {
					return nil
				}
			}

			// Set up context with timeout and signal handling
			ctx, cancel := context.WithTimeout(context.Background(), opts.Timeout)
			defer cancel()

			sigs := make(chan os.Signal, 1)
			signal.Notify(sigs, os.Interrupt)
			go func() {
				select {
				case <-sigs:
					cancel()
				case <-ctx.Done():
				}
			}()

			// Run tests
			result, err := playwright.Run(ctx, cfg)
			if err != nil {
				fmt.Fprintln(os.Stderr, result.String())

				// Show artifacts if collected
				if cfg.CollectArtifacts {
					if len(result.Screenshots) > 0 {
						fmt.Fprintf(os.Stderr, "\n📸 Screenshots (%d):\n", len(result.Screenshots))
						for _, s := range result.Screenshots {
							fmt.Fprintf(os.Stderr, "  - %s\n", s)
						}
					}
					if len(result.Videos) > 0 {
						fmt.Fprintf(os.Stderr, "\n🎥 Videos (%d):\n", len(result.Videos))
						for _, v := range result.Videos {
							fmt.Fprintf(os.Stderr, "  - %s\n", v)
						}
					}
					if len(result.Traces) > 0 {
						fmt.Fprintf(os.Stderr, "\n🔍 Traces (%d):\n", len(result.Traces))
						for _, t := range result.Traces {
							fmt.Fprintf(os.Stderr, "  - %s\n", t)
						}
					}
				}

				return fmt.Errorf("playwright tests failed: %w", err)
			}

			fmt.Println(result.String())
			log.Println("✅ Playwright suite completed successfully")
			return nil
		},
	}

	// Test execution flags
	cmd.Flags().IntVar(&opts.Workers, "workers", 0, "Number of parallel workers (0 = Playwright default)")
	cmd.Flags().IntVar(&opts.Retries, "retries", 0, "Number of retries for flaky tests")
	cmd.Flags().StringVar(&opts.Grep, "grep", "", "Run tests matching this pattern")
	cmd.Flags().StringVar(&opts.GrepInvert, "grep-invert", "", "Skip tests matching this pattern")
	cmd.Flags().StringVar(&opts.Project, "project", "", "Run specific project from playwright.config")
	cmd.Flags().BoolVar(&opts.UpdateSnapshots, "update-snapshots", false, "Update visual snapshots")
	cmd.Flags().BoolVar(&opts.Debug, "debug", false, "Enable Playwright Inspector")
	cmd.Flags().BoolVar(&opts.Headed, "headed", false, "Show browser during tests")

	// Server flags
	cmd.Flags().StringVar(&opts.ServerCommand, "server-command", "", "Custom server command (e.g., 'go run .')")
	cmd.Flags().StringVar(&opts.Binary, "binary", "", "Path to compiled server binary")
	cmd.Flags().BoolVar(&opts.SkipServer, "skip-server", false, "Don't start a server (test external URL)")

	// Workflow flags
	cmd.Flags().StringVar(&opts.Workflow, "workflow", "bun", "Workflow mode: bun or node")
	cmd.Flags().StringVar(&opts.BaseURL, "base-url", "http://localhost:4242", "Base URL for tests")
	cmd.Flags().DurationVar(&opts.Timeout, "timeout", 5*time.Minute, "Overall test timeout")

	// Reporter flags
	cmd.Flags().StringVar(&opts.Reporter, "reporter", "", "Reporter type: list, dot, line, json, junit, html, github")
	cmd.Flags().StringVar(&opts.ReporterOutput, "reporter-output", "", "Output file for reporter (e.g., junit.xml)")

	// Artifact flags
	cmd.Flags().StringVar(&opts.Trace, "trace", "", "Trace mode: on, off, on-first-retry, retain-on-failure")
	cmd.Flags().StringVar(&opts.Screenshot, "screenshot", "", "Screenshot mode: on, off, only-on-failure")
	cmd.Flags().StringVar(&opts.Video, "video", "", "Video mode: on, off, retain-on-failure")
	cmd.Flags().BoolVar(&opts.CollectArtifacts, "collect-artifacts", false, "Collect screenshots/videos/traces into result")

	// Misc flags
	cmd.Flags().BoolVarP(&opts.Verbose, "verbose", "v", false, "Verbose output")
	cmd.Flags().BoolVar(&opts.ShowVersion, "version", false, "Show version and exit")

	return cmd
}

func newPlaywrightInitCommand() *cobra.Command {
	var projectName string
	var workflow string

	cmd := &cobra.Command{
		Use:   "init [directory]",
		Short: "Initialize a new Playwright test project",
		Args:  cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			targetDir := "."
			if len(args) > 0 {
				targetDir = args[0]
			}

			if projectName == "" {
				projectName = "my-app"
			}

			fmt.Printf("🎭 Initializing Playwright test project in %s\n", targetDir)
			fmt.Printf("   Project: %s\n", projectName)
			fmt.Printf("   Workflow: %s\n", workflow)

			// Generate scaffold
			if err := playwright.GenerateTestScaffold(targetDir, projectName, workflow); err != nil {
				return fmt.Errorf("failed to generate test scaffold: %w", err)
			}

			fmt.Println("\n✅ Playwright test project initialized!")
			fmt.Println("\nNext steps:")
			fmt.Println("  1. cd", targetDir)
			fmt.Println("  2. go run . playwright run")
			fmt.Println("\nOr run with options:")
			fmt.Println("  go run . playwright run --workers=4 --retries=2 --verbose")

			return nil
		},
	}

	cmd.Flags().StringVar(&projectName, "name", "", "Project name (default: directory name)")
	cmd.Flags().StringVar(&workflow, "workflow", "bun", "Workflow mode: bun or node")

	return cmd
}
