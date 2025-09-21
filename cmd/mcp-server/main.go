package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/sabry-awad97/mcp-server-whatsapp/internal/domain/entities"
	"github.com/sabry-awad97/mcp-server-whatsapp/internal/domain/ports"
	"github.com/sabry-awad97/mcp-server-whatsapp/internal/infrastructure/logging"
	"github.com/sabry-awad97/mcp-server-whatsapp/internal/infrastructure/mcp"
	"github.com/sabry-awad97/mcp-server-whatsapp/internal/infrastructure/tools"
)

var (
	transportType = flag.String("transport", "stdio", "Transport type: stdio, http")
	logLevel      = flag.String("log-level", "info", "Log level: debug, info, warn, error")
	logOutput     = flag.String("log-output", "console", "Log output: console, file, both")
	logFile       = flag.String("log-file", "mcp-server.log", "Log file path")
	httpAddr      = flag.String("http-addr", ":8080", "HTTP server address")
	version       = flag.Bool("version", false, "Show version information")
	help          = flag.Bool("help", false, "Show help information")
)

const (
	serverName    = "WhatsApp MCP Server"
	serverVersion = "1.0.0"
	serverDesc    = "Model Context Protocol server for WhatsApp integration"
)

func main() {
	flag.Parse()

	if *help {
		showHelp()
		return
	}

	if *version {
		showVersion()
		return
	}

	// Initialize logger
	logger, err := initializeLogger()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Failed to initialize logger: %v\n", err)
		os.Exit(1)
	}

	logger.Info("Starting MCP server",
		"name", serverName,
		"version", serverVersion,
		"transport", *transportType,
	)

	// Create server info
	serverInfo := &entities.ServerInfo{
		Name:        serverName,
		Version:     serverVersion,
		Description: serverDesc,
		Author:      "Sabry Awad",
		License:     "MIT",
		Homepage:    "https://github.com/sabry-awad97/mcp-server-whatsapp",
		Capabilities: entities.ServerCapability{
			Tools:     true,
			Resources: false,
			Prompts:   false,
			Sampling:  false,
			Logging:   true,
			Limits: &entities.CapabilityLimits{
				MaxTools:       50,
				MaxRequestSize: 1024 * 1024, // 1MB
			},
		},
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	// Create MCP server
	server := mcp.NewServer(serverInfo, logger)

	// Add middleware
	server.AddMiddleware(mcp.RecoveryMiddleware(logger))
	server.AddMiddleware(mcp.LoggingMiddleware(logger))
	server.AddMiddleware(mcp.ValidationMiddleware())

	// Add rate limiting
	rateLimiter := mcp.NewTokenBucketRateLimiter(100, time.Second)
	server.SetRateLimiter(rateLimiter)
	server.AddMiddleware(mcp.RateLimitingMiddleware(rateLimiter))

	// Initialize WhatsApp service (mock for now)
	whatsappService := &MockWhatsAppService{}

	// Register WhatsApp tools
	if err := registerWhatsAppTools(server, whatsappService); err != nil {
		logger.Error("Failed to register WhatsApp tools", err)
		os.Exit(1)
	}

	// Start server
	if err := server.Start(*transportType); err != nil {
		logger.Error("Failed to start server", err)
		os.Exit(1)
	}

	// Setup graceful shutdown
	setupGracefulShutdown(server, logger)

	logger.Info("MCP server started successfully",
		"transport", *transportType,
		"tools_count", len(server.GetRegisteredTools()),
	)

	// Wait for shutdown signal
	waitForShutdown()

	// Shutdown server
	if err := server.Stop(); err != nil {
		logger.Error("Failed to stop server", err)
	}

	logger.Info("MCP server stopped")
}

func initializeLogger() (*logging.ZerologLogger, error) {
	config := logging.LoggerConfig{
		Level:    *logLevel,
		Output:   *logOutput,
		Filename: *logFile,
	}

	baseLogger, err := logging.NewLoggerFromConfig(config)
	if err != nil {
		return nil, err
	}

	// Type assert to get the underlying ZerologLogger
	if zerologLogger, ok := baseLogger.(*logging.ZerologLogger); ok {
		return zerologLogger, nil
	}

	// Fallback to console logger
	return logging.NewConsoleLogger(*logLevel), nil
}

func registerWhatsAppTools(server *mcp.Server, whatsappService tools.WhatsAppService) error {
	registry := tools.NewWhatsAppToolsRegistry(whatsappService)

	// Get all tools and their handlers
	toolDefinitions := registry.GetTools()
	toolHandlers := registry.GetToolHandlers()

	// Register each tool
	for _, toolDef := range toolDefinitions {
		handler, exists := toolHandlers[toolDef.Name]
		if !exists {
			return fmt.Errorf("handler not found for tool: %s", toolDef.Name)
		}

		// Convert to ports.Tool
		portsTool := convertToPortsTool(toolDef)

		if err := server.RegisterTool(portsTool, handler); err != nil {
			return fmt.Errorf("failed to register tool %s: %w", toolDef.Name, err)
		}
	}

	return nil
}

func convertToPortsTool(toolDef *entities.ToolDefinition) ports.Tool {
	return ports.Tool{
		Name:         toolDef.Name,
		Description:  toolDef.Description,
		InputSchema:  toolDef.InputSchema,
		OutputSchema: toolDef.OutputSchema,
	}
}

func setupGracefulShutdown(server *mcp.Server, logger *logging.ZerologLogger) {
	c := make(chan os.Signal, 1)
	signal.Notify(c, os.Interrupt, syscall.SIGTERM)

	go func() {
		<-c
		logger.Info("Received shutdown signal")

		// Create shutdown context with timeout
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()

		// Perform graceful shutdown
		shutdownChan := make(chan error, 1)
		go func() {
			shutdownChan <- server.Stop()
		}()

		select {
		case err := <-shutdownChan:
			if err != nil {
				logger.Error("Error during shutdown", err)
			}
		case <-ctx.Done():
			logger.Warn("Shutdown timeout exceeded, forcing exit")
		}

		os.Exit(0)
	}()
}

func waitForShutdown() {
	// Block forever until shutdown signal
	select {}
}

func showHelp() {
	fmt.Printf(`%s v%s

DESCRIPTION:
    %s

USAGE:
    mcp-server [OPTIONS]

OPTIONS:
    -transport string
        Transport type: stdio, http (default "stdio")
    
    -log-level string
        Log level: debug, info, warn, error (default "info")
    
    -log-output string
        Log output: console, file, both (default "console")
    
    -log-file string
        Log file path (default "mcp-server.log")
    
    -http-addr string
        HTTP server address (default ":8080")
    
    -version
        Show version information
    
    -help
        Show this help message

EXAMPLES:
    # Start with stdio transport (default)
    mcp-server

    # Start with HTTP transport
    mcp-server -transport http -http-addr :8080

    # Start with debug logging to file
    mcp-server -log-level debug -log-output file -log-file debug.log

    # Start with both console and file logging
    mcp-server -log-output both -log-file mcp-server.log

ENVIRONMENT VARIABLES:
    MCP_LOG_LEVEL     Override log level
    MCP_TRANSPORT     Override transport type
    MCP_HTTP_ADDR     Override HTTP address

For more information, visit: https://github.com/sabry-awad97/mcp-server-whatsapp
`, serverName, serverVersion, serverDesc)
}

func showVersion() {
	fmt.Printf(`%s v%s

Build Information:
  Name:        %s
  Version:     %s
  Description: %s
  Author:      Sabry Awad
  License:     MIT
  Homepage:    https://github.com/sabry-awad97/mcp-server-whatsapp

Capabilities:
  ✓ Tools support
  ✓ Logging support
  ✓ Rate limiting
  ✓ Middleware support
  ✓ Multiple transports (stdio, http)
  ✓ WhatsApp integration

Supported Tools:
  • send_message         - Send text messages
  • get_contacts         - Retrieve contacts list
  • get_chats           - Get recent chats
  • get_chat_history    - Get message history
  • get_connection_status - Check connection status
  • create_group        - Create WhatsApp groups
  • send_media_message  - Send media files
`, serverName, serverVersion, serverName, serverVersion, serverDesc)
}

// MockWhatsAppService provides a mock implementation for development
type MockWhatsAppService struct{}

func (m *MockWhatsAppService) SendMessage(ctx context.Context, phoneNumber, message string) error {
	// Mock implementation
	time.Sleep(100 * time.Millisecond) // Simulate network delay
	return nil
}

func (m *MockWhatsAppService) GetContacts(ctx context.Context) ([]tools.Contact, error) {
	return []tools.Contact{
		{
			PhoneNumber: "+1234567890",
			Name:        "John Doe",
			IsBlocked:   false,
			LastSeen:    "2024-01-15T10:30:00Z",
		},
		{
			PhoneNumber: "+0987654321",
			Name:        "Jane Smith",
			IsBlocked:   false,
			LastSeen:    "2024-01-15T09:15:00Z",
		},
	}, nil
}

func (m *MockWhatsAppService) GetChats(ctx context.Context, limit int) ([]tools.Chat, error) {
	return []tools.Chat{
		{
			ID:           "chat_1",
			Name:         "John Doe",
			PhoneNumber:  "+1234567890",
			IsGroup:      false,
			UnreadCount:  2,
			LastActivity: time.Now().Add(-1 * time.Hour),
		},
		{
			ID:           "chat_2",
			Name:         "Family Group",
			IsGroup:      true,
			UnreadCount:  5,
			LastActivity: time.Now().Add(-30 * time.Minute),
		},
	}, nil
}

func (m *MockWhatsAppService) GetChatHistory(ctx context.Context, chatID string, limit int) ([]tools.Message, error) {
	return []tools.Message{
		{
			ID:        "msg_1",
			ChatID:    chatID,
			From:      "+1234567890",
			To:        "+0987654321",
			Content:   "Hello, how are you?",
			Type:      "text",
			Timestamp: time.Now().Add(-2 * time.Hour),
			IsFromMe:  false,
		},
		{
			ID:        "msg_2",
			ChatID:    chatID,
			From:      "+0987654321",
			To:        "+1234567890",
			Content:   "I'm doing great, thanks!",
			Type:      "text",
			Timestamp: time.Now().Add(-1 * time.Hour),
			IsFromMe:  true,
		},
	}, nil
}

func (m *MockWhatsAppService) GetConnectionStatus(ctx context.Context) (tools.ConnectionStatus, error) {
	return tools.ConnectionStatus{
		IsConnected: true,
		PhoneNumber: "+1234567890",
		Status:      "connected",
		LastSeen:    time.Now(),
	}, nil
}

func (m *MockWhatsAppService) CreateGroup(ctx context.Context, name string, participants []string) (*tools.Group, error) {
	return &tools.Group{
		ID:           fmt.Sprintf("group_%d", time.Now().Unix()),
		Name:         name,
		Description:  "",
		Participants: participants,
		AdminJID:     "+1234567890",
		CreatedAt:    time.Now(),
	}, nil
}

func (m *MockWhatsAppService) SendMediaMessage(ctx context.Context, phoneNumber, mediaPath, caption string) error {
	// Mock implementation
	time.Sleep(200 * time.Millisecond) // Simulate upload delay
	return nil
}
