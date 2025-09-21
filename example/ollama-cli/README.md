# 🤖 Ollama CLI Chat with MCP Support

A fully functional, real-time CLI chat interface powered by Ollama AI with **Model Context Protocol (MCP)** support, built with Bun, TypeScript, and the AI SDK. This application demonstrates clean architecture principles with Domain-Driven Design (DDD) and SOLID principles.

## ✨ Features

### Core Features

- **Real-time AI Chat**: Interactive CLI interface with streaming responses
- **Multiple AI Models**: Support for various Ollama models (llama3.2, codellama, etc.)
- **Clean Architecture**: Follows DDD and SOLID principles
- **Type Safety**: Full TypeScript support with strict type checking
- **Build Automation**: Comprehensive Makefile for all development tasks
- **Colorful Output**: Beautiful CLI interface with colored output
- **Command System**: Built-in commands for configuration and control
- **Error Handling**: Robust error handling with helpful messages
- **Graceful Shutdown**: Proper cleanup on exit

### 🌐 MCP (Model Context Protocol) Features

- **Multi-Server Support**: Connect to multiple MCP servers simultaneously
- **Tool Integration**: Seamlessly use external tools through MCP servers
- **Dynamic Tool Loading**: Automatically discover and load tools from connected servers
- **Tool Name Conflict Resolution**: Smart handling of duplicate tool names across servers
- **Server Management**: Connect, disconnect, and reload MCP servers on-the-fly
- **Configuration-Driven**: JSON-based server configuration with validation
- **Real-time Tool Execution**: Execute tools with streaming feedback and results
- **Enhanced UI**: Beautiful visualization of tool executions and results

### Available Commands

#### Basic Commands

| Command         | Description                |
| --------------- | -------------------------- |
| `/help`         | Show available commands    |
| `/clear`        | Clear chat history         |
| `/model <name>` | Change AI model            |
| `/config`       | Show current configuration |
| `/quit`         | Exit the application       |

#### MCP Commands

| Command           | Description                   |
| ----------------- | ----------------------------- |
| `/list-tools`     | List all available MCP tools  |
| `/list-servers`   | List connected MCP servers    |
| `/reload-servers` | Reload MCP server connections |

## 🚀 Quick Start

### Prerequisites

- [Bun](https://bun.sh/) runtime
- [Ollama](https://ollama.ai/) installed

## 🔧 Configuration

### AI Model Configuration

The application uses `llama3.2` by default. You can change models using:

```bash
# In the CLI
> /model codellama
> /model llama2
> /model mistral
```

### 🌐 MCP Server Configuration

MCP servers are configured via the `config/mcp-config.json` file:

```json
{
  "mcpServers": {
    "time": {
      "command": "mcp-server-time",
      "args": [],
      "disabled": false
    },
    "filesystem": {
      "command": "mcp-server-filesystem",
      "args": ["--root", "/path/to/directory"],
      "env": {
        "CUSTOM_VAR": "value"
      },
      "disabled": false
    }
  }
}
```

#### Server Configuration Options

- **`command`**: The executable command for the MCP server
- **`args`**: Array of command-line arguments (optional)
- **`env`**: Environment variables for the server (optional)
- **`disabled`**: Set to `true` to disable the server (optional, default: false)

#### Popular MCP Servers

- **mcp-server-time**: Provides time-related tools
- **mcp-server-filesystem**: File system operations
- **mcp-server-git**: Git repository operations
- **mcp-server-sqlite**: SQLite database operations
- **mcp-server-fetch**: HTTP request tools

### Environment Variables

Configure the application using environment variables (create `.env` from `.env.example`):

- `OLLAMA_HOST`: Ollama server host (default: localhost:11434)
- `DEFAULT_MODEL`: Default AI model (default: llama3.2)
- `MCP_CONFIG_PATH`: Path to MCP configuration file (default: ./config/mcp-config.json)
- `DEBUG`: Enable debug logging (default: false)
- `ENABLE_COLORS`: Enable colored output (default: true)

### Installation & Setup

```bash
# Clone and navigate to the project
cd example/ollama-cli

# Complete setup (install dependencies + check Ollama)
make setup

# Pull the default AI model
make ollama-pull

# Start chatting!
make run
```

### Alternative Setup

````bash
# Manual installation
bun install

# Check if Ollama is running
make ollama-check

```bash
bun run index.ts
````

This project was created using `bun init` in bun v1.2.19. [Bun](https://bun.com) is a fast all-in-one JavaScript runtime.
