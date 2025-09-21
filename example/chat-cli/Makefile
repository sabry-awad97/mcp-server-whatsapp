# Makefile for Ollama CLI Chat Application
# Filename: Makefile
# Folder: /

.PHONY: help install dev build clean test type-check lint format run setup ollama-check all

# Default target
all: install type-check build

# Help target
help: ## Show this help message
	@echo "Available targets:"
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | sort | awk 'BEGIN {FS = ":.*?## "}; {printf "  \033[36m%-15s\033[0m %s\n", $$1, $$2}'

# Installation and setup
install: ## Install dependencies
	@echo "📦 Installing dependencies..."
	bun install

setup: install ollama-check ## Complete setup (install + check Ollama)
	@echo "✅ Setup complete!"

# Development
dev: ## Run in development mode with hot reload
	@echo "🚀 Starting development server..."
	bun run dev

run: ## Run the application
	@echo "🤖 Starting Ollama CLI Chat..."
	bun run start

# Build and compilation
build: ## Build the application
	@echo "🔨 Building application..."
	bun run build

# Code quality
type-check: ## Run TypeScript type checking
	@echo "🔍 Running type check..."
	bun run type-check

lint: ## Run linting (using TypeScript compiler for now)
	@echo "🧹 Running linter..."
	bun run type-check

format: ## Format code (placeholder - add prettier if needed)
	@echo "💅 Formatting code..."
	@echo "Note: Add prettier to package.json for code formatting"

# Testing
test: ## Run tests (placeholder)
	@echo "🧪 Running tests..."
	@echo "Note: Add test framework and tests"

# Cleanup
clean: ## Clean build artifacts and dependencies
	@echo "🧹 Cleaning up..."
	bun run clean
	@echo "✅ Cleanup complete!"

# Ollama integration
ollama-check: ## Check if Ollama is running and available
	@echo "🔍 Checking Ollama availability..."
	@powershell -Command "if (Get-Command ollama -ErrorAction SilentlyContinue) { Write-Host '✅ Ollama CLI found'; try { $$response = Invoke-RestMethod -Uri 'http://localhost:11434/api/tags' -Method Get -TimeoutSec 5; Write-Host '✅ Ollama server is running'; Write-Host '📋 Available models:'; $$response.models | ForEach-Object { Write-Host '  - ' $$_.name } } catch { Write-Host '⚠️  Ollama server is not running. Start it with: ollama serve' } } else { Write-Host '❌ Ollama not found. Install it from: https://ollama.ai' }"

ollama-pull: ## Pull default model (llama3.2)
	@echo "📥 Pulling llama3.2 model..."
	ollama pull llama3.2

ollama-serve: ## Start Ollama server
	@echo "🚀 Starting Ollama server..."
	ollama serve

# Docker support (optional)
docker-build: ## Build Docker image
	@echo "🐳 Building Docker image..."
	@echo "Note: Add Dockerfile for containerization"

docker-run: ## Run in Docker container
	@echo "🐳 Running in Docker..."
	@echo "Note: Add Docker configuration"

# Deployment
deploy: build ## Deploy the application
	@echo "🚀 Deploying application..."
	@echo "Note: Add deployment configuration"

# Development utilities
watch: ## Watch for file changes and rebuild
	@echo "👀 Watching for changes..."
	bun --watch index.ts

debug: ## Run with debug information
	@echo "🐛 Running in debug mode..."
	DEBUG=* bun run start

# Performance
benchmark: ## Run performance benchmarks
	@echo "⚡ Running benchmarks..."
	@echo "Note: Add benchmark tests"

# Documentation
docs: ## Generate documentation
	@echo "📚 Generating documentation..."
	@echo "Note: Add documentation generation"

# Version management
version: ## Show version information
	@echo "📋 Version Information:"
	@powershell -Command "Write-Host 'Node.js:' (node --version)"
	@powershell -Command "Write-Host 'Bun:' (bun --version)"
	@powershell -Command "Write-Host 'TypeScript:' (bun x tsc --version)"
	@powershell -Command "if (Get-Command ollama -ErrorAction SilentlyContinue) { Write-Host 'Ollama:' (ollama --version) }"

# Quick start
quick-start: setup ollama-pull run ## Complete quick start (setup + pull model + run)

# CI/CD targets
ci: install type-check build test ## CI pipeline
	@echo "✅ CI pipeline completed successfully!"

# MCP Server Management
mcp-build: ## Build the WhatsApp MCP server
	@echo "🔨 Building WhatsApp MCP Server..."
	@cd ../.. && make build
	@echo "✅ MCP Server built!"

mcp-run-stdio: ## Run MCP server with stdio transport
	@echo "🚀 Starting MCP server (stdio)..."
	@cd ../.. && make run-stdio

mcp-run-http: ## Run MCP server with HTTP transport
	@echo "🚀 Starting MCP server (HTTP)..."
	@cd ../.. && make run-http

mcp-test: ## Test MCP server initialization
	@echo "🧪 Testing MCP server..."
	@cd ../.. && make demo-init

# Enhanced CLI modes
run-simple: ## Run simple CLI mode (no MCP)
	@echo "🤖 Starting Simple Chat CLI..."
	bun start simple

run-enhanced: ## Run enhanced CLI mode (with MCP)
	@echo "🌟 Starting Enhanced Chat CLI with MCP..."
	bun start enhanced

run-mcp: run-enhanced ## Alias for run-enhanced

# Full development workflow
dev-full: mcp-build run-enhanced ## Build MCP server and run enhanced CLI

# Environment setup
env-check: ## Check environment requirements
	@echo "🔍 Checking environment..."
	@powershell -Command "if (-not (Get-Command bun -ErrorAction SilentlyContinue)) { Write-Host '❌ Bun not found'; exit 1 }"
	@powershell -Command "if (-not (Get-Command node -ErrorAction SilentlyContinue)) { Write-Host '❌ Node.js not found'; exit 1 }"
	@powershell -Command "if (-not (Get-Command go -ErrorAction SilentlyContinue)) { Write-Host '❌ Go not found'; exit 1 }"
	@echo "✅ Environment check passed!"

# MCP Integration check
mcp-check: ## Check MCP server availability
	@echo "🔍 Checking MCP server..."
	@if exist "..\\..\\bin\\mcp-server-whatsapp.exe" ( echo "✅ MCP server binary found" ) else ( echo "❌ MCP server not built. Run: make mcp-build" )

# Complete setup with MCP
setup-full: setup mcp-build ## Complete setup including MCP server
	@echo "✅ Full setup complete with MCP server!"
