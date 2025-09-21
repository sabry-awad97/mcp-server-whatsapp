/**
 * Enhanced CLI interface with MCP support
 * Filename: enhanced-chat-cli.ts
 * Folder: /src/interfaces/cli/
 */

import { stepCountIs, streamText } from "ai";
import inquirer from "inquirer";
import { ollama } from "ollama-ai-provider-v2";
import type { IChatService } from "../../application/services/chat-service.js";
import type { IMCPService } from "../../application/services/mcp-service.js";
import { Chat, Configuration } from "../../domain/chat/entities.js";
import { MCPServersConfiguration } from "../../domain/mcp/entities.js";
import type {
  MCPServerClient,
  MCPToolMapping,
} from "../../domain/mcp/types.js";
import type { IEnhancedOutputFormatter } from "../../infrastructure/cli/enhanced-output-formatter.js";
import type { IInputHandler } from "../../infrastructure/cli/input-handler.js";
import { CommandParser } from "../../infrastructure/cli/input-handler.js";

export class EnhancedChatCLI {
  private chat: Chat;
  private config: Configuration;
  private isRunning = false;
  private serverClients: MCPServerClient[] = [];
  private toolMapping: MCPToolMapping | null = null;
  private mcpConfig: MCPServersConfiguration;

  constructor(
    private readonly chatService: IChatService,
    private readonly mcpService: IMCPService,
    private readonly inputHandler: IInputHandler,
    private readonly outputFormatter: IEnhancedOutputFormatter
  ) {
    this.chat = Chat.create();
    this.config = Configuration.default();
    this.mcpConfig = MCPServersConfiguration.default();
  }

  async start(): Promise<void> {
    this.isRunning = true;
    console.log(this.outputFormatter.formatWelcomeBanner());

    // Initialize MCP servers
    await this.initializeMCPServers();

    // Select model interactively
    await this.selectModel();

    // Check if selected model is available
    const isAvailable = await this.chatService.isModelAvailable(
      this.config.model
    );
    if (!isAvailable) {
      console.log(
        this.outputFormatter.formatError(
          `Model '${this.config.model}' is not available. Make sure Ollama is running and the model is installed.`
        )
      );
      console.log(
        this.outputFormatter.formatInfo(
          "You can still use the CLI, but AI responses may fail."
        )
      );
    } else {
      console.log(
        this.outputFormatter.formatSuccess(
          `Connected to Ollama with model: ${this.config.model}`
        )
      );
    }

    // Display tools summary if MCP is available
    if (this.toolMapping && this.serverClients.length > 0) {
      console.log(
        this.outputFormatter.formatToolsSummary(
          this.toolMapping.toolMapping,
          this.serverClients
        )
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
          this.outputFormatter.formatError("An unexpected error occurred")
        );
        console.error(error);
      }
    }

    await this.cleanup();
  }

  private async initializeMCPServers(): Promise<void> {
    try {
      console.log(
        this.outputFormatter.formatInfo("Initializing MCP servers...")
      );

      const connectionResult = await this.mcpService.connectToServers(
        this.mcpConfig
      );
      this.serverClients = connectionResult.serverClients;

      console.log(
        this.outputFormatter.formatMCPConnectionResult(connectionResult)
      );

      if (connectionResult.connectedCount > 0) {
        this.toolMapping = this.mcpService.createToolMapping(
          connectionResult.serverClients,
          connectionResult.allTools
        );
      }
    } catch (error) {
      console.log(
        this.outputFormatter.formatError("Failed to initialize MCP servers")
      );
      console.error(error);
    }
  }

  private async selectModel(): Promise<void> {
    try {
      console.log(
        this.outputFormatter.formatInfo("Loading available models...")
      );

      // Get available models from Ollama
      const availableModels = await this.getAvailableModels();

      if (availableModels.length === 0) {
        console.log(
          this.outputFormatter.formatError(
            "No models found. Make sure Ollama is running and has models installed."
          )
        );
        console.log(
          this.outputFormatter.formatInfo(
            "Install a model with: ollama pull llama3.2"
          )
        );
        return;
      }

      // Show current model if it exists in the list
      const currentModelIndex = availableModels.findIndex(
        (model) => model.value === this.config.model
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

      console.log(this.outputFormatter.formatModelSelection(selectedModel));
    } catch (error) {
      console.log(this.outputFormatter.formatError("Failed to load models"));
      console.log(
        this.outputFormatter.formatInfo(
          `Using default model: ${this.config.model}`
        )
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
        .filter((model: any) => {
          const modelName = model.name.toLowerCase();
          // Filter out embedding models and other non-chat models
          return (
            !modelName.includes("embed") &&
            !modelName.includes("bge") &&
            !modelName.includes("mxbai")
          );
        })
        .map((model: any) => ({
          name: `${model.name} (${this.formatModelSize(model.size)})`,
          value: model.name,
        }));
    } catch (error) {
      // Fallback to common models if API fails
      console.log(
        this.outputFormatter.formatInfo(
          "Could not fetch models from Ollama API, using common models list"
        )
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

  private async handleCommand(input: string): Promise<void> {
    const { command, args } = CommandParser.parseCommand(input);

    switch (command) {
      case "help":
        const baseCommands = [
          "/help - Show available commands",
          "/clear - Clear chat history",
          "/model <name> - Change AI model",
          "/config - Show current configuration",
          "/quit - Exit the application",
        ];
        console.log(this.outputFormatter.formatHelp(baseCommands));
        break;

      case "clear":
        this.chat.clear();
        console.clear();
        console.log(this.outputFormatter.formatSuccess("Chat history cleared"));
        break;

      case "model":
        await this.handleModelCommand(args);
        break;

      case "config":
        console.log(this.outputFormatter.formatConfig(this.config));
        break;

      case "list-tools":
        if (this.toolMapping) {
          console.log(
            this.outputFormatter.formatToolsList(this.toolMapping.toolMapping)
          );
        } else {
          console.log(
            this.outputFormatter.formatInfo("No MCP tools available")
          );
        }
        break;

      case "list-servers":
        if (this.serverClients.length > 0) {
          console.log(
            this.outputFormatter.formatServersList(this.serverClients)
          );
        } else {
          console.log(
            this.outputFormatter.formatInfo("No MCP servers connected")
          );
        }
        break;

      case "reload-servers":
        await this.reloadMCPServers();
        break;

      case "quit":
      case "exit":
        this.isRunning = false;
        console.log(this.outputFormatter.formatInfo("Goodbye! 👋"));
        break;

      default:
        console.log(
          this.outputFormatter.formatError(`Unknown command: /${command}`)
        );
        console.log(
          this.outputFormatter.formatInfo(
            "Type /help to see available commands"
          )
        );
    }
  }

  private async handleModelCommand(args: string[]): Promise<void> {
    if (args.length === 0) {
      console.log(
        this.outputFormatter.formatInfo(`Current model: ${this.config.model}`)
      );
    } else {
      const newModel = args[0];
      if (!newModel) {
        console.log(
          this.outputFormatter.formatError("Model name cannot be empty")
        );
        return;
      }
      console.log(
        this.outputFormatter.formatInfo(
          `Checking model availability: ${newModel}`
        )
      );

      const isAvailable = await this.chatService.isModelAvailable(newModel);
      if (isAvailable) {
        this.config = Configuration.withModel(newModel);
        console.log(
          this.outputFormatter.formatSuccess(`Model changed to: ${newModel}`)
        );
      } else {
        console.log(
          this.outputFormatter.formatError(
            `Model '${newModel}' is not available`
          )
        );
      }
    }
  }

  private async reloadMCPServers(): Promise<void> {
    console.log(this.outputFormatter.formatInfo("Reloading MCP servers..."));

    // Disconnect existing servers
    await this.mcpService.disconnectServers(this.serverClients);

    // Reinitialize
    await this.initializeMCPServers();

    console.log(this.outputFormatter.formatSuccess("MCP servers reloaded"));
  }

  private async handleMessage(input: string): Promise<void> {
    console.log(this.outputFormatter.formatUserMessage(input));

    try {
      // Show thinking indicator
      process.stdout.write(this.outputFormatter.formatThinking());

      // Prepare messages for AI with system prompt
      const systemPrompt = {
        role: "system" as const,
        content: `You are a helpful AI assistant. You have access to tools, but only use them when specifically needed.

For simple greetings like "hi", "hello", or general conversation, just respond naturally without using any tools.

Only use tools when the user explicitly asks for something that requires them, such as:
- Time conversions or timezone queries
- File operations  
- Data lookups
- Specific calculations

Respond conversationally and helpfully.`,
      };

      const userMessage = { role: "user" as const, content: input };
      const messages = [
        systemPrompt,
        ...this.chat.messages.map((m) => ({
          role: m.role as "user" | "assistant" | "system",
          content: m.content,
        })),
        userMessage,
      ];

      // Stream the response with MCP tools if available
      process.stdout.write("\r\x1b[K"); // Clear thinking line
      process.stdout.write(this.outputFormatter.formatStreamingStart());

      const result = streamText({
        model: ollama(this.config.model),
        messages,
        tools: this.toolMapping?.aiTools || {},
        stopWhen: stepCountIs(5),
        onStepFinish: async ({ toolResults }) => {
          if (toolResults.length) {
            console.log(
              "\n" + this.outputFormatter.formatToolResult(toolResults)
            );
          }
        },
      });

      let fullResponse = "";
      let hasContent = false;

      for await (const delta of result.textStream) {
        if (!hasContent) {
          hasContent = true;
        }
        fullResponse += delta;
        process.stdout.write(delta);
      }

      if (hasContent) {
        console.log(); // New line after streaming

        // Add messages to chat history
        this.chat.addMessage({
          id: crypto.randomUUID(),
          content: input,
          role: "user",
          timestamp: new Date(),
        });

        this.chat.addMessage({
          id: crypto.randomUUID(),
          content: fullResponse,
          role: "assistant",
          timestamp: new Date(),
        });
      } else {
        console.log(
          "\r\x1b[K" + this.outputFormatter.formatError("No response received")
        );
      }
    } catch (error: any) {
      console.log(
        "\r\x1b[K" +
          this.outputFormatter.formatError(
            error.message || "Failed to get AI response"
          )
      );

      if (error.code === "CONNECTION_ERROR") {
        console.log(
          this.outputFormatter.formatInfo(
            "Make sure Ollama is running: ollama serve"
          )
        );
      } else if (error.code === "MODEL_ERROR") {
        console.log(
          this.outputFormatter.formatInfo(
            `Try installing the model: ollama pull ${this.config.model}`
          )
        );
      }
    }
  }

  private async cleanup(): Promise<void> {
    if (this.serverClients.length > 0) {
      console.log(
        this.outputFormatter.formatInfo("Disconnecting MCP servers...")
      );
      await this.mcpService.disconnectServers(this.serverClients);
    }
    this.inputHandler.close();
  }

  stop(): void {
    this.isRunning = false;
  }

  // Method to update MCP configuration
  updateMCPConfig(config: MCPServersConfiguration): void {
    this.mcpConfig = config;
  }
}
