package ports

import (
	"context"
)

// MCPServer defines the interface for MCP protocol operations
type MCPServer interface {
	// Server lifecycle
	Start(transport string) error
	Stop() error
	IsRunning() bool

	// Tool management
	RegisterTool(tool Tool, handler ToolHandler) error
	UnregisterTool(toolName string) error
	GetRegisteredTools() []string

	// Capabilities
	GetCapabilities() Capabilities
	SetCapabilities(capabilities Capabilities) error

	// Request handling
	HandleRequest(ctx context.Context, request *MCPRequest) (*MCPResponse, error)

	// Transport management
	SetTransport(transport Transport) error
	GetTransport() Transport
}

// Tool represents an MCP tool definition
type Tool struct {
	Name         string         `json:"name"`
	Description  string         `json:"description"`
	InputSchema  map[string]any `json:"inputSchema"`
	OutputSchema map[string]any `json:"outputSchema,omitempty"`
}

// ToolHandler defines the function signature for tool handlers
type ToolHandler func(ctx context.Context, params map[string]any) (any, error)

// Capabilities represents MCP server capabilities
type Capabilities struct {
	Tools        []Tool              `json:"tools"`
	Resources    []Resource          `json:"resources,omitempty"`
	Prompts      []Prompt            `json:"prompts,omitempty"`
	Sampling     *SamplingCapability `json:"sampling,omitempty"`
	Logging      *LoggingCapability  `json:"logging,omitempty"`
	Experimental map[string]any      `json:"experimental,omitempty"`
}

// Resource represents an MCP resource
type Resource struct {
	URI         string `json:"uri"`
	Name        string `json:"name"`
	Description string `json:"description,omitempty"`
	MimeType    string `json:"mimeType,omitempty"`
}

// Prompt represents an MCP prompt
type Prompt struct {
	Name        string           `json:"name"`
	Description string           `json:"description,omitempty"`
	Arguments   []PromptArgument `json:"arguments,omitempty"`
}

// PromptArgument represents a prompt argument
type PromptArgument struct {
	Name        string `json:"name"`
	Description string `json:"description,omitempty"`
	Required    bool   `json:"required,omitempty"`
}

// SamplingCapability represents sampling capabilities
type SamplingCapability struct {
	Supported bool `json:"supported"`
}

// LoggingCapability represents logging capabilities
type LoggingCapability struct {
	Supported bool `json:"supported"`
}

// MCPRequest represents an MCP protocol request
type MCPRequest struct {
	JSONRPC string         `json:"jsonrpc"`
	ID      any            `json:"id"`
	Method  string         `json:"method"`
	Params  map[string]any `json:"params,omitempty"`
}

// MCPResponse represents an MCP protocol response
type MCPResponse struct {
	JSONRPC string    `json:"jsonrpc"`
	ID      any       `json:"id"`
	Result  any       `json:"result,omitempty"`
	Error   *MCPError `json:"error,omitempty"`
}

// MCPError represents an MCP protocol error
type MCPError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
	Data    any    `json:"data,omitempty"`
}

// Transport defines the interface for MCP transport mechanisms
type Transport interface {
	// Transport lifecycle
	Start() error
	Stop() error
	IsConnected() bool

	// Message handling
	Send(message []byte) error
	Receive() ([]byte, error)

	// Connection management
	SetMessageHandler(handler MessageHandler) error
	GetConnectionInfo() *ConnectionInfo
}

// MessageHandler defines the function signature for message handlers
type MessageHandler func(message []byte) error

// ConnectionInfo represents connection information
type ConnectionInfo struct {
	Type        string            `json:"type"` // "stdio", "http", "websocket"
	Address     string            `json:"address,omitempty"`
	Port        int               `json:"port,omitempty"`
	Connected   bool              `json:"connected"`
	ConnectedAt string            `json:"connected_at,omitempty"`
	Metadata    map[string]string `json:"metadata,omitempty"`
}

// ToolResult represents the result of a tool execution
type ToolResult struct {
	Content []ContentBlock `json:"content"`
	IsError bool           `json:"isError,omitempty"`
}

// ContentBlock represents a content block in tool results
type ContentBlock struct {
	Type string `json:"type"`
	Text string `json:"text,omitempty"`
	Data any    `json:"data,omitempty"`
}

// MCPToolRequest represents a tool execution request
type MCPToolRequest struct {
	Name      string         `json:"name"`
	Arguments map[string]any `json:"arguments,omitempty"`
}

// MCPToolResponse represents a tool execution response
type MCPToolResponse struct {
	Content []ContentBlock `json:"content"`
	IsError bool           `json:"isError,omitempty"`
	Meta    map[string]any `json:"_meta,omitempty"`
}
