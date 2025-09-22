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
	"github.com/sabry-awad97/mcp-server-whatsapp/internal/infrastructure/config"
	"github.com/sabry-awad97/mcp-server-whatsapp/internal/infrastructure/database"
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
	serverName    = config.DefaultServerName
	serverVersion = config.DefaultServerVersion
	serverDesc    = config.DefaultServerDescription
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
	whatsappService, messageRepo, err := initializeWhatsAppService(cfg, logger)
	if err != nil {
		logger.Error("Failed to initialize WhatsApp service", err)
		os.Exit(1)
	}

	// Start WhatsApp connection in background (non-blocking)
	go func() {
		logger.Info("Starting WhatsApp connection in background...")
		if err := connectWhatsAppAsync(whatsappService, cfg, logger); err != nil {
			logger.Error("WhatsApp connection failed", err)
		}
	}()

	// Register WhatsApp tools
	if err := registerWhatsAppTools(server, whatsappService, messageRepo); err != nil {
		logger.Error("Failed to register WhatsApp tools", err)
		os.Exit(1)
	}

	// Setup graceful shutdown before starting server
	setupGracefulShutdown(server, logger)

	// Start server based on transport type
	switch cfg.Server.Transport.Type {
	case "http":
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
			"whatsapp_status", "connecting_in_background",
			"endpoints", []string{
				fmt.Sprintf("http://%s:%d/mcp", cfg.Server.Transport.HTTP.Address, cfg.Server.Transport.HTTP.Port),
				fmt.Sprintf("ws://%s:%d/mcp", cfg.Server.Transport.HTTP.Address, cfg.Server.Transport.HTTP.Port),
			},
		)

		// For HTTP mode, keep the server running
		logger.Info("HTTP server is running. WhatsApp connection in progress...")
		logger.Info("Server ready to accept MCP connections",
			"note", "WhatsApp tools will be available once connection is established")

	case "stdio":
		// For stdio transport, start normally (blocking)
		logger.Info("Starting stdio server")
		logger.Info("MCP server starting",
			"transport", cfg.Server.Transport.Type,
			"tools_count", len(server.GetRegisteredTools()),
			"whatsapp_status", "connecting_in_background",
		)

		if err := server.Start(cfg.Server.Transport.Type); err != nil {
			logger.Error("Failed to start server", err)
			os.Exit(1)
		}

		logger.Info("MCP server started successfully",
			"transport", cfg.Server.Transport.Type,
			"tools_count", len(server.GetRegisteredTools()),
		)

	default:
		logger.Error("Unknown transport type", fmt.Errorf("unsupported transport: %s", cfg.Server.Transport.Type))
		os.Exit(1)
	}

	// Wait for shutdown signal
	waitForShutdown()

	// Shutdown server
	if err := server.Stop(); err != nil {
		logger.Error("Failed to stop server", err)
	}

	logger.Info("MCP server stopped")
}

func registerWhatsAppTools(server *mcp.Server, whatsappService tools.WhatsAppService, messageRepo ports.MessageRepository) error {
	registry := tools.NewWhatsAppToolsRegistry(whatsappService, messageRepo)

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

func initializeWhatsAppService(cfg *config.Config, logger *logging.ZerologLogger) (tools.WhatsAppService, ports.MessageRepository, error) {
	// Initialize database manager with optimization features
	dbConfig := database.DefaultDatabaseConfig()
	dbConfig.Pool.DatabasePath = cfg.Database.DSN
	dbConfig.Pool.MaxOpenConns = cfg.Database.MaxOpenConns
	dbConfig.Pool.MaxIdleConns = cfg.Database.MaxIdleConns

	if cfg.Database.MaxLifetime != "" {
		maxLifetime, err := time.ParseDuration(cfg.Database.MaxLifetime)
		if err == nil {
			dbConfig.Pool.ConnMaxLifetime = maxLifetime
		}
	}

	// Create zerolog logger for database manager
	zerologLogger := logger.GetZerolog()

	dbManager, err := database.NewDatabaseManager(dbConfig, zerologLogger)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to initialize database: %w", err)
	}

	// Create message repository
	messageRepo := database.NewGormMessageRepository(dbManager.GetDB())

	// Get whatsmeow configuration from centralized config
	whatsmeowCfg := cfg.GetWhatsmeowConfig()
	qrCfg := cfg.GetQRServiceConfig()

	// Initialize real WhatsApp service with whatsmeow
	whatsmeowConfig := whatsapp.WhatsmeowConfig{
		DatabasePath: whatsmeowCfg.DatabasePath,
		LogLevel:     whatsmeowCfg.LogLevel,
		DeviceName:   whatsmeowCfg.DeviceName,
		QRPort:       qrCfg.Port,
		AutoOpenQR:   qrCfg.AutoOpen,
	}

	// Create zerolog logger for whatsmeow
	zerologLogger = logger.GetZerolog()

	service, err := whatsapp.NewWhatsAppService(whatsmeowConfig, zerologLogger, messageRepo)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to create WhatsApp service: %w", err)
	}

	logger.Info("WhatsApp service initialized with message history storage (connection will start in background)")
	return service, messageRepo, nil
}

// connectWhatsAppAsync connects to WhatsApp asynchronously
func connectWhatsAppAsync(service tools.WhatsAppService, cfg *config.Config, logger *logging.ZerologLogger) error {
	// Type assert to get the underlying WhatsApp service
	whatsappSvc, ok := service.(*whatsapp.WhatsAppService)
	if !ok {
		logger.Warn("WhatsApp service is not the expected type, skipping connection")
		return nil
	}

	// Get timeout from configuration
	timeouts := cfg.GetWhatsAppTimeouts()
	qrScanTimeout, err := time.ParseDuration(timeouts.QRScan)
	if err != nil {
		logger.Warn("Invalid QR scan timeout, using default", "timeout", timeouts.QRScan, "error", err)
		qrScanTimeout = 300 * time.Second // fallback to 5 minutes
	}

	// Connect to WhatsApp (this will display QR code if needed)
	ctx, cancel := context.WithTimeout(context.Background(), qrScanTimeout)
	defer cancel()

	logger.Info("Connecting to WhatsApp... (QR code will be displayed)")
	if err := whatsappSvc.Connect(ctx); err != nil {
		logger.Error("Failed to connect to WhatsApp", err)
		return fmt.Errorf("failed to connect to WhatsApp: %w", err)
	}

	logger.Info("Successfully connected to WhatsApp")
	return nil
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
