package test

import (
	"context"
	"crypto/rand"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"time"

	"agentupgradetest/config"
)

// Runner executes the upgrade test
type Runner struct {
	config         *config.Config
	fillFiles      []string
	skipEnrollment bool
	skipUpgrade    bool
	extractionTest bool
}

// NewRunner creates a new test runner
func NewRunner(cfg *config.Config) *Runner {
	return &Runner{
		config: cfg,
	}
}

// SetSkipEnrollment sets whether to skip the enrollment step
func (r *Runner) SetSkipEnrollment(skip bool) {
	r.skipEnrollment = skip
}

// SetSkipUpgrade sets whether to skip the upgrade step
func (r *Runner) SetSkipUpgrade(skip bool) {
	r.skipUpgrade = skip
}

// SetExtractionTest sets whether to test extraction failure instead of download failure
func (r *Runner) SetExtractionTest(test bool) {
	r.extractionTest = test
}

// Run executes the complete test workflow
func (r *Runner) Run(ctx context.Context) error {
	fmt.Println("=== Elastic Agent Upgrade Disk Space Test ===")
	fmt.Printf("OS: %s\n", runtime.GOOS)
	fmt.Printf("Time: %s\n\n", time.Now().Format(time.RFC3339))

	// Create work directory
	if err := os.MkdirAll(r.config.Test.WorkDir, 0755); err != nil {
		return fmt.Errorf("failed to create work directory: %v", err)
	}

	// Only defer cleanup if we're not skipping upgrade
	// When skipping upgrade, user wants to manually test with filled disk
	if !r.skipUpgrade {
		defer r.cleanup()
	}

	// Step 1: Install and enroll agent
	if r.skipEnrollment {
		fmt.Println("Step 1: Installing Elastic Agent (enrollment skipped)...")
	} else {
		fmt.Println("Step 1: Installing and enrolling Elastic Agent...")
	}
	if err := r.installAndEnrollAgent(ctx); err != nil {
		return fmt.Errorf("failed to install/enroll agent: %v", err)
	}

	// Step 2: Wait for agent to be running
	fmt.Println("Step 2: Waiting for agent to be running...")
	timeout := time.Duration(r.config.Test.AgentStartTimeoutSeconds) * time.Second
	if err := r.waitForAgentRunning(ctx, timeout); err != nil {
		return fmt.Errorf("agent failed to start: %v", err)
	}

	// Step 3: Fill disk space (strategy depends on test type)
	var freeSpace int64
	var err error

	if r.extractionTest {
		// Extraction test: Download artifact first, then fill disk strategically
		fmt.Printf("Step 3a: Downloading target artifact (v%s) to measure size...\n", r.config.Agent.TargetVersion)
		artifactSize, err := r.downloadAndMeasureArtifact()
		if err != nil {
			return fmt.Errorf("failed to download and measure artifact: %v", err)
		}
		fmt.Printf("✓ Target artifact size: %.2f MB\n", float64(artifactSize)/(1024*1024))

		targetFreeSpace := r.calculateTargetFreeSpace(artifactSize)
		fmt.Printf("Step 3b: Filling disk space to leave ~%.2f MB free (artifact size + buffer)...\n", float64(targetFreeSpace)/(1024*1024))
		if err := r.fillDiskSpaceForExtraction(targetFreeSpace); err != nil {
			return fmt.Errorf("failed to fill disk space: %v", err)
		}

		freeSpace, err = r.getDiskFreeSpace(r.config.Test.WorkDir)
		if err != nil {
			fmt.Printf("Warning: Could not check free space: %v\n", err)
		} else {
			fmt.Printf("Current free space: %.2f MB (artifact: %.2f MB)\n",
				float64(freeSpace)/(1024*1024), float64(artifactSize)/(1024*1024))
		}
	} else {
		// Download test: Fill disk to very low space
		fmt.Printf("Step 3: Filling disk space to leave ~%dMB free...\n", r.config.Test.TargetFreeSpaceMB)
		if err := r.fillDiskSpace(); err != nil {
			return fmt.Errorf("failed to fill disk space: %v", err)
		}

		freeSpace, err = r.getDiskFreeSpace(r.config.Test.WorkDir)
		if err != nil {
			fmt.Printf("Warning: Could not check free space: %v\n", err)
		} else {
			fmt.Printf("Current free space: %.2f MB\n", float64(freeSpace)/(1024*1024))
		}
	}

	if r.skipUpgrade {
		// Skip upgrade - let user trigger manually
		fmt.Println("Step 4: Skipping upgrade as requested")
		fmt.Println("\n=== SETUP COMPLETED ===")
		fmt.Println("✓ Agent installed and running")

		if r.extractionTest {
			fmt.Printf("✓ Disk space filled for extraction test (%.2f MB free)\n", float64(freeSpace)/(1024*1024))
			fmt.Println("\n⚠️  DISK SPACE WILL REMAIN FILLED FOR MANUAL TESTING")
			fmt.Println("💡 Download should succeed, but extraction should fail due to insufficient space")
		} else {
			fmt.Printf("✓ Disk space filled for download test (%.2f MB free)\n", float64(freeSpace)/(1024*1024))
			fmt.Println("\n⚠️  DISK SPACE WILL REMAIN FILLED FOR MANUAL TESTING")
			fmt.Println("💡 Download should fail or be very slow due to insufficient space")
		}

		fmt.Println("You can now manually trigger the upgrade through Fleet UI or elastic-agent CLI.")
		fmt.Println("Use 'agentupgradetest cleanup' to free up disk space when done.")
		return nil
	}

	// Step 5: Attempt upgrade
	fmt.Println("Step 4: Attempting agent upgrade with low disk space...")
	upgradeErr := r.attemptAgentUpgrade(ctx)

	// Step 6: Check agent status and logs
	fmt.Println("Step 5: Checking agent status and upgrade details...")
	r.checkAgentStatus()
	r.checkUpgradeDetails()

	// Step 7: Report results
	fmt.Println("\n=== TEST RESULTS ===")
	if upgradeErr != nil {
		fmt.Printf("✓ Upgrade failed as expected: %v\n", upgradeErr)
		fmt.Println("This suggests disk space error handling is working.")
	} else {
		fmt.Println("✗ Upgrade succeeded unexpectedly")
		fmt.Println("This might indicate the disk wasn't full enough or error handling needs improvement.")
	}

	fmt.Println("\nTest completed. Check agent logs and Fleet UI for error reporting.")
	return nil
}

func (r *Runner) installAndEnrollAgent(ctx context.Context) error {
	// Extract agent artifact from local path
	extractDir := filepath.Join(r.config.Test.WorkDir, "agent-extracted")
	if err := os.MkdirAll(extractDir, 0755); err != nil {
		return fmt.Errorf("failed to create extract directory: %v", err)
	}

	fmt.Printf("Extracting agent from %s...\n", r.config.Agent.ArtifactPath)
	if err := r.extractArtifact(r.config.Agent.ArtifactPath, extractDir); err != nil {
		return fmt.Errorf("failed to extract agent: %v", err)
	}

	// Find agent binary
	agentBinary, err := r.findAgentBinary(extractDir)
	if err != nil {
		return fmt.Errorf("failed to find agent binary: %v", err)
	}

	fmt.Printf("Found agent binary: %s\n", agentBinary)

	// Install agent
	fmt.Println("Installing agent...")
	if err := r.runCommandWithRealTimeOutput(ctx, agentBinary, "install", "--force"); err != nil {
		return fmt.Errorf("failed to install agent: %v", err)
	}

	// Wait a moment for the installation to complete and agent to start
	fmt.Println("Waiting for agent to start after installation...")
	time.Sleep(5 * time.Second)

	if r.skipEnrollment {
		fmt.Println("Skipping enrollment as requested")
		fmt.Println("Agent installed successfully (enrollment skipped)")
		return nil
	}

	// Enroll agent using system-installed binary
	fmt.Println("Enrolling agent...")
	if err := r.runCommandWithRealTimeOutput(ctx, "elastic-agent", "enroll",
		"--url", r.config.Fleet.URL,
		"--enrollment-token", r.config.Fleet.EnrollmentToken,
		"--force"); err != nil {
		return fmt.Errorf("failed to enroll agent: %v", err)
	}

	fmt.Println("Agent installed and enrolled successfully")
	return nil
}

// runCommandWithRealTimeOutput runs a command and prints output in real time
func (r *Runner) runCommandWithRealTimeOutput(ctx context.Context, name string, args ...string) error {
	cmd := exec.CommandContext(ctx, name, args...)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	return cmd.Run()
}

func (r *Runner) extractArtifact(artifactPath, extractDir string) error {
	if strings.HasSuffix(artifactPath, ".tar.gz") {
		cmd := exec.Command("tar", "-xzf", artifactPath, "-C", extractDir)
		return cmd.Run()
	} else if strings.HasSuffix(artifactPath, ".zip") {
		cmd := exec.Command("unzip", "-q", artifactPath, "-d", extractDir)
		return cmd.Run()
	}
	return fmt.Errorf("unsupported artifact format")
}

func (r *Runner) findAgentBinary(extractDir string) (string, error) {
	var agentBinary string

	err := filepath.Walk(extractDir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}

		if info.Name() == "elastic-agent" || info.Name() == "elastic-agent.exe" {
			agentBinary = path
			return filepath.SkipDir
		}
		return nil
	})

	if err != nil {
		return "", err
	}

	if agentBinary == "" {
		return "", fmt.Errorf("elastic-agent binary not found in extracted files")
	}

	return agentBinary, nil
}

func (r *Runner) waitForAgentRunning(ctx context.Context, timeout time.Duration) error {
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	ticker := time.NewTicker(5 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return fmt.Errorf("timeout waiting for agent to start")
		case <-ticker.C:
			cmd := exec.Command("elastic-agent", "status")
			if output, err := cmd.CombinedOutput(); err == nil {
				if strings.Contains(string(output), "HEALTHY") {
					fmt.Println("Agent is running and healthy")
					return nil
				}
			}
		}
	}
}

func (r *Runner) fillDiskSpace() error {
	fmt.Println("Filling disk space...")

	var fillFiles []string
	fileCounter := 0

	targetFreeSpace := int64(r.config.Test.TargetFreeSpaceMB) * 1024 * 1024 // Convert MB to bytes
	fillChunkSize := r.config.Test.FillChunkSizeMB * 1024 * 1024            // Convert MB to bytes

	for {
		// Check current free space
		freeSpace, err := r.getDiskFreeSpace(r.config.Test.WorkDir)
		if err != nil {
			return fmt.Errorf("failed to check disk space: %v", err)
		}

		fmt.Printf("Current free space: %.2f MB\n", float64(freeSpace)/(1024*1024))

		// Stop if we're close to target
		if freeSpace <= targetFreeSpace {
			fmt.Printf("Target reached. Free space: %.2f MB\n", float64(freeSpace)/(1024*1024))
			break
		}

		// Calculate how much to write this iteration
		remainingToFill := freeSpace - targetFreeSpace
		chunkSize := fillChunkSize
		if remainingToFill < int64(fillChunkSize) {
			chunkSize = int(remainingToFill)
		}

		// Create fill file
		fillFile := filepath.Join(r.config.Test.WorkDir, fmt.Sprintf("fillfile_%d.tmp", fileCounter))
		if err := r.createFillFile(fillFile, chunkSize); err != nil {
			return fmt.Errorf("failed to create fill file: %v", err)
		}

		fillFiles = append(fillFiles, fillFile)
		fileCounter++

		// Safety check - don't create too many files
		if fileCounter > 1000 {
			return fmt.Errorf("created too many fill files, stopping for safety")
		}
	}

	r.fillFiles = fillFiles

	// Save fill file list for cleanup command
	if err := r.saveFillFileList(); err != nil {
		fmt.Printf("Warning: Failed to save fill file list: %v\n", err)
	}

	return nil
}

func (r *Runner) createFillFile(filePath string, size int) error {
	file, err := os.Create(filePath)
	if err != nil {
		return err
	}
	defer file.Close()

	// Write random data
	_, err = io.CopyN(file, rand.Reader, int64(size))
	return err
}

func (r *Runner) saveFillFileList() error {
	if len(r.fillFiles) == 0 {
		return nil
	}

	listFile := filepath.Join(r.config.Test.WorkDir, "fill_files_list.txt")
	file, err := os.Create(listFile)
	if err != nil {
		return err
	}
	defer file.Close()

	for _, fillFile := range r.fillFiles {
		if _, err := fmt.Fprintln(file, fillFile); err != nil {
			return err
		}
	}

	return nil
}

func (r *Runner) getDiskFreeSpace(path string) (int64, error) {
	if runtime.GOOS == "windows" {
		return r.getDiskFreeSpaceWindows(path)
	}
	return r.getDiskFreeSpaceUnix(path)
}

func (r *Runner) getDiskFreeSpaceUnix(path string) (int64, error) {
	cmd := exec.Command("df", "-B1", path)
	output, err := cmd.Output()
	if err != nil {
		return 0, err
	}

	lines := strings.Split(string(output), "\n")
	if len(lines) < 2 {
		return 0, fmt.Errorf("unexpected df output")
	}

	fields := strings.Fields(lines[1])
	if len(fields) < 4 {
		return 0, fmt.Errorf("unexpected df output format")
	}

	return strconv.ParseInt(fields[3], 10, 64)
}

func (r *Runner) getDiskFreeSpaceWindows(path string) (int64, error) {
	cmd := exec.Command("powershell", "-Command",
		fmt.Sprintf("(Get-WmiObject -Class Win32_LogicalDisk -Filter \"DeviceID='%s'\").FreeSpace",
			strings.ToUpper(string(filepath.VolumeName(path)[0]))))
	output, err := cmd.Output()
	if err != nil {
		return 0, err
	}

	return strconv.ParseInt(strings.TrimSpace(string(output)), 10, 64)
}

func (r *Runner) attemptAgentUpgrade(ctx context.Context) error {
	fmt.Printf("Attempting upgrade to version %s...\n", r.config.Agent.TargetVersion)

	// Check if an upgrade is already in progress
	fmt.Println("Checking if upgrade is already in progress...")
	if inProgress, err := r.checkUpgradeInProgress(); err != nil {
		fmt.Printf("Warning: Could not check upgrade status: %v\n", err)
	} else if inProgress {
		return fmt.Errorf("an upgrade is already in progress - cannot start another upgrade")
	}

	// Create a context with timeout for the upgrade command
	upgradeCtx, cancel := context.WithTimeout(ctx, 15*time.Minute)
	defer cancel()

	// Add progress updates
	fmt.Println("Note: This may take several minutes to download and install the new version...")
	fmt.Println("The upgrade will timeout after 15 minutes if it hangs.")
	fmt.Println("Monitoring upgrade progress...")

	// Start monitoring in a separate goroutine
	progressDone := make(chan bool)
	go r.monitorUpgradeProgress(upgradeCtx, progressDone)

	// Try the upgrade
	upgradeErr := r.runCommandWithRealTimeOutput(upgradeCtx, "elastic-agent", "upgrade", r.config.Agent.TargetVersion, "--force")

	// Stop monitoring
	close(progressDone)

	if upgradeErr != nil {
		// Check if it was a timeout
		if upgradeCtx.Err() == context.DeadlineExceeded {
			return fmt.Errorf("upgrade command timed out after 15 minutes - this might indicate insufficient disk space or network issues")
		}
		return fmt.Errorf("upgrade command failed: %v", upgradeErr)
	}

	return nil
}

func (r *Runner) checkUpgradeInProgress() (bool, error) {
	statusCmd := exec.Command("elastic-agent", "status", "--output", "json")
	output, err := statusCmd.CombinedOutput()
	if err != nil {
		return false, fmt.Errorf("failed to get agent status: %v", err)
	}

	// Simple check for upgrade activity in the status output
	statusStr := strings.ToLower(string(output))
	upgradeKeywords := []string{"upgrade", "downloading", "installing"}

	for _, keyword := range upgradeKeywords {
		if strings.Contains(statusStr, keyword) {
			fmt.Printf("Found upgrade activity: %s\n", keyword)
			return true, nil
		}
	}

	return false, nil
}

func (r *Runner) monitorUpgradeProgress(ctx context.Context, done chan bool) {
	ticker := time.NewTicker(5 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-done:
			return
		case <-ticker.C:
			// Check agent status periodically
			fmt.Println("⏱️  Upgrade still in progress (checking agent status)...")

			// Try to get agent status
			statusCmd := exec.Command("elastic-agent", "status", "--output", "json")
			if output, err := statusCmd.CombinedOutput(); err == nil {
				// Look for upgrade information in the status
				if strings.Contains(string(output), "upgrade") {
					fmt.Println("📊 Agent status shows upgrade activity")
				}
			}

			// Check current disk space
			if freeSpace, err := r.getDiskFreeSpace(r.config.Test.WorkDir); err == nil {
				fmt.Printf("💾 Current free space: %.2f MB\n", float64(freeSpace)/(1024*1024))
			}
		}
	}
}

func (r *Runner) checkAgentStatus() {
	fmt.Println("\n--- Agent Status ---")
	cmd := exec.Command("elastic-agent", "status")
	if output, err := cmd.CombinedOutput(); err == nil {
		fmt.Printf("%s\n", output)
	} else {
		fmt.Printf("Failed to get agent status: %v\n", err)
	}
}

func (r *Runner) checkUpgradeDetails() {
	fmt.Println("\n--- Upgrade Details ---")

	// Try to find and read upgrade details from common locations
	possiblePaths := []string{
		"/opt/Elastic/Agent/data/elastic-agent/upgrade.details",
		"/var/lib/elastic-agent/upgrade.details",
		"C:\\Program Files\\Elastic\\Agent\\data\\elastic-agent\\upgrade.details",
	}

	for _, path := range possiblePaths {
		if content, err := os.ReadFile(path); err == nil {
			fmt.Printf("Upgrade details from %s:\n%s\n", path, content)
			return
		}
	}

	fmt.Println("No upgrade details file found")
}

func (r *Runner) cleanup() {
	if len(r.fillFiles) == 0 {
		return
	}

	fmt.Println("Cleaning up fill files...")
	for _, file := range r.fillFiles {
		if err := os.Remove(file); err != nil {
			fmt.Printf("Warning: Failed to remove %s: %v\n", file, err)
		}
	}
}

// downloadAndMeasureArtifact downloads the target artifact to measure its size, then deletes it
func (r *Runner) downloadAndMeasureArtifact() (int64, error) {
	// Determine the artifact filename based on OS and architecture
	var artifactName string
	switch runtime.GOOS {
	case "linux":
		switch runtime.GOARCH {
		case "amd64":
			artifactName = fmt.Sprintf("elastic-agent-%s-linux-x86_64.tar.gz", r.config.Agent.TargetVersion)
		case "arm64":
			artifactName = fmt.Sprintf("elastic-agent-%s-linux-arm64.tar.gz", r.config.Agent.TargetVersion)
		default:
			return 0, fmt.Errorf("unsupported architecture: %s", runtime.GOARCH)
		}
	case "windows":
		switch runtime.GOARCH {
		case "amd64":
			artifactName = fmt.Sprintf("elastic-agent-%s-windows-x86_64.zip", r.config.Agent.TargetVersion)
		default:
			return 0, fmt.Errorf("unsupported architecture: %s", runtime.GOARCH)
		}
	case "darwin":
		switch runtime.GOARCH {
		case "amd64":
			artifactName = fmt.Sprintf("elastic-agent-%s-darwin-x86_64.tar.gz", r.config.Agent.TargetVersion)
		case "arm64":
			artifactName = fmt.Sprintf("elastic-agent-%s-darwin-aarch64.tar.gz", r.config.Agent.TargetVersion)
		default:
			return 0, fmt.Errorf("unsupported architecture: %s", runtime.GOARCH)
		}
	default:
		return 0, fmt.Errorf("unsupported operating system: %s", runtime.GOOS)
	}

	// Construct download URL
	artifactURL := fmt.Sprintf("%s/beats/elastic-agent/%s", r.config.Agent.ArtifactBaseURL, artifactName)

	// Create temporary file
	tempFile := filepath.Join(r.config.Test.WorkDir, "temp_"+artifactName)

	// Download the artifact
	resp, err := http.Get(artifactURL)
	if err != nil {
		return 0, fmt.Errorf("failed to download artifact: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return 0, fmt.Errorf("download failed with status: %d", resp.StatusCode)
	}

	// Create the file
	file, err := os.Create(tempFile)
	if err != nil {
		return 0, fmt.Errorf("failed to create temp file: %v", err)
	}
	defer file.Close()

	// Copy the content and measure size
	size, err := io.Copy(file, resp.Body)
	if err != nil {
		os.Remove(tempFile) // Cleanup on error
		return 0, fmt.Errorf("failed to download content: %v", err)
	}

	// Delete the file after measuring
	if err := os.Remove(tempFile); err != nil {
		fmt.Printf("Warning: Failed to remove temp file %s: %v\n", tempFile, err)
	}

	return size, nil
}

// calculateTargetFreeSpace calculates how much free space to leave for extraction test
func (r *Runner) calculateTargetFreeSpace(artifactSize int64) int64 {
	// Leave space for:
	// 1. The artifact download (artifactSize)
	// 2. Small buffer for OS operations (50MB)
	// 3. Extraction should fail because decompressed size is typically 2-3x compressed size
	buffer := int64(50 * 1024 * 1024) // 50MB buffer
	return artifactSize + buffer
}

// fillDiskSpaceForExtraction fills disk space leaving the specified target free space
func (r *Runner) fillDiskSpaceForExtraction(targetFreeSpace int64) error {
	// Get current free space
	currentFreeSpace, err := r.getDiskFreeSpace(r.config.Test.WorkDir)
	if err != nil {
		return fmt.Errorf("failed to get current free space: %v", err)
	}

	// Calculate how much to fill
	spaceToFill := currentFreeSpace - targetFreeSpace
	if spaceToFill <= 0 {
		fmt.Printf("Note: Already at target free space (%.2f MB)\n", float64(currentFreeSpace)/(1024*1024))
		return nil
	}

	fmt.Printf("Filling %.2f MB of disk space...\n", float64(spaceToFill)/(1024*1024))

	// Fill in chunks
	chunkSize := int64(r.config.Test.FillChunkSizeMB) * 1024 * 1024
	fileCounter := 0

	for spaceToFill > 0 {
		currentChunkSize := chunkSize
		if spaceToFill < chunkSize {
			currentChunkSize = spaceToFill
		}

		fileName := filepath.Join(r.config.Test.WorkDir, fmt.Sprintf("fill_extraction_%d.tmp", fileCounter))

		if err := r.createFillFile(fileName, int(currentChunkSize)); err != nil {
			return fmt.Errorf("failed to create fill file: %v", err)
		}

		r.fillFiles = append(r.fillFiles, fileName)
		spaceToFill -= currentChunkSize
		fileCounter++

		// Check if we're getting close to target
		if remainingSpace, err := r.getDiskFreeSpace(r.config.Test.WorkDir); err == nil {
			if remainingSpace <= targetFreeSpace {
				break
			}
		}
	}

	return nil
}
