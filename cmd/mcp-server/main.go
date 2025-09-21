package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/spf13/viper"

	"github.com/sabry-awad97/mcp-server-whatsapp/internal/domain/entities"
	"github.com/sabry-awad97/mcp-server-whatsapp/internal/domain/ports"
	"github.com/sabry-awad97/mcp-server-whatsapp/internal/infrastructure/config"
	"github.com/sabry-awad97/mcp-server-whatsapp/internal/infrastructure/logging"
	"github.com/sabry-awad97/mcp-server-whatsapp/internal/infrastructure/mcp"
	"github.com/sabry-awad97/mcp-server-whatsapp/internal/infrastructure/tools"
	"github.com/sabry-awad97/mcp-server-whatsapp/internal/infrastructure/whatsapp"
)

var (
	configPath    = flag.String("config", "", "Path to configuration file")
	environment   = flag.String("env", "", "Environment (development, staging, production)")
	transportType = flag.String("transport", "", "Transport type: stdio, http (overrides config)")
	logLevel      = flag.String("log-level", "", "Log level: debug, info, warn, error (overrides config)")
	logOutput     = flag.String("log-output", "", "Log output: console, file, both (overrides config)")
	logFile       = flag.String("log-file", "", "Log file path (overrides config)")
	httpAddr      = flag.String("http-addr", "", "HTTP server address (overrides config)")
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

	// Detect environment
	env := config.DetectEnvironment()
	if *environment != "" {
		env = config.Environment(*environment)
	}

	// Load configuration
	cfg, err := config.LoadConfig(*configPath, env)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Failed to load configuration: %v\n", err)
		os.Exit(1)
	}

	// Override config with command line flags
	applyFlagOverrides(cfg)

	// Initialize logger with config
	logger, err := initializeLoggerFromConfig(cfg)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Failed to initialize logger: %v\n", err)
		os.Exit(1)
	}

	logger.Info("Starting MCP server",
		"name", cfg.Server.Name,
		"version", cfg.Server.Version,
		"environment", env.String(),
		"transport", cfg.Server.Transport.Type,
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

	// Initialize WhatsApp service based on configuration
	whatsappService, err := initializeWhatsAppService(cfg, logger)
	if err != nil {
		logger.Error("Failed to initialize WhatsApp service", err)
		os.Exit(1)
	}

	// Register WhatsApp tools
	if err := registerWhatsAppTools(server, whatsappService); err != nil {
		logger.Error("Failed to register WhatsApp tools", err)
		os.Exit(1)
	}

	// Setup graceful shutdown before starting server
	setupGracefulShutdown(server, logger)

	// Start server based on transport type
	if cfg.Server.Transport.Type == "http" {
		// Start HTTP server in goroutine to avoid blocking
		go func() {
			logger.Info("Starting HTTP server",
				"address", cfg.Server.Transport.HTTP.Address,
				"port", cfg.Server.Transport.HTTP.Port,
			)
			if err := server.Start(cfg.Server.Transport.Type); err != nil {
				logger.Error("HTTP server failed", err)
				os.Exit(1)
			}
		}()

		// Give the server a moment to start
		time.Sleep(100 * time.Millisecond)

		logger.Info("MCP server started successfully",
			"transport", cfg.Server.Transport.Type,
			"address", fmt.Sprintf("%s:%d", cfg.Server.Transport.HTTP.Address, cfg.Server.Transport.HTTP.Port),
			"tools_count", len(server.GetRegisteredTools()),
			"endpoints", []string{
				fmt.Sprintf("http://%s:%d/mcp", cfg.Server.Transport.HTTP.Address, cfg.Server.Transport.HTTP.Port),
				fmt.Sprintf("ws://%s:%d/mcp", cfg.Server.Transport.HTTP.Address, cfg.Server.Transport.HTTP.Port),
			},
		)
	} else {
		// For stdio transport, start normally (blocking)
		logger.Info("Starting stdio server")
		if err := server.Start(cfg.Server.Transport.Type); err != nil {
			logger.Error("Failed to start server", err)
			os.Exit(1)
		}

		logger.Info("MCP server started successfully",
			"transport", cfg.Server.Transport.Type,
			"tools_count", len(server.GetRegisteredTools()),
		)
	}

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
	// Create a channel to receive OS signals
	sigChan := make(chan os.Signal, 1)

	// Register the channel to receive specific signals
	signal.Notify(sigChan, os.Interrupt, syscall.SIGTERM)

	// Block until we receive a signal
	sig := <-sigChan
	fmt.Printf("\nReceived signal: %s\n", sig)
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

func initializeWhatsAppService(cfg *config.Config, logger *logging.ZerologLogger) (tools.WhatsAppService, error) {
	// Check if we should use real WhatsApp integration
	useRealWhatsApp := viper.GetBool("whatsapp.use_real_client")

	if useRealWhatsApp {
		// Initialize real WhatsApp service with whatsmeow
		whatsmeowConfig := whatsapp.WhatsmeowConfig{
			DatabasePath: viper.GetString("whatsapp.database_path"),
			LogLevel:     viper.GetString("logging.level"),
			DeviceName:   viper.GetString("whatsapp.device_name"),
		}

		// Set default values if not configured
		if whatsmeowConfig.DatabasePath == "" {
			whatsmeowConfig.DatabasePath = "./whatsapp_session.db"
		}
		if whatsmeowConfig.DeviceName == "" {
			whatsmeowConfig.DeviceName = "MCP WhatsApp Server"
		}

		// Create zerolog logger for whatsmeow
		zerologLogger := logger.GetZerolog()

		service, err := whatsapp.NewWhatsAppService(whatsmeowConfig, zerologLogger)
		if err != nil {
			return nil, fmt.Errorf("failed to create WhatsApp service: %w", err)
		}

		// Connect to WhatsApp (this may require QR code scanning)
		ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
		defer cancel()

		logger.Info("Connecting to WhatsApp... (QR code may be required)")
		if err := service.Connect(ctx); err != nil {
			logger.Warn("Failed to connect to WhatsApp, falling back to mock service", "error", err.Error())
			return &MockWhatsAppService{}, nil
		}

		logger.Info("Successfully connected to WhatsApp")
		return service, nil
	}

	// Use mock service for development
	logger.Info("Using mock WhatsApp service for development")
	return &MockWhatsAppService{}, nil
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

func (m *MockWhatsAppService) GetMessageStatus(ctx context.Context, messageID string) (*tools.MessageStatus, error) {
	// Mock implementation for message status tracking
	time.Sleep(100 * time.Millisecond) // Simulate API delay

	// Mock different status scenarios based on message ID
	var status string
	var deliveredAt, readAt, failedAt time.Time
	var error string

	// Simulate different message states based on ID pattern
	switch {
	case messageID == "":
		return nil, fmt.Errorf("message ID is required")
	case len(messageID) < 10:
		return nil, fmt.Errorf("invalid message ID format")
	case messageID[len(messageID)-1] == '0': // 10% failed messages
		status = "failed"
		failedAt = time.Now().Add(-5 * time.Minute)
		error = "Message delivery failed: recipient not reachable"
	case messageID[len(messageID)-1] == '1': // 10% pending messages
		status = "pending"
	case messageID[len(messageID)-1] == '2': // 10% sent but not delivered
		status = "sent"
	case messageID[len(messageID)-1] <= '6': // 40% delivered but not read
		status = "delivered"
		deliveredAt = time.Now().Add(-2 * time.Minute)
	default: // 30% read messages
		status = "read"
		deliveredAt = time.Now().Add(-10 * time.Minute)
		readAt = time.Now().Add(-5 * time.Minute)
	}

	sentAt := time.Now().Add(-15 * time.Minute)

	// Create mock read receipts for read messages
	var readReceipts []tools.ReadReceipt
	if status == "read" {
		readReceipts = []tools.ReadReceipt{
			{
				PhoneNumber: "+1234567890",
				ReadAt:      readAt,
				UserName:    "John Doe",
			},
		}
	}

	// Create mock delivery info
	deliveryInfo := &tools.DeliveryInfo{
		Attempts:      1,
		LastAttemptAt: sentAt,
		RetryCount:    0,
		Cost:          0.005,
		Provider:      "WhatsApp Business API",
		NetworkInfo: map[string]interface{}{
			"carrier": "Verizon",
			"country": "US",
		},
	}

	if status == "failed" {
		deliveryInfo.Attempts = 3
		deliveryInfo.RetryCount = 2
		deliveryInfo.LastAttemptAt = failedAt
	}

	return &tools.MessageStatus{
		MessageID:     messageID,
		Status:        status,
		PhoneNumber:   "+1234567890",
		SentAt:        sentAt,
		DeliveredAt:   deliveredAt,
		ReadAt:        readAt,
		FailedAt:      failedAt,
		Error:         error,
		MessageType:   "text",
		MessageLength: 25, // Mock message length
		Metadata: map[string]interface{}{
			"template_name": "",
			"campaign_id":   "",
			"user_agent":    "WhatsApp/2.23.24",
		},
		ReadReceipts: readReceipts,
		DeliveryInfo: deliveryInfo,
	}, nil
}

func (m *MockWhatsAppService) SendBulkMessages(ctx context.Context, recipients []tools.BulkRecipient) (*tools.BulkMessageResult, error) {
	// Mock implementation for bulk messaging
	startTime := time.Now()
	results := make([]tools.BulkMessageStatus, len(recipients))

	successCount := 0
	failedCount := 0
	rateLimitHits := 0

	for i, recipient := range recipients {
		// Simulate processing delay
		time.Sleep(50 * time.Millisecond)

		// Mock some failures and rate limits
		var status string
		var errorMsg string
		messageID := ""

		switch {
		case i%20 == 0: // 5% rate limit simulation
			status = "rate_limited"
			errorMsg = "Rate limit exceeded, will retry"
			rateLimitHits++
		case i%15 == 0: // ~7% failure simulation
			status = "failed"
			errorMsg = "Invalid phone number format"
			failedCount++
		default:
			status = "sent"
			messageID = fmt.Sprintf("msg_%d_%d", time.Now().Unix(), i)
			successCount++
		}

		results[i] = tools.BulkMessageStatus{
			PhoneNumber: recipient.PhoneNumber,
			MessageID:   messageID,
			Status:      status,
			Error:       errorMsg,
			SentAt:      time.Now(),
			RetryCount:  0,
		}
	}

	processingTime := time.Since(startTime)

	return &tools.BulkMessageResult{
		TotalMessages:  len(recipients),
		SuccessfulSent: successCount,
		Failed:         failedCount,
		Results:        results,
		ProcessingTime: processingTime,
		RateLimitHits:  rateLimitHits,
		EstimatedCost:  float64(successCount) * 0.005, // Mock cost calculation
	}, nil
}

// applyFlagOverrides applies command line flag overrides to the configuration
func applyFlagOverrides(cfg *config.Config) {
	if *transportType != "" {
		cfg.Server.Transport.Type = *transportType
	}

	if *logLevel != "" {
		cfg.Logging.Level = *logLevel
	}

	if *logOutput != "" {
		// Convert single output to slice
		cfg.Logging.Output = []string{*logOutput}
	}

	if *logFile != "" {
		cfg.Logging.File.Path = *logFile
	}

	if *httpAddr != "" {
		// Parse address and port
		if cfg.Server.Transport.Type == "http" {
			cfg.Server.Transport.HTTP.Address = *httpAddr
		}
	}
}

// initializeLoggerFromConfig initializes the logger from configuration
func initializeLoggerFromConfig(cfg *config.Config) (*logging.ZerologLogger, error) {
	logConfig := logging.LoggerConfig{
		Level:      cfg.Logging.Level,
		Output:     "console", // Default to console
		Filename:   cfg.Logging.File.Path,
		MaxSize:    cfg.Logging.File.MaxSize,
		MaxBackups: cfg.Logging.File.MaxBackups,
		MaxAge:     cfg.Logging.File.MaxAge,
		Compress:   cfg.Logging.File.Compress,
	}

	// Determine output type from config
	if len(cfg.Logging.Output) > 0 {
		if len(cfg.Logging.Output) == 1 {
			logConfig.Output = cfg.Logging.Output[0]
		} else {
			// Multiple outputs - use "both" if console and file are present
			hasConsole := false
			hasFile := false
			for _, output := range cfg.Logging.Output {
				if output == "console" {
					hasConsole = true
				}
				if output == "file" {
					hasFile = true
				}
			}
			if hasConsole && hasFile {
				logConfig.Output = "both"
			} else if hasFile {
				logConfig.Output = "file"
			} else {
				logConfig.Output = "console"
			}
		}
	}

	baseLogger, err := logging.NewLoggerFromConfig(logConfig)
	if err != nil {
		return nil, err
	}

	// Type assert to get the underlying ZerologLogger
	if zerologLogger, ok := baseLogger.(*logging.ZerologLogger); ok {
		return zerologLogger, nil
	}

	// Fallback to console logger
	return logging.NewConsoleLogger(cfg.Logging.Level), nil
}
