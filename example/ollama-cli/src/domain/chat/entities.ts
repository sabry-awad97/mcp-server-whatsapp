/**
 * Domain entities for the chat application
 * Filename: entities.ts
 * Folder: /src/domain/chat/
 */

import type { Message, ChatSession, ChatConfig } from "./types.js";

export class ChatMessage implements Message {
  constructor(
    public readonly id: string,
    public readonly content: string,
    public readonly role: "user" | "assistant" | "system",
    public readonly timestamp: Date = new Date(),
  ) {}

  static createUserMessage(content: string): ChatMessage {
    return new ChatMessage(crypto.randomUUID(), content, "user");
  }

  static createAssistantMessage(content: string): ChatMessage {
    return new ChatMessage(crypto.randomUUID(), content, "assistant");
  }

  static createSystemMessage(content: string): ChatMessage {
    return new ChatMessage(crypto.randomUUID(), content, "system");
  }
}

export class Chat implements ChatSession {
  constructor(
    public readonly id: string,
    public messages: Message[] = [],
    public readonly createdAt: Date = new Date(),
    public updatedAt: Date = new Date(),
  ) {}

  addMessage(message: Message): void {
    this.messages.push(message);
    this.updatedAt = new Date();
  }

  getLastMessages(count: number): Message[] {
    return this.messages.slice(-count);
  }

  clear(): void {
    this.messages = [];
    this.updatedAt = new Date();
  }

  static create(): Chat {
    return new Chat(crypto.randomUUID());
  }
}

export class Configuration implements ChatConfig {
  constructor(
    public model: string = "llama3.2",
    public temperature: number = 0.7,
    public maxTokens: number = 2048,
    public systemPrompt: string = "You are a helpful AI assistant.",
  ) {}

  static default(): Configuration {
    return new Configuration();
  }

  static withModel(model: string): Configuration {
    return new Configuration(model);
  }
}
