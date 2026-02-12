package checkov

import (
	"encoding/json"
	"fmt"
	"os/exec"

	"github.com/intendcloud/intend/internal/scanners"
)

// Runner executes Checkov scans
type Runner struct {
	BinaryPath string
}

// NewRunner creates a new Checkov runner instance
// Returns error if Checkov is not installed
func NewRunner() (*Runner, error) {
	path, err := EnsureInstalled()
	if err != nil {
		return nil, err
	}
	return &Runner{BinaryPath: path}, nil
}

// ScanDirectory runs Checkov against a Terraform directory
func (r *Runner) ScanDirectory(dir string) (*scanners.CheckovResult, error) {
	cmd := exec.Command(r.BinaryPath,
		"-d", dir,
		"--output", "json",
		"--framework", "terraform",
		"--quiet",
		"--compact",
	)

	output, err := cmd.CombinedOutput()
	// Checkov returns non-zero exit code if findings exist
	// This is expected behavior, not an error
	if err != nil {
		// Check if it's a real error (not just findings)
		if len(output) == 0 {
			return nil, fmt.Errorf("checkov execution failed: %w\nOutput: %s", err, string(output))
		}
	}

	// Parse JSON output
	var result scanners.CheckovResult
	if err := json.Unmarshal(output, &result); err != nil {
		return nil, fmt.Errorf("failed to parse Checkov output: %w\nRaw output: %s", err, string(output))
	}

	return &result, nil
}

// GetSummary calculates summary statistics from Checkov results
func (r *Runner) GetSummary(result *scanners.CheckovResult) (passed, failed, skipped int) {
	passed = len(result.Results.PassedChecks)
	failed = len(result.Results.FailedChecks)
	skipped = len(result.Results.SkippedChecks)
	return
}
