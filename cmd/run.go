package cmd

import (
	"context"
	"fmt"
	"os"

	"github.com/spf13/cobra"

	"agentupgradetest/config"
	"agentupgradetest/test"
)

var (
	configFile     string
	skipEnroll     bool
	skipUpgrade    bool
	extractionTest bool
	// Build information - set by build process
	Version     = "1.0.0" // Set by build
	BuildNumber = "dev"   // Set by build
)

var RunCmd = &cobra.Command{
	Use:   "run",
	Short: "Run the agent upgrade disk space test",
	Long: `Run the complete agent upgrade disk space test.

By default, tests download failure (disk fills up so download fails/is slow).
Use --extraction-test to test extraction failure (download succeeds but extraction fails).

This command will:
1. Install and enroll an Elastic Agent (enrollment can be skipped with --skip-enroll)
2. Fill disk space to configured limits (strategy depends on test type)
3. Attempt an upgrade to trigger disk space issues (can be skipped with --skip-upgrade)  
4. Monitor error reporting and cleanup behavior

Test types:
  Default: Fill disk to very low space, download should fail/timeout
  --extraction-test: Download target artifact first, fill disk leaving just enough 
                     space for download but not extraction

Use --skip-upgrade to stop after filling disk space, allowing manual upgrade testing.
Use 'agentupgradetest cleanup' to free up disk space after manual testing.

⚠️  WARNING: This will fill up disk space! Only run in VMs or test environments.`,
	Example: `  # Run with default config.yaml (requires root)
  sudo agentupgradetest run

  # Run with custom config
  sudo agentupgradetest run --config my-config.yaml
  sudo agentupgradetest run -c production-test.yaml

  # Test extraction failure instead of download failure
  sudo agentupgradetest run --extraction-test
  sudo agentupgradetest run --extraction-test --config my-config.yaml

  # Skip enrollment (install agent only)
  sudo agentupgradetest run --skip-enroll
  sudo agentupgradetest run --skip-enroll --config my-config.yaml

  # Skip upgrade (fill disk then stop for manual testing)
  sudo agentupgradetest run --skip-upgrade
  sudo agentupgradetest run --skip-upgrade --config my-config.yaml

  # Combine multiple options
  sudo agentupgradetest run --extraction-test --skip-enroll --config test-config.yaml
  sudo agentupgradetest run --skip-upgrade --config /etc/agent-test/config.yaml`,
	PreRunE: func(cmd *cobra.Command, args []string) error {
		// Check if running as root/admin
		if os.Geteuid() != 0 {
			return fmt.Errorf("this command must be run as root/administrator (agent installation requires privileges)")
		}
		return nil
	},
	RunE: func(cmd *cobra.Command, args []string) error {
		// Print build information
		fmt.Printf("Elastic Agent Upgrade Test %s (build %s)\n", Version, BuildNumber)
		fmt.Println("==========================================")
		if extractionTest {
			fmt.Println("🧪 Testing: EXTRACTION FAILURE (download succeeds, extraction fails)")
		} else {
			fmt.Println("🧪 Testing: DOWNLOAD FAILURE (download fails/slow due to disk space)")
		}
		fmt.Println()

		// Load configuration
		cfg, err := config.LoadConfig(configFile)
		if err != nil {
			return fmt.Errorf("failed to load config: %v", err)
		}

		// Validate configuration
		if err := cfg.Validate(); err != nil {
			return fmt.Errorf("config validation failed: %v", err)
		}

		// Create and run test
		runner := test.NewRunner(cfg)
		runner.SetSkipEnrollment(skipEnroll)
		runner.SetSkipUpgrade(skipUpgrade)
		runner.SetExtractionTest(extractionTest)
		ctx := context.Background()

		return runner.Run(ctx)
	},
}

func init() {
	RunCmd.Flags().StringVarP(&configFile, "config", "c", "config.yaml", "path to configuration file")
	RunCmd.Flags().BoolVar(&skipEnroll, "skip-enroll", false, "skip Fleet enrollment step (install agent only)")
	RunCmd.Flags().BoolVar(&skipUpgrade, "skip-upgrade", false, "skip agent upgrade step (install, fill disk, then stop for manual upgrade)")
	RunCmd.Flags().BoolVar(&extractionTest, "extraction-test", false, "test extraction failure instead of download failure")
}
