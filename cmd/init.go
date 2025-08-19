package cmd

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"

	"agentupgradetest/config"
)

var InitCmd = &cobra.Command{
	Use:   "init",
	Short: "Initialize a new configuration file",
	Long: `Create a new configuration file with example values.

This command creates a config.yaml file with commented examples 
for all configuration options. You can then edit this file 
with your actual values.`,
	Example: `  # Create default config.yaml
  agentupgradetest init

  # Create config with custom name
  agentupgradetest init --output my-config.yaml
  agentupgradetest init -o production-test.yaml

  # Overwrite existing file
  agentupgradetest init --force
  agentupgradetest init -f -o dev-environment.yaml

  # Create config in different directory
  agentupgradetest init --output /etc/agent-test/config.yaml
  agentupgradetest init -o ~/my-configs/test-config.yaml

  # -------------------------------------------------------
  # Default example config YAML (created by this command):
  # -------------------------------------------------------
  agent:
    artifact_path: "/path/to/elastic-agent-8.15.0-linux-x86_64.tar.gz"
    artifact_base_url: "https://artifacts.elastic.co/downloads"
    target_version: "9.0.4"

  fleet:
    url: "https://your-fleet-server:8220"
    enrollment_token: "your-enrollment-token-here"

  test:
    work_dir: "/tmp/agent-upgrade-test"
    target_free_space_mb: 200
    fill_chunk_size_mb: 10
    agent_start_timeout_seconds: 120`,
	RunE: func(cmd *cobra.Command, args []string) error {
		configPath, _ := cmd.Flags().GetString("output")
		force, _ := cmd.Flags().GetBool("force")

		// Check if file exists
		if _, err := os.Stat(configPath); err == nil && !force {
			return fmt.Errorf("config file %s already exists (use --force to overwrite)", configPath)
		}

		// Write example config
		exampleConfig := config.GetExampleConfig()
		if err := os.WriteFile(configPath, []byte(exampleConfig), 0644); err != nil {
			return fmt.Errorf("failed to write config file: %v", err)
		}

		fmt.Printf("✅ Created example configuration file: %s\n", configPath)
		fmt.Println()
		fmt.Println("Next steps:")
		fmt.Println("1. Edit the config.yaml file with your actual values")
		fmt.Println("2. Validate the config: agentupgradetest validate")
		fmt.Println("3. Run the test: sudo agentupgradetest run")

		return nil
	},
}

func init() {
	InitCmd.Flags().StringP("output", "o", "config.yaml", "output file path")
	InitCmd.Flags().BoolP("force", "f", false, "overwrite existing file")
}
