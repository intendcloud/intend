package cmd

import (
	"fmt"
	"os"

	"github.com/intendcloud/intend/cmd/audit"
	"github.com/spf13/cobra"
)

var (
	// Global flags
	verbose bool
	noColor bool

	// Version information (set by goreleaser)
	Version = "dev"
	Commit  = "none"
	Date    = "unknown"
)

// rootCmd represents the base command when called without any subcommands
var rootCmd = &cobra.Command{
	Use:   "intend",
	Short: "Free compliance scanning for cloud infrastructure",
	Long: `IntendCloud Audit - Scan Terraform/IaC and live cloud environments 
for compliance violations against CIS benchmarks.

FREE TIER INCLUDES:
  • CIS AWS Foundations Benchmark v3.0.0 (120 controls)
  • CIS Azure Foundations Benchmark v2.0.0 (coming soon)
  • CIS GCP Foundations Benchmark v2.0.0 (coming soon)
  • Terraform/IaC scanning (Checkov integration)
  • AWS runtime scanning (Prowler integration - coming soon)
  • JSON, HTML, CSV report output

ENTERPRISE PLATFORM:
For SOC2, ISO 27001, PCI-DSS, NIST 800-53, DORA frameworks and 
production-ready infrastructure deployment:
  Visit: https://intendcloud.com

Examples:
  intend audit --terraform-dir ./infra --frameworks cis-aws
  intend audit --terraform-dir ./infra --frameworks cis-aws --format html
  intend --version`,
	Version: fmt.Sprintf("%s (commit: %s, built: %s)", Version, Commit, Date),
}

func init() {
	rootCmd.PersistentFlags().BoolVarP(&verbose, "verbose", "v", false, "enable verbose output")
	rootCmd.PersistentFlags().BoolVar(&noColor, "no-color", false, "disable colored output")

	// Add audit subcommand
	rootCmd.AddCommand(audit.AuditCmd)
}

// Execute adds all child commands to the root command and sets flags appropriately.
func Execute() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
