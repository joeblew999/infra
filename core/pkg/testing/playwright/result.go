package playwright

import (
	"bytes"
	"fmt"
	"strings"
	"time"
)

// Result contains the complete test execution results with timing and artifacts.
type Result struct {
	// Execution summary
	Success  bool
	Duration time.Duration
	Error    error

	// Stage-by-stage breakdown
	Stages []StageResult

	// Captured output
	ServerLogs bytes.Buffer
	TestOutput bytes.Buffer

	// Artifacts collected during test execution
	Screenshots []string
	Videos      []string
	Traces      []string
}

// StageResult represents the result of a single workflow stage.
type StageResult struct {
	Name     string
	Duration time.Duration
	Error    error
	Skipped  bool
}

// String returns a formatted summary of the test results.
func (r *Result) String() string {
	var b strings.Builder

	if r.Success {
		fmt.Fprintf(&b, "✅ Playwright tests PASSED in %v\n", r.Duration)
	} else {
		fmt.Fprintf(&b, "❌ Playwright tests FAILED in %v\n", r.Duration)
		if r.Error != nil {
			fmt.Fprintf(&b, "   Error: %v\n", r.Error)
		}
	}

	fmt.Fprintf(&b, "\nStage breakdown:\n")
	for _, stage := range r.Stages {
		if stage.Skipped {
			fmt.Fprintf(&b, "  ⊘ %s (skipped)\n", stage.Name)
			continue
		}
		if stage.Error != nil {
			fmt.Fprintf(&b, "  ✗ %s: %v (%v)\n", stage.Name, stage.Error, stage.Duration)
		} else {
			fmt.Fprintf(&b, "  ✓ %s (%v)\n", stage.Name, stage.Duration)
		}
	}

	return b.String()
}

// addStage executes a workflow stage and records timing/errors.
func (r *Result) addStage(name string, fn func() error) error {
	start := time.Now()
	err := fn()
	duration := time.Since(start)

	r.Stages = append(r.Stages, StageResult{
		Name:     name,
		Duration: duration,
		Error:    err,
	})

	if err != nil {
		r.Error = fmt.Errorf("%s failed: %w", name, err)
		return err
	}

	return nil
}

// skipStage records a skipped stage.
func (r *Result) skipStage(name string) {
	r.Stages = append(r.Stages, StageResult{
		Name:    name,
		Skipped: true,
	})
}
