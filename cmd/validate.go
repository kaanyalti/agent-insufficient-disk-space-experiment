package cmd

import (
	"fmt"

	"github.com/spf13/cobra"

	"agentupgradetest/config"
)

var ValidateCmd = &cobra.Command{
	Use:   "validate",
	Short: "Validate the configuration file",
	Long: `Validate the configuration file for syntax and required fields.

This command checks:
- YAML syntax is valid
- All required fields are present
- File paths exist
- Values are in valid ranges`,
	Example: `  # Validate default config.yaml
  agentupgradetest validate

  # Validate custom config file
  agentupgradetest validate --config my-config.yaml
  agentupgradetest validate -c production-test.yaml

  # Validate config in different directory
  agentupgradetest validate --config /etc/agent-test/config.yaml
  agentupgradetest validate -c ~/my-configs/test-config.yaml

  # Validate with absolute path
  agentupgradetest validate --config /absolute/path/to/config.yaml`,
	RunE: func(cmd *cobra.Command, args []string) error {
		configPath, _ := cmd.Flags().GetString("config")

		// Load configuration
		cfg, err := config.LoadConfig(configPath)
		if err != nil {
			return fmt.Errorf("failed to load config: %v", err)
		}

		// Validate configuration
		if err := cfg.Validate(); err != nil {
			return fmt.Errorf("config validation failed: %v", err)
		}

		fmt.Println("✅ Configuration is valid!")
		fmt.Printf("Initial agent artifact: %s\n", cfg.Agent.ArtifactPath)
		fmt.Printf("Upgrade artifact base URL: %s\n", cfg.Agent.ArtifactBaseURL)
		fmt.Printf("Target version: %s\n", cfg.Agent.TargetVersion)
		fmt.Printf("Fleet URL: %s\n", cfg.Fleet.URL)
		fmt.Printf("Work directory: %s\n", cfg.Test.WorkDir)
		fmt.Printf("Target free space: %d MB\n", cfg.Test.TargetFreeSpaceMB)

		return nil
	},
}

func init() {
	ValidateCmd.Flags().StringP("config", "c", "config.yaml", "path to configuration file")
}
