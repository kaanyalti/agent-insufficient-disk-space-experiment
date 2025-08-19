package config

import (
	"fmt"
	"os"

	"gopkg.in/yaml.v3"
)

// Config represents the YAML configuration structure
type Config struct {
	Agent struct {
		ArtifactPath    string `yaml:"artifact_path"`     // Local path to initial agent version for installation
		ArtifactBaseURL string `yaml:"artifact_base_url"` // Base URL for downloading upgrade target
		TargetVersion   string `yaml:"target_version"`    // Version to upgrade to
	} `yaml:"agent"`
	Fleet struct {
		URL             string `yaml:"url"`
		EnrollmentToken string `yaml:"enrollment_token"`
	} `yaml:"fleet"`
	Test struct {
		WorkDir                  string `yaml:"work_dir"`
		TargetFreeSpaceMB        int    `yaml:"target_free_space_mb"`
		FillChunkSizeMB          int    `yaml:"fill_chunk_size_mb"`
		AgentStartTimeoutSeconds int    `yaml:"agent_start_timeout_seconds"`
	} `yaml:"test"`
}

// LoadConfig loads and parses the YAML configuration file
func LoadConfig(configPath string) (*Config, error) {
	data, err := os.ReadFile(configPath)
	if err != nil {
		return nil, fmt.Errorf("failed to read config file: %v", err)
	}

	var config Config
	if err := yaml.Unmarshal(data, &config); err != nil {
		return nil, fmt.Errorf("failed to parse YAML config: %v", err)
	}

	return &config, nil
}

// Validate validates the configuration and sets defaults for optional values
func (c *Config) Validate() error {
	if c.Agent.ArtifactPath == "" {
		return fmt.Errorf("agent.artifact_path is required (local path to initial agent version)")
	}
	if c.Agent.ArtifactBaseURL == "" {
		return fmt.Errorf("agent.artifact_base_url is required (base URL for upgrade target)")
	}
	if c.Agent.TargetVersion == "" {
		return fmt.Errorf("agent.target_version is required")
	}
	if c.Fleet.URL == "" {
		return fmt.Errorf("fleet.url is required")
	}
	if c.Fleet.EnrollmentToken == "" {
		return fmt.Errorf("fleet.enrollment_token is required")
	}
	if c.Test.WorkDir == "" {
		return fmt.Errorf("test.work_dir is required")
	}

	// Check if artifact file exists
	if _, err := os.Stat(c.Agent.ArtifactPath); err != nil {
		return fmt.Errorf("agent artifact not found: %v", err)
	}

	// Set defaults for optional values
	if c.Test.TargetFreeSpaceMB <= 0 {
		c.Test.TargetFreeSpaceMB = 200
	}
	if c.Test.FillChunkSizeMB <= 0 {
		c.Test.FillChunkSizeMB = 10
	}
	if c.Test.AgentStartTimeoutSeconds <= 0 {
		c.Test.AgentStartTimeoutSeconds = 120
	}

	return nil
}

// GetExampleConfig returns an example configuration string
func GetExampleConfig() string {
	return `# Elastic Agent Upgrade Disk Space Test Configuration

# Agent artifact settings  
agent:
  # Local path to the initial agent artifact file for installation (.tar.gz or .zip)
  artifact_path: "/path/to/elastic-agent-8.15.0-linux-x86_64.tar.gz"
  
  # Base URL for downloading upgrade target artifacts 
  # The test will append the appropriate artifact filename based on OS/architecture
  artifact_base_url: "https://artifacts.elastic.co/downloads"
  
  # Target version to upgrade to
  target_version: "9.0.4"

# Fleet enrollment settings
fleet:
  # Fleet server URL
  url: "https://your-fleet-server:8220"
  
  # Enrollment token from Fleet
  enrollment_token: "your-enrollment-token-here"

# Test settings
test:
  # Working directory for test files (will be created if it doesn't exist)
  work_dir: "/tmp/agent-upgrade-test"
  
  # Target free space to leave on disk (in MB) - default 200MB  
  target_free_space_mb: 200
  
  # Chunk size for filling disk space (in MB) - default 10MB
  fill_chunk_size_mb: 10
  
  # Timeout for waiting for agent to start (in seconds) - default 120
  agent_start_timeout_seconds: 120`
}
