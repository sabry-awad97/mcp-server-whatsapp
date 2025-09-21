/**
 * Main CLI interface for the chat application
 */

import { Chat, Configuration } from "../../domain/chat/entities.js";
import type { IChatService } from "../../application/services/chat-service.js";
import { CommandParser } from "../../infrastructure/cli/input-handler.js";
import type { IInputHandler } from "../../infrastructure/cli/input-handler.js";
import type { IOutputFormatter } from "../../infrastructure/cli/output-formatter.js";

export class ChatCLI {
  private chat: Chat;
  private config: Configuration;
  private isRunning = false;

  constructor(
    private readonly chatService: IChatService,
    private readonly inputHandler: IInputHandler,
    private readonly outputFormatter: IOutputFormatter,
  ) {
    this.chat = Chat.create();
    this.config = Configuration.default();
  }

  async start(): Promise<void> {
    this.isRunning = true;
    console.log(this.outputFormatter.formatWelcome());

    // Check if Ollama is available
    const isAvailable = await this.chatService.isModelAvailable(
      this.config.model,
    );
    if (!isAvailable) {
      console.log(
        this.outputFormatter.formatError(
          `Model '${this.config.model}' is not available. Make sure Ollama is running and the model is installed.`,
        ),
      );
      console.log(
        this.outputFormatter.formatInfo(
          "You can still use the CLI, but AI responses may fail.",
        ),
      );
    } else {
      console.log(
        this.outputFormatter.formatSuccess(
          `Connected to Ollama with model: ${this.config.model}`,
        ),
      );
    }

    while (this.isRunning) {
      try {
        const input = await this.inputHandler.prompt("\n> ");

        if (!input.trim()) continue;

        if (CommandParser.isCommand(input)) {
          await this.handleCommand(input);
        } else {
          await this.handleMessage(input);
        }
      } catch (error) {
        console.log(
          this.outputFormatter.formatError("An unexpected error occurred"),
        );
        console.error(error);
      }
    }

    this.inputHandler.close();
  }

  private async handleCommand(input: string): Promise<void> {
    const { command, args } = CommandParser.parseCommand(input);

    switch (command) {
      case "help":
        console.log(
          this.outputFormatter.formatHelp(CommandParser.getAvailableCommands()),
        );
        break;

      case "clear":
        this.chat.clear();
        console.clear();
        console.log(this.outputFormatter.formatSuccess("Chat history cleared"));
        break;

      case "model":
        if (args.length === 0) {
          console.log(
            this.outputFormatter.formatInfo(
              `Current model: ${this.config.model}`,
            ),
          );
        } else {
          const newModel = args[0];
          if (!newModel) {
            console.log(
              this.outputFormatter.formatError("Model name cannot be empty"),
            );
            break;
          }
          console.log(
            this.outputFormatter.formatInfo(
              `Checking model availability: ${newModel}`,
            ),
          );

          const isAvailable = await this.chatService.isModelAvailable(newModel);
          if (isAvailable) {
            this.config = Configuration.withModel(newModel);
            console.log(
              this.outputFormatter.formatSuccess(
                `Model changed to: ${newModel}`,
              ),
            );
          } else {
            console.log(
              this.outputFormatter.formatError(
                `Model '${newModel}' is not available`,
              ),
            );
          }
        }
        break;

      case "config":
        console.log(this.outputFormatter.formatConfig(this.config));
        break;

      case "quit":
      case "exit":
        this.isRunning = false;
        console.log(this.outputFormatter.formatInfo("Goodbye! 👋"));
        break;

      default:
        console.log(
          this.outputFormatter.formatError(`Unknown command: /${command}`),
        );
        console.log(
          this.outputFormatter.formatInfo(
            "Type /help to see available commands",
          ),
        );
    }
  }

  private async handleMessage(input: string): Promise<void> {
    console.log(this.outputFormatter.formatUserMessage(input));

    try {
      // Show thinking indicator
      process.stdout.write(this.outputFormatter.formatThinking());

      // Stream the response
      process.stdout.write("\r\x1b[K"); // Clear thinking line
      process.stdout.write(this.outputFormatter.formatStreamingStart());

      let hasContent = false;
      for await (const chunk of this.chatService.streamMessage(
        this.chat,
        input,
        this.config,
      )) {
        process.stdout.write(chunk);
        hasContent = true;
      }

      if (hasContent) {
        console.log(); // New line after streaming
      } else {
        console.log(
          "\r\x1b[K" + this.outputFormatter.formatError("No response received"),
        );
      }
    } catch (error: any) {
      console.log(
        "\r\x1b[K" +
          this.outputFormatter.formatError(
            error.message || "Failed to get AI response",
          ),
      );

      if (error.code === "CONNECTION_ERROR") {
        console.log(
          this.outputFormatter.formatInfo(
            "Make sure Ollama is running: ollama serve",
          ),
        );
      } else if (error.code === "MODEL_ERROR") {
        console.log(
          this.outputFormatter.formatInfo(
            `Try installing the model: ollama pull ${this.config.model}`,
          ),
        );
      }
    }
  }

  stop(): void {
    this.isRunning = false;
  }
}
