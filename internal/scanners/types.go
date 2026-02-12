package scanners

// CheckovResult represents the output from Checkov scanner
type CheckovResult struct {
	CheckType string                `json:"check_type"`
	Results   CheckovResultsSection `json:"results"`
}

// CheckovResultsSection contains the passed and failed checks
type CheckovResultsSection struct {
	PassedChecks  []CheckovFinding `json:"passed_checks"`
	FailedChecks  []CheckovFinding `json:"failed_checks"`
	SkippedChecks []CheckovFinding `json:"skipped_checks"`
}

// CheckovSummary provides aggregate statistics from Checkov scan
type CheckovSummary struct {
	Passed  int `json:"passed"`
	Failed  int `json:"failed"`
	Skipped int `json:"skipped"`
}

// CheckovFinding represents a single check result from Checkov
type CheckovFinding struct {
	CheckID      string             `json:"check_id"`
	CheckName    string             `json:"check_name"`
	ResourceType string             `json:"resource"`
	FilePath     string             `json:"file_path"`
	LineRange    []int              `json:"file_line_range"`
	CheckResult  CheckovCheckResult `json:"check_result"`
	CheckClass   string             `json:"check_class"`
	Guideline    string             `json:"guideline"`
}

// CheckovCheckResult represents the detailed check result
type CheckovCheckResult struct {
	Result        string   `json:"result"`
	EvaluatedKeys []string `json:"evaluated_keys"`
}

// ProwlerResult represents the output from Prowler scanner
type ProwlerResult struct {
	Findings []ProwlerFinding `json:"findings"`
}

// ProwlerFinding represents a single check result from Prowler
type ProwlerFinding struct {
	CheckID        string `json:"CheckID"`
	CheckTitle     string `json:"CheckTitle"`
	ServiceName    string `json:"ServiceName"`
	Severity       string `json:"Severity"`
	ResourceID     string `json:"ResourceId"`
	Status         string `json:"Status"` // PASS, FAIL
	StatusExtended string `json:"StatusExtended"`
	Region         string `json:"Region"`
}
