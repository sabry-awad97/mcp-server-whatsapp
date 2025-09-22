package config

import (
	"fmt"
	"os"
	"strings"

	"github.com/spf13/viper"
)

// Config represents the application configuration
type Config struct {
	Server   ServerConfig   `yaml:"server" mapstructure:"server"`
	Database DatabaseConfig `yaml:"database" mapstructure:"database"`
	WhatsApp WhatsAppConfig `yaml:"whatsapp" mapstructure:"whatsapp"`
	Logging  LoggingConfig  `yaml:"logging" mapstructure:"logging"`
	Security SecurityConfig `yaml:"security" mapstructure:"security"`
	Metrics  MetricsConfig  `yaml:"metrics" mapstructure:"metrics"`
	Features FeaturesConfig `yaml:"features" mapstructure:"features"`
}

// ServerConfig holds server-related configuration
type ServerConfig struct {
	Name        string            `yaml:"name" mapstructure:"name"`
	Version     string            `yaml:"version" mapstructure:"version"`
	Description string            `yaml:"description" mapstructure:"description"`
	Transport   TransportConfig   `yaml:"transport" mapstructure:"transport"`
	Timeouts    TimeoutConfig     `yaml:"timeouts" mapstructure:"timeouts"`
	RateLimit   RateLimitConfig   `yaml:"rate_limit" mapstructure:"rate_limit"`
	Metadata    map[string]string `yaml:"metadata" mapstructure:"metadata"`
}

// TransportConfig holds transport-related configuration
type TransportConfig struct {
	Type string     `yaml:"type" mapstructure:"type"` // stdio, http
	HTTP HTTPConfig `yaml:"http" mapstructure:"http"`
}

// HTTPConfig holds HTTP transport configuration
type HTTPConfig struct {
	Address         string `yaml:"address" mapstructure:"address"`
	Port            int    `yaml:"port" mapstructure:"port"`
	ReadTimeout     string `yaml:"read_timeout" mapstructure:"read_timeout"`
	WriteTimeout    string `yaml:"write_timeout" mapstructure:"write_timeout"`
	ShutdownTimeout string `yaml:"shutdown_timeout" mapstructure:"shutdown_timeout"`
	CORS            CORS   `yaml:"cors" mapstructure:"cors"`
}

// CORS holds CORS configuration
type CORS struct {
	Enabled        bool     `yaml:"enabled" mapstructure:"enabled"`
	AllowedOrigins []string `yaml:"allowed_origins" mapstructure:"allowed_origins"`
	AllowedMethods []string `yaml:"allowed_methods" mapstructure:"allowed_methods"`
	AllowedHeaders []string `yaml:"allowed_headers" mapstructure:"allowed_headers"`
}

// TimeoutConfig holds timeout configuration
type TimeoutConfig struct {
	Request  string `yaml:"request" mapstructure:"request"`
	Shutdown string `yaml:"shutdown" mapstructure:"shutdown"`
	ToolExec string `yaml:"tool_execution" mapstructure:"tool_execution"`
}

// RateLimitConfig holds rate limiting configuration
type RateLimitConfig struct {
	Enabled    bool   `yaml:"enabled" mapstructure:"enabled"`
	Strategy   string `yaml:"strategy" mapstructure:"strategy"` // token_bucket, sliding_window, adaptive
	Requests   int    `yaml:"requests" mapstructure:"requests"`
	Window     string `yaml:"window" mapstructure:"window"`
	BurstLimit int    `yaml:"burst_limit" mapstructure:"burst_limit"`
}

// DatabaseConfig holds database configuration
type DatabaseConfig struct {
	Type         string `yaml:"type" mapstructure:"type"` // sqlite, postgres, mysql
	DSN          string `yaml:"dsn" mapstructure:"dsn"`
	MaxOpenConns int    `yaml:"max_open_conns" mapstructure:"max_open_conns"`
	MaxIdleConns int    `yaml:"max_idle_conns" mapstructure:"max_idle_conns"`
	MaxLifetime  string `yaml:"max_lifetime" mapstructure:"max_lifetime"`
	AutoMigrate  bool   `yaml:"auto_migrate" mapstructure:"auto_migrate"`
}

// WhatsAppConfig holds WhatsApp API configuration
type WhatsAppConfig struct {
	Provider    string            `yaml:"provider" mapstructure:"provider"` // mock, business_api, cloud_api, whatsmeow
	APIKey      string            `yaml:"api_key" mapstructure:"api_key"`
	APISecret   string            `yaml:"api_secret" mapstructure:"api_secret"`
	BaseURL     string            `yaml:"base_url" mapstructure:"base_url"`
	WebhookURL  string            `yaml:"webhook_url" mapstructure:"webhook_url"`
	PhoneNumber string            `yaml:"phone_number" mapstructure:"phone_number"`
	Timeouts    WhatsAppTimeouts  `yaml:"timeouts" mapstructure:"timeouts"`
	RateLimit   RateLimitConfig   `yaml:"rate_limit" mapstructure:"rate_limit"`
	Features    WhatsAppFeatures  `yaml:"features" mapstructure:"features"`
	Metadata    map[string]string `yaml:"metadata" mapstructure:"metadata"`
	Whatsmeow   WhatsmeowConfig   `yaml:"whatsmeow" mapstructure:"whatsmeow"`
	QRService   QRServiceConfig   `yaml:"qr_service" mapstructure:"qr_service"`
}

// WhatsAppTimeouts holds WhatsApp-specific timeout configuration
type WhatsAppTimeouts struct {
	Request       string `yaml:"request" mapstructure:"request"`
	Connection    string `yaml:"connection" mapstructure:"connection"`
	QRScan        string `yaml:"qr_scan" mapstructure:"qr_scan"`
	Reconnect     string `yaml:"reconnect" mapstructure:"reconnect"`
	ToolExecution string `yaml:"tool_execution" mapstructure:"tool_execution"`
}

// WhatsmeowConfig holds whatsmeow-specific configuration
type WhatsmeowConfig struct {
	DatabasePath   string `yaml:"database_path" mapstructure:"database_path"`
	DeviceName     string `yaml:"device_name" mapstructure:"device_name"`
	LogLevel       string `yaml:"log_level" mapstructure:"log_level"`
	AutoOpenQR     bool   `yaml:"auto_open_qr" mapstructure:"auto_open_qr"`
	SessionTimeout string `yaml:"session_timeout" mapstructure:"session_timeout"`
	RetryAttempts  int    `yaml:"retry_attempts" mapstructure:"retry_attempts"`
	RetryDelay     string `yaml:"retry_delay" mapstructure:"retry_delay"`
}

// QRServiceConfig holds QR service configuration
type QRServiceConfig struct {
	Port            int    `yaml:"port" mapstructure:"port"`
	Timeout         string `yaml:"timeout" mapstructure:"timeout"`
	CountdownUpdate string `yaml:"countdown_update" mapstructure:"countdown_update"`
	AutoOpen        bool   `yaml:"auto_open" mapstructure:"auto_open"`
	Theme           string `yaml:"theme" mapstructure:"theme"` // light, dark, auto
}

// WhatsAppFeatures holds WhatsApp feature flags
type WhatsAppFeatures struct {
	MediaMessages       bool `yaml:"media_messages" mapstructure:"media_messages"`
	TemplateMessages    bool `yaml:"template_messages" mapstructure:"template_messages"`
	InteractiveMessages bool `yaml:"interactive_messages" mapstructure:"interactive_messages"`
	GroupManagement     bool `yaml:"group_management" mapstructure:"group_management"`
	ContactSync         bool `yaml:"contact_sync" mapstructure:"contact_sync"`
	MessageHistory      bool `yaml:"message_history" mapstructure:"message_history"`
}

// LoggingConfig holds logging configuration
type LoggingConfig struct {
	Level      string     `yaml:"level" mapstructure:"level"`
	Format     string     `yaml:"format" mapstructure:"format"` // json, text
	Output     []string   `yaml:"output" mapstructure:"output"` // console, file, syslog
	File       FileConfig `yaml:"file" mapstructure:"file"`
	Structured bool       `yaml:"structured" mapstructure:"structured"`
	Fields     LogFields  `yaml:"fields" mapstructure:"fields"`
}

// FileConfig holds file logging configuration
type FileConfig struct {
	Path       string `yaml:"path" mapstructure:"path"`
	MaxSize    int    `yaml:"max_size" mapstructure:"max_size"`       // MB
	MaxBackups int    `yaml:"max_backups" mapstructure:"max_backups"` // number of files
	MaxAge     int    `yaml:"max_age" mapstructure:"max_age"`         // days
	Compress   bool   `yaml:"compress" mapstructure:"compress"`
}

// LogFields holds additional log fields
type LogFields struct {
	Service   string `yaml:"service" mapstructure:"service"`
	Version   string `yaml:"version" mapstructure:"version"`
	Component string `yaml:"component" mapstructure:"component"`
}

// SecurityConfig holds security configuration
type SecurityConfig struct {
	Authentication AuthConfig   `yaml:"authentication" mapstructure:"authentication"`
	Authorization  AuthzConfig  `yaml:"authorization" mapstructure:"authorization"`
	Encryption     CryptoConfig `yaml:"encryption" mapstructure:"encryption"`
	APIKeys        APIKeyConfig `yaml:"api_keys" mapstructure:"api_keys"`
}

// AuthConfig holds authentication configuration
type AuthConfig struct {
	Enabled    bool   `yaml:"enabled" mapstructure:"enabled"`
	Provider   string `yaml:"provider" mapstructure:"provider"` // jwt, oauth2, api_key
	JWTSecret  string `yaml:"jwt_secret" mapstructure:"jwt_secret"`
	TokenTTL   string `yaml:"token_ttl" mapstructure:"token_ttl"`
	RefreshTTL string `yaml:"refresh_ttl" mapstructure:"refresh_ttl"`
}

// AuthzConfig holds authorization configuration
type AuthzConfig struct {
	Enabled     bool                `yaml:"enabled" mapstructure:"enabled"`
	Model       string              `yaml:"model" mapstructure:"model"` // rbac, abac
	Roles       map[string][]string `yaml:"roles" mapstructure:"roles"`
	Permissions map[string][]string `yaml:"permissions" mapstructure:"permissions"`
}

// CryptoConfig holds encryption configuration
type CryptoConfig struct {
	Algorithm string `yaml:"algorithm" mapstructure:"algorithm"`
	KeySize   int    `yaml:"key_size" mapstructure:"key_size"`
	SecretKey string `yaml:"secret_key" mapstructure:"secret_key"`
}

// APIKeyConfig holds API key configuration
type APIKeyConfig struct {
	Enabled     bool              `yaml:"enabled" mapstructure:"enabled"`
	Keys        map[string]string `yaml:"keys" mapstructure:"keys"`
	Rotation    bool              `yaml:"rotation" mapstructure:"rotation"`
	RotationTTL string            `yaml:"rotation_ttl" mapstructure:"rotation_ttl"`
}

// MetricsConfig holds metrics configuration
type MetricsConfig struct {
	Enabled   bool         `yaml:"enabled" mapstructure:"enabled"`
	Provider  string       `yaml:"provider" mapstructure:"provider"` // prometheus, statsd
	Address   string       `yaml:"address" mapstructure:"address"`
	Path      string       `yaml:"path" mapstructure:"path"`
	Namespace string       `yaml:"namespace" mapstructure:"namespace"`
	Subsystem string       `yaml:"subsystem" mapstructure:"subsystem"`
	Labels    MetricLabels `yaml:"labels" mapstructure:"labels"`
}

// MetricLabels holds metric label configuration
type MetricLabels struct {
	Service   string `yaml:"service" mapstructure:"service"`
	Version   string `yaml:"version" mapstructure:"version"`
	Instance  string `yaml:"instance" mapstructure:"instance"`
	Component string `yaml:"component" mapstructure:"component"`
}

// FeaturesConfig holds feature flag configuration
type FeaturesConfig struct {
	HealthChecks    bool `yaml:"health_checks" mapstructure:"health_checks"`
	Metrics         bool `yaml:"metrics" mapstructure:"metrics"`
	Tracing         bool `yaml:"tracing" mapstructure:"tracing"`
	Profiling       bool `yaml:"profiling" mapstructure:"profiling"`
	HotReload       bool `yaml:"hot_reload" mapstructure:"hot_reload"`
	ExperimentalAPI bool `yaml:"experimental_api" mapstructure:"experimental_api"`
}

// Environment represents the deployment environment
type Environment string

const (
	EnvDevelopment Environment = "development"
	EnvStaging     Environment = "staging"
	EnvProduction  Environment = "production"
	EnvTesting     Environment = "testing"
)

// Application constants
const (
	// Server information
	DefaultServerName        = "WhatsApp MCP Server"
	DefaultServerVersion     = "1.0.0"
	DefaultServerDescription = "Model Context Protocol server for WhatsApp integration"

	// Default ports and addresses
	DefaultHTTPPort    = 8080
	DefaultQRPort      = 8081
	DefaultHTTPAddress = "localhost"

	// Default timeouts
	DefaultRequestTimeout    = "30s"
	DefaultConnectionTimeout = "60s"
	DefaultQRScanTimeout     = "300s" // 5 minutes
	DefaultShutdownTimeout   = "30s"
	DefaultToolTimeout       = "60s"

	// Default database settings
	DefaultDatabasePath = "./whatsapp_session.db"
	DefaultDeviceName   = "MCP WhatsApp Server"

	// QR Service constants
	DefaultQRTimeout         = "2m"
	DefaultCountdownInterval = "1s"

	// Rate limiting defaults
	DefaultRateLimit       = 100
	DefaultRateLimitWindow = "1m"
	DefaultBurstLimit      = 10

	// WhatsApp specific defaults
	DefaultWhatsAppRateLimit = 80
	DefaultRetryAttempts     = 3
	DefaultRetryDelay        = "5s"

	// Logging defaults
	DefaultLogLevel = "info"
	DefaultLogFile  = "mcp-server.log"
)

// LoadConfig loads configuration from file and environment variables
func LoadConfig(configPath string, env Environment) (*Config, error) {
	v := viper.New()

	// Set default configuration
	setDefaults(v)

	// Configure viper
	v.SetConfigName("config")
	v.SetConfigType("yaml")

	// Add config paths
	if configPath != "" {
		v.AddConfigPath(configPath)
	}
	v.AddConfigPath("./config")
	v.AddConfigPath("./configs")
	v.AddConfigPath(".")

	// Environment-specific config
	if env != "" {
		v.SetConfigName(fmt.Sprintf("config.%s", env))
	}

	// Environment variables
	v.SetEnvPrefix("MCP")
	v.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))
	v.AutomaticEnv()

	// Read config file
	if err := v.ReadInConfig(); err != nil {
		if _, ok := err.(viper.ConfigFileNotFoundError); !ok {
			return nil, fmt.Errorf("failed to read config file: %w", err)
		}
		// Config file not found, use defaults and env vars
	}

	// Unmarshal config
	var config Config
	if err := v.Unmarshal(&config); err != nil {
		return nil, fmt.Errorf("failed to unmarshal config: %w", err)
	}

	// Validate configuration
	if err := validateConfig(&config); err != nil {
		return nil, fmt.Errorf("invalid configuration: %w", err)
	}

	return &config, nil
}

// setDefaults sets default configuration values
func setDefaults(v *viper.Viper) {
	// Server defaults
	v.SetDefault("server.name", DefaultServerName)
	v.SetDefault("server.version", DefaultServerVersion)
	v.SetDefault("server.description", DefaultServerDescription)
	v.SetDefault("server.transport.type", "stdio")
	v.SetDefault("server.transport.http.address", DefaultHTTPAddress)
	v.SetDefault("server.transport.http.port", DefaultHTTPPort)
	v.SetDefault("server.transport.http.read_timeout", DefaultRequestTimeout)
	v.SetDefault("server.transport.http.write_timeout", DefaultRequestTimeout)
	v.SetDefault("server.transport.http.shutdown_timeout", DefaultShutdownTimeout)
	v.SetDefault("server.timeouts.request", DefaultRequestTimeout)
	v.SetDefault("server.timeouts.shutdown", DefaultShutdownTimeout)
	v.SetDefault("server.timeouts.tool_execution", DefaultToolTimeout)
	v.SetDefault("server.rate_limit.enabled", true)
	v.SetDefault("server.rate_limit.strategy", "token_bucket")
	v.SetDefault("server.rate_limit.requests", DefaultRateLimit)
	v.SetDefault("server.rate_limit.window", DefaultRateLimitWindow)
	v.SetDefault("server.rate_limit.burst_limit", DefaultBurstLimit)

	// Database defaults
	v.SetDefault("database.type", "sqlite")
	v.SetDefault("database.dsn", "mcp_server.db")
	v.SetDefault("database.max_open_conns", 25)
	v.SetDefault("database.max_idle_conns", 5)
	v.SetDefault("database.max_lifetime", "5m")
	v.SetDefault("database.auto_migrate", true)

	// WhatsApp defaults
	v.SetDefault("whatsapp.provider", "whatsmeow")
	v.SetDefault("whatsapp.base_url", "https://graph.facebook.com/v18.0")

	// WhatsApp timeouts
	v.SetDefault("whatsapp.timeouts.request", DefaultRequestTimeout)
	v.SetDefault("whatsapp.timeouts.connection", DefaultConnectionTimeout)
	v.SetDefault("whatsapp.timeouts.qr_scan", DefaultQRScanTimeout)
	v.SetDefault("whatsapp.timeouts.reconnect", DefaultRequestTimeout)
	v.SetDefault("whatsapp.timeouts.tool_execution", DefaultToolTimeout)

	// WhatsApp rate limiting
	v.SetDefault("whatsapp.rate_limit.enabled", true)
	v.SetDefault("whatsapp.rate_limit.requests", DefaultWhatsAppRateLimit)
	v.SetDefault("whatsapp.rate_limit.window", DefaultRateLimitWindow)
	v.SetDefault("whatsapp.rate_limit.burst_limit", DefaultBurstLimit)

	// WhatsApp features
	v.SetDefault("whatsapp.features.media_messages", true)
	v.SetDefault("whatsapp.features.template_messages", false)
	v.SetDefault("whatsapp.features.interactive_messages", false)
	v.SetDefault("whatsapp.features.group_management", true)
	v.SetDefault("whatsapp.features.contact_sync", true)
	v.SetDefault("whatsapp.features.message_history", true)

	// Whatsmeow defaults
	v.SetDefault("whatsapp.whatsmeow.database_path", DefaultDatabasePath)
	v.SetDefault("whatsapp.whatsmeow.device_name", DefaultDeviceName)
	v.SetDefault("whatsapp.whatsmeow.log_level", DefaultLogLevel)
	v.SetDefault("whatsapp.whatsmeow.auto_open_qr", true)
	v.SetDefault("whatsapp.whatsmeow.session_timeout", "24h")
	v.SetDefault("whatsapp.whatsmeow.retry_attempts", DefaultRetryAttempts)
	v.SetDefault("whatsapp.whatsmeow.retry_delay", DefaultRetryDelay)

	// QR Service defaults
	v.SetDefault("whatsapp.qr_service.port", DefaultQRPort)
	v.SetDefault("whatsapp.qr_service.timeout", DefaultQRTimeout)
	v.SetDefault("whatsapp.qr_service.countdown_update", DefaultCountdownInterval)
	v.SetDefault("whatsapp.qr_service.auto_open", true)
	v.SetDefault("whatsapp.qr_service.theme", "auto")

	// Logging defaults
	v.SetDefault("logging.level", DefaultLogLevel)
	v.SetDefault("logging.format", "json")
	v.SetDefault("logging.output", []string{"console"})
	v.SetDefault("logging.structured", true)
	v.SetDefault("logging.file.path", DefaultLogFile)
	v.SetDefault("logging.file.max_size", 100)
	v.SetDefault("logging.file.max_backups", 3)
	v.SetDefault("logging.file.max_age", 28)
	v.SetDefault("logging.file.compress", true)

	// Security defaults
	v.SetDefault("security.authentication.enabled", false)
	v.SetDefault("security.authentication.provider", "jwt")
	v.SetDefault("security.authentication.token_ttl", "24h")
	v.SetDefault("security.authentication.refresh_ttl", "168h")
	v.SetDefault("security.authorization.enabled", false)
	v.SetDefault("security.authorization.model", "rbac")
	v.SetDefault("security.api_keys.enabled", false)
	v.SetDefault("security.api_keys.rotation", false)
	v.SetDefault("security.api_keys.rotation_ttl", "720h")

	// Metrics defaults
	v.SetDefault("metrics.enabled", false)
	v.SetDefault("metrics.provider", "prometheus")
	v.SetDefault("metrics.address", ":9090")
	v.SetDefault("metrics.path", "/metrics")
	v.SetDefault("metrics.namespace", "mcp")
	v.SetDefault("metrics.subsystem", "whatsapp")

	// Features defaults
	v.SetDefault("features.health_checks", true)
	v.SetDefault("features.metrics", false)
	v.SetDefault("features.tracing", false)
	v.SetDefault("features.profiling", false)
	v.SetDefault("features.hot_reload", false)
	v.SetDefault("features.experimental_api", false)
}

// validateConfig validates the configuration
func validateConfig(config *Config) error {
	// Validate server config
	if config.Server.Name == "" {
		return fmt.Errorf("server.name is required")
	}

	if config.Server.Transport.Type != "stdio" && config.Server.Transport.Type != "http" {
		return fmt.Errorf("server.transport.type must be 'stdio' or 'http'")
	}

	if config.Server.Transport.Type == "http" && config.Server.Transport.HTTP.Port <= 0 {
		return fmt.Errorf("server.transport.http.port must be greater than 0")
	}

	// Validate database config
	if config.Database.Type == "" {
		return fmt.Errorf("database.type is required")
	}

	if config.Database.DSN == "" {
		return fmt.Errorf("database.dsn is required")
	}

	// Validate WhatsApp config
	if config.WhatsApp.Provider == "" {
		return fmt.Errorf("whatsapp.provider is required")
	}

	// API key is only required for business/cloud API providers, not for whatsmeow
	if config.WhatsApp.Provider != "mock" && config.WhatsApp.Provider != "whatsmeow" && config.WhatsApp.APIKey == "" {
		return fmt.Errorf("whatsapp.api_key is required for business_api and cloud_api providers")
	}

	// Validate logging config
	if config.Logging.Level == "" {
		return fmt.Errorf("logging.level is required")
	}

	return nil
}

// GetConfigPath returns the configuration file path for the given environment
func GetConfigPath(env Environment) string {
	if env == "" {
		return "config.yaml"
	}
	return fmt.Sprintf("config.%s.yaml", env)
}

// DetectEnvironment detects the current environment from environment variables
func DetectEnvironment() Environment {
	env := os.Getenv("MCP_ENV")
	if env == "" {
		env = os.Getenv("ENVIRONMENT")
	}
	if env == "" {
		env = os.Getenv("ENV")
	}

	switch strings.ToLower(env) {
	case "dev", "development":
		return EnvDevelopment
	case "stage", "staging":
		return EnvStaging
	case "prod", "production":
		return EnvProduction
	case "test", "testing":
		return EnvTesting
	default:
		return EnvDevelopment
	}
}

// IsProduction returns true if the environment is production
func (e Environment) IsProduction() bool {
	return e == EnvProduction
}

// IsDevelopment returns true if the environment is development
func (e Environment) IsDevelopment() bool {
	return e == EnvDevelopment
}

// String returns the string representation of the environment
func (e Environment) String() string {
	return string(e)
}

// GetWhatsmeowConfig returns whatsmeow configuration from the main config
func (c *Config) GetWhatsmeowConfig() WhatsmeowConfig {
	return c.WhatsApp.Whatsmeow
}

// GetQRServiceConfig returns QR service configuration from the main config
func (c *Config) GetQRServiceConfig() QRServiceConfig {
	return c.WhatsApp.QRService
}

// GetWhatsAppTimeouts returns WhatsApp timeout configuration
func (c *Config) GetWhatsAppTimeouts() WhatsAppTimeouts {
	return c.WhatsApp.Timeouts
}

// IsWhatsmeowProvider returns true if the WhatsApp provider is whatsmeow
func (c *Config) IsWhatsmeowProvider() bool {
	return c.WhatsApp.Provider == "whatsmeow"
}

// IsMockProvider returns true if the WhatsApp provider is mock
func (c *Config) IsMockProvider() bool {
	return c.WhatsApp.Provider == "mock"
}

// GetHTTPAddress returns the full HTTP address (host:port)
func (c *Config) GetHTTPAddress() string {
	return fmt.Sprintf("%s:%d", c.Server.Transport.HTTP.Address, c.Server.Transport.HTTP.Port)
}

// GetQRServiceAddress returns the full QR service address (host:port)
func (c *Config) GetQRServiceAddress() string {
	return fmt.Sprintf("%s:%d", c.Server.Transport.HTTP.Address, c.WhatsApp.QRService.Port)
}
