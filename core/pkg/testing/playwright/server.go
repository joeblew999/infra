package playwright

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"syscall"
	"time"
)

// StartServer starts the test server based on the configuration.
// Returns the running command or nil if SkipServer is true.
// Captures output to the provided writers and uses process groups to ensure cleanup.
func StartServer(ctx context.Context, sourceDir string, cfg ServerConfig, serverOut io.Writer) (*exec.Cmd, error) {
	if cfg.SkipServer {
		return nil, nil
	}

	env := os.Environ()

	// Add custom environment variables
	for k, v := range cfg.Env {
		env = append(env, fmt.Sprintf("%s=%s", k, v))
	}

	var cmd *exec.Cmd

	// Use custom command if provided
	if len(cfg.Command) > 0 {
		cmd = exec.CommandContext(ctx, cfg.Command[0], cfg.Command[1:]...)
	} else if cfg.Binary != "" {
		// Use binary (absolute or relative to sourceDir)
		binaryPath := cfg.Binary
		if !filepath.IsAbs(binaryPath) {
			binaryPath = filepath.Join(sourceDir, binaryPath)
		}
		if _, err := os.Stat(binaryPath); err == nil {
			cmd = exec.CommandContext(ctx, binaryPath)
		} else {
			return nil, err
		}
	} else {
		// Default: run with "go run ."
		cmd = exec.CommandContext(ctx, "go", "run", ".")
		env = append(env, "GOWORK=off")
	}

	cmd.Dir = sourceDir
	cmd.Env = env

	// Set up output capture
	if serverOut == nil {
		serverOut = os.Stdout
	}
	cmd.Stdout = serverOut
	cmd.Stderr = serverOut

	// Set up process group for reliable cleanup
	setupProcessGroup(cmd)

	if err := cmd.Start(); err != nil {
		return nil, err
	}

	return cmd, nil
}

// setupProcessGroup configures the command to run in its own process group.
// This ensures all child processes are killed when the parent is stopped.
func setupProcessGroup(cmd *exec.Cmd) {
	// Only Unix systems (macOS, Linux) support process groups this way
	// For Windows, process cleanup is less reliable
	if runtime.GOOS != "windows" {
		cmd.SysProcAttr = &syscall.SysProcAttr{
			Setpgid: true,
		}
	}
}

// StopServer gracefully stops the server process and all its children.
// Sends SIGINT to the process group, waits, then kills if still running.
func StopServer(cmd *exec.Cmd) {
	if cmd == nil || cmd.Process == nil {
		return
	}

	// Send interrupt signal to process group
	if runtime.GOOS == "windows" {
		// Windows: send CTRL_BREAK_EVENT to process group
		_ = cmd.Process.Signal(os.Interrupt)
	} else {
		// Unix: send SIGINT to negative PID (process group)
		pgid := cmd.Process.Pid
		_ = syscall.Kill(-pgid, syscall.SIGINT)
	}

	// Wait for graceful shutdown
	done := make(chan struct{})
	go func() {
		_ = cmd.Wait()
		close(done)
	}()

	select {
	case <-done:
		// Graceful shutdown succeeded
	case <-time.After(5 * time.Second):
		// Force kill process group after timeout
		if runtime.GOOS == "windows" {
			_ = cmd.Process.Kill()
		} else {
			pgid := cmd.Process.Pid
			_ = syscall.Kill(-pgid, syscall.SIGKILL)
		}
		_ = cmd.Wait()
	}
}

// WaitForHTTP polls the given URL using the provided ReadinessConfig.
// Returns nil when the server is ready, error on timeout.
// Supports exponential backoff and detailed error detection.
func WaitForHTTP(baseURL string, cfg ReadinessConfig, verbose bool) error {
	// Build full URL
	u, err := url.Parse(baseURL)
	if err != nil {
		return fmt.Errorf("invalid base URL: %w", err)
	}

	u.Path = cfg.Path
	checkURL := u.String()

	if verbose {
		fmt.Fprintf(os.Stderr, "[playwright] Waiting for %s %s\n", cfg.Method, checkURL)
	}

	deadline := time.Now().Add(cfg.Timeout)
	interval := cfg.Interval
	client := &http.Client{Timeout: 2 * time.Second}

	attempt := 0
	for time.Now().Before(deadline) {
		attempt++

		// Create request
		req, err := http.NewRequest(cfg.Method, checkURL, nil)
		if err != nil {
			return fmt.Errorf("invalid request: %w", err)
		}

		// Perform check
		resp, err := client.Do(req)
		if err == nil {
			resp.Body.Close()

			// Check if status code is in success list
			for _, code := range cfg.SuccessCodes {
				if resp.StatusCode == code {
					if verbose {
						fmt.Fprintf(os.Stderr, "[playwright] Server ready (status %d after %d attempts)\n",
							resp.StatusCode, attempt)
					}
					return nil
				}
			}

			// Got response but wrong status code
			if verbose {
				fmt.Fprintf(os.Stderr, "[playwright] Attempt %d: status %d (want %v)\n",
					attempt, resp.StatusCode, cfg.SuccessCodes)
			}
		} else {
			// Detailed error detection
			if verbose {
				errorType := detectHTTPError(err)
				fmt.Fprintf(os.Stderr, "[playwright] Attempt %d: %s\n", attempt, errorType)
			}
		}

		// Sleep before next attempt
		time.Sleep(interval)

		// Use exponential backoff if enabled
		if cfg.UseBackoff && interval < 5*time.Second {
			interval = time.Duration(float64(interval) * 1.5)
			if interval > 5*time.Second {
				interval = 5 * time.Second
			}
		}
	}

	return fmt.Errorf("timeout waiting for %s (tried for %v)", checkURL, cfg.Timeout)
}

// detectHTTPError categorizes HTTP errors for better debugging.
func detectHTTPError(err error) string {
	if err == nil {
		return "no error"
	}

	// Check for specific error types
	if netErr, ok := err.(net.Error); ok {
		if netErr.Timeout() {
			return "timeout"
		}
	}

	// Check error message for common patterns
	errMsg := err.Error()
	switch {
	case contains(errMsg, "connection refused"):
		return "connection refused (server not started yet)"
	case contains(errMsg, "connection reset"):
		return "connection reset (server crashed or restarting)"
	case contains(errMsg, "no such host"):
		return "DNS lookup failed"
	case contains(errMsg, "network is unreachable"):
		return "network unreachable"
	case contains(errMsg, "too many open files"):
		return "resource exhaustion (too many open files)"
	default:
		return fmt.Sprintf("error: %v", err)
	}
}

// contains checks if a string contains a substring (case-insensitive helper).
func contains(s, substr string) bool {
	return len(s) >= len(substr) && findSubstring(s, substr)
}

func findSubstring(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}

// CaptureOutput wraps an io.Writer to capture output to a buffer while also writing through.
type CaptureOutput struct {
	buffer *bytes.Buffer
	writer io.Writer
}

// NewCaptureOutput creates a new output capturer.
func NewCaptureOutput(w io.Writer) *CaptureOutput {
	return &CaptureOutput{
		buffer: &bytes.Buffer{},
		writer: w,
	}
}

// Write implements io.Writer, capturing to buffer and writing through to underlying writer.
func (c *CaptureOutput) Write(p []byte) (n int, err error) {
	// Write to buffer
	c.buffer.Write(p)

	// Write through to underlying writer if provided
	if c.writer != nil {
		return c.writer.Write(p)
	}

	return len(p), nil
}

// String returns the captured output as a string.
func (c *CaptureOutput) String() string {
	return c.buffer.String()
}

// Bytes returns the captured output as bytes.
func (c *CaptureOutput) Bytes() []byte {
	return c.buffer.Bytes()
}
