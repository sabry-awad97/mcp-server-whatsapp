/**
 * Configuration loader for MCP and application settings
 * Filename: config-loader.ts
 * Folder: /src/infrastructure/config/
 */

import { readFileSync, existsSync } from "fs";
import { join } from "path";
import { MCPServersConfiguration } from "../../domain/mcp/entities.js";
import type { MCPServersConfig } from "../../domain/mcp/types.js";

export interface IConfigLoader {
  loadMCPConfig(configPath?: string): MCPServersConfiguration;
  getDefaultMCPConfigPath(): string;
}

export class ConfigLoader implements IConfigLoader {
  private readonly defaultConfigPath = join(
    process.cwd(),
    "config",
    "mcp-config.json",
  );

  loadMCPConfig(configPath?: string): MCPServersConfiguration {
    const path = configPath || this.defaultConfigPath;

    try {
      if (!existsSync(path)) {
        console.warn(
          `MCP config file not found at ${path}, using default configuration`,
        );
        return MCPServersConfiguration.default();
      }

      const configContent = readFileSync(path, "utf-8");
      const configData = JSON.parse(configContent) as MCPServersConfig;

      return MCPServersConfiguration.fromConfig(configData);
    } catch (error) {
      console.error(`Failed to load MCP config from ${path}:`, error);
      console.warn("Using default MCP configuration");
      return MCPServersConfiguration.default();
    }
  }

  getDefaultMCPConfigPath(): string {
    return this.defaultConfigPath;
  }

  static createDefaultConfig(): MCPServersConfig {
    return {
      mcpServers: {
        time: {
          command: "mcp-server-time",
          args: [],
          disabled: false,
        },
      },
    };
  }
}
