/**
 * Chat service for handling AI interactions
 * Filename: chat-service.ts
 * Folder: /src/application/services/
 */

import { generateText, streamText } from "ai";
import { ollama } from "ollama-ai-provider-v2";
import {
  Chat,
  ChatMessage,
  Configuration,
} from "../../domain/chat/entities.js";
import type { ChatError, Message } from "../../domain/chat/types.js";

export interface IChatService {
  sendMessage(
    chat: Chat,
    message: string,
    config: Configuration,
  ): Promise<string>;
  streamMessage(
    chat: Chat,
    message: string,
    config: Configuration,
  ): AsyncIterable<string>;
  isModelAvailable(model: string): Promise<boolean>;
}

export class OllamaChatService implements IChatService {
  private readonly provider = ollama;

  async sendMessage(
    chat: Chat,
    message: string,
    config: Configuration,
  ): Promise<string> {
    try {
      const userMessage = ChatMessage.createUserMessage(message);
      chat.addMessage(userMessage);

      const messages = this.formatMessagesForAI(chat.messages, config);

      const { text } = await generateText({
        model: this.provider(config.model),
        providerOptions: { ollama: { think: false } },
        messages,
        temperature: config.temperature,
        maxOutputTokens: config.maxTokens,
      });

      const assistantMessage = ChatMessage.createAssistantMessage(text);
      chat.addMessage(assistantMessage);

      return text;
    } catch (error) {
      throw this.handleError(error);
    }
  }

  async *streamMessage(
    chat: Chat,
    message: string,
    config: Configuration,
  ): AsyncIterable<string> {
    try {
      const userMessage = ChatMessage.createUserMessage(message);
      chat.addMessage(userMessage);

      const messages = this.formatMessagesForAI(chat.messages, config);

      const { textStream } = streamText({
        model: this.provider(config.model),
        providerOptions: { ollama: { think: false } },
        messages,
        temperature: config.temperature,
        maxOutputTokens: config.maxTokens,
      });

      let fullResponse = "";
      for await (const delta of textStream) {
        fullResponse += delta;
        yield delta;
      }

      const assistantMessage = ChatMessage.createAssistantMessage(fullResponse);
      chat.addMessage(assistantMessage);
    } catch (error) {
      throw this.handleError(error);
    }
  }

  async isModelAvailable(model: string): Promise<boolean> {
    try {
      await generateText({
        model: this.provider(model),
        providerOptions: { ollama: { think: false } },
        messages: [{ role: "user", content: "test" }],
        maxOutputTokens: 1,
      });
      return true;
    } catch {
      return false;
    }
  }

  private formatMessagesForAI(messages: Message[], config: Configuration) {
    const formattedMessages = messages
      .filter((msg) => msg.role !== "system")
      .map((msg) => ({
        role: msg.role as "user" | "assistant",
        content: msg.content,
      }));

    // Add system prompt if provided
    if (config.systemPrompt) {
      formattedMessages.unshift({
        role: "user" as const,
        content: `System: ${config.systemPrompt}`,
      });
    }

    return formattedMessages;
  }

  private handleError(error: unknown): ChatError {
    if (error instanceof Error) {
      if (error.message.includes("connection")) {
        return {
          code: "CONNECTION_ERROR",
          message: "Failed to connect to Ollama. Make sure Ollama is running.",
          details: error,
        };
      }
      if (error.message.includes("model")) {
        return {
          code: "MODEL_ERROR",
          message: "Model not found or unavailable.",
          details: error,
        };
      }
      return {
        code: "UNKNOWN_ERROR",
        message: error.message,
        details: error,
      };
    }
    return {
      code: "UNKNOWN_ERROR",
      message: "An unknown error occurred",
      details: error,
    };
  }
}
