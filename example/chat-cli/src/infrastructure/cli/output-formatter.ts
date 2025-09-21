/**
 * CLI output formatting utilities
 * Filename: output-formatter.ts
 * Folder: /src/infrastructure/cli/
 */

import pc from "picocolors";

export interface IOutputFormatter {
  formatUserMessage(message: string): string;
  formatAssistantMessage(message: string): string;
  formatSystemMessage(message: string): string;
  formatError(error: string): string;
  formatSuccess(message: string): string;
  formatInfo(message: string): string;
  formatWelcome(): string;
  formatHelp(commands: string[]): string;
  formatStreamingStart(): string;
  formatConfig(config: any): string;
  formatThinking(): string;
  clearLine(): void;
  moveCursorUp(lines?: number): void;
}

export class ColoredOutputFormatter implements IOutputFormatter {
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
    return `
${pc.bold(pc.blue("🤖 Ollama CLI Chat"))}
${pc.dim("Type your message and press Enter to chat with AI.")}
${pc.dim("Use /help to see available commands or /quit to exit.")}
${pc.dim("─".repeat(50))}
`;
  }

  formatHelp(commands: string[]): string {
    const header = `${pc.bold("Available Commands:")}`;
    const commandList = commands.map((cmd) => `  ${pc.cyan(cmd)}`).join("\n");
    return `${header}\n${commandList}`;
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
}
