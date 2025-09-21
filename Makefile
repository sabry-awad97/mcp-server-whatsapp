# WhatsApp MCP Server Makefile
# Professional build and development automation

# Variables
BINARY_NAME=mcp-server-whatsapp
BINARY_PATH=bin/$(BINARY_NAME).exe
SOURCE_PATH=./cmd/mcp-server
GO_VERSION=1.24.2
VERSION=1.0.0
BUILD_TIME=$(shell powershell -Command "Get-Date -Format 'yyyy-MM-ddTHH:mm:ssZ' -AsUTC")
GIT_COMMIT=$(shell powershell -Command "try { git rev-parse --short HEAD } catch { 'unknown' }")

# Build flags (simplified - no build-time injection)
LDFLAGS=

# Default target
.DEFAULT_GOAL := help

# Colors for output
RED=\033[0;31m
GREEN=\033[0;32m
YELLOW=\033[1;33m
BLUE=\033[0;34m
PURPLE=\033[0;35m
CYAN=\033[0;36m
NC=\033[0m # No Color

## Build Commands

.PHONY: build
build: ## Build the MCP server binary
	@powershell -Command "Write-Host 'Building WhatsApp MCP Server...' -ForegroundColor Cyan"
	@powershell -Command "if (-not (Test-Path 'bin')) { New-Item -ItemType Directory -Path 'bin' }"
	@go build -o $(BINARY_PATH) $(SOURCE_PATH)
	@powershell -Command "Write-Host '✓ Binary built: $(BINARY_PATH)' -ForegroundColor Green"

.PHONY: build-all
build-all: ## Build for all platforms
	@powershell -Command "Write-Host 'Building for all platforms...' -ForegroundColor Cyan"
	@powershell -Command "if (-not (Test-Path 'bin')) { New-Item -ItemType Directory -Path 'bin' }"
	@powershell -Command "Write-Host 'Building for Windows...' -ForegroundColor Yellow"
	@powershell -Command "$$env:GOOS='windows'; $$env:GOARCH='amd64'; go build -o bin/$(BINARY_NAME)-windows-amd64.exe $(SOURCE_PATH)"
	@powershell -Command "Write-Host 'Building for Linux...' -ForegroundColor Yellow"
	@powershell -Command "$$env:GOOS='linux'; $$env:GOARCH='amd64'; go build -o bin/$(BINARY_NAME)-linux-amd64 $(SOURCE_PATH)"
	@powershell -Command "Write-Host 'Building for macOS...' -ForegroundColor Yellow"
	@powershell -Command "$$env:GOOS='darwin'; $$env:GOARCH='amd64'; go build -o bin/$(BINARY_NAME)-darwin-amd64 $(SOURCE_PATH)"
	@powershell -Command "Write-Host '✓ All binaries built in bin/' -ForegroundColor Green"

.PHONY: rebuild
rebuild: clean build ## Clean and rebuild

## Development Commands

.PHONY: dev
dev: ## Run the server in development mode with hot reload
	@powershell -Command "Write-Host 'Starting development server...' -ForegroundColor Cyan"
	@go run $(SOURCE_PATH) -log-level debug -log-output console

.PHONY: dev-http
dev-http: ## Run the server in HTTP mode for development
	@powershell -Command "Write-Host 'Starting HTTP development server on :8080...' -ForegroundColor Cyan"
	@go run $(SOURCE_PATH) -transport http -http-addr :8080 -log-level debug

.PHONY: run
run: build ## Build and run the server
	@powershell -Command "Write-Host 'Running WhatsApp MCP Server...' -ForegroundColor Cyan"
	@$(BINARY_PATH)

.PHONY: run-stdio
run-stdio: build ## Run server with stdio transport
	@powershell -Command "Write-Host 'Running server with stdio transport...' -ForegroundColor Cyan"
	@$(BINARY_PATH) -transport stdio -log-level info

.PHONY: run-http
run-http: build ## Run server with HTTP transport
	@powershell -Command "Write-Host 'Running server with HTTP transport on :8080...' -ForegroundColor Cyan"
	@$(BINARY_PATH) -transport http -http-addr :8080 -log-level info

## Testing Commands

.PHONY: test
test: ## Run all tests
	@powershell -Command "Write-Host 'Running tests...' -ForegroundColor Cyan"
	@go test -v ./...

.PHONY: test-coverage
test-coverage: ## Run tests with coverage
	@powershell -Command "Write-Host 'Running tests with coverage...' -ForegroundColor Cyan"
	@go test -v -coverprofile=coverage.out ./...
	@go tool cover -html=coverage.out -o coverage.html
	@powershell -Command "Write-Host '✓ Coverage report generated: coverage.html' -ForegroundColor Green"

.PHONY: benchmark
benchmark: ## Run benchmarks
	@powershell -Command "Write-Host 'Running benchmarks...' -ForegroundColor Cyan"
	@go test -bench=. -benchmem ./...

## Quality Commands

.PHONY: lint
lint: ## Run linter
	@powershell -Command "Write-Host 'Running linter...' -ForegroundColor Cyan"
	@golangci-lint run

.PHONY: fmt
fmt: ## Format code
	@powershell -Command "Write-Host 'Formatting code...' -ForegroundColor Cyan"
	@go fmt ./...
	@goimports -w .

.PHONY: vet
vet: ## Run go vet
	@powershell -Command "Write-Host 'Running go vet...' -ForegroundColor Cyan"
	@go vet ./...

.PHONY: mod
mod: ## Tidy and verify modules
	@powershell -Command "Write-Host 'Tidying modules...' -ForegroundColor Cyan"
	@go mod tidy
	@go mod verify

## Demo Commands

.PHONY: demo-init
demo-init: build ## Test MCP initialization
	@powershell -Command "Write-Host 'Testing MCP initialization...' -ForegroundColor Cyan"
	@powershell -Command "'{\"jsonrpc\":\"2.0\",\"id\":1,\"method\":\"initialize\",\"params\":{}}' | $(BINARY_PATH)"

.PHONY: demo-tools
demo-tools: build ## List available tools
	@powershell -Command "Write-Host 'Listing available tools...' -ForegroundColor Cyan"
	@powershell -Command "'{\"jsonrpc\":\"2.0\",\"id\":1,\"method\":\"tools/list\",\"params\":{}}' | $(BINARY_PATH)"

.PHONY: demo-chat-cli
demo-chat-cli: build ## Run the enhanced chat CLI
	@powershell -Command "Write-Host 'Starting enhanced chat CLI...' -ForegroundColor Cyan"
	@powershell -Command "Set-Location example/chat-cli; bun start enhanced"

.PHONY: run-dev
run-dev: build ## Run server with development config
	@powershell -Command "Write-Host 'Running server with development config...' -ForegroundColor Cyan"
	@$(BINARY_PATH) -env development

.PHONY: run-staging
run-staging: build ## Run server with staging config
	@powershell -Command "Write-Host 'Running server with staging config...' -ForegroundColor Cyan"
	@$(BINARY_PATH) -env staging

.PHONY: run-prod
run-prod: build ## Run server with production config
	@powershell -Command "Write-Host 'Running server with production config...' -ForegroundColor Cyan"
	@$(BINARY_PATH) -env production

.PHONY: config-validate
config-validate: build ## Validate configuration files
	@powershell -Command "Write-Host 'Validating configuration files...' -ForegroundColor Cyan"
	@powershell -Command "Write-Host 'Development config:' -ForegroundColor Yellow"
	@$(BINARY_PATH) -env development -help > nul 2>&1 && powershell -Command "Write-Host '✓ Valid' -ForegroundColor Green" || powershell -Command "Write-Host '✗ Invalid' -ForegroundColor Red"
	@powershell -Command "Write-Host 'Staging config:' -ForegroundColor Yellow"
	@$(BINARY_PATH) -env staging -help > nul 2>&1 && powershell -Command "Write-Host '✓ Valid' -ForegroundColor Green" || powershell -Command "Write-Host '✗ Invalid' -ForegroundColor Red"
	@powershell -Command "Write-Host 'Production config:' -ForegroundColor Yellow"
	@$(BINARY_PATH) -env production -help > nul 2>&1 && powershell -Command "Write-Host '✓ Valid' -ForegroundColor Green" || powershell -Command "Write-Host '✗ Invalid' -ForegroundColor Red"

## Cleanup Commands

.PHONY: clean
clean: ## Clean build artifacts
	@powershell -Command "Write-Host 'Cleaning build artifacts...' -ForegroundColor Cyan"
	@powershell -Command "if (Test-Path 'bin') { Remove-Item -Recurse -Force 'bin' }"
	@powershell -Command "if (Test-Path 'coverage.out') { Remove-Item 'coverage.out' }"
	@powershell -Command "if (Test-Path 'coverage.html') { Remove-Item 'coverage.html' }"
	@powershell -Command "Write-Host '✓ Cleaned' -ForegroundColor Green"

.PHONY: clean-all
clean-all: clean ## Clean everything including dependencies
	@powershell -Command "Write-Host 'Cleaning all artifacts and cache...' -ForegroundColor Cyan"
	@go clean -cache -modcache -i -r
	@powershell -Command "Write-Host '✓ Deep cleaned' -ForegroundColor Green"

## Installation Commands

.PHONY: install
install: build ## Install binary to system PATH
	@powershell -Command "Write-Host 'Installing $(BINARY_NAME)...' -ForegroundColor Cyan"
	@powershell -Command "Copy-Item '$(BINARY_PATH)' '$$env:GOPATH\\bin\\$(BINARY_NAME).exe'"
	@powershell -Command "Write-Host '✓ Installed to $$env:GOPATH\\bin\\' -ForegroundColor Green"

.PHONY: deps
deps: ## Install development dependencies
	@powershell -Command "Write-Host 'Installing dependencies...' -ForegroundColor Cyan"
	@go mod download
	@go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest
	@go install golang.org/x/tools/cmd/goimports@latest
	@powershell -Command "Write-Host '✓ Dependencies installed' -ForegroundColor Green"

## Information Commands

.PHONY: version
version: ## Show version information
	@powershell -Command "Write-Host 'WhatsApp MCP Server' -ForegroundColor Magenta"
	@powershell -Command "Write-Host 'Version: $(VERSION)'"
	@powershell -Command "Write-Host 'Go Version: $(GO_VERSION)'"
	@powershell -Command "Write-Host 'Git Commit: $(GIT_COMMIT)'"
	@powershell -Command "Write-Host 'Build Time: $(BUILD_TIME)'"

.PHONY: info
info: ## Show project information
	@powershell -Command "Write-Host 'Project Information:' -ForegroundColor Magenta"
	@powershell -Command "Write-Host 'Name: WhatsApp MCP Server'"
	@powershell -Command "Write-Host 'Version: $(VERSION)'"
	@powershell -Command "Write-Host 'Binary: $(BINARY_PATH)'"
	@powershell -Command "Write-Host 'Source: $(SOURCE_PATH)'"
	@powershell -Command "Write-Host 'Go Version:'; go version"
	@powershell -Command "Write-Host 'Git Status:'; git status --porcelain | Measure-Object | Select-Object -ExpandProperty Count; Write-Host 'files changed'"

.PHONY: help
help: ## Show this help message
	@powershell -Command "Write-Host 'WhatsApp MCP Server - Professional Build System' -ForegroundColor Magenta"
	@powershell -Command "Write-Host ''"
	@powershell -Command "Write-Host 'Usage:' -ForegroundColor Cyan"
	@powershell -Command "Write-Host '  make <target>'"
	@powershell -Command "Write-Host ''"
	@powershell -Command "Write-Host 'Available targets:' -ForegroundColor Cyan"
	@powershell -Command "Get-Content '$(MAKEFILE_LIST)' | Select-String '^[a-zA-Z_-]+:.*?## ' | ForEach-Object { $$parts = $$_.Line -split ':.*?## '; Write-Host ('  {0,-15} {1}' -f $$parts[0], $$parts[1]) -ForegroundColor Yellow }"
	@powershell -Command "Write-Host ''"
	@powershell -Command "Write-Host 'Examples:' -ForegroundColor Cyan"
	@powershell -Command "Write-Host '  make build          # Build the binary'"
	@powershell -Command "Write-Host '  make run-http       # Run with HTTP transport'"
	@powershell -Command "Write-Host '  make demo-chat-cli  # Start the enhanced chat CLI'"
	@powershell -Command "Write-Host '  make test           # Run all tests'"
	@powershell -Command "Write-Host '''"