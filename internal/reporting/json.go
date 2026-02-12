package reporting

import (
	"encoding/json"
	"fmt"
	"os"

	"github.com/intendcloud/intend/internal/audit"
)

// OutputJSON writes the scan result to a JSON file
func OutputJSON(result *audit.ScanResult, outputFile string) error {
	data, err := json.MarshalIndent(result, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal JSON: %w", err)
	}

	if err := os.WriteFile(outputFile, data, 0644); err != nil {
		return fmt.Errorf("failed to write output file: %w", err)
	}

	return nil
}

// OutputJSONToStdout writes the scan result to stdout
func OutputJSONToStdout(result *audit.ScanResult) error {
	data, err := json.MarshalIndent(result, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal JSON: %w", err)
	}

	fmt.Println(string(data))
	return nil
}
