#!/usr/bin/env bun

/**
 * Main entry point for the Ollama CLI Chat application
 * Supports both simple and enhanced (MCP) modes via CLI arguments
 */

import "dotenv/config";
import { ChatCLI } from "./src/interfaces/cli/chat-cli.js";
import { EnhancedChatCLI } from "./src/interfaces/cli/enhanced-chat-cli.js";
import { OllamaChatService } from "./src/application/services/chat-service.js";
import { MCPService } from "./src/application/services/mcp-service.js";
import { CLIInputHandler } from "./src/infrastructure/cli/input-handler.js";
import { ColoredOutputFormatter } from "./src/infrastructure/cli/output-formatter.js";
import { EnhancedOutputFormatter } from "./src/infrastructure/cli/enhanced-output-formatter.js";
import { ConfigLoader } from "./src/infrastructure/config/config-loader.js";

function showHelp(): void {
  console.log(`
🤖 Ollama CLI Chat

Usage:
  bun start [mode]

Modes:
  simple    - Simple chat interface without MCP support (default)
  enhanced  - Enhanced chat interface with MCP (Model Context Protocol) support
  mcp       - Alias for enhanced mode
  help      - Show this help message

Examples:
  bun start           # Run simple mode
  bun start simple    # Run simple mode
  bun start enhanced  # Run enhanced mode with MCP
  bun start mcp       # Run enhanced mode with MCP
  bun start help      # Show this help
`);
}

async function runSimpleMode(): Promise<void> {
  console.log("🚀 Starting Simple Chat Mode...\n");

  // Dependency injection for simple mode
  const chatService = new OllamaChatService();
  const inputHandler = new CLIInputHandler();
  const outputFormatter = new ColoredOutputFormatter();

  const chatCLI = new ChatCLI(chatService, inputHandler, outputFormatter);

  // Handle graceful shutdown
  const shutdown = () => {
    console.log("\n\nShutting down gracefully...");
    chatCLI.stop();
    process.exit(0);
  };

  process.on("SIGINT", shutdown);
  process.on("SIGTERM", shutdown);

  try {
    await chatCLI.start();
  } catch (error) {
    console.error("Failed to start simple CLI:", error);
    process.exit(1);
  }
}

async function runEnhancedMode(): Promise<void> {
  console.log("🌐 Starting Enhanced Chat Mode with MCP Support...\n");

  // Dependency injection for enhanced mode
  const chatService = new OllamaChatService();
  const mcpService = new MCPService();
  const inputHandler = new CLIInputHandler();
  const outputFormatter = new EnhancedOutputFormatter();
  const configLoader = new ConfigLoader();

  // Load MCP configuration
  const mcpConfig = configLoader.loadMCPConfig();

  const chatCLI = new EnhancedChatCLI(
    chatService,
    mcpService,
    inputHandler,
    outputFormatter,
  );

  // Update MCP configuration
  chatCLI.updateMCPConfig(mcpConfig);

  // Handle graceful shutdown
  const shutdown = () => {
    console.log("\n\nShutting down gracefully...");
    chatCLI.stop();
    process.exit(0);
  };

  process.on("SIGINT", shutdown);
  process.on("SIGTERM", shutdown);

  try {
    await chatCLI.start();
  } catch (error) {
    console.error("Failed to start enhanced CLI:", error);
    process.exit(1);
  }
}

async function main(): Promise<void> {
  const args = process.argv.slice(2);
  const mode = args[0]?.toLowerCase() || "simple";

  switch (mode) {
    case "simple":
    case "s":
      await runSimpleMode();
      break;

    case "enhanced":
    case "mcp":
    case "e":
      await runEnhancedMode();
      break;

    case "help":
    case "--help":
    case "-h":
      showHelp();
      break;

    default:
      console.log(`❌ Unknown mode: ${mode}`);
      showHelp();
      process.exit(1);
  }
}

// Run the application
if (import.meta.main) {
  main().catch((error) => {
    console.error("Unhandled error:", error);
    process.exit(1);
  });
}
