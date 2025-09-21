/**
 * Main CLI interface for the chat application
 */

import { stepCountIs, streamText } from "ai";
import { ollama } from "ollama-ai-provider-v2";
import inquirer from "inquirer";
import { Chat, Configuration } from "../../domain/chat/entities.js";
import type { IChatService } from "../../application/services/chat-service.js";
import type { IInputHandler } from "../../infrastructure/cli/input-handler.js";
import type { IOutputFormatter } from "../../infrastructure/cli/output-formatter.js";
import { CommandParser } from "../../infrastructure/cli/input-handler.js";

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

    // Select model interactively
    await this.selectModel();

    // Check if selected model is available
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

  private async selectModel(): Promise<void> {
    try {
      console.log(
        this.outputFormatter.formatInfo("Loading available models..."),
      );

      // Get available models from Ollama
      const availableModels = await this.getAvailableModels();

      if (availableModels.length === 0) {
        console.log(
          this.outputFormatter.formatError(
            "No models found. Make sure Ollama is running and has models installed.",
          ),
        );
        console.log(
          this.outputFormatter.formatInfo(
            "Install a model with: ollama pull llama3.2",
          ),
        );
        return;
      }

      // Show current model if it exists in the list
      const currentModelIndex = availableModels.findIndex(
        (model) => model.value === this.config.model,
      );

      const { selectedModel } = await inquirer.prompt([
        {
          type: "list",
          name: "selectedModel",
          message: "🤖 Select an AI model:",
          choices: availableModels,
          default: currentModelIndex >= 0 ? currentModelIndex : 0,
          pageSize: 10,
        },
      ]);

      // Update configuration with selected model
      this.config = Configuration.withModel(selectedModel);

      console.log(
        this.outputFormatter.formatSuccess(`Selected model: ${selectedModel}`),
      );
    } catch (error) {
      console.log(this.outputFormatter.formatError("Failed to load models"));
      console.log(
        this.outputFormatter.formatInfo(
          `Using default model: ${this.config.model}`,
        ),
      );
    }
  }

  private async getAvailableModels(): Promise<
    Array<{ name: string; value: string }>
  > {
    try {
      // Try to get models from Ollama API
      const response = await fetch("http://localhost:11434/api/tags");
      if (!response.ok) {
        throw new Error("Failed to fetch models");
      }

      const data = (await response.json()) as {
        models?: Array<{ name: string; size: number }>;
      };
      const models = data.models || [];

      return models
        .filter((model) => {
          const modelName = model.name.toLowerCase();
          // Filter out embedding models and other non-chat models
          return (
            !modelName.includes("embed") &&
            !modelName.includes("nomic") &&
            !modelName.includes("bge") &&
            !modelName.includes("mxbai")
          );
        })
        .map((model) => ({
          name: `${model.name} (${this.formatModelSize(model.size)})`,
          value: model.name,
        }));
    } catch (error) {
      // Fallback to common models if API fails
      console.log(
        this.outputFormatter.formatInfo(
          "Could not fetch models from Ollama API, using common models list",
        ),
      );
      return [
        { name: "llama3.2 (Recommended)", value: "llama3.2" },
        { name: "llama3.1", value: "llama3.1" },
        { name: "llama3", value: "llama3" },
        { name: "codellama", value: "codellama" },
        { name: "mistral", value: "mistral" },
        { name: "phi3", value: "phi3" },
        { name: "gemma2", value: "gemma2" },
      ];
    }
  }

  private formatModelSize(bytes: number): string {
    const sizes = ["B", "KB", "MB", "GB", "TB"];
    if (bytes === 0) return "0 B";
    const i = Math.floor(Math.log(bytes) / Math.log(1024));
    return Math.round((bytes / Math.pow(1024, i)) * 100) / 100 + " " + sizes[i];
  }
}
