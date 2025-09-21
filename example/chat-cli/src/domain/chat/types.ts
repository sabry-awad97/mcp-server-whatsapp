/**
 * Domain types for the chat application
 * Filename: types.ts
 * Folder: /src/domain/chat/
 */

export interface Message {
  id: string;
  content: string;
  role: "user" | "assistant" | "system";
  timestamp: Date;
}

export interface ChatSession {
  id: string;
  messages: Message[];
  createdAt: Date;
  updatedAt: Date;
}

export interface AIProvider {
  name: string;
  model: string;
  available: boolean;
}

export interface ChatConfig {
  model: string;
  temperature?: number;
  maxTokens?: number;
  systemPrompt?: string;
}

export type ChatError = {
  code:
    | "CONNECTION_ERROR"
    | "MODEL_ERROR"
    | "VALIDATION_ERROR"
    | "UNKNOWN_ERROR";
  message: string;
  details?: unknown;
};
