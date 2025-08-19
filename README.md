# Elastic Agent Upgrade Disk Space Test

This experiment tests whether the Elastic Agent properly reports disk space errors during upgrade operations, as described in [issue #5235](https://github.com/elastic/elastic-agent/issues/5235).

**Note**: This tool was built using AI tools for experimentation purposes. Code quality was not a primary concern as this is intended for testing and validation rather than production use.

## Purpose

The test validates that when an agent upgrade fails due to insufficient disk space:
1. The error is properly reported to Fleet
2. Partial files are cleaned up
3. The upgrade is prevented from proceeding

## What the Test Does

1. **Installs and enrolls** an Elastic Agent with provided credentials
2. **Fills disk space** to leave approximately 200MB free (configurable)
3. **Attempts an upgrade** to trigger disk space issues during download/extraction
4. **Monitors the results** including agent status, upgrade details, and error reporting

## Prerequisites

- Go 1.21+
- An Elastic Agent artifact (`.tar.gz` or `.zip`)
- Fleet enrollment token and URL
- Target version for upgrade
- Root/Administrator privileges (for agent installation)
- VM or test environment (will fill disk space!)

## ⚠️ WARNING

**This test fills up disk space and should only be run in VMs or test environments!**

## Installation

```bash
# Clone or download the experiment
# Navigate to the directory
cd agentUpgradeTest

# Install dependencies and build the tool
make deps
make build

# The binary will be created in the bin/ directory
```

## Quick Start

```bash
# 1. Create example configuration
./bin/agentupgradetest init

# 2. Edit config.yaml with your values
editor config.yaml

# 3. Validate configuration
./bin/agentupgradetest validate

# 4. Run the test (requires root)
sudo ./bin/agentupgradetest run
```

## CLI Commands

The tool provides a Cobra-based CLI with the following commands:

### `init` - Create Configuration

```bash
# Create example config.yaml
./bin/agentupgradetest init

# Create config with custom name
./bin/agentupgradetest init --output my-config.yaml

# Overwrite existing file
./bin/agentupgradetest init --force
```

### `validate` - Validate Configuration

```bash
# Validate default config.yaml
./bin/agentupgradetest validate

# Validate custom config file
./bin/agentupgradetest validate --config my-config.yaml
```

### `run` - Execute Test

```bash
# Run test with default config.yaml (requires root)
sudo ./bin/agentupgradetest run

# Run with custom config
sudo ./bin/agentupgradetest run --config my-config.yaml
```

### Global Options

- `--help` - Show help for any command
- `--version` - Show version information

## Configuration

The test uses a YAML configuration file. Create one using `agentupgradetest init`:

### config.yaml Example

```yaml
# Agent artifact settings
agent:
  # Path to the elastic agent artifact file (.tar.gz or .zip)
  artifact_path: "/path/to/elastic-agent-8.15.0-linux-x86_64.tar.gz"
  
  # Target version to upgrade to
  target_version: "8.16.0"

# Fleet enrollment settings
fleet:
  # Fleet server URL
  url: "https://your-fleet-server:8220"
  
  # Enrollment token from Fleet
  enrollment_token: "your-enrollment-token-here"

# Test settings
test:
  # Working directory for test files
  work_dir: "/tmp/agent-upgrade-test"
  
  # Target free space to leave on disk (in MB)
  target_free_space_mb: 200
  
  # Chunk size for filling disk space (in MB)
  fill_chunk_size_mb: 10
  
  # Timeout for waiting for agent to start (in seconds)
  agent_start_timeout_seconds: 120
```

### Required Configuration

**Required fields:**
- `agent.artifact_path` - Path to agent artifact file
- `agent.target_version` - Version to upgrade to
- `fleet.url` - Fleet server URL
- `fleet.enrollment_token` - Fleet enrollment token
- `test.work_dir` - Working directory for test files

**Optional fields** (have defaults):
- `test.target_free_space_mb` - Defaults to 200MB
- `test.fill_chunk_size_mb` - Defaults to 10MB
- `test.agent_start_timeout_seconds` - Defaults to 120 seconds

## Usage Examples

### Basic Workflow

```bash
# 1. Create and edit config
./bin/agentupgradetest init
editor config.yaml

# 2. Test config before running
./bin/agentupgradetest validate

# 3. Run the test
sudo ./bin/agentupgradetest run
```

### Custom Configuration

```bash
# Create config with custom settings
./bin/agentupgradetest init --output test-config.yaml

# Edit the file...
editor test-config.yaml

# Run with custom config
sudo ./bin/agentupgradetest run --config test-config.yaml
```

### Development/Testing

```bash
# Just validate without running
./bin/agentupgradetest validate --config my-test-config.yaml

# Quick run with direct build
make build && ./bin/agentupgradetest run --config config.yaml
```

## Expected Behavior

If disk space error handling works correctly:
- ✅ **Upgrade should fail** with a disk space error
- ✅ **Error should be reported** to Fleet (check Fleet UI)
- ✅ **Partial files should be cleaned up**
- ✅ **Agent should remain in stable state**

If there are issues:
- ❌ Upgrade succeeds despite low disk space
- ❌ No error reporting to Fleet
- ❌ Partial files left behind
- ❌ Agent becomes unstable

## Test Output

The tool provides detailed output including:
- Configuration validation results
- Installation and enrollment status
- Disk space monitoring during fill operation
- Upgrade attempt results
- Agent status after upgrade attempt
- Upgrade details from agent's internal files

## Cleanup

The tool automatically cleans up:
- Fill files created during the test
- Extracted agent artifacts

**Note**: The tool does NOT uninstall the agent - you may want to do this manually after testing.

## Troubleshooting

### Common Issues

1. **"config.yaml not found"**: Run `agentupgradetest init` to create example config
2. **Permission errors**: Run with `sudo` on Unix or as Administrator on Windows
3. **"no required module provides package"**: Run `go mod tidy` to download dependencies
4. **Disk not filling**: Check if the work directory is on the same filesystem as agent installation
5. **Agent not found**: Ensure the agent is in PATH after installation
6. **Network errors**: Verify Fleet URL and enrollment token in config.yaml

### CLI Help

```bash
# General help
./bin/agentupgradetest --help

# Command-specific help
./bin/agentupgradetest run --help
./bin/agentupgradetest init --help
./bin/agentupgradetest validate --help
```

### Manual Verification

After running the test, manually verify:
1. Check Fleet UI for error reporting
2. Look at agent logs: `elastic-agent logs`
3. Check upgrade details file location
4. Verify no partial download files remain

## Development

### Building

```bash
# Build for current platform (recommended)
make build

# Build for all platforms
make all

# Build for specific platform
make linux-arm64
make windows-amd64

# Show current build number
make build-number

# Clean build artifacts
make clean
```

**Note**: The build number in the version output is for development purposes. It helps ensure you're using a newly built version of the tool when testing.

### Project Structure

```
agentUpgradeTest/
├── main.go              # CLI entry point
├── cmd/                 # Cobra commands
│   ├── cmd.go          # Command exports
│   ├── init.go         # Init command
│   ├── validate.go     # Validate command
│   └── run.go          # Run command
├── config/             # Configuration handling
│   └── config.go       # Config loading and validation
├── test/               # Test execution
│   └── runner.go       # Test runner logic
├── Makefile            # Build automation
├── go.mod              # Go dependencies
├── config.yaml         # Configuration file (created by init)
└── README.md           # This file
```

## Integration with Issue #5235

This test specifically validates the requirements from [issue #5235](https://github.com/elastic/elastic-agent/issues/5235):

- **Requirement 1**: "reports this situation to the user" → Check Fleet UI for error messages
- **Requirement 2**: "cleans up any partially downloaded or extracted files" → Verify no orphaned files
- **Requirement 3**: "prevents the upgrade from proceeding further" → Upgrade should fail gracefully

The test provides empirical evidence of whether the existing error handling mechanisms in the HTTP downloader are working as expected for the upgrade flow.

## Configuration Examples

### Small VM (Low Disk Space)
```yaml
test:
  target_free_space_mb: 50    # Only 50MB free
  fill_chunk_size_mb: 5       # Smaller chunks
```

### Large Downloads (Bigger Chunks)
```yaml
test:
  target_free_space_mb: 500   # 500MB free
  fill_chunk_size_mb: 50      # Larger chunks for faster fill
```

### Slow Networks (Longer Timeout)
```yaml
test:
  agent_start_timeout_seconds: 300  # 5 minutes
``` 