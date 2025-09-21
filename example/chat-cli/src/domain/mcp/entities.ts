/**
 * Domain entities for MCP functionality
 * Filename: entities.ts
 * Folder: /src/domain/mcp/
 */

import { z } from "zod";
import type {
  EnhancedMCPTool,
  MCPError,
  MCPServerConfig,
  MCPServersConfig,
  MCPTool,
} from "./types.js";

// Zod schemas for validation
export const ServerConfigSchema = z.object({
  command: z.string().min(1, "Command cannot be empty"),
  args: z.array(z.string()).optional().default([]),
  env: z.record(z.string(), z.string()).optional(),
  disabled: z.boolean().optional().default(false),
});

export const ServersConfigSchema = z.object({
  mcpServers: z.record(z.string(), ServerConfigSchema),
});

export class MCPServerConfiguration implements MCPServerConfig {
  constructor(
    public readonly command: string,
    public readonly args: string[] = [],
    public readonly env: Record<string, string> = {},
    public readonly disabled: boolean = false,
  ) {}

  static fromConfig(config: unknown): MCPServerConfiguration {
    const validated = ServerConfigSchema.parse(config);
    return new MCPServerConfiguration(
      validated.command,
      validated.args,
      validated.env,
      validated.disabled,
    );
  }

  static validate(config: unknown): boolean {
    try {
      ServerConfigSchema.parse(config);
      return true;
    } catch {
      return false;
    }
  }
}

export class MCPServersConfiguration implements MCPServersConfig {
  constructor(public readonly mcpServers: Record<string, MCPServerConfig>) {}

  static fromConfig(config: unknown): MCPServersConfiguration {
    const validated = ServersConfigSchema.parse(config);
    const servers: Record<string, MCPServerConfig> = {};

    for (const [name, serverConfig] of Object.entries(validated.mcpServers)) {
      servers[name] = MCPServerConfiguration.fromConfig(serverConfig);
    }

    return new MCPServersConfiguration(servers);
  }

  static default(): MCPServersConfiguration {
    return new MCPServersConfiguration({
      time: new MCPServerConfiguration("mcp-server-time", []),
    });
  }

  getEnabledServers(): Record<string, MCPServerConfig> {
    const enabled: Record<string, MCPServerConfig> = {};
    for (const [name, config] of Object.entries(this.mcpServers)) {
      if (!config.disabled) {
        enabled[name] = config;
      }
    }
    return enabled;
  }

  getServerNames(): string[] {
    return Object.keys(this.mcpServers);
  }

  getEnabledServerNames(): string[] {
    return Object.keys(this.getEnabledServers());
  }
}

export class MCPToolEntity implements MCPTool {
  constructor(
    public readonly name: string,
    public readonly serverName: string,
    public readonly description?: string,
    public readonly inputSchema?: unknown,
  ) {}

  static fromMCPTool(tool: any, serverName: string): MCPToolEntity {
    return new MCPToolEntity(
      tool.name,
      serverName,
      tool.description,
      tool.inputSchema,
    );
  }
}

export class EnhancedMCPToolEntity implements EnhancedMCPTool {
  constructor(
    public readonly name: string,
    public readonly originalName: string,
    public readonly uniqueName: string,
    public readonly serverName: string,
    public readonly description?: string,
    public readonly inputSchema?: unknown,
  ) {}

  static fromMCPTool(tool: MCPTool, uniqueName: string): EnhancedMCPToolEntity {
    return new EnhancedMCPToolEntity(
      tool.name,
      tool.name,
      uniqueName,
      tool.serverName,
      tool.description,
      tool.inputSchema,
    );
  }

  hasNameConflict(): boolean {
    return this.name !== this.uniqueName;
  }

  getDisplayName(): string {
    return this.hasNameConflict()
      ? `${this.uniqueName} (${this.originalName})`
      : this.uniqueName;
  }
}

export class MCPToolNameResolver {
  private existingNames = new Set<string>();
  private conflicts: string[] = [];

  createUniqueToolName(toolName: string, serverName: string): string {
    if (!this.existingNames.has(toolName)) {
      this.existingNames.add(toolName);
      return toolName;
    }

    // If there's a conflict, prefix with server name
    const prefixedName = `${serverName}_${toolName}`;
    if (!this.existingNames.has(prefixedName)) {
      this.existingNames.add(prefixedName);
      this.conflicts.push(`${toolName} → ${prefixedName} (from ${serverName})`);
      return prefixedName;
    }

    // If still conflicts, add a counter
    let counter = 1;
    let uniqueName = `${serverName}_${toolName}_${counter}`;
    while (this.existingNames.has(uniqueName)) {
      counter++;
      uniqueName = `${serverName}_${toolName}_${counter}`;
    }

    this.existingNames.add(uniqueName);
    this.conflicts.push(`${toolName} → ${uniqueName} (from ${serverName})`);
    return uniqueName;
  }

  getConflicts(): string[] {
    return [...this.conflicts];
  }

  hasConflicts(): boolean {
    return this.conflicts.length > 0;
  }

  reset(): void {
    this.existingNames.clear();
    this.conflicts = [];
  }
}

export class MCPErrorEntity implements MCPError {
  constructor(
    public readonly code: MCPError["code"],
    public readonly message: string,
    public readonly serverName?: string,
    public readonly details?: unknown,
  ) {}

  static connectionError(
    serverName: string,
    details?: unknown,
  ): MCPErrorEntity {
    return new MCPErrorEntity(
      "CONNECTION_ERROR",
      `Failed to connect to MCP server: ${serverName}`,
      serverName,
      details,
    );
  }

  static validationError(
    message: string,
    serverName?: string,
    details?: unknown,
  ): MCPErrorEntity {
    return new MCPErrorEntity("VALIDATION_ERROR", message, serverName, details);
  }

  static toolExecutionError(
    toolName: string,
    serverName: string,
    details?: unknown,
  ): MCPErrorEntity {
    return new MCPErrorEntity(
      "TOOL_EXECUTION_ERROR",
      `Tool execution failed: ${toolName} on ${serverName}`,
      serverName,
      details,
    );
  }

  static unknownError(
    message: string,
    serverName?: string,
    details?: unknown,
  ): MCPErrorEntity {
    return new MCPErrorEntity("UNKNOWN_ERROR", message, serverName, details);
  }
}
