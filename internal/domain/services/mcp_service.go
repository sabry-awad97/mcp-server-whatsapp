package services

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/sabry-awad97/mcp-server-whatsapp/internal/domain/entities"
	"github.com/sabry-awad97/mcp-server-whatsapp/internal/domain/ports"
)

// MCPService implements the core MCP server business logic
type MCPService struct {
	mu           sync.RWMutex
	serverInfo   *entities.ServerInfo
	tools        map[string]*entities.ToolDefinition
	toolHandlers map[string]ports.ToolHandler
	resources    map[string]*entities.ResourceDefinition
	sessions     map[string]*entities.SessionInfo
	transport    ports.Transport
	capabilities ports.Capabilities
	logger       Logger
}

// Logger interface for structured logging
type Logger interface {
	Info(msg string, fields ...interface{})
	Error(msg string, err error, fields ...interface{})
	Debug(msg string, fields ...interface{})
	Warn(msg string, fields ...interface{})
}

// NewMCPService creates a new MCP service instance
func NewMCPService(serverInfo *entities.ServerInfo, logger Logger) *MCPService {
	return &MCPService{
		serverInfo:   serverInfo,
		tools:        make(map[string]*entities.ToolDefinition),
		toolHandlers: make(map[string]ports.ToolHandler),
		resources:    make(map[string]*entities.ResourceDefinition),
		sessions:     make(map[string]*entities.SessionInfo),
		logger:       logger,
		capabilities: ports.Capabilities{
			Tools:     []ports.Tool{},
			Resources: []ports.Resource{},
			Prompts:   []ports.Prompt{},
		},
	}
}

// RegisterTool registers a new tool with its handler
func (s *MCPService) RegisterTool(tool *entities.ToolDefinition, handler ports.ToolHandler) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if tool.Name == "" {
		return fmt.Errorf("tool name cannot be empty")
	}

	if handler == nil {
		return fmt.Errorf("tool handler cannot be nil")
	}

	// Check if tool already exists
	if _, exists := s.tools[tool.Name]; exists {
		return fmt.Errorf("tool '%s' already registered", tool.Name)
	}

	// Validate tool definition
	if err := s.validateToolDefinition(tool); err != nil {
		return fmt.Errorf("invalid tool definition: %w", err)
	}

	// Set timestamps
	now := time.Now()
	tool.CreatedAt = now
	tool.UpdatedAt = now

	// Register tool
	s.tools[tool.Name] = tool
	s.toolHandlers[tool.Name] = handler

	// Update capabilities
	s.updateCapabilities()

	s.logger.Info("Tool registered successfully", "tool_name", tool.Name, "version", tool.Version)
	return nil
}

// UnregisterTool removes a tool and its handler
func (s *MCPService) UnregisterTool(toolName string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, exists := s.tools[toolName]; !exists {
		return fmt.Errorf("tool '%s' not found", toolName)
	}

	delete(s.tools, toolName)
	delete(s.toolHandlers, toolName)

	// Update capabilities
	s.updateCapabilities()

	s.logger.Info("Tool unregistered successfully", "tool_name", toolName)
	return nil
}

// ExecuteTool executes a tool with the given parameters
func (s *MCPService) ExecuteTool(ctx context.Context, request *ports.MCPToolRequest, sessionID string) (*entities.ToolExecution, error) {
	s.mu.RLock()
	_, toolExists := s.tools[request.Name]
	handler, handlerExists := s.toolHandlers[request.Name]
	s.mu.RUnlock()

	if !toolExists || !handlerExists {
		return nil, fmt.Errorf("tool '%s' not found", request.Name)
	}

	// Create execution record
	execution := &entities.ToolExecution{
		ID:        generateExecutionID(),
		ToolName:  request.Name,
		Arguments: request.Arguments,
		Status:    entities.ExecutionStatusPending,
		StartedAt: time.Now(),
		Metadata:  map[string]string{"session_id": sessionID},
	}

	s.logger.Info("Starting tool execution",
		"execution_id", execution.ID,
		"tool_name", request.Name,
		"session_id", sessionID,
	)

	// Update status to running
	execution.Status = entities.ExecutionStatusRunning

	// Execute tool
	result, err := handler(ctx, request.Arguments)
	completedAt := time.Now()
	execution.CompletedAt = &completedAt
	execution.Duration = completedAt.Sub(execution.StartedAt)

	if err != nil {
		execution.Status = entities.ExecutionStatusFailed
		execution.Error = &entities.ExecutionError{
			Code:    "EXECUTION_ERROR",
			Message: err.Error(),
		}
		s.logger.Error("Tool execution failed", err,
			"execution_id", execution.ID,
			"tool_name", request.Name,
			"duration", execution.Duration,
		)
		return execution, err
	}

	execution.Status = entities.ExecutionStatusCompleted
	execution.Result = result

	s.logger.Info("Tool execution completed successfully",
		"execution_id", execution.ID,
		"tool_name", request.Name,
		"duration", execution.Duration,
	)

	return execution, nil
}

// GetRegisteredTools returns a list of all registered tools
func (s *MCPService) GetRegisteredTools() []*entities.ToolDefinition {
	s.mu.RLock()
	defer s.mu.RUnlock()

	tools := make([]*entities.ToolDefinition, 0, len(s.tools))
	for _, tool := range s.tools {
		tools = append(tools, tool)
	}
	return tools
}

// GetToolByName returns a specific tool by name
func (s *MCPService) GetToolByName(name string) (*entities.ToolDefinition, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	tool, exists := s.tools[name]
	if !exists {
		return nil, fmt.Errorf("tool '%s' not found", name)
	}
	return tool, nil
}

// GetCapabilities returns the current server capabilities
func (s *MCPService) GetCapabilities() ports.Capabilities {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.capabilities
}

// RegisterSession registers a new client session
func (s *MCPService) RegisterSession(sessionID string, clientInfo entities.ClientInfo) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, exists := s.sessions[sessionID]; exists {
		return fmt.Errorf("session '%s' already exists", sessionID)
	}

	session := &entities.SessionInfo{
		ID:           sessionID,
		ClientInfo:   clientInfo,
		ConnectedAt:  time.Now(),
		LastActivity: time.Now(),
		Status:       entities.SessionStatusActive,
		Metadata:     make(map[string]string),
	}

	s.sessions[sessionID] = session
	s.logger.Info("Session registered", "session_id", sessionID, "client", clientInfo.Name)
	return nil
}

// UnregisterSession removes a client session
func (s *MCPService) UnregisterSession(sessionID string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	session, exists := s.sessions[sessionID]
	if !exists {
		return fmt.Errorf("session '%s' not found", sessionID)
	}

	session.Status = entities.SessionStatusDisconnected
	delete(s.sessions, sessionID)
	s.logger.Info("Session unregistered", "session_id", sessionID)
	return nil
}

// UpdateSessionActivity updates the last activity time for a session
func (s *MCPService) UpdateSessionActivity(sessionID string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	session, exists := s.sessions[sessionID]
	if !exists {
		return fmt.Errorf("session '%s' not found", sessionID)
	}

	session.LastActivity = time.Now()
	return nil
}

// GetActiveSessions returns all active sessions
func (s *MCPService) GetActiveSessions() []*entities.SessionInfo {
	s.mu.RLock()
	defer s.mu.RUnlock()

	sessions := make([]*entities.SessionInfo, 0, len(s.sessions))
	for _, session := range s.sessions {
		if session.Status == entities.SessionStatusActive {
			sessions = append(sessions, session)
		}
	}
	return sessions
}

// validateToolDefinition validates a tool definition
func (s *MCPService) validateToolDefinition(tool *entities.ToolDefinition) error {
	if tool.Name == "" {
		return fmt.Errorf("tool name is required")
	}

	if tool.Description == "" {
		return fmt.Errorf("tool description is required")
	}

	if tool.InputSchema == nil {
		return fmt.Errorf("tool input schema is required")
	}

	// Validate schema structure
	if schemaType, ok := tool.InputSchema["type"]; !ok || schemaType != "object" {
		return fmt.Errorf("tool input schema must be of type 'object'")
	}

	return nil
}

// updateCapabilities updates the server capabilities based on registered tools
func (s *MCPService) updateCapabilities() {
	tools := make([]ports.Tool, 0, len(s.tools))
	for _, tool := range s.tools {
		tools = append(tools, ports.Tool{
			Name:         tool.Name,
			Description:  tool.Description,
			InputSchema:  tool.InputSchema,
			OutputSchema: tool.OutputSchema,
		})
	}

	s.capabilities.Tools = tools
}

// generateExecutionID generates a unique execution ID
func generateExecutionID() string {
	return fmt.Sprintf("exec_%d", time.Now().UnixNano())
}
