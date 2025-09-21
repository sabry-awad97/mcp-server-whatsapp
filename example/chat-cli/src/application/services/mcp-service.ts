/**
 * MCP service for handling Model Context Protocol server connections and tools
 * Filename: mcp-service.ts
 * Folder: /src/application/services/
 */

import { Client } from "@modelcontextprotocol/sdk/client/index.js";
import { StdioClientTransport } from "@modelcontextprotocol/sdk/client/stdio.js";
import { jsonSchema, type ToolSet } from "ai";
import {
  MCPServerConfiguration,
  MCPServersConfiguration,
  MCPToolEntity,
  EnhancedMCPToolEntity,
  MCPToolNameResolver,
  MCPErrorEntity,
} from "../../domain/mcp/entities.js";
import type {
  MCPServerClient,
  MCPConnectionResult,
  MCPToolMapping,
  MCPTool,
  MCPServersConfig,
  MCPToolExecutionResult,
} from "../../domain/mcp/types.js";

export interface IMCPService {
  connectToServers(config: MCPServersConfig): Promise<MCPConnectionResult>;
  createToolMapping(
    serverClients: MCPServerClient[],
    tools: MCPTool[],
  ): MCPToolMapping;
  executeTool(
    toolName: string,
    args: Record<string, any>,
    toolMapping: Map<string, EnhancedMCPToolEntity>,
    serverClients: MCPServerClient[],
  ): Promise<MCPToolExecutionResult>;
  disconnectServers(serverClients: MCPServerClient[]): Promise<void>;
}

export class MCPService implements IMCPService {
  async connectToServers(
    config: MCPServersConfig,
  ): Promise<MCPConnectionResult> {
    const serverClients: MCPServerClient[] = [];
    const allTools: MCPTool[] = [];
    let connectedCount = 0;
    let failedCount = 0;

    const serversConfig = MCPServersConfiguration.fromConfig(config);
    const enabledServers = serversConfig.getEnabledServers();

    for (const [serverName, rawConfig] of Object.entries(enabledServers)) {
      try {
        const serverConfig = MCPServerConfiguration.fromConfig(rawConfig);
        const serverClient = await this.connectToServer(
          serverName,
          serverConfig,
        );

        if (serverClient) {
          serverClients.push(serverClient);
          const tools = await this.getServerTools(serverClient);
          allTools.push(...tools);
          connectedCount++;
        } else {
          failedCount++;
        }
      } catch (error) {
        console.error(`Failed to connect to server ${serverName}:`, error);
        failedCount++;
      }
    }

    return {
      serverClients,
      allTools,
      connectedCount,
      failedCount,
    };
  }

  private async connectToServer(
    serverName: string,
    config: MCPServerConfiguration,
  ): Promise<MCPServerClient | null> {
    try {
      const transport = new StdioClientTransport({
        command: config.command,
        args: config.args,
        env: config.env,
      });

      const client = new Client({
        name: "ollama-cli-client",
        version: "1.0.0",
      });

      await client.connect(transport);

      return {
        client,
        serverName,
        isConnected: true,
      };
    } catch (error) {
      throw MCPErrorEntity.connectionError(serverName, error);
    }
  }

  private async getServerTools(
    serverClient: MCPServerClient,
  ): Promise<MCPTool[]> {
    try {
      const { tools } = await serverClient.client.listTools();
      return tools.map((tool) =>
        MCPToolEntity.fromMCPTool(tool, serverClient.serverName),
      );
    } catch (error) {
      throw MCPErrorEntity.unknownError(
        `Failed to list tools for server: ${serverClient.serverName}`,
        serverClient.serverName,
        error,
      );
    }
  }

  createToolMapping(
    serverClients: MCPServerClient[],
    tools: MCPTool[],
  ): MCPToolMapping {
    const toolMapping = new Map<string, EnhancedMCPToolEntity>();
    const nameResolver = new MCPToolNameResolver();

    // Create enhanced tools with unique names
    const enhancedTools: EnhancedMCPToolEntity[] = tools.map((tool) => {
      const uniqueName = nameResolver.createUniqueToolName(
        tool.name,
        tool.serverName,
      );
      return EnhancedMCPToolEntity.fromMCPTool(tool, uniqueName);
    });

    // Create AI tools
    const aiTools = enhancedTools.reduce((acc, tool) => {
      const serverClient = serverClients.find(
        (sc) => sc.serverName === tool.serverName,
      );
      if (!serverClient) {
        console.warn(`No client found for server: ${tool.serverName}`);
        return acc;
      }

      toolMapping.set(tool.uniqueName, tool);

      acc[tool.uniqueName] = {
        description: `${tool.description ?? "No description"} [from ${tool.serverName}]`,
        inputSchema: jsonSchema(tool.inputSchema),
        execute: async (args: Record<string, any>) => {
          const result = await this.executeToolInternal(
            tool,
            args,
            serverClient,
          );
          if (!result.success && result.error) {
            throw new Error(result.error.message);
          }
          return result.result;
        },
      };

      return acc;
    }, {} as ToolSet);

    return { aiTools, toolMapping };
  }

  async executeToolInternal(
    tool: EnhancedMCPToolEntity,
    args: Record<string, any>,
    serverClient: MCPServerClient,
  ): Promise<MCPToolExecutionResult> {
    const startTime = Date.now();

    try {
      const result = await serverClient.client.callTool({
        name: tool.originalName, // Use original name for the actual call
        arguments: args,
      });

      return {
        success: true,
        result,
        toolName: tool.uniqueName,
        serverName: tool.serverName,
        executionTime: Date.now() - startTime,
      };
    } catch (error) {
      const mcpError = MCPErrorEntity.toolExecutionError(
        tool.uniqueName,
        tool.serverName,
        error,
      );

      return {
        success: false,
        error: mcpError,
        toolName: tool.uniqueName,
        serverName: tool.serverName,
        executionTime: Date.now() - startTime,
      };
    }
  }

  async executeTool(
    toolName: string,
    args: Record<string, any>,
    toolMapping: Map<string, EnhancedMCPToolEntity>,
    serverClients: MCPServerClient[],
  ): Promise<MCPToolExecutionResult> {
    const tool = toolMapping.get(toolName);
    if (!tool) {
      return {
        success: false,
        error: MCPErrorEntity.validationError(`Tool not found: ${toolName}`),
        toolName,
        serverName: "unknown",
        executionTime: 0,
      };
    }

    const serverClient = serverClients.find(
      (sc) => sc.serverName === tool.serverName,
    );
    if (!serverClient) {
      return {
        success: false,
        error: MCPErrorEntity.connectionError(tool.serverName),
        toolName,
        serverName: tool.serverName,
        executionTime: 0,
      };
    }

    return this.executeToolInternal(tool, args, serverClient);
  }

  async disconnectServers(serverClients: MCPServerClient[]): Promise<void> {
    const disconnectPromises = serverClients.map(async (serverClient) => {
      try {
        if (serverClient.isConnected) {
          await serverClient.client.close();
          serverClient.isConnected = false;
        }
      } catch (error) {
        console.error(
          `Error disconnecting from ${serverClient.serverName}:`,
          error,
        );
      }
    });

    await Promise.all(disconnectPromises);
  }
}
