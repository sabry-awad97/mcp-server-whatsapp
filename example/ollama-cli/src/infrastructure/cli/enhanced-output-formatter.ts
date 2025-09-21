/**
 * Enhanced CLI output formatting with MCP support
 * Filename: enhanced-output-formatter.ts
 * Folder: /src/infrastructure/cli/
 */

import boxen from "boxen";
import figlet from "figlet";
import gradient from "gradient-string";
import pc from "picocolors";
import type {
  EnhancedMCPTool,
  MCPConnectionResult,
  MCPServerClient,
} from "../../domain/mcp/types.js";
import type { IOutputFormatter } from "./output-formatter.js";

export interface IEnhancedOutputFormatter extends IOutputFormatter {
  formatWelcomeBanner(): string;
  formatMCPConnectionResult(result: MCPConnectionResult): string;
  formatToolsSummary(
    toolMapping: Map<string, EnhancedMCPTool>,
    serverClients: MCPServerClient[],
  ): string;
  formatToolsList(toolMapping: Map<string, EnhancedMCPTool>): string;
  formatToolConflicts(conflicts: string[]): string;
  formatToolExecution(toolName: string, serverName: string): string;
  formatToolResult(result: any): string;
  formatMCPCommands(): string;
  formatServersList(serverClients: MCPServerClient[]): string;
  formatModelSelection(selectedModel: string): string;
}

export class EnhancedOutputFormatter implements IEnhancedOutputFormatter {
  // Implement base IOutputFormatter methods
  formatUserMessage(message: string): string {
    return `${pc.blue("You:")} ${message}`;
  }

  formatAssistantMessage(message: string): string {
    return `${pc.green("AI:")} ${message}`;
  }

  formatSystemMessage(message: string): string {
    return `${pc.yellow("System:")} ${message}`;
  }

  formatError(error: string): string {
    return `${pc.red("Error:")} ${error}`;
  }

  formatSuccess(message: string): string {
    return `${pc.green("✓")} ${message}`;
  }

  formatInfo(message: string): string {
    return `${pc.cyan("ℹ")} ${message}`;
  }

  formatWelcome(): string {
    return this.formatWelcomeBanner();
  }

  formatHelp(commands: string[]): string {
    const mcpCommands = this.formatMCPCommands();
    const baseCommands = commands.map((cmd) => `  ${pc.cyan(cmd)}`).join("\n");

    return `${pc.bold("Available Commands:")}
${baseCommands}

${mcpCommands}`;
  }

  formatStreamingStart(): string {
    return `${pc.green("AI:")} `;
  }

  formatConfig(config: any): string {
    return `${pc.bold("Current Configuration:")}
  ${pc.cyan("Model:")} ${config.model}
  ${pc.cyan("Temperature:")} ${config.temperature}
  ${pc.cyan("Max Tokens:")} ${config.maxTokens}
  ${pc.cyan("System Prompt:")} ${config.systemPrompt}`;
  }

  formatThinking(): string {
    return `${pc.dim("🤔 Thinking...")}`;
  }

  clearLine(): void {
    process.stdout.write("\r\x1b[K");
  }

  moveCursorUp(lines: number = 1): void {
    process.stdout.write(`\x1b[${lines}A`);
  }

  // Enhanced MCP-specific methods
  formatWelcomeBanner(): string {
    const title = figlet.textSync("Ollama CLI", {
      font: "ANSI Shadow",
      horizontalLayout: "default",
      verticalLayout: "default",
    });

    const rainbowTitle = gradient.rainbow(title);

    return `${rainbowTitle}
${boxen(
  pc.bold(pc.cyan("🤖 Multi-Server MCP Client\n")) +
    pc.gray("Connect to multiple Model Context Protocol servers\n") +
    pc.yellow('Type "help" for available commands or "exit" to quit'),
  {
    padding: 1,
    margin: 1,
    borderStyle: "round",
    borderColor: "cyan",
  },
)}`;
  }

  formatMCPConnectionResult(result: MCPConnectionResult): string {
    const { connectedCount, failedCount, allTools } = result;

    let message = `${pc.green("✓")} MCP Connection Summary:\n`;
    message += `  ${pc.cyan("Connected servers:")} ${connectedCount}\n`;

    if (failedCount > 0) {
      message += `  ${pc.red("Failed connections:")} ${failedCount}\n`;
    }

    message += `  ${pc.cyan("Total tools available:")} ${allTools.length}`;

    return boxen(message, {
      padding: 1,
      margin: 1,
      borderStyle: "round",
      borderColor: connectedCount > 0 ? "green" : "red",
    });
  }

  formatToolsSummary(
    toolMapping: Map<string, EnhancedMCPTool>,
    serverClients: MCPServerClient[],
  ): string {
    const serverStats = serverClients.map((sc) => {
      const serverTools = Array.from(toolMapping.values()).filter(
        (t) => t.serverName === sc.serverName,
      );
      return `${pc.magenta(sc.serverName)}: ${pc.cyan(
        serverTools.length,
      )} tools`;
    });

    return boxen(
      pc.bold(pc.green("🛠️  Available Tools Summary\n\n")) +
        serverStats.join("\n") +
        "\n\n" +
        pc.dim('Use "list-tools" to see all available tools'),
      {
        padding: 1,
        margin: 1,
        borderStyle: "round",
        borderColor: "green",
      },
    );
  }

  formatToolsList(toolMapping: Map<string, EnhancedMCPTool>): string {
    const toolsByServer = new Map<string, EnhancedMCPTool[]>();

    for (const tool of toolMapping.values()) {
      if (!toolsByServer.has(tool.serverName)) {
        toolsByServer.set(tool.serverName, []);
      }
      toolsByServer.get(tool.serverName)!.push(tool);
    }

    let toolsOutput = pc.bold(pc.green("🔧 Available Tools\n\n"));

    for (const [serverName, tools] of toolsByServer) {
      toolsOutput += pc.bold(pc.magenta(`${serverName}:\n`));
      tools.forEach((tool) => {
        const displayName = tool.hasNameConflict()
          ? `${pc.cyan(tool.uniqueName)} ${pc.dim(`(${tool.originalName})`)}`
          : pc.cyan(tool.uniqueName);
        toolsOutput += `  • ${displayName} - ${
          tool.description || "No description"
        }\n`;
      });
      toolsOutput += "\n";
    }

    return boxen(toolsOutput.trim(), {
      padding: 1,
      margin: 1,
      borderStyle: "round",
      borderColor: "green",
    });
  }

  formatToolConflicts(conflicts: string[]): string {
    if (conflicts.length === 0) return "";

    return boxen(
      pc.bold(pc.yellow("⚠️  Tool Name Conflicts Resolved:\n\n")) +
        conflicts.map((conflict) => `  ${conflict}`).join("\n"),
      {
        padding: 1,
        margin: 1,
        borderStyle: "round",
        borderColor: "yellow",
      },
    );
  }

  formatToolExecution(toolName: string, serverName: string): string {
    return `Executing ${pc.cyan(toolName)} on ${pc.magenta(serverName)}`;
  }

  formatToolResult(result: any): string {
    return boxen(
      pc.bold(pc.green("🔧 Tool Results:\n\n")) +
        JSON.stringify(result, null, 2),
      {
        padding: 1,
        margin: 1,
        borderStyle: "round",
        borderColor: "green",
      },
    );
  }

  formatMCPCommands(): string {
    return `${pc.bold("MCP Commands:")}
  ${pc.cyan("/list-tools")} - List all available MCP tools
  ${pc.cyan("/list-servers")} - List connected MCP servers
  ${pc.cyan("/reload-servers")} - Reload MCP server connections`;
  }

  formatServersList(serverClients: MCPServerClient[]): string {
    let output = pc.bold(pc.blue("🌐 Connected MCP Servers\n\n"));

    serverClients.forEach((sc, index) => {
      const status = sc.isConnected
        ? pc.green("✓ Connected")
        : pc.red("✗ Disconnected");
      output += `${index + 1}. ${pc.magenta(sc.serverName)} - ${status}\n`;
    });

    return boxen(output.trim(), {
      padding: 1,
      margin: 1,
      borderStyle: "round",
      borderColor: "blue",
    });
  }

  formatModelSelection(selectedModel: string): string {
    return boxen(
      pc.bold(pc.green(`Selected Model: ${pc.cyan(selectedModel)}`)),
      {
        padding: 1,
        margin: 1,
        borderStyle: "round",
        borderColor: "green",
      },
    );
  }
}
