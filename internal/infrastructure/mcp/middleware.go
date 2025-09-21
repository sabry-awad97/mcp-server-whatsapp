package mcp

import (
	"context"
	"fmt"
	"time"

	"github.com/sabry-awad97/mcp-server-whatsapp/internal/domain/ports"
	"github.com/sabry-awad97/mcp-server-whatsapp/internal/domain/services"
)

// LoggingMiddleware logs request and response information
func LoggingMiddleware(logger services.Logger) Middleware {
	return func(next RequestHandler) RequestHandler {
		return func(ctx context.Context, request *ports.MCPRequest) (*ports.MCPResponse, error) {
			start := time.Now()

			logger.Info("Request received",
				"method", request.Method,
				"id", request.ID,
				"params_count", len(request.Params),
			)

			response, err := next(ctx, request)

			duration := time.Since(start)

			if err != nil {
				logger.Error("Request failed", err,
					"method", request.Method,
					"id", request.ID,
					"duration", duration,
				)
			} else {
				logger.Info("Request completed",
					"method", request.Method,
					"id", request.ID,
					"duration", duration,
				)
			}

			return response, err
		}
	}
}

// RateLimitingMiddleware implements rate limiting
func RateLimitingMiddleware(rateLimiter RateLimiter) Middleware {
	return func(next RequestHandler) RequestHandler {
		return func(ctx context.Context, request *ports.MCPRequest) (*ports.MCPResponse, error) {
			// Extract session ID from context or request
			sessionID := extractSessionID(ctx, request)

			if !rateLimiter.Allow(sessionID) {
				return &ports.MCPResponse{
					JSONRPC: "2.0",
					ID:      request.ID,
					Error: &ports.MCPError{
						Code:    -32000,
						Message: "Rate limit exceeded",
						Data:    "Too many requests",
					},
				}, nil
			}

			return next(ctx, request)
		}
	}
}

// ValidationMiddleware validates incoming requests
func ValidationMiddleware() Middleware {
	return func(next RequestHandler) RequestHandler {
		return func(ctx context.Context, request *ports.MCPRequest) (*ports.MCPResponse, error) {
			// Validate JSON-RPC version
			if request.JSONRPC != "2.0" {
				return &ports.MCPResponse{
					JSONRPC: "2.0",
					ID:      request.ID,
					Error: &ports.MCPError{
						Code:    -32600,
						Message: "Invalid Request",
						Data:    "JSON-RPC version must be 2.0",
					},
				}, nil
			}

			// Validate method
			if request.Method == "" {
				return &ports.MCPResponse{
					JSONRPC: "2.0",
					ID:      request.ID,
					Error: &ports.MCPError{
						Code:    -32600,
						Message: "Invalid Request",
						Data:    "Method is required",
					},
				}, nil
			}

			// Validate specific method requirements
			if err := validateMethodParams(request); err != nil {
				return &ports.MCPResponse{
					JSONRPC: "2.0",
					ID:      request.ID,
					Error: &ports.MCPError{
						Code:    -32602,
						Message: "Invalid params",
						Data:    err.Error(),
					},
				}, nil
			}

			return next(ctx, request)
		}
	}
}

// AuthenticationMiddleware handles authentication (placeholder)
func AuthenticationMiddleware(authProvider AuthProvider) Middleware {
	return func(next RequestHandler) RequestHandler {
		return func(ctx context.Context, request *ports.MCPRequest) (*ports.MCPResponse, error) {
			// Skip authentication for certain methods
			if isPublicMethod(request.Method) {
				return next(ctx, request)
			}

			// Extract and validate authentication token
			token := extractAuthToken(ctx, request)
			if token == "" {
				return &ports.MCPResponse{
					JSONRPC: "2.0",
					ID:      request.ID,
					Error: &ports.MCPError{
						Code:    -32001,
						Message: "Authentication required",
						Data:    "Missing authentication token",
					},
				}, nil
			}

			// Validate token
			userInfo, err := authProvider.ValidateToken(token)
			if err != nil {
				return &ports.MCPResponse{
					JSONRPC: "2.0",
					ID:      request.ID,
					Error: &ports.MCPError{
						Code:    -32002,
						Message: "Authentication failed",
						Data:    err.Error(),
					},
				}, nil
			}

			// Add user info to context
			ctx = context.WithValue(ctx, "user", userInfo)
			return next(ctx, request)
		}
	}
}

// MetricsMiddleware collects metrics
func MetricsMiddleware(metricsCollector MetricsCollector) Middleware {
	return func(next RequestHandler) RequestHandler {
		return func(ctx context.Context, request *ports.MCPRequest) (*ports.MCPResponse, error) {
			start := time.Now()

			// Increment request counter
			metricsCollector.IncrementCounter("mcp_requests_total", map[string]string{
				"method": request.Method,
			})

			response, err := next(ctx, request)

			duration := time.Since(start)

			// Record request duration
			metricsCollector.RecordDuration("mcp_request_duration", duration, map[string]string{
				"method": request.Method,
			})

			// Record error if any
			if err != nil {
				metricsCollector.IncrementCounter("mcp_errors_total", map[string]string{
					"method": request.Method,
					"error":  "internal",
				})
			} else if response.Error != nil {
				metricsCollector.IncrementCounter("mcp_errors_total", map[string]string{
					"method": request.Method,
					"error":  fmt.Sprintf("%d", response.Error.Code),
				})
			}

			return response, err
		}
	}
}

// RecoveryMiddleware handles panics
func RecoveryMiddleware(logger services.Logger) Middleware {
	return func(next RequestHandler) RequestHandler {
		return func(ctx context.Context, request *ports.MCPRequest) (response *ports.MCPResponse, err error) {
			defer func() {
				if r := recover(); r != nil {
					logger.Error("Panic recovered", fmt.Errorf("%v", r),
						"method", request.Method,
						"id", request.ID,
					)

					response = &ports.MCPResponse{
						JSONRPC: "2.0",
						ID:      request.ID,
						Error: &ports.MCPError{
							Code:    -32603,
							Message: "Internal error",
							Data:    "Server panic recovered",
						},
					}
					err = nil
				}
			}()

			return next(ctx, request)
		}
	}
}

// Helper functions

func extractSessionID(ctx context.Context, request *ports.MCPRequest) string {
	// Try to get session ID from context first
	if sessionID, ok := ctx.Value("session_id").(string); ok {
		return sessionID
	}

	// Fallback to extracting from request params or headers
	if sessionID, ok := request.Params["session_id"].(string); ok {
		return sessionID
	}

	// Default session ID
	return "default"
}

func validateMethodParams(request *ports.MCPRequest) error {
	switch request.Method {
	case "tools/call":
		if _, ok := request.Params["name"]; !ok {
			return fmt.Errorf("tool name is required")
		}
	case "resources/read":
		if _, ok := request.Params["uri"]; !ok {
			return fmt.Errorf("resource URI is required")
		}
	case "prompts/get":
		if _, ok := request.Params["name"]; !ok {
			return fmt.Errorf("prompt name is required")
		}
	}
	return nil
}

func isPublicMethod(method string) bool {
	publicMethods := map[string]bool{
		"initialize": true,
		"ping":       true,
		"tools/list": true,
	}
	return publicMethods[method]
}

func extractAuthToken(ctx context.Context, request *ports.MCPRequest) string {
	// Try to get token from context
	if token, ok := ctx.Value("auth_token").(string); ok {
		return token
	}

	// Try to get token from request params
	if token, ok := request.Params["auth_token"].(string); ok {
		return token
	}

	return ""
}

// Interfaces for dependency injection

// AuthProvider interface for authentication
type AuthProvider interface {
	ValidateToken(token string) (*UserInfo, error)
}

// UserInfo represents authenticated user information
type UserInfo struct {
	ID       string            `json:"id"`
	Username string            `json:"username"`
	Roles    []string          `json:"roles"`
	Metadata map[string]string `json:"metadata"`
}

// MetricsCollector interface for metrics collection
type MetricsCollector interface {
	IncrementCounter(name string, labels map[string]string)
	RecordDuration(name string, duration time.Duration, labels map[string]string)
	RecordGauge(name string, value float64, labels map[string]string)
}
