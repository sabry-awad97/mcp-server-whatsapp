package qr

import (
	"context"
	"embed"
	"encoding/base64"
	"fmt"
	"html/template"
	"net/http"
	"os"
	"os/exec"
	"runtime"
	"strings"
	"sync"
	"time"

	"github.com/mdp/qrterminal/v3"
	"github.com/rs/zerolog"
	"github.com/skip2/go-qrcode"
)

//go:embed templates/*.html
var templateFS embed.FS

//go:embed static/*
var staticFS embed.FS

var indexTemplate *template.Template

// CountdownInterval defines the interval for countdown updates
const CountdownInterval = 1 * time.Second

// QRService handles QR code display and web interface
type QRService struct {
	logger    zerolog.Logger
	server    *http.Server
	qrCode    string
	qrImage   string
	status    string
	mutex     sync.RWMutex
	port      int
	onScan    func()
	onTimeout func()
}

// QRConfig holds configuration for QR service
type QRConfig struct {
	Port    int
	Timeout time.Duration
}

func initTemplates() error {
	htmlContent, err := templateFS.ReadFile("templates/index.html")
	if err != nil {
		return fmt.Errorf("failed to read template: %w", err)
	}
	indexTemplate = template.Must(template.New("index.html").Parse(string(htmlContent)))
	return nil
}

// NewQRService creates a new QR code service
func NewQRService(config QRConfig, logger zerolog.Logger) *QRService {
	if config.Port == 0 {
		config.Port = 8081
	}
	if config.Timeout == 0 {
		config.Timeout = 2 * time.Minute
	}

	// Initialize templates
	if err := initTemplates(); err != nil {
		logger.Error().Err(err).Msg("Failed to initialize templates")
	}

	return &QRService{
		logger: logger.With().Str("component", "qr-service").Logger(),
		port:   config.Port,
		status: "waiting",
	}
}

// DisplayQRCode shows QR code in terminal and starts web server
func (q *QRService) DisplayQRCode(ctx context.Context, qrCode string) error {
	q.mutex.Lock()
	q.qrCode = qrCode
	q.status = "scanning"
	q.mutex.Unlock()

	// Generate QR code image
	if err := q.generateQRImage(); err != nil {
		q.logger.Error().Err(err).Msg("Failed to generate QR image")
	}

	// Display in terminal
	q.displayInTerminal()

	// Start web server
	if err := q.startWebServer(ctx); err != nil {
		return fmt.Errorf("failed to start web server: %w", err)
	}

	// Always open browser automatically
	q.logger.Info().Msg("Automatically opening browser for QR code")
	q.openBrowser()

	return nil
}

// displayInTerminal shows QR code in terminal using ASCII art
func (q *QRService) displayInTerminal() {
	fmt.Println("\n" + strings.Repeat("=", 60))
	fmt.Println("🔗 WhatsApp QR Code Connection")
	fmt.Println(strings.Repeat("=", 60))

	// Generate terminal QR code

	fmt.Println("\n📱 Scan this QR code with WhatsApp:")
	qrterminal.GenerateHalfBlock(q.qrCode, qrterminal.L, os.Stdout)

	fmt.Printf("\n🌐 Or open in browser: http://localhost:%d\n", q.port)
	fmt.Println("\n📋 Instructions:")
	fmt.Println("  1. Open WhatsApp on your phone")
	fmt.Println("  2. Go to Settings → Linked Devices")
	fmt.Println("  3. Tap 'Link a Device'")
	fmt.Println("  4. Scan the QR code above")
	fmt.Println("\n⏱️  QR code expires in 2 minutes")
	fmt.Println(strings.Repeat("=", 60) + "\n")
}

// generateQRImage creates a base64 encoded QR code image
func (q *QRService) generateQRImage() error {
	// Generate QR code as PNG
	png, err := qrcode.Encode(q.qrCode, qrcode.Medium, 256)
	if err != nil {
		return fmt.Errorf("failed to encode QR code: %w", err)
	}

	// Convert to base64
	q.qrImage = base64.StdEncoding.EncodeToString(png)
	return nil
}

// startWebServer starts HTTP server for web interface
func (q *QRService) startWebServer(ctx context.Context) error {
	mux := http.NewServeMux()

	// QR code page
	mux.HandleFunc("/", q.handleQRPage)
	mux.HandleFunc("/api/status", q.handleAPIStatus)
	mux.HandleFunc("/refresh", q.handleRefresh)

	// Static files with proper MIME types
	mux.HandleFunc("/static/", q.handleStaticFiles)
	mux.HandleFunc("/favicon.ico", q.handleFavicon)

	q.server = &http.Server{
		Addr:    fmt.Sprintf(":%d", q.port),
		Handler: mux,
	}

	// Start server in goroutine
	go func() {
		q.logger.Info().
			Int("port", q.port).
			Msg("Starting QR code web server")

		if err := q.server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			q.logger.Error().Err(err).Msg("QR web server error")
		}
	}()

	// Wait a moment for server to start
	time.Sleep(100 * time.Millisecond)
	return nil
}

// handleQRPage serves the QR code web page
func (q *QRService) handleQRPage(w http.ResponseWriter, r *http.Request) {
	q.mutex.RLock()
	qrImage := q.qrImage
	status := q.status
	q.mutex.RUnlock()

	data := struct {
		QRImage string
		Status  string
	}{
		QRImage: qrImage,
		Status:  status,
	}

	w.Header().Set("Content-Type", "text/html")
	if err := indexTemplate.Execute(w, data); err != nil {
		q.logger.Error().Err(err).Msg("Failed to execute template")
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
	}
}

// handleAPIStatus returns JSON status for AJAX requests
func (q *QRService) handleAPIStatus(w http.ResponseWriter, r *http.Request) {
	q.mutex.RLock()
	status := q.status
	q.mutex.RUnlock()

	w.Header().Set("Content-Type", "application/json")
	fmt.Fprintf(w, `{"status": "%s"}`, status)
}

// handleRefresh refreshes the page
func (q *QRService) handleRefresh(w http.ResponseWriter, r *http.Request) {
	http.Redirect(w, r, "/", http.StatusFound)
}

// handleStaticFiles serves static files with correct MIME types
func (q *QRService) handleStaticFiles(w http.ResponseWriter, r *http.Request) {
	// Remove /static/ prefix to get the file path
	filePath := strings.TrimPrefix(r.URL.Path, "/static/")

	// Read file from embedded filesystem
	content, err := staticFS.ReadFile("static/" + filePath)
	if err != nil {
		q.logger.Error().
			Err(err).
			Str("file", filePath).
			Msg("Static file not found")
		http.NotFound(w, r)
		return
	}

	// Set correct MIME type based on file extension
	switch {
	case strings.HasSuffix(filePath, ".css"):
		w.Header().Set("Content-Type", "text/css")
	case strings.HasSuffix(filePath, ".js"):
		w.Header().Set("Content-Type", "application/javascript")
	case strings.HasSuffix(filePath, ".png"):
		w.Header().Set("Content-Type", "image/png")
	case strings.HasSuffix(filePath, ".jpg"), strings.HasSuffix(filePath, ".jpeg"):
		w.Header().Set("Content-Type", "image/jpeg")
	case strings.HasSuffix(filePath, ".svg"):
		w.Header().Set("Content-Type", "image/svg+xml")
	case strings.HasSuffix(filePath, ".ico"):
		w.Header().Set("Content-Type", "image/x-icon")
	default:
		w.Header().Set("Content-Type", "text/plain")
	}

	// Set cache headers for static files
	w.Header().Set("Cache-Control", "public, max-age=3600")

	// Write the file content
	w.Write(content)
}

// SetCallbacks sets callback functions for QR events
func (q *QRService) SetCallbacks(onScan, onTimeout func()) {
	q.mutex.Lock()
	q.onScan = onScan
	q.onTimeout = onTimeout
	q.mutex.Unlock()
}

// UpdateStatus updates the connection status
func (q *QRService) UpdateStatus(status string) {
	q.mutex.Lock()
	q.status = status
	q.mutex.Unlock()

	q.logger.Info().
		Str("status", status).
		Msg("QR service status updated")

	// Call appropriate callback
	switch status {
	case "connected":
		if q.onScan != nil {
			q.onScan()
		}
	case "expired":
		if q.onTimeout != nil {
			q.onTimeout()
		}
	}
}

// handleFavicon serves a simple favicon
func (q *QRService) handleFavicon(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "image/x-icon")
	// Simple 16x16 favicon data (WhatsApp green)
	favicon := []byte{
		0x00, 0x00, 0x01, 0x00, 0x01, 0x00, 0x10, 0x10, 0x00, 0x00, 0x01, 0x00, 0x20, 0x00, 0x68, 0x04,
		0x00, 0x00, 0x16, 0x00, 0x00, 0x00, 0x28, 0x00, 0x00, 0x00, 0x10, 0x00, 0x00, 0x00, 0x20, 0x00,
	}
	w.Write(favicon)
}

// openBrowser opens the default browser to the QR page
func (q *QRService) openBrowser() {
	q.logger.Info().
		Str("os", runtime.GOOS).
		Msg("Starting browser open process")

	// Wait a moment for the web server to fully start
	time.Sleep(1 * time.Second)

	url := fmt.Sprintf("http://localhost:%d", q.port)

	q.logger.Info().
		Str("url", url).
		Str("os", runtime.GOOS).
		Msg("Attempting to open browser")

	var err error
	switch runtime.GOOS {
	case "windows":
		q.logger.Debug().Msg("Using Windows rundll32 command")
		err = exec.Command("rundll32", "url.dll,FileProtocolHandler", url).Start()
	case "darwin":
		q.logger.Debug().Msg("Using macOS open command")
		err = exec.Command("open", url).Start()
	case "linux":
		q.logger.Debug().Msg("Using Linux xdg-open command")
		err = exec.Command("xdg-open", url).Start()
	default:
		q.logger.Warn().
			Str("url", url).
			Str("os", runtime.GOOS).
			Msg("Unsupported OS for auto-opening browser - please open manually")
		return
	}

	if err != nil {
		q.logger.Error().
			Err(err).
			Str("url", url).
			Str("os", runtime.GOOS).
			Msg("Failed to open browser - please open manually")
	} else {
		q.logger.Info().
			Str("url", url).
			Str("os", runtime.GOOS).
			Msg("Successfully executed browser open command")
	}
}

// Stop gracefully stops the QR service
func (q *QRService) Stop(ctx context.Context) error {
	if q.server != nil {
		q.logger.Info().Msg("Stopping QR service web server")
		return q.server.Shutdown(ctx)
	}
	return nil
}
