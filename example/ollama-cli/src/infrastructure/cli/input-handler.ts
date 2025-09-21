/**
 * CLI input handling utilities
 * Filename: input-handler.ts
 * Folder: /src/infrastructure/cli/
 */

import { stdin, stdout } from "process";

export interface IInputHandler {
  prompt(message: string): Promise<string>;
  close(): void;
}

export class CLIInputHandler implements IInputHandler {
  private isReading = false;

  async prompt(message: string): Promise<string> {
    return new Promise((resolve) => {
      if (this.isReading) {
        resolve("");
        return;
      }

      this.isReading = true;
      stdout.write(message);

      stdin.setEncoding("utf8");
      stdin.resume();

      const onData = (data: string) => {
        const input = data.toString().trim();
        stdin.removeListener("data", onData);
        stdin.pause();
        this.isReading = false;
        resolve(input);
      };

      stdin.on("data", onData);
    });
  }

  close(): void {
    if (stdin.readable) {
      stdin.pause();
    }
  }
}

export class CommandParser {
  static isCommand(input: string): boolean {
    return input.startsWith("/");
  }

  static parseCommand(input: string): { command: string; args: string[] } {
    const parts = input.slice(1).split(" ");
    const command = parts[0] || "";
    const args = parts.slice(1);
    return { command, args };
  }

  static getAvailableCommands(): string[] {
    return [
      "/help - Show available commands",
      "/clear - Clear chat history",
      "/model <name> - Change AI model",
      "/config - Show current configuration",
      "/quit - Exit the application",
    ];
  }
}
