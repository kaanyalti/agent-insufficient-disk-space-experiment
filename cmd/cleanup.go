package cmd

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/spf13/cobra"

	"agentupgradetest/config"
)

var CleanupCmd = &cobra.Command{
	Use:   "cleanup",
	Short: "Clean up disk fill files from previous test runs",
	Long: `Clean up disk fill files created during test runs.

This command will:
1. Find and remove all fill files created by the test
2. Report the amount of space freed
3. Leave the agent installation intact

This is useful when you used --skip-upgrade and want to free up disk space
after manually testing the upgrade through Fleet UI.`,
	Example: `  # Clean up with default config.yaml
  agentupgradetest cleanup

  # Clean up with custom config
  agentupgradetest cleanup --config my-config.yaml
  agentupgradetest cleanup -c production-test.yaml

  # Clean up config in different directory
  agentupgradetest cleanup --config /etc/agent-test/config.yaml
  agentupgradetest cleanup -c ~/my-configs/test-config.yaml

  # Clean up after manual testing
  agentupgradetest cleanup --config test-config.yaml

  # Clean up with absolute path
  agentupgradetest cleanup --config /absolute/path/to/config.yaml`,
	RunE: func(cmd *cobra.Command, args []string) error {
		// Load configuration to get work directory
		cfg, err := config.LoadConfig(configFile)
		if err != nil {
			return fmt.Errorf("failed to load config: %v", err)
		}

		return cleanupFillFiles(cfg.Test.WorkDir)
	},
}

func cleanupFillFiles(workDir string) error {
	fmt.Println("=== Cleaning up disk fill files ===")

	if _, err := os.Stat(workDir); os.IsNotExist(err) {
		fmt.Println("No work directory found - nothing to clean up")
		return nil
	}

	var totalSizeFreed int64
	var filesRemoved int
	filesToRemove := make(map[string]bool)

	// First, try to read from the saved fill files list
	listFile := filepath.Join(workDir, "fill_files_list.txt")
	if data, err := os.ReadFile(listFile); err == nil {
		lines := strings.Split(string(data), "\n")
		for _, line := range lines {
			line = strings.TrimSpace(line)
			if line != "" {
				filesToRemove[line] = true
			}
		}
		fmt.Printf("Found %d files in saved list\n", len(filesToRemove))
	}

	// Also scan directory for any fill files that might not be in the list
	err := filepath.Walk(workDir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}

		// Skip directories
		if info.IsDir() {
			return nil
		}

		// Look for fill files (they have "fill" in the name and .tmp extension)
		if (strings.Contains(info.Name(), "fill") && strings.HasSuffix(info.Name(), ".tmp")) ||
			strings.HasPrefix(info.Name(), "fillfile_") {
			filesToRemove[path] = true
		}

		return nil
	})

	if err != nil {
		return fmt.Errorf("failed to walk directory: %v", err)
	}

	// Remove all identified fill files
	for filePath := range filesToRemove {
		if info, err := os.Stat(filePath); err == nil {
			fmt.Printf("Removing fill file: %s (%.2f MB)\n",
				filepath.Base(filePath),
				float64(info.Size())/(1024*1024))

			if err := os.Remove(filePath); err != nil {
				fmt.Printf("Warning: Failed to remove %s: %v\n", filePath, err)
			} else {
				totalSizeFreed += info.Size()
				filesRemoved++
			}
		}
	}

	// Remove the list file itself
	if _, err := os.Stat(listFile); err == nil {
		os.Remove(listFile)
	}

	if filesRemoved == 0 {
		fmt.Println("No fill files found to clean up")
	} else {
		fmt.Printf("\n✓ Cleanup completed:\n")
		fmt.Printf("  Files removed: %d\n", filesRemoved)
		fmt.Printf("  Space freed: %.2f MB\n", float64(totalSizeFreed)/(1024*1024))
	}

	return nil
}

func init() {
	CleanupCmd.Flags().StringVarP(&configFile, "config", "c", "config.yaml", "path to configuration file")
}
