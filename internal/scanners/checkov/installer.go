package checkov

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
)

// EnsureInstalled checks if Checkov is available in the system
// Returns the path to the checkov binary if found
// Week 1: Manual installation required
// Week 2+: Will implement auto-download
func EnsureInstalled() (string, error) {
	// Check system PATH first
	if path, err := exec.LookPath("checkov"); err == nil {
		return path, nil
	}

	// Check cache directory
	homeDir, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("failed to get home directory: %w", err)
	}

	cachePath := filepath.Join(homeDir, ".intend", "tools", "checkov", "bin", "checkov")
	if _, err := os.Stat(cachePath); err == nil {
		return cachePath, nil
	}

	// Not found - return helpful error message
	return "", fmt.Errorf("checkov not found. Please install checkov:\n\n" +
		"  Option 1 (recommended): pip install checkov\n" +
		"  Option 2: brew install checkov (macOS)\n" +
		"  Option 3: pipx install checkov\n\n" +
		"After installation, verify with: checkov --version\n\n" +
		"For more information: https://www.checkov.io/")
}
