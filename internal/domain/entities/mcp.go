package entities

import (
	"time"
)

// ServerInfo represents MCP server information
type ServerInfo struct {
	Name         string            `json:"name"`
	Version      string            `json:"version"`
	Description  string            `json:"description"`
	Author       string            `json:"author,omitempty"`
	License      string            `json:"license,omitempty"`
	Homepage     string            `json:"homepage,omitempty"`
	Capabilities ServerCapability  `json:"capabilities"`
	Metadata     map[string]string `json:"metadata,omitempty"`
	CreatedAt    time.Time         `json:"created_at"`
	UpdatedAt    time.Time         `json:"updated_at"`
}

// ServerCapability represents server capabilities
type ServerCapability struct {
	Tools        bool              `json:"tools"`
	Resources    bool              `json:"resources"`
	Prompts      bool              `json:"prompts"`
	Sampling     bool              `json:"sampling"`
	Logging      bool              `json:"logging"`
	Experimental map[string]bool   `json:"experimental,omitempty"`
	Limits       *CapabilityLimits `json:"limits,omitempty"`
}

// CapabilityLimits represents capability limits
type CapabilityLimits struct {
	MaxTools       int `json:"max_tools,omitempty"`
	MaxResources   int `json:"max_resources,omitempty"`
	MaxPrompts     int `json:"max_prompts,omitempty"`
	MaxRequestSize int `json:"max_request_size,omitempty"`
}

// ToolDefinition represents a tool definition entity
type ToolDefinition struct {
	ID           string                 `json:"id"`
	Name         string                 `json:"name"`
	Description  string                 `json:"description"`
	Version      string                 `json:"version,omitempty"`
	Category     string                 `json:"category,omitempty"`
	Tags         []string               `json:"tags,omitempty"`
	InputSchema  map[string]interface{} `json:"input_schema"`
	OutputSchema map[string]interface{} `json:"output_schema,omitempty"`
	Examples     []ToolExample          `json:"examples,omitempty"`
	Deprecated   bool                   `json:"deprecated,omitempty"`
	CreatedAt    time.Time              `json:"created_at"`
	UpdatedAt    time.Time              `json:"updated_at"`
}

// ToolExample represents a tool usage example
type ToolExample struct {
	Name        string                 `json:"name"`
	Description string                 `json:"description"`
	Input       map[string]interface{} `json:"input"`
	Output      interface{}            `json:"output"`
}

// ToolExecution represents a tool execution instance
type ToolExecution struct {
	ID          string                 `json:"id"`
	ToolName    string                 `json:"tool_name"`
	Arguments   map[string]interface{} `json:"arguments"`
	Result      interface{}            `json:"result,omitempty"`
	Error       *ExecutionError        `json:"error,omitempty"`
	Status      ExecutionStatus        `json:"status"`
	StartedAt   time.Time              `json:"started_at"`
	CompletedAt *time.Time             `json:"completed_at,omitempty"`
	Duration    time.Duration          `json:"duration,omitempty"`
	Metadata    map[string]string      `json:"metadata,omitempty"`
}

// ExecutionStatus represents the status of a tool execution
type ExecutionStatus string

const (
	ExecutionStatusPending   ExecutionStatus = "pending"
	ExecutionStatusRunning   ExecutionStatus = "running"
	ExecutionStatusCompleted ExecutionStatus = "completed"
	ExecutionStatusFailed    ExecutionStatus = "failed"
	ExecutionStatusCancelled ExecutionStatus = "cancelled"
)

// ExecutionError represents an execution error
type ExecutionError struct {
	Code    string      `json:"code"`
	Message string      `json:"message"`
	Details interface{} `json:"details,omitempty"`
}

// ResourceDefinition represents a resource entity
type ResourceDefinition struct {
	ID          string            `json:"id"`
	URI         string            `json:"uri"`
	Name        string            `json:"name"`
	Description string            `json:"description,omitempty"`
	MimeType    string            `json:"mime_type,omitempty"`
	Size        int64             `json:"size,omitempty"`
	Checksum    string            `json:"checksum,omitempty"`
	Tags        []string          `json:"tags,omitempty"`
	Metadata    map[string]string `json:"metadata,omitempty"`
	CreatedAt   time.Time         `json:"created_at"`
	UpdatedAt   time.Time         `json:"updated_at"`
}

// SessionInfo represents a client session
type SessionInfo struct {
	ID           string            `json:"id"`
	ClientInfo   ClientInfo        `json:"client_info"`
	ConnectedAt  time.Time         `json:"connected_at"`
	LastActivity time.Time         `json:"last_activity"`
	Status       SessionStatus     `json:"status"`
	Metadata     map[string]string `json:"metadata,omitempty"`
}

// ClientInfo represents client information
type ClientInfo struct {
	Name      string `json:"name"`
	Version   string `json:"version"`
	UserAgent string `json:"user_agent,omitempty"`
}

// SessionStatus represents session status
type SessionStatus string

const (
	SessionStatusActive       SessionStatus = "active"
	SessionStatusInactive     SessionStatus = "inactive"
	SessionStatusDisconnected SessionStatus = "disconnected"
)
