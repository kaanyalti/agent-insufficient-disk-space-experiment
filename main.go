package main

import (
	"fmt"
	"os"
	"strings"

	"github.com/spf13/cobra"

	"agentupgradetest/cmd"
)

var rootCmd = &cobra.Command{
	Use:   "agentupgradetest",
	Short: "Elastic Agent Upgrade Disk Space Test",
	Long: `A testing tool that validates disk space error handling during Elastic Agent upgrades.

This tool helps test the requirements from issue #5235:
- Reports disk space errors to Fleet
- Cleans up partial files on failure
- Prevents upgrade from proceeding when disk is full

⚠️  WARNING: This tool fills up disk space and should only be run in VMs or test environments!`,
	Version: fmt.Sprintf("%s (build %s)", cmd.Version, cmd.BuildNumber),
}

func main() {
	// Add commands
	rootCmd.AddCommand(cmd.InitCmd)
	rootCmd.AddCommand(cmd.ValidateCmd)
	rootCmd.AddCommand(cmd.RunCmd)
	rootCmd.AddCommand(cmd.CleanupCmd)

	// Dynamically build examples from subcommands to avoid repetition
	rootCmd.Example = buildRootExamples(rootCmd)

	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
}

// buildRootExamples aggregates Example strings from all direct subcommands.
// Each subcommand's examples are prefixed with the command name for clarity.
func buildRootExamples(root *cobra.Command) string {
	var examples []string
	for _, c := range root.Commands() {
		ex := strings.TrimSpace(c.Example)
		if ex == "" || c.Hidden {
			continue
		}
		examples = append(examples, fmt.Sprintf("%s:\n%s", c.Use, indent(ex, "  ")))
	}
	return strings.Join(examples, "\n\n")
}

// indent prefixes each line of the input string with the given prefix.
func indent(s, prefix string) string {
	lines := strings.Split(s, "\n")
	for i, l := range lines {
		lines[i] = prefix + l
	}
	return strings.Join(lines, "\n")
}
