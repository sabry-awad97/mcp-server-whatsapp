#!/usr/bin/env bun

/**
 * Main entry point for the Ollama CLI Chat application with MCP support
 */

import "dotenv/config";
import { OllamaChatService } from "./src/application/services/chat-service.js";
import { MCPService } from "./src/application/services/mcp-service.js";
import { EnhancedOutputFormatter } from "./src/infrastructure/cli/enhanced-output-formatter.js";
import { CLIInputHandler } from "./src/infrastructure/cli/input-handler.js";
import { ConfigLoader } from "./src/infrastructure/config/config-loader.js";
import { EnhancedChatCLI } from "./src/interfaces/cli/enhanced-chat-cli.js";

async function main(): Promise<void> {
  // Dependency injection following SOLID principles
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
    console.error("Failed to start CLI:", error);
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
