package logging

import (
	"io"
	"os"
	"time"

	"github.com/rs/zerolog"
	"github.com/sabry-awad97/mcp-server-whatsapp/internal/domain/services"
)

// ZerologLogger implements the Logger interface using zerolog
type ZerologLogger struct {
	logger zerolog.Logger
}

// NewZerologLogger creates a new zerolog logger instance
func NewZerologLogger(level string, output io.Writer) *ZerologLogger {
	if output == nil {
		output = os.Stdout
	}

	// Parse log level
	logLevel, err := zerolog.ParseLevel(level)
	if err != nil {
		logLevel = zerolog.InfoLevel
	}

	// Configure zerolog
	zerolog.TimeFieldFormat = time.RFC3339
	logger := zerolog.New(output).
		Level(logLevel).
		With().
		Timestamp().
		Caller().
		Logger()

	return &ZerologLogger{
		logger: logger,
	}
}

// NewConsoleLogger creates a console-friendly logger with pretty output
func NewConsoleLogger(level string) *ZerologLogger {
	logLevel, err := zerolog.ParseLevel(level)
	if err != nil {
		logLevel = zerolog.InfoLevel
	}

	output := zerolog.ConsoleWriter{
		Out:        os.Stdout,
		TimeFormat: time.RFC3339,
		NoColor:    false,
	}

	logger := zerolog.New(output).
		Level(logLevel).
		With().
		Timestamp().
		Caller().
		Logger()

	return &ZerologLogger{
		logger: logger,
	}
}

// NewFileLogger creates a file-based logger
func NewFileLogger(level, filename string) (*ZerologLogger, error) {
	file, err := os.OpenFile(filename, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0666)
	if err != nil {
		return nil, err
	}

	return NewZerologLogger(level, file), nil
}

// Info logs an info message
func (l *ZerologLogger) Info(msg string, fields ...interface{}) {
	event := l.logger.Info()
	l.addFields(event, fields...)
	event.Msg(msg)
}

// Error logs an error message
func (l *ZerologLogger) Error(msg string, err error, fields ...interface{}) {
	event := l.logger.Error().Err(err)
	l.addFields(event, fields...)
	event.Msg(msg)
}

// Debug logs a debug message
func (l *ZerologLogger) Debug(msg string, fields ...interface{}) {
	event := l.logger.Debug()
	l.addFields(event, fields...)
	event.Msg(msg)
}

// Warn logs a warning message
func (l *ZerologLogger) Warn(msg string, fields ...interface{}) {
	event := l.logger.Warn()
	l.addFields(event, fields...)
	event.Msg(msg)
}

// addFields adds key-value pairs to the log event
func (l *ZerologLogger) addFields(event *zerolog.Event, fields ...interface{}) {
	for i := 0; i < len(fields); i += 2 {
		if i+1 < len(fields) {
			key, ok := fields[i].(string)
			if ok {
				value := fields[i+1]
				event.Interface(key, value)
			}
		}
	}
}

// WithFields returns a new logger with additional fields
func (l *ZerologLogger) WithFields(fields map[string]interface{}) services.Logger {
	ctx := l.logger.With()
	for key, value := range fields {
		ctx = ctx.Interface(key, value)
	}
	return &ZerologLogger{
		logger: ctx.Logger(),
	}
}

// WithComponent returns a new logger with a component field
func (l *ZerologLogger) WithComponent(component string) services.Logger {
	return &ZerologLogger{
		logger: l.logger.With().Str("component", component).Logger(),
	}
}

// GetLevel returns the current log level
func (l *ZerologLogger) GetLevel() string {
	return l.logger.GetLevel().String()
}

// SetLevel sets the log level
func (l *ZerologLogger) SetLevel(level string) error {
	logLevel, err := zerolog.ParseLevel(level)
	if err != nil {
		return err
	}
	l.logger = l.logger.Level(logLevel)
	return nil
}

// GetZerolog returns the underlying zerolog logger for advanced usage
func (l *ZerologLogger) GetZerolog() zerolog.Logger {
	return l.logger
}

// LoggerConfig represents logger configuration
type LoggerConfig struct {
	Level      string `json:"level" yaml:"level"`
	Output     string `json:"output" yaml:"output"` // "console", "file", "both"
	Filename   string `json:"filename" yaml:"filename"`
	MaxSize    int    `json:"max_size" yaml:"max_size"`       // MB
	MaxBackups int    `json:"max_backups" yaml:"max_backups"` // number of backup files
	MaxAge     int    `json:"max_age" yaml:"max_age"`         // days
	Compress   bool   `json:"compress" yaml:"compress"`
}

// DefaultLoggerConfig returns default logger configuration
func DefaultLoggerConfig() LoggerConfig {
	return LoggerConfig{
		Level:      "info",
		Output:     "console",
		Filename:   "mcp-server.log",
		MaxSize:    100,
		MaxBackups: 3,
		MaxAge:     28,
		Compress:   true,
	}
}

// NewLoggerFromConfig creates a logger from configuration
func NewLoggerFromConfig(config LoggerConfig) (services.Logger, error) {
	switch config.Output {
	case "console":
		return NewConsoleLogger(config.Level), nil
	case "file":
		return NewFileLogger(config.Level, config.Filename)
	case "both":
		// Create multi-writer for both console and file
		fileLogger, err := NewFileLogger(config.Level, config.Filename)
		if err != nil {
			return nil, err
		}

		consoleLogger := NewConsoleLogger(config.Level)

		// Return a composite logger that writes to both
		return NewCompositeLogger(consoleLogger, fileLogger), nil
	default:
		return NewConsoleLogger(config.Level), nil
	}
}

// CompositeLogger writes to multiple loggers
type CompositeLogger struct {
	loggers []services.Logger
}

// NewCompositeLogger creates a new composite logger
func NewCompositeLogger(loggers ...services.Logger) *CompositeLogger {
	return &CompositeLogger{
		loggers: loggers,
	}
}

// Info logs to all underlying loggers
func (c *CompositeLogger) Info(msg string, fields ...interface{}) {
	for _, logger := range c.loggers {
		logger.Info(msg, fields...)
	}
}

// Error logs to all underlying loggers
func (c *CompositeLogger) Error(msg string, err error, fields ...interface{}) {
	for _, logger := range c.loggers {
		logger.Error(msg, err, fields...)
	}
}

// Debug logs to all underlying loggers
func (c *CompositeLogger) Debug(msg string, fields ...interface{}) {
	for _, logger := range c.loggers {
		logger.Debug(msg, fields...)
	}
}

// Warn logs to all underlying loggers
func (c *CompositeLogger) Warn(msg string, fields ...interface{}) {
	for _, logger := range c.loggers {
		logger.Warn(msg, fields...)
	}
}

// StructuredLogger provides structured logging capabilities
type StructuredLogger struct {
	*ZerologLogger
	context map[string]interface{}
}

// NewStructuredLogger creates a new structured logger
func NewStructuredLogger(baseLogger *ZerologLogger) *StructuredLogger {
	return &StructuredLogger{
		ZerologLogger: baseLogger,
		context:       make(map[string]interface{}),
	}
}

// WithContext adds context to the logger
func (s *StructuredLogger) WithContext(key string, value interface{}) *StructuredLogger {
	newContext := make(map[string]interface{})
	for k, v := range s.context {
		newContext[k] = v
	}
	newContext[key] = value

	return &StructuredLogger{
		ZerologLogger: s.ZerologLogger,
		context:       newContext,
	}
}

// LogEvent logs a structured event
func (s *StructuredLogger) LogEvent(event LogEvent) {
	logEvent := s.logger.Info()

	// Add context fields
	for key, value := range s.context {
		logEvent.Interface(key, value)
	}

	// Add event fields
	for key, value := range event.Fields {
		logEvent.Interface(key, value)
	}

	logEvent.
		Str("event_type", event.Type).
		Str("event_id", event.ID).
		Time("event_time", event.Timestamp).
		Msg(event.Message)
}

// LogEvent represents a structured log event
type LogEvent struct {
	ID        string                 `json:"id"`
	Type      string                 `json:"type"`
	Message   string                 `json:"message"`
	Timestamp time.Time              `json:"timestamp"`
	Fields    map[string]interface{} `json:"fields"`
}

// NewLogEvent creates a new log event
func NewLogEvent(eventType, message string) LogEvent {
	return LogEvent{
		ID:        generateEventID(),
		Type:      eventType,
		Message:   message,
		Timestamp: time.Now(),
		Fields:    make(map[string]interface{}),
	}
}

// WithField adds a field to the log event
func (e LogEvent) WithField(key string, value interface{}) LogEvent {
	e.Fields[key] = value
	return e
}

// generateEventID generates a unique event ID
func generateEventID() string {
	return time.Now().Format("20060102150405") + "_" + randomString(8)
}

// randomString generates a random string of specified length
func randomString(length int) string {
	const charset = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
	b := make([]byte, length)
	for i := range b {
		b[i] = charset[time.Now().UnixNano()%int64(len(charset))]
	}
	return string(b)
}
