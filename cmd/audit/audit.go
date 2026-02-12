package audit

import (
	"fmt"
	"time"

	"github.com/intendcloud/intend/internal/audit"
	"github.com/intendcloud/intend/internal/compliance"
	"github.com/intendcloud/intend/internal/reporting"
	"github.com/intendcloud/intend/internal/scanners"
	"github.com/intendcloud/intend/internal/scanners/checkov"
	"github.com/spf13/cobra"
)

var (
	terraformDir string
	frameworks   []string
	outputFile   string
	outputFormat string
	provider     string
	region       string
	profile      string
)

// AuditCmd is the root command for audit functionality
var AuditCmd = &cobra.Command{
	Use:   "audit",
	Short: "Scan infrastructure for compliance violations",
	Long: `Scan Terraform code and live cloud environments for compliance 
violations against frameworks like CIS, SOC2, ISO 27001.

IntendCloud Audit correlates infrastructure-as-code findings with runtime
configuration to provide comprehensive compliance visibility.

Examples:
  # Scan Terraform code for CIS AWS compliance
  intend audit --terraform-dir ./infra --frameworks cis-aws

  # Scan with JSON output
  intend audit --terraform-dir ./infra --frameworks cis-aws --format json

  # Scan multiple frameworks
  intend audit --terraform-dir ./infra --frameworks cis-aws,soc2 --format html

Free tier: CIS AWS v3.0.0 (full framework)
Paid tiers: SOC2, ISO 27001, PCI-DSS, NIST 800-53, DORA
`,
	RunE: runAudit,
}

func init() {
	AuditCmd.Flags().StringVar(&terraformDir, "terraform-dir", "", "Path to Terraform code directory")
	AuditCmd.Flags().StringSliceVar(&frameworks, "frameworks", []string{"cis-aws"}, "Compliance frameworks to check (cis-aws, soc2, iso27001)")
	AuditCmd.Flags().StringVar(&outputFile, "output", "audit-report.json", "Output file path")
	AuditCmd.Flags().StringVar(&outputFormat, "format", "json", "Output format (json, html, pdf, csv)")
	AuditCmd.Flags().StringVar(&provider, "provider", "aws", "Cloud provider (aws, azure, gcp)")
	AuditCmd.Flags().StringVar(&region, "region", "", "Cloud region")
	AuditCmd.Flags().StringVar(&profile, "profile", "", "Cloud provider profile/credentials")

	// Mark terraform-dir as required for now
	AuditCmd.MarkFlagRequired("terraform-dir")
}

func runAudit(cmd *cobra.Command, args []string) error {
	fmt.Println("🔍 IntendCloud Audit")
	fmt.Println("=" + string(make([]byte, 50)) + "=\n")

	startTime := time.Now()
	scanID := fmt.Sprintf("audit-%s", time.Now().Format("20060102-150405"))

	// Display scan parameters
	fmt.Printf("Scan ID:        %s\n", scanID)
	fmt.Printf("Provider:       %s\n", provider)
	fmt.Printf("Frameworks:     %v\n", frameworks)
	fmt.Printf("Terraform Dir:  %s\n", terraformDir)
	fmt.Println()

	// Step 1: Scan Terraform code with Checkov
	var checkovResult *scanners.CheckovResult
	var checkovFindings int

	if terraformDir != "" {
		fmt.Println("📂 Scanning Terraform code with Checkov...")
		runner, err := checkov.NewRunner()
		if err != nil {
			return fmt.Errorf("Checkov not available: %w", err)
		}

		checkovResult, err = runner.ScanDirectory(terraformDir)
		if err != nil {
			return fmt.Errorf("Checkov scan failed: %w", err)
		}

		passed, failed, skipped := runner.GetSummary(checkovResult)
		checkovFindings = passed + failed + skipped

		fmt.Printf("   ✓ Scan complete: %d checks run\n", checkovFindings)
		fmt.Printf("   ✓ Passed: %d\n", passed)
		fmt.Printf("   ✗ Failed: %d\n", failed)
		fmt.Printf("   ⊘ Skipped: %d\n\n", skipped)
	}

	// Step 2: Load compliance database
	fmt.Println("📚 Loading compliance frameworks...")
	db, err := compliance.LoadDatabase()
	if err != nil {
		return fmt.Errorf("failed to load compliance database: %w", err)
	}
	fmt.Printf("   ✓ Loaded frameworks: %v\n\n", db.GetAllFrameworks())

	// Step 3: Correlate findings with compliance controls
	fmt.Println("📊 Analyzing compliance...")
	engine := compliance.NewEngine(db)
	correlationResult, err := engine.Correlate(checkovResult, nil, frameworks, provider)
	if err != nil {
		return fmt.Errorf("compliance correlation failed: %w", err)
	}

	fmt.Printf("   ✓ Mapped %d findings to compliance controls\n", len(correlationResult.Findings))
	for framework, score := range correlationResult.Scores {
		fmt.Printf("   ✓ %s: %.1f%% (%d/%d controls passing)\n",
			framework,
			score.Score,
			score.PassingControls,
			score.TotalControls)
	}
	fmt.Println()

	// Step 4: Generate output
	duration := time.Since(startTime)

	scanResult := &audit.ScanResult{
		ScanID:          scanID,
		Timestamp:       startTime,
		Provider:        provider,
		Region:          region,
		Frameworks:      frameworks,
		Findings:        correlationResult.Findings,
		FrameworkScores: correlationResult.Scores,
		OverallScore:    correlationResult.OverallScore,
		Duration:        duration,
	}

	// Output based on format
	switch outputFormat {
	case "json":
		if err := reporting.OutputJSON(scanResult, outputFile); err != nil {
			return fmt.Errorf("failed to write JSON report: %w", err)
		}
	default:
		return fmt.Errorf("output format %s not yet implemented (available: json)", outputFormat)
	}

	// Display summary
	fmt.Println("✅ Scan Complete!")
	fmt.Println("=" + string(make([]byte, 50)) + "=")
	fmt.Printf("Overall Score:  %.1f%%\n", scanResult.OverallScore)
	fmt.Printf("Duration:       %s\n", duration)
	fmt.Printf("Total Findings: %d\n", len(scanResult.Findings))
	fmt.Printf("Report:         %s\n", outputFile)
	fmt.Println()

	return nil
}
