package mcp

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"sync"

	"github.com/sabry-awad97/mcp-server-whatsapp/internal/domain/entities"
	"github.com/sabry-awad97/mcp-server-whatsapp/internal/domain/ports"
	"github.com/sabry-awad97/mcp-server-whatsapp/internal/domain/services"
)

// Server implements the MCPServer interface
type Server struct {
	mu          sync.RWMutex
	mcpService  *services.MCPService
	transport   ports.Transport
	isRunning   bool
	serverInfo  *entities.ServerInfo
	logger      services.Logger
	middleware  []Middleware
	rateLimiter RateLimiter
}

// Middleware represents a middleware function
type Middleware func(next RequestHandler) RequestHandler

// RequestHandler represents a request handler function
type RequestHandler func(ctx context.Context, request *ports.MCPRequest) (*ports.MCPResponse, error)

// RateLimiter interface for rate limiting
type RateLimiter interface {
	Allow(sessionID string) bool
	Reset(sessionID string)
}

// NewServer creates a new MCP server instance
func NewServer(serverInfo *entities.ServerInfo, logger services.Logger) *Server {
	mcpService := services.NewMCPService(serverInfo, logger)

	return &Server{
		mcpService: mcpService,
		serverInfo: serverInfo,
		logger:     logger,
		middleware: []Middleware{},
	}
}

// Start starts the MCP server with the specified transport
func (s *Server) Start(transportType string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if s.isRunning {
		return fmt.Errorf("server is already running")
	}

	// Create transport based on type
	transport, err := s.createTransport(transportType)
	if err != nil {
		return fmt.Errorf("failed to create transport: %w", err)
	}

	s.transport = transport

	// Set message handler
	if err := s.transport.SetMessageHandler(s.handleMessage); err != nil {
		return fmt.Errorf("failed to set message handler: %w", err)
	}

	// Start transport
	if err := s.transport.Start(); err != nil {
		return fmt.Errorf("failed to start transport: %w", err)
	}

	s.isRunning = true
	s.logger.Info("MCP server started successfully",
		"transport", transportType,
		"server_name", s.serverInfo.Name,
		"version", s.serverInfo.Version,
	)

	return nil
}

// Stop stops the MCP server
func (s *Server) Stop() error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if !s.isRunning {
		return fmt.Errorf("server is not running")
	}

	if s.transport != nil {
		if err := s.transport.Stop(); err != nil {
			s.logger.Error("Failed to stop transport", err)
		}
	}

	s.isRunning = false
	s.logger.Info("MCP server stopped")
	return nil
}

// IsRunning returns whether the server is currently running
func (s *Server) IsRunning() bool {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.isRunning
}

// RegisterTool registers a new tool with its handler
func (s *Server) RegisterTool(tool ports.Tool, handler ports.ToolHandler) error {
	toolDef := &entities.ToolDefinition{
		Name:         tool.Name,
		Description:  tool.Description,
		InputSchema:  tool.InputSchema,
		OutputSchema: tool.OutputSchema,
		Version:      "1.0.0",
		Category:     "general",
	}

	return s.mcpService.RegisterTool(toolDef, handler)
}

// UnregisterTool removes a tool and its handler
func (s *Server) UnregisterTool(toolName string) error {
	return s.mcpService.UnregisterTool(toolName)
}

// GetRegisteredTools returns a list of all registered tool names
func (s *Server) GetRegisteredTools() []string {
	tools := s.mcpService.GetRegisteredTools()
	names := make([]string, len(tools))
	for i, tool := range tools {
		names[i] = tool.Name
	}
	return names
}

// GetCapabilities returns the server capabilities
func (s *Server) GetCapabilities() ports.Capabilities {
	return s.mcpService.GetCapabilities()
}

// SetCapabilities sets the server capabilities
func (s *Server) SetCapabilities(capabilities ports.Capabilities) error {
	// This would typically update the server's advertised capabilities
	// For now, we'll just log it
	s.logger.Info("Capabilities updated", "tools_count", len(capabilities.Tools))
	return nil
}

// HandleRequest handles an MCP request
func (s *Server) HandleRequest(ctx context.Context, request *ports.MCPRequest) (*ports.MCPResponse, error) {
	// Apply middleware chain
	handler := s.buildMiddlewareChain(s.handleCoreRequest)
	return handler(ctx, request)
}

// SetTransport sets the transport for the server
func (s *Server) SetTransport(transport ports.Transport) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if s.isRunning {
		return fmt.Errorf("cannot change transport while server is running")
	}

	s.transport = transport
	return nil
}

// GetTransport returns the current transport
func (s *Server) GetTransport() ports.Transport {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.transport
}

// AddMiddleware adds a middleware to the server
func (s *Server) AddMiddleware(middleware Middleware) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.middleware = append(s.middleware, middleware)
}

// SetRateLimiter sets the rate limiter for the server
func (s *Server) SetRateLimiter(limiter RateLimiter) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.rateLimiter = limiter
}

// handleMessage handles incoming messages from the transport
func (s *Server) handleMessage(message []byte) error {
	var request ports.MCPRequest
	if err := json.Unmarshal(message, &request); err != nil {
		s.logger.Error("Failed to unmarshal request", err, "message", string(message))
		return err
	}

	ctx := context.Background()
	response, err := s.HandleRequest(ctx, &request)
	if err != nil {
		s.logger.Error("Failed to handle request", err, "method", request.Method, "id", request.ID)

		// Send error response
		errorResponse := &ports.MCPResponse{
			JSONRPC: "2.0",
			ID:      request.ID,
			Error: &ports.MCPError{
				Code:    -32603,
				Message: "Internal error",
				Data:    err.Error(),
			},
		}
		return s.sendResponse(errorResponse)
	}

	return s.sendResponse(response)
}

// sendResponse sends a response through the transport
func (s *Server) sendResponse(response *ports.MCPResponse) error {
	data, err := json.Marshal(response)
	if err != nil {
		s.logger.Error("Failed to marshal response", err)
		return err
	}

	return s.transport.Send(data)
}

// buildMiddlewareChain builds the middleware chain
func (s *Server) buildMiddlewareChain(handler RequestHandler) RequestHandler {
	// Build chain in reverse order
	for i := len(s.middleware) - 1; i >= 0; i-- {
		handler = s.middleware[i](handler)
	}
	return handler
}

// handleCoreRequest handles the core request logic
func (s *Server) handleCoreRequest(ctx context.Context, request *ports.MCPRequest) (*ports.MCPResponse, error) {
	response := &ports.MCPResponse{
		JSONRPC: "2.0",
		ID:      request.ID,
	}

	switch request.Method {
	case "initialize":
		result, err := s.handleInitialize(ctx, request)
		if err != nil {
			return nil, err
		}
		response.Result = result

	case "tools/list":
		result, err := s.handleToolsList(ctx, request)
		if err != nil {
			return nil, err
		}
		response.Result = result

	case "tools/call":
		result, err := s.handleToolsCall(ctx, request)
		if err != nil {
			return nil, err
		}
		response.Result = result

	case "ping":
		response.Result = map[string]interface{}{"status": "pong"}

	default:
		return nil, fmt.Errorf("unknown method: %s", request.Method)
	}

	return response, nil
}

// handleInitialize handles the initialize request
func (s *Server) handleInitialize(ctx context.Context, request *ports.MCPRequest) (interface{}, error) {
	return map[string]interface{}{
		"protocolVersion": "2024-11-05",
		"capabilities": map[string]interface{}{
			"tools": map[string]interface{}{
				"listChanged": true,
			},
			"logging": map[string]interface{}{},
			"resources": map[string]interface{}{
				"subscribe":   true,
				"listChanged": true,
			},
			"prompts": map[string]interface{}{
				"listChanged": true,
			},
		},
		"serverInfo": map[string]interface{}{
			"name":    s.serverInfo.Name,
			"version": s.serverInfo.Version,
		},
		"instructions": fmt.Sprintf("You are connected to %s - a professional WhatsApp MCP server. Use the available tools to send messages, manage contacts, and interact with WhatsApp. Available tools: %s",
			s.serverInfo.Name,
			strings.Join(s.GetRegisteredTools(), ", ")),
	}, nil
}

// handleToolsList handles the tools/list request
func (s *Server) handleToolsList(ctx context.Context, request *ports.MCPRequest) (interface{}, error) {
	tools := s.mcpService.GetRegisteredTools()

	toolsList := make([]map[string]interface{}, len(tools))
	for i, tool := range tools {
		toolsList[i] = map[string]interface{}{
			"name":        tool.Name,
			"description": tool.Description,
			"inputSchema": tool.InputSchema,
		}
	}

	return map[string]interface{}{
		"tools": toolsList,
	}, nil
}

// handleToolsCall handles the tools/call request
func (s *Server) handleToolsCall(ctx context.Context, request *ports.MCPRequest) (interface{}, error) {
	// Extract tool call parameters
	params, ok := request.Params["name"]
	if !ok {
		return nil, fmt.Errorf("missing tool name")
	}

	toolName, ok := params.(string)
	if !ok {
		return nil, fmt.Errorf("invalid tool name type")
	}

	arguments := make(map[string]interface{})
	if args, exists := request.Params["arguments"]; exists {
		if argsMap, ok := args.(map[string]interface{}); ok {
			arguments = argsMap
		}
	}

	toolRequest := &ports.MCPToolRequest{
		Name:      toolName,
		Arguments: arguments,
	}

	// Execute tool
	execution, err := s.mcpService.ExecuteTool(ctx, toolRequest, "default_session")
	if err != nil {
		return nil, fmt.Errorf("tool execution failed: %w", err)
	}

	// Format response
	content := []map[string]interface{}{
		{
			"type": "text",
			"text": fmt.Sprintf("Tool '%s' executed successfully", toolName),
		},
	}

	if execution.Result != nil {
		if resultStr, ok := execution.Result.(string); ok {
			content[0]["text"] = resultStr
		} else {
			// Convert result to JSON string
			if resultData, err := json.Marshal(execution.Result); err == nil {
				content[0]["text"] = string(resultData)
			}
		}
	}

	return map[string]interface{}{
		"content": content,
		"isError": execution.Status == entities.ExecutionStatusFailed,
		"_meta": map[string]interface{}{
			"executionId": execution.ID,
			"duration":    execution.Duration.String(),
			"status":      string(execution.Status),
		},
	}, nil
}

// createTransport creates a transport based on the specified type
func (s *Server) createTransport(transportType string) (ports.Transport, error) {
	switch transportType {
	case "stdio":
		return NewStdioTransport(s.logger), nil
	case "http":
		return NewHTTPTransport(s.logger), nil
	default:
		return nil, fmt.Errorf("unsupported transport type: %s", transportType)
	}
}
