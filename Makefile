# Makefile for Agent Upgrade Test

# Binary name
BINARY_NAME=agentupgradetest

# Build directory
BUILD_DIR=bin

# Build number file
BUILD_NUMBER_FILE=.build_number

# Version can be overridden
VERSION?=1.0.0

# Build number increment script
define increment_build_script
if [ ! -f $(BUILD_NUMBER_FILE) ]; then echo "1" > $(BUILD_NUMBER_FILE); fi; \
BUILD_NUM=$$(cat $(BUILD_NUMBER_FILE)); \
NEW_BUILD_NUM=$$((BUILD_NUM + 1)); \
echo $$NEW_BUILD_NUM > $(BUILD_NUMBER_FILE); \
echo $$NEW_BUILD_NUM
endef

# -----------------------------------------------------------------------------
# Host platform detection (for conditional builds)
# -----------------------------------------------------------------------------
# Determine the current host GOOS/GOARCH so we can optionally build for the
# platform we're running on if it's not already covered by the default targets.
HOST_OS    := $(shell go env GOOS)
HOST_ARCH  := $(shell go env GOARCH)
HOST_TARGET:= $(HOST_OS)-$(HOST_ARCH)

# Default targets (always build for these)
DEFAULT_TARGETS := linux-arm64 windows-amd64

# Include host build when the host platform is not already one of the defaults
ifeq ($(filter $(HOST_TARGET),linux-arm64 windows-amd64),)
    ALL_TARGETS := $(DEFAULT_TARGETS) build
else
    ALL_TARGETS := $(DEFAULT_TARGETS)
endif

# -----------------------------------------------------------------------------
# Default target
# -----------------------------------------------------------------------------
.PHONY: all
all: $(ALL_TARGETS)

# Linux ARM64 build
.PHONY: linux-arm64
linux-arm64: deps
	@echo "Building for Linux ARM64..."
	@mkdir -p $(BUILD_DIR)
	@BUILD_NUM=$$($(increment_build_script)); \
	echo "Build number: $$BUILD_NUM"; \
	GOOS=linux GOARCH=arm64 go build -ldflags "-X agentupgradetest/cmd.Version=$(VERSION) -X agentupgradetest/cmd.BuildNumber=$$BUILD_NUM" -o $(BUILD_DIR)/$(BINARY_NAME)-linux-arm64 .

# Windows AMD64 build
.PHONY: windows-amd64
windows-amd64: deps
	@echo "Building for Windows AMD64..."
	@mkdir -p $(BUILD_DIR)
	@BUILD_NUM=$$($(increment_build_script)); \
	echo "Build number: $$BUILD_NUM"; \
	GOOS=windows GOARCH=amd64 go build -ldflags "-X agentupgradetest/cmd.Version=$(VERSION) -X agentupgradetest/cmd.BuildNumber=$$BUILD_NUM" -o $(BUILD_DIR)/$(BINARY_NAME)-windows-amd64.exe .

# Local build (current platform)
.PHONY: build
build: deps
	@echo "Building for current platform..."
	@mkdir -p $(BUILD_DIR)
	@BUILD_NUM=$$($(increment_build_script)); \
	echo "Build number: $$BUILD_NUM"; \
	go build -ldflags "-X agentupgradetest/cmd.Version=$(VERSION) -X agentupgradetest/cmd.BuildNumber=$$BUILD_NUM" -o $(BUILD_DIR)/$(BINARY_NAME) .

# Show current build number
.PHONY: build-number
build-number:
	@if [ ! -f $(BUILD_NUMBER_FILE) ]; then echo "1" > $(BUILD_NUMBER_FILE); fi
	@echo "Current build number: $$(cat $(BUILD_NUMBER_FILE))"

# Clean build artifacts
.PHONY: clean
clean:
	@echo "Cleaning build artifacts..."
	@rm -rf $(BUILD_DIR)

# Clean everything including build number
.PHONY: clean-all
clean-all: clean
	@echo "Removing build number file..."
	@rm -f $(BUILD_NUMBER_FILE)

# Test
.PHONY: test
test:
	@echo "Running tests..."
	go test ./...

# Format code
.PHONY: fmt
fmt:
	@echo "Formatting code..."
	go fmt ./...

# Lint code
.PHONY: lint
lint:
	@echo "Linting code..."
	golangci-lint run

# Install dependencies
.PHONY: deps
deps:
	@echo "Installing dependencies..."
	go mod download
	go mod tidy

# Show help
.PHONY: help
help:
	@echo "Available targets:"
	@echo "  all          - Build for all platforms (Linux ARM64, Windows AMD64)"
	@echo "  linux-arm64  - Build for Linux ARM64"
	@echo "  windows-amd64- Build for Windows AMD64"
	@echo "  build        - Build for current platform"
	@echo "  build-number - Show current build number"
	@echo "  test         - Run tests"
	@echo "  fmt          - Format code"
	@echo "  lint         - Lint code (requires golangci-lint)"
	@echo "  deps         - Install/update dependencies"
	@echo "  clean        - Clean build artifacts"
	@echo "  clean-all    - Clean build artifacts and reset build number"
	@echo "  help         - Show this help"
	@echo ""
	@echo "Variables:"
	@echo "  VERSION      - Version to embed in binary (default: 1.0.0)"
	@echo ""
	@echo "Examples:"
	@echo "  make all VERSION=1.2.3"
	@echo "  make linux-arm64"
	@echo "  make windows-amd64" 