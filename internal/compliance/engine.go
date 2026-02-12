package compliance

import (
	"fmt"

	"github.com/intendcloud/intend/internal/audit"
	"github.com/intendcloud/intend/internal/scanners"
)

// Engine correlates scanner findings with compliance controls
type Engine struct {
	db *Database
}

// NewEngine creates a new compliance correlation engine
func NewEngine(db *Database) *Engine {
	return &Engine{db: db}
}

// CorrelationResult holds the correlated compliance findings
type CorrelationResult struct {
	Findings     []audit.UnifiedFinding
	Scores       map[string]audit.FrameworkScore
	OverallScore float64
}

// Correlate maps Checkov findings to compliance controls
func (e *Engine) Correlate(
	checkovResult *scanners.CheckovResult,
	prowlerResult *scanners.ProwlerResult,
	frameworks []string,
	provider string,
) (*CorrelationResult, error) {

	result := &CorrelationResult{
		Findings: []audit.UnifiedFinding{},
		Scores:   make(map[string]audit.FrameworkScore),
	}

	// Process each requested framework
	for _, framework := range frameworks {
		frameworkMapping, err := e.db.GetFramework(framework)
		if err != nil {
			return nil, fmt.Errorf("failed to load framework %s: %w", framework, err)
		}

		// Track controls for scoring
		controlStatus := make(map[string]bool) // controlID -> passing

		// Process Checkov findings
		if checkovResult != nil {
			// Process failed checks
			for _, finding := range checkovResult.Results.FailedChecks {
				control, err := e.db.FindControlByCheckID(framework, provider, finding.CheckID)
				if err != nil {
					// Check not mapped to this framework - skip
					continue
				}

				// Mark control as failing
				controlStatus[control.ID] = false

				// Create unified finding
				unifiedFinding := audit.UnifiedFinding{
					ControlID:    control.ID,
					ControlName:  control.Name,
					Framework:    framework,
					Severity:     control.Severity,
					Status:       "code_failing",
					ResourceType: finding.ResourceType,
					ResourceName: "", // Checkov doesn't always provide this
					FilePath:     finding.FilePath,
					LineNumber:   0,
					Description:  finding.CheckName,
				}

				if len(finding.LineRange) > 0 {
					unifiedFinding.LineNumber = finding.LineRange[0]
				}

				result.Findings = append(result.Findings, unifiedFinding)
			}

			// Process passed checks
			for _, finding := range checkovResult.Results.PassedChecks {
				control, err := e.db.FindControlByCheckID(framework, provider, finding.CheckID)
				if err != nil {
					// Check not mapped to this framework - skip
					continue
				}

				// Mark control as passing (if not already marked as failing)
				if _, exists := controlStatus[control.ID]; !exists {
					controlStatus[control.ID] = true
				}
			}
		}

		// TODO: Process Prowler findings (Week 2)

		// Calculate framework score
		totalControls := len(frameworkMapping.Controls)
		passingControls := 0
		failingControls := 0

		for _, passing := range controlStatus {
			if passing {
				passingControls++
			} else {
				failingControls++
			}
		}

		score := 0.0
		if totalControls > 0 {
			score = (float64(passingControls) / float64(totalControls)) * 100.0
		}

		result.Scores[framework] = audit.FrameworkScore{
			Framework:       framework,
			Score:           score,
			TotalControls:   totalControls,
			PassingControls: passingControls,
			FailingControls: failingControls,
		}
	}

	// Calculate overall score (average of all framework scores)
	if len(result.Scores) > 0 {
		totalScore := 0.0
		for _, score := range result.Scores {
			totalScore += score.Score
		}
		result.OverallScore = totalScore / float64(len(result.Scores))
	}

	return result, nil
}
