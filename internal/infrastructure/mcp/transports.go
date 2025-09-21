package mcp

import (
	"bufio"
	"fmt"
	"net/http"
	"os"
	"sync"
	"time"

	"github.com/gorilla/websocket"
	"github.com/sabry-awad97/mcp-server-whatsapp/internal/domain/ports"
	"github.com/sabry-awad97/mcp-server-whatsapp/internal/domain/services"
)

// StdioTransport implements the Transport interface for stdio communication
type StdioTransport struct {
	mu             sync.RWMutex
	messageHandler ports.MessageHandler
	isConnected    bool
	logger         services.Logger
	stopChan       chan struct{}
	wg             sync.WaitGroup
}

// NewStdioTransport creates a new stdio transport
func NewStdioTransport(logger services.Logger) *StdioTransport {
	return &StdioTransport{
		logger:   logger,
		stopChan: make(chan struct{}),
	}
}

// Start starts the stdio transport
func (t *StdioTransport) Start() error {
	t.mu.Lock()
	defer t.mu.Unlock()

	if t.isConnected {
		return fmt.Errorf("transport already started")
	}

	if t.messageHandler == nil {
		return fmt.Errorf("message handler not set")
	}

	t.isConnected = true

	// Start reading from stdin
	t.wg.Add(1)
	go t.readLoop()

	t.logger.Info("Stdio transport started")
	return nil
}

// Stop stops the stdio transport
func (t *StdioTransport) Stop() error {
	t.mu.Lock()
	defer t.mu.Unlock()

	if !t.isConnected {
		return fmt.Errorf("transport not started")
	}

	close(t.stopChan)
	t.wg.Wait()
	t.isConnected = false

	t.logger.Info("Stdio transport stopped")
	return nil
}

// IsConnected returns whether the transport is connected
func (t *StdioTransport) IsConnected() bool {
	t.mu.RLock()
	defer t.mu.RUnlock()
	return t.isConnected
}

// Send sends a message through stdout
func (t *StdioTransport) Send(message []byte) error {
	t.mu.RLock()
	defer t.mu.RUnlock()

	if !t.isConnected {
		return fmt.Errorf("transport not connected")
	}

	// Write message to stdout
	_, err := os.Stdout.Write(append(message, '\n'))
	if err != nil {
		t.logger.Error("Failed to write to stdout", err)
		return err
	}

	return nil
}

// Receive reads a message from stdin
func (t *StdioTransport) Receive() ([]byte, error) {
	scanner := bufio.NewScanner(os.Stdin)
	if scanner.Scan() {
		return scanner.Bytes(), nil
	}

	if err := scanner.Err(); err != nil {
		return nil, err
	}

	return nil, fmt.Errorf("EOF")
}

// SetMessageHandler sets the message handler
func (t *StdioTransport) SetMessageHandler(handler ports.MessageHandler) error {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.messageHandler = handler
	return nil
}

// GetConnectionInfo returns connection information
func (t *StdioTransport) GetConnectionInfo() *ports.ConnectionInfo {
	t.mu.RLock()
	defer t.mu.RUnlock()

	return &ports.ConnectionInfo{
		Type:        "stdio",
		Connected:   t.isConnected,
		ConnectedAt: time.Now().Format(time.RFC3339),
		Metadata: map[string]string{
			"pid": fmt.Sprintf("%d", os.Getpid()),
		},
	}
}

// readLoop continuously reads from stdin
func (t *StdioTransport) readLoop() {
	defer t.wg.Done()

	scanner := bufio.NewScanner(os.Stdin)
	for {
		select {
		case <-t.stopChan:
			return
		default:
			if scanner.Scan() {
				message := scanner.Bytes()
				if len(message) > 0 {
					if err := t.messageHandler(message); err != nil {
						t.logger.Error("Message handler error", err)
					}
				}
			} else {
				if err := scanner.Err(); err != nil {
					t.logger.Error("Scanner error", err)
				}
				return
			}
		}
	}
}

// HTTPTransport implements the Transport interface for HTTP communication
type HTTPTransport struct {
	mu             sync.RWMutex
	messageHandler ports.MessageHandler
	isConnected    bool
	logger         services.Logger
	server         *http.Server
	upgrader       websocket.Upgrader
	connections    map[*websocket.Conn]bool
	connMutex      sync.RWMutex
}

// NewHTTPTransport creates a new HTTP transport
func NewHTTPTransport(logger services.Logger) *HTTPTransport {
	return &HTTPTransport{
		logger: logger,
		upgrader: websocket.Upgrader{
			CheckOrigin: func(r *http.Request) bool {
				return true // Allow all origins for now
			},
		},
		connections: make(map[*websocket.Conn]bool),
	}
}

// Start starts the HTTP transport
func (t *HTTPTransport) Start() error {
	t.mu.Lock()
	defer t.mu.Unlock()

	if t.isConnected {
		return fmt.Errorf("transport already started")
	}

	if t.messageHandler == nil {
		return fmt.Errorf("message handler not set")
	}

	mux := http.NewServeMux()
	mux.HandleFunc("/mcp", t.handleWebSocket)
	mux.HandleFunc("/health", t.handleHealth)

	t.server = &http.Server{
		Addr:    ":8080",
		Handler: mux,
	}

	go func() {
		if err := t.server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			t.logger.Error("HTTP server error", err)
		}
	}()

	t.isConnected = true
	t.logger.Info("HTTP transport started", "address", ":8080")
	return nil
}

// Stop stops the HTTP transport
func (t *HTTPTransport) Stop() error {
	t.mu.Lock()
	defer t.mu.Unlock()

	if !t.isConnected {
		return fmt.Errorf("transport not started")
	}

	// Close all WebSocket connections
	t.connMutex.Lock()
	for conn := range t.connections {
		conn.Close()
	}
	t.connections = make(map[*websocket.Conn]bool)
	t.connMutex.Unlock()

	// Stop HTTP server
	if t.server != nil {
		if err := t.server.Close(); err != nil {
			t.logger.Error("Failed to close HTTP server", err)
		}
	}

	t.isConnected = false
	t.logger.Info("HTTP transport stopped")
	return nil
}

// IsConnected returns whether the transport is connected
func (t *HTTPTransport) IsConnected() bool {
	t.mu.RLock()
	defer t.mu.RUnlock()
	return t.isConnected
}

// Send sends a message to all connected WebSocket clients
func (t *HTTPTransport) Send(message []byte) error {
	t.connMutex.RLock()
	defer t.connMutex.RUnlock()

	if len(t.connections) == 0 {
		return fmt.Errorf("no connected clients")
	}

	for conn := range t.connections {
		if err := conn.WriteMessage(websocket.TextMessage, message); err != nil {
			t.logger.Error("Failed to write to WebSocket", err)
			// Remove failed connection
			delete(t.connections, conn)
			conn.Close()
		}
	}

	return nil
}

// Receive is not used in HTTP transport as it's event-driven
func (t *HTTPTransport) Receive() ([]byte, error) {
	return nil, fmt.Errorf("receive not supported in HTTP transport")
}

// SetMessageHandler sets the message handler
func (t *HTTPTransport) SetMessageHandler(handler ports.MessageHandler) error {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.messageHandler = handler
	return nil
}

// GetConnectionInfo returns connection information
func (t *HTTPTransport) GetConnectionInfo() *ports.ConnectionInfo {
	t.mu.RLock()
	defer t.mu.RUnlock()

	t.connMutex.RLock()
	connectionCount := len(t.connections)
	t.connMutex.RUnlock()

	return &ports.ConnectionInfo{
		Type:        "http",
		Address:     "localhost",
		Port:        8080,
		Connected:   t.isConnected,
		ConnectedAt: time.Now().Format(time.RFC3339),
		Metadata: map[string]string{
			"connections": fmt.Sprintf("%d", connectionCount),
		},
	}
}

// handleWebSocket handles WebSocket connections
func (t *HTTPTransport) handleWebSocket(w http.ResponseWriter, r *http.Request) {
	conn, err := t.upgrader.Upgrade(w, r, nil)
	if err != nil {
		t.logger.Error("WebSocket upgrade failed", err)
		return
	}

	// Add connection to the pool
	t.connMutex.Lock()
	t.connections[conn] = true
	t.connMutex.Unlock()

	t.logger.Info("New WebSocket connection established")

	// Handle messages from this connection
	go t.handleConnection(conn)
}

// handleConnection handles a single WebSocket connection
func (t *HTTPTransport) handleConnection(conn *websocket.Conn) {
	defer func() {
		t.connMutex.Lock()
		delete(t.connections, conn)
		t.connMutex.Unlock()
		conn.Close()
		t.logger.Info("WebSocket connection closed")
	}()

	for {
		_, message, err := conn.ReadMessage()
		if err != nil {
			if websocket.IsUnexpectedCloseError(err, websocket.CloseGoingAway, websocket.CloseAbnormalClosure) {
				t.logger.Error("WebSocket error", err)
			}
			break
		}

		if len(message) > 0 {
			if err := t.messageHandler(message); err != nil {
				t.logger.Error("Message handler error", err)
			}
		}
	}
}

// handleHealth handles health check requests
func (t *HTTPTransport) handleHealth(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	w.Write([]byte(`{"status":"healthy","transport":"http"}`))
}
