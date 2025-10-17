package playwright

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

// Run executes the complete Playwright test workflow with comprehensive error handling and progress tracking.
// Returns a Result with timing, logs, and stage breakdowns.
//
// Workflow stages:
// 1. Config validation
// 2. Workflow tool verification
// 3. Optional prepare hook
// 4. Auto-install dependencies (if enabled)
// 5. Smart browser installation (with caching)
// 6. Server startup (if configured)
// 7. Server readiness check
// 8. Playwright test execution
// 9. Server cleanup
func Run(ctx context.Context, cfg Config) (*Result, error) {
	result := &Result{
		Success: false,
		Stages:  make([]StageResult, 0),
	}

	overallStart := time.Now()
	defer func() {
		result.Duration = time.Since(overallStart)
	}()

	// Stage 1: Config validation
	if err := result.addStage("Config Validation", func() error {
		return cfg.Validate()
	}); err != nil {
		return result, err
	}

	// Stage 2: Verify workflow tools
	if err := result.addStage("Verify Workflow Tools", func() error {
		return VerifyWorkflow(cfg.Workflow)
	}); err != nil {
		return result, err
	}

	// Stage 3: Verify Playwright config
	if err := result.addStage("Verify Playwright Config", func() error {
		return VerifyPlaywrightConfig(cfg.SourceDir, cfg.Verbose, cfg.TestOut)
	}); err != nil {
		return result, err
	}

	// Stage 4: Run optional prepare hook
	if cfg.Prepare != nil {
		if err := result.addStage("Prepare Hook", func() error {
			return cfg.Prepare(ctx, cfg.SourceDir)
		}); err != nil {
			return result, err
		}
	} else {
		result.skipStage("Prepare Hook")
	}

	// Stage 5: Auto-install dependencies if enabled
	if cfg.AutoInstallDeps {
		if err := result.addStage("Install Dependencies", func() error {
			installed, err := InstallNodeModules(ctx, cfg.SourceDir, cfg.Workflow, cfg.Verbose, cfg.TestOut)
			if err != nil {
				return err
			}
			if installed && cfg.Verbose {
				fmt.Fprintf(os.Stderr, "[playwright] Dependencies installed successfully\n")
			}
			return nil
		}); err != nil {
			return result, err
		}
	} else {
		result.skipStage("Install Dependencies")
	}

	// Stage 6: Smart browser installation
	skipBrowserInstall := cfg.SkipBrowserInstall && !cfg.ForceReinstall
	if !skipBrowserInstall {
		if err := result.addStage("Install Browsers", func() error {
			return InstallPlaywright(
				ctx,
				cfg.SourceDir,
				cfg.Workflow,
				cfg.Browsers,
				cfg.SkipBrowserInstall,
				cfg.ForceReinstall,
				cfg.Verbose,
				cfg.TestOut,
			)
		}); err != nil {
			return result, err
		}
	} else {
		result.skipStage("Install Browsers")
	}

	// Stage 7: Start server if needed
	var srvCmd *exec.Cmd
	var serverCapture *CaptureOutput

	if !cfg.ServerConfig.SkipServer {
		if err := result.addStage("Start Server", func() error {
			// Set up output capture
			serverOut := cfg.ServerOut
			if serverOut == nil {
				serverOut = os.Stdout
			}
			serverCapture = NewCaptureOutput(serverOut)

			var err error
			srvCmd, err = StartServer(ctx, cfg.SourceDir, cfg.ServerConfig, serverCapture)
			if err != nil {
				return err
			}

			if cfg.Verbose {
				fmt.Fprintf(os.Stderr, "[playwright] Server started (PID %d)\n", srvCmd.Process.Pid)
			}

			return nil
		}); err != nil {
			return result, err
		}
	} else {
		result.skipStage("Start Server")
	}

	// Ensure server cleanup
	if srvCmd != nil {
		defer func() {
			if cfg.Verbose {
				fmt.Fprintf(os.Stderr, "[playwright] Stopping server...\n")
			}
			StopServer(srvCmd)

			// Capture server logs
			if serverCapture != nil {
				result.ServerLogs.WriteString(serverCapture.String())
			}
		}()
	}

	// Stage 8: Wait for server readiness
	if srvCmd != nil {
		if err := result.addStage("Wait for Server", func() error {
			return WaitForHTTP(cfg.BaseURL, cfg.ReadinessCheck, cfg.Verbose)
		}); err != nil {
			return result, err
		}
	} else if !cfg.ServerConfig.SkipServer {
		result.skipStage("Wait for Server")
	}

	// Stage 9: Run Playwright tests
	var testCapture *CaptureOutput
	if err := result.addStage("Run Tests", func() error {
		// Set up output capture
		testOut := cfg.TestOut
		if testOut == nil {
			testOut = os.Stdout
		}
		testCapture = NewCaptureOutput(testOut)

		return RunPlaywrightTests(ctx, cfg, testCapture)
	}); err != nil {
		// Capture test output even on failure
		if testCapture != nil {
			result.TestOutput.WriteString(testCapture.String())
		}
		return result, err
	}

	// Capture test output on success
	if testCapture != nil {
		result.TestOutput.WriteString(testCapture.String())
	}

	// Stage 10: Collect artifacts if enabled
	if cfg.CollectArtifacts {
		result.addStage("Collect Artifacts", func() error {
			return collectArtifacts(cfg.SourceDir, result)
		})
		// Don't fail if artifact collection fails, just warn
	}

	// Success!
	result.Success = true
	return result, nil
}

// collectArtifacts scans for Playwright artifacts and adds them to the result.
func collectArtifacts(sourceDir string, result *Result) error {
	// Playwright stores artifacts in test-results/ by default
	artifactsDir := filepath.Join(sourceDir, "test-results")

	if _, err := os.Stat(artifactsDir); os.IsNotExist(err) {
		// No artifacts directory, nothing to collect
		return nil
	}

	// Walk the artifacts directory
	err := filepath.Walk(artifactsDir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}

		if info.IsDir() {
			return nil
		}

		// Collect by file type
		ext := filepath.Ext(path)
		switch ext {
		case ".png", ".jpg", ".jpeg":
			result.Screenshots = append(result.Screenshots, path)
		case ".webm", ".mp4":
			result.Videos = append(result.Videos, path)
		case ".zip": // Playwright trace files
			// Check if it's a trace file
			if strings.Contains(info.Name(), "trace") {
				result.Traces = append(result.Traces, path)
			}
		}

		return nil
	})

	return err
}
