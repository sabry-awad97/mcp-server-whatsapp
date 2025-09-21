/**
 * Domain types for MCP (Model Context Protocol) functionality
 * Filename: types.ts
 * Folder: /src/domain/mcp/
 */

import type { Client } from "@modelcontextprotocol/sdk/client/index.js";
import type { ToolSet } from "ai";

export interface MCPServerConfig {
  command: string;
  args?: string[];
  env?: Record<string, string>;
  disabled?: boolean;
}

export interface MCPServersConfig {
  mcpServers: Record<string, MCPServerConfig>;
}

export interface MCPServerClient {
  client: Client;
  serverName: string;
  isConnected: boolean;
}

export interface MCPTool {
  name: string;
  description?: string;
  inputSchema?: unknown;
  serverName: string;
}

export interface EnhancedMCPTool extends MCPTool {
  originalName: string;
  uniqueName: string;
  hasNameConflict(): boolean;
  getDisplayName(): string;
}

export interface MCPToolMapping {
  aiTools: ToolSet;
  toolMapping: Map<string, EnhancedMCPTool>;
}

export interface MCPConnectionResult {
  serverClients: MCPServerClient[];
  allTools: MCPTool[];
  connectedCount: number;
  failedCount: number;
}

export type MCPError = {
  code:
    | "CONNECTION_ERROR"
    | "VALIDATION_ERROR"
    | "TOOL_EXECUTION_ERROR"
    | "UNKNOWN_ERROR";
  message: string;
  serverName?: string;
  details?: unknown;
};

export interface MCPToolExecutionResult {
  success: boolean;
  result?: any;
  error?: MCPError;
  toolName: string;
  serverName: string;
  executionTime: number;
}
