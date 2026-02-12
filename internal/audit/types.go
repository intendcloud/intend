package audit

import "time"

// ScanResult represents the complete output of an audit scan
type ScanResult struct {
	ScanID          string                    `json:"scan_id"`
	Timestamp       time.Time                 `json:"timestamp"`
	Provider        string                    `json:"provider"`
	Region          string                    `json:"region"`
	Frameworks      []string                  `json:"frameworks"`
	Findings        []UnifiedFinding          `json:"findings"`
	FrameworkScores map[string]FrameworkScore `json:"framework_scores"`
	OverallScore    float64                   `json:"overall_score"`
	Duration        time.Duration             `json:"duration"`
}

// UnifiedFinding represents a single compliance violation or pass
type UnifiedFinding struct {
	ControlID    string `json:"control_id"`
	ControlName  string `json:"control_name"`
	Framework    string `json:"framework"`
	Severity     string `json:"severity"`
	Status       string `json:"status"` // passing, code_failing, env_failing, drift
	ResourceType string `json:"resource_type"`
	ResourceName string `json:"resource_name"`
	FilePath     string `json:"file_path,omitempty"`
	LineNumber   int    `json:"line_number,omitempty"`
	Description  string `json:"description,omitempty"`
}

// FrameworkScore represents compliance score for a specific framework
type FrameworkScore struct {
	Framework       string  `json:"framework"`
	Score           float64 `json:"score"`
	TotalControls   int     `json:"total_controls"`
	PassingControls int     `json:"passing_controls"`
	FailingControls int     `json:"failing_controls"`
}
