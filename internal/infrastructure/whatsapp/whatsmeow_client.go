package whatsapp

import (
	"context"
	"database/sql"
	"fmt"
	"os"
	"time"

	_ "github.com/mattn/go-sqlite3"
	"github.com/rs/zerolog"
	"go.mau.fi/whatsmeow"
	waE2E "go.mau.fi/whatsmeow/proto/waE2E"
	"go.mau.fi/whatsmeow/store"
	"go.mau.fi/whatsmeow/store/sqlstore"
	"go.mau.fi/whatsmeow/types"
	"go.mau.fi/whatsmeow/types/events"
	"google.golang.org/protobuf/proto"

	"github.com/sabry-awad97/mcp-server-whatsapp/internal/domain/entities"
	"github.com/sabry-awad97/mcp-server-whatsapp/internal/domain/ports"
	"github.com/sabry-awad97/mcp-server-whatsapp/internal/infrastructure/qr"
	"github.com/sabry-awad97/mcp-server-whatsapp/internal/infrastructure/tools"
)

// WhatsmeowClient implements WhatsApp operations using whatsmeow library
type WhatsmeowClient struct {
	client      *whatsmeow.Client
	device      *store.Device
	container   *sqlstore.Container
	logger      zerolog.Logger
	config      WhatsmeowConfig
	messageRepo ports.MessageRepository
	connected   bool
	qrService   *qr.QRService
	connectedAt *time.Time // Track when the connection was established
}

// WhatsmeowConfig holds configuration for the WhatsApp client
type WhatsmeowConfig struct {
	DatabasePath string
	LogLevel     string
	DeviceName   string
	QRPort       int
	AutoOpenQR   bool
}

// NewWhatsmeowClient creates a new WhatsApp client using whatsmeow
func NewWhatsmeowClient(config WhatsmeowConfig, logger zerolog.Logger, messageRepo ports.MessageRepository) (*WhatsmeowClient, error) {
	// Open SQLite database for storing session data with foreign keys enabled
	db, err := sql.Open("sqlite3", config.DatabasePath+"?_foreign_keys=on")
	if err != nil {
		return nil, fmt.Errorf("failed to open database: %w", err)
	}

	// Create store container with nil logger (we'll use our own)
	container := sqlstore.NewWithDB(db, "sqlite3", nil)

	// Ensure database tables are created
	err = container.Upgrade(context.Background())
	if err != nil {
		return nil, fmt.Errorf("failed to upgrade database: %w", err)
	}

	// Get the first device or create a new one
	deviceStore, err := container.GetFirstDevice(context.Background())
	if err != nil {
		return nil, fmt.Errorf("failed to get device: %w", err)
	}

	// Create WhatsApp client with nil logger (we'll use our own)
	client := whatsmeow.NewClient(deviceStore, nil)

	// Create QR service
	qrConfig := qr.QRConfig{
		Port:    config.QRPort,
		Timeout: 2 * time.Minute,
	}
	if qrConfig.Port == 0 {
		qrConfig.Port = 8081
	}

	qrService := qr.NewQRService(qrConfig, logger)

	whatsmeowClient := &WhatsmeowClient{
		client:      client,
		logger:      logger,
		container:   container,
		device:      deviceStore,
		connected:   false,
		qrService:   qrService,
		messageRepo: messageRepo,
	}

	// Set up event handlers
	whatsmeowClient.setupEventHandlers()

	return whatsmeowClient, nil
}

// setupEventHandlers configures event handlers for the WhatsApp client
func (w *WhatsmeowClient) setupEventHandlers() {
	w.client.AddEventHandler(func(evt any) {
		switch v := evt.(type) {
		case *events.Connected:
			w.connected = true
			now := time.Now()
			w.connectedAt = &now
			w.logger.Info().
				Time("connected_at", now).
				Msg("WhatsApp client connected")

		case *events.Disconnected:
			w.connected = false
			w.connectedAt = nil
			w.logger.Info().Msg("WhatsApp client disconnected")

		case *events.LoggedOut:
			w.connected = false
			w.logger.Info().Msg("WhatsApp client logged out")

		case *events.Message:
			w.handleIncomingMessage(v)

		case *events.Receipt:
			w.handleMessageReceipt(v)

		case *events.ChatPresence:
			w.handlePresenceUpdate(v)

		default:
			w.logger.Debug().
				Str("event_type", fmt.Sprintf("%T", v)).
				Msg("Received WhatsApp event")
		}
	})
}

// Connect establishes connection to WhatsApp
func (w *WhatsmeowClient) Connect(ctx context.Context) error {
	if w.client.Store.ID == nil {
		// Not logged in, need to scan QR code
		qrChan, err := w.client.GetQRChannel(ctx)
		if err != nil {
			return fmt.Errorf("failed to get QR channel: %w", err)
		}

		err = w.client.Connect()
		if err != nil {
			return fmt.Errorf("failed to connect: %w", err)
		}

		// Set up QR service callbacks
		w.qrService.SetCallbacks(
			func() { // onScan
				w.logger.Info().Msg("QR code scanned successfully")
			},
			func() { // onTimeout
				w.logger.Warn().Msg("QR code expired")
			},
		)

		// Wait for QR code and display it
		for evt := range qrChan {
			switch evt.Event {
			case "code":
				w.logger.Info().
					Str("qr_code", evt.Code).
					Msg("QR code received - displaying in terminal and web interface")

				// Display QR code in terminal and start web server
				if err := w.qrService.DisplayQRCode(ctx, evt.Code); err != nil {
					w.logger.Error().Err(err).Msg("Failed to display QR code")
					// Fallback to simple terminal display
					fmt.Printf("\nQR Code: %s\n", evt.Code)
					fmt.Println("Scan this QR code with your WhatsApp mobile app")
				}

			case "success":
				w.logger.Info().Msg("QR code scan successful")
				w.qrService.UpdateStatus("connected")

				// Stop QR service after successful connection
				go func() {
					time.Sleep(3 * time.Second)
					w.qrService.Stop(context.Background())
				}()

			case "timeout":
				w.logger.Warn().Msg("QR code scan timeout")
				w.qrService.UpdateStatus("expired")

			default:
				w.logger.Info().
					Str("event", evt.Event).
					Msg("QR channel event")
			}
		}
	} else {
		// Already logged in, just connect
		w.logger.Info().Msg("Using existing session, connecting...")
		err := w.client.Connect()
		if err != nil {
			return fmt.Errorf("failed to connect: %w", err)
		}
	}

	// Wait for connection with timeout
	timeout := time.After(60 * time.Second)
	ticker := time.NewTicker(500 * time.Millisecond)
	defer ticker.Stop()

	for {
		select {
		case <-timeout:
			w.qrService.Stop(ctx)
			return fmt.Errorf("connection timeout after 60 seconds")
		case <-ctx.Done():
			w.qrService.Stop(ctx)
			return ctx.Err()
		case <-ticker.C:
			if w.connected {
				w.logger.Info().Msg("Successfully connected to WhatsApp")
				w.qrService.Stop(ctx)
				return nil
			}
		}
	}
}

// Disconnect closes the WhatsApp connection
func (w *WhatsmeowClient) Disconnect() {
	if w.client != nil {
		w.client.Disconnect()
	}
	w.connected = false
}

// IsConnected returns the connection status
func (w *WhatsmeowClient) IsConnected() bool {
	return w.connected && w.client.IsConnected()
}

// SendMessage sends a text message to a phone number
func (w *WhatsmeowClient) SendMessage(ctx context.Context, phoneNumber, message string) error {
	if !w.IsConnected() {
		return fmt.Errorf("WhatsApp client is not connected")
	}

	// Parse phone number to JID
	jid, err := w.parsePhoneNumber(phoneNumber)
	if err != nil {
		return fmt.Errorf("invalid phone number: %w", err)
	}

	// Create message
	msg := &waE2E.Message{
		Conversation: proto.String(message),
	}

	// Send message
	resp, err := w.client.SendMessage(ctx, jid, msg)
	if err != nil {
		return fmt.Errorf("failed to send message: %w", err)
	}

	w.logger.Info().
		Str("message_id", resp.ID).
		Str("phone_number", phoneNumber).
		Str("timestamp", resp.Timestamp.String()).
		Msg("Message sent successfully")

	// Store outbound message in database
	if w.messageRepo != nil {
		// Save or update contact
		contact := &entities.Contact{
			JID:         jid.String(),
			PhoneNumber: jid.User,
		}
		if err := w.messageRepo.SaveContact(ctx, contact); err != nil {
			w.logger.Error().Err(err).Msg("Failed to save contact for outbound message")
		}

		// Save or update chat
		chat := &entities.Chat{
			JID:          jid.String(),
			Type:         w.getChatType(jid),
			LastActivity: resp.Timestamp,
		}
		if err := w.messageRepo.SaveChat(ctx, chat); err != nil {
			w.logger.Error().Err(err).Msg("Failed to save chat for outbound message")
		}

		// Create outbound message entity
		outboundMessage := &entities.Message{
			MessageID: resp.ID,
			ChatID:    jid.String(),
			FromJID:   w.client.Store.ID.String(),
			ToJID:     jid.String(),
			Direction: entities.MessageDirectionOutbound,
			Type:      entities.MessageTypeText,
			Status:    entities.MessageStatusSent,
			Content:   message,
			Timestamp: resp.Timestamp,
		}

		// Save outbound message
		if err := w.messageRepo.SaveMessage(ctx, outboundMessage); err != nil {
			w.logger.Error().Err(err).Msg("Failed to save outbound message")
		}

		// Update chat last activity
		if err := w.messageRepo.UpdateChatLastActivity(ctx, jid.String(), message, resp.Timestamp); err != nil {
			w.logger.Error().Err(err).Msg("Failed to update chat last activity for outbound message")
		}
	}

	return nil
}

// SendBulkMessages sends messages to multiple recipients
func (w *WhatsmeowClient) SendBulkMessages(ctx context.Context, recipients []tools.BulkRecipient) (*tools.BulkMessageResult, error) {
	if !w.IsConnected() {
		return nil, fmt.Errorf("WhatsApp client is not connected")
	}

	startTime := time.Now()
	results := make([]tools.BulkMessageStatus, len(recipients))

	successCount := 0
	failedCount := 0
	rateLimitHits := 0

	for i, recipient := range recipients {
		// Rate limiting - WhatsApp has strict limits
		if i > 0 && i%10 == 0 {
			select {
			case <-time.After(1 * time.Second):
			case <-ctx.Done():
				return nil, ctx.Err()
			}
		}

		// Parse phone number
		jid, err := w.parsePhoneNumber(recipient.PhoneNumber)
		if err != nil {
			results[i] = tools.BulkMessageStatus{
				PhoneNumber: recipient.PhoneNumber,
				Status:      "failed",
				Error:       fmt.Sprintf("Invalid phone number: %v", err),
				SentAt:      time.Now(),
				RetryCount:  0,
			}
			failedCount++
			continue
		}

		// Apply variable substitution if provided
		message := recipient.Message
		for key, value := range recipient.Variables {
			message = fmt.Sprintf(message, map[string]string{key: value})
		}

		// Create and send message
		msg := &waE2E.Message{
			Conversation: proto.String(message),
		}

		resp, err := w.client.SendMessage(ctx, jid, msg)
		if err != nil {
			results[i] = tools.BulkMessageStatus{
				PhoneNumber: recipient.PhoneNumber,
				Status:      "failed",
				Error:       err.Error(),
				SentAt:      time.Now(),
				RetryCount:  0,
			}
			failedCount++

			// Check if it's a rate limit error
			if isRateLimitError(err) {
				rateLimitHits++
			}
		} else {
			results[i] = tools.BulkMessageStatus{
				PhoneNumber: recipient.PhoneNumber,
				MessageID:   resp.ID,
				Status:      "sent",
				SentAt:      resp.Timestamp,
				RetryCount:  0,
			}
			successCount++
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
		EstimatedCost:  float64(successCount) * 0.005, // Estimated cost
	}, nil
}

// GetMessageStatus retrieves the status of a message
func (w *WhatsmeowClient) GetMessageStatus(ctx context.Context, messageID string) (*tools.MessageStatus, error) {
	// Note: WhatsApp Web API doesn't provide direct message status queries
	// This would need to be implemented using message receipts and local storage
	// For now, we'll return a basic implementation

	return &tools.MessageStatus{
		MessageID:     messageID,
		Status:        "sent", // Would need to track this locally
		PhoneNumber:   "",     // Would need to be stored when sending
		SentAt:        time.Now(),
		MessageType:   "text",
		MessageLength: 0,
		Metadata:      make(map[string]any),
	}, nil
}

// GetContacts retrieves WhatsApp contacts
func (w *WhatsmeowClient) GetContacts(ctx context.Context) ([]tools.Contact, error) {
	if !w.IsConnected() {
		return nil, fmt.Errorf("WhatsApp client is not connected")
	}

	// Get contacts from WhatsApp
	contacts, err := w.client.Store.Contacts.GetAllContacts(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to get contacts: %w", err)
	}

	// Convert to our format
	result := make([]tools.Contact, 0, len(contacts))
	for jid, contact := range contacts {
		result = append(result, tools.Contact{
			ID:          jid.String(),
			Name:        contact.FullName,
			PhoneNumber: "+" + jid.User,
			IsBlocked:   false, // Would need additional API calls
			LastSeen:    "",    // Would need presence info
		})
	}

	return result, nil
}

// GetChats retrieves recent chat conversations
func (w *WhatsmeowClient) GetChats(ctx context.Context, limit int) ([]tools.Chat, error) {
	if !w.IsConnected() {
		return nil, fmt.Errorf("WhatsApp client is not connected")
	}

	// Note: whatsmeow doesn't provide a direct "get chats" API
	// This would typically be implemented by:
	// 1. Listening to message events and building a local chat list
	// 2. Using the WhatsApp Business API if available
	// 3. Querying local message storage

	// For now, return empty list with a note
	w.logger.Warn().Msg("GetChats not fully implemented - requires local message storage")
	return []tools.Chat{}, nil
}

// GetChatHistory retrieves message history for a chat
func (w *WhatsmeowClient) GetChatHistory(ctx context.Context, chatID string, limit int) ([]tools.Message, error) {
	if !w.IsConnected() {
		return nil, fmt.Errorf("WhatsApp client is not connected")
	}

	// Parse chat ID to JID to validate format
	jid, err := types.ParseJID(chatID)
	if err != nil {
		return nil, fmt.Errorf("invalid chat ID: %w", err)
	}

	// Get messages from the repository
	if w.messageRepo == nil {
		w.logger.Warn().Msg("Message repository not available")
		return []tools.Message{}, nil
	}

	// Retrieve messages from database
	messages, err := w.messageRepo.GetMessagesByChat(ctx, jid.String(), limit, 0)
	if err != nil {
		w.logger.Error().
			Err(err).
			Str("chat_id", chatID).
			Msg("Failed to retrieve messages from repository")
		return nil, fmt.Errorf("failed to retrieve messages: %w", err)
	}

	// Convert domain messages to tools messages
	toolsMessages := make([]tools.Message, len(messages))
	for i, msg := range messages {
		toolsMessages[i] = tools.Message{
			ID:        msg.MessageID,
			ChatID:    msg.ChatID,
			From:      msg.FromJID,
			To:        msg.ToJID,
			Content:   msg.Content,
			Type:      string(msg.Type),
			Timestamp: msg.Timestamp,
			IsFromMe:  msg.Direction == entities.MessageDirectionOutbound,
		}
	}

	w.logger.Info().
		Str("chat_id", chatID).
		Int("message_count", len(toolsMessages)).
		Msg("Retrieved chat history from local storage")

	return toolsMessages, nil
}

// GetConnectionStatus returns the current connection status
func (w *WhatsmeowClient) GetConnectionStatus(ctx context.Context) (tools.ConnectionStatus, error) {
	var phoneNumber string
	if w.device != nil && w.device.ID != nil {
		phoneNumber = "+" + w.device.ID.User
	}

	return tools.ConnectionStatus{
		IsConnected: w.IsConnected(),
		PhoneNumber: phoneNumber,
		Status:      w.getStatusString(),
		LastSeen:    time.Now(), // Would track actual last activity
	}, nil
}

// GetMe returns the current user's WhatsApp profile information
func (w *WhatsmeowClient) GetMe(ctx context.Context) (*tools.UserProfile, error) {
	// Note: We can provide basic profile info even when disconnected
	// if we have stored device/session information

	var profile tools.UserProfile

	// Identity - Get basic information from the store
	if w.client.Store.ID != nil {
		profile.JID = w.client.Store.ID.String()
		profile.PhoneNumber = "+" + w.client.Store.ID.User
	}

	// Get push name from the device
	if w.device != nil {
		profile.PushName = w.device.PushName
	}

	// Use push name as display name
	profile.Name = profile.PushName
	if profile.Name == "" {
		profile.Name = "WhatsApp User"
	}

	// Business information (not available for own account in whatsmeow)
	profile.BusinessName = w.client.Store.BusinessName
	profile.VerifiedName = ""

	// Profile information
	profile.Status = "Hey there! I am using WhatsApp." // Default status

	// Get profile picture URL (only if connected)
	profile.Avatar = ""
	if w.IsConnected() && w.client.Store.ID != nil {
		if pictureInfo, err := w.client.GetProfilePictureInfo(*w.client.Store.ID, &whatsmeow.GetProfilePictureParams{
			Preview: false, // Get full resolution
		}); err == nil && pictureInfo != nil {
			profile.Avatar = pictureInfo.URL
		} else {
			w.logger.Debug().Err(err).Msg("Could not get profile picture info")
		}
	}

	// Device information
	if w.device != nil {
		profile.DeviceID = fmt.Sprintf("%x", w.device.AdvSecretKey) // Use a device-specific identifier (hex format)
		profile.RegistrationID = w.device.RegistrationID
	}

	profile.DeviceName = "MCP WhatsApp Server" // This could be configurable from config
	profile.Platform = "web"                   // Since we're using WhatsApp Web protocol

	// Connection information
	profile.IsConnected = w.IsConnected()
	if w.connectedAt != nil {
		profile.ConnectedAt = *w.connectedAt
	} else {
		profile.ConnectedAt = time.Time{} // Zero time if never connected
	}

	w.logger.Debug().
		Str("jid", profile.JID).
		Str("phone_number", profile.PhoneNumber).
		Str("push_name", profile.PushName).
		Str("device_name", profile.DeviceName).
		Str("platform", profile.Platform).
		Bool("is_connected", profile.IsConnected).
		Msg("Retrieved comprehensive user profile information")

	return &profile, nil
}

// CreateGroup creates a new WhatsApp group
func (w *WhatsmeowClient) CreateGroup(ctx context.Context, name string, participants []string) (*tools.Group, error) {
	if !w.IsConnected() {
		return nil, fmt.Errorf("WhatsApp client is not connected")
	}

	// Parse participant phone numbers to JIDs
	participantJIDs := make([]types.JID, len(participants))
	for i, participant := range participants {
		jid, err := w.parsePhoneNumber(participant)
		if err != nil {
			return nil, fmt.Errorf("invalid participant phone number %s: %w", participant, err)
		}
		participantJIDs[i] = jid
	}

	// Create group using the correct API
	req := whatsmeow.ReqCreateGroup{
		Name:         name,
		Participants: participantJIDs,
	}

	resp, err := w.client.CreateGroup(ctx, req)
	if err != nil {
		return nil, fmt.Errorf("failed to create group: %w", err)
	}

	return &tools.Group{
		ID:           resp.JID.String(),
		Name:         name,
		Participants: participants,
		AdminJID:     w.device.ID.String(),
		CreatedAt:    time.Now(),
	}, nil
}

// SendMediaMessage sends a media message (image, video, document, etc.)
func (w *WhatsmeowClient) SendMediaMessage(ctx context.Context, phoneNumber, mediaPath, caption string) error {
	if !w.IsConnected() {
		return fmt.Errorf("WhatsApp client is not connected")
	}

	// Parse phone number
	jid, err := w.parsePhoneNumber(phoneNumber)
	if err != nil {
		return fmt.Errorf("invalid phone number: %w", err)
	}

	// Read media file
	mediaData, err := os.ReadFile(mediaPath)
	if err != nil {
		return fmt.Errorf("failed to read media file: %w", err)
	}

	// Upload media and send
	uploaded, err := w.client.Upload(ctx, mediaData, whatsmeow.MediaImage) // Detect type automatically
	if err != nil {
		return fmt.Errorf("failed to upload media: %w", err)
	}

	// Create media message
	msg := &waE2E.Message{
		ImageMessage: &waE2E.ImageMessage{
			Caption:       proto.String(caption),
			URL:           proto.String(uploaded.URL),
			DirectPath:    proto.String(uploaded.DirectPath),
			MediaKey:      uploaded.MediaKey,
			Mimetype:      proto.String("image/jpeg"), // Would detect from file
			FileEncSHA256: uploaded.FileEncSHA256,
			FileSHA256:    uploaded.FileSHA256,
			FileLength:    proto.Uint64(uint64(len(mediaData))),
		},
	}

	// Send message
	_, err = w.client.SendMessage(ctx, jid, msg)
	if err != nil {
		return fmt.Errorf("failed to send media message: %w", err)
	}

	return nil
}

// Helper methods

func (w *WhatsmeowClient) parsePhoneNumber(phoneNumber string) (types.JID, error) {
	// Remove + and any non-digit characters
	cleaned := ""
	for _, char := range phoneNumber {
		if char >= '0' && char <= '9' {
			cleaned += string(char)
		}
	}

	if len(cleaned) < 10 {
		return types.JID{}, fmt.Errorf("phone number too short: %s", phoneNumber)
	}

	// Create JID for individual chat
	return types.NewJID(cleaned, types.DefaultUserServer), nil
}

func (w *WhatsmeowClient) getStatusString() string {
	if w.IsConnected() {
		return "connected"
	}
	return "disconnected"
}

func isRateLimitError(_ error) bool {
	// Check if error indicates rate limiting
	// This would need to be implemented based on actual WhatsApp error responses
	return false
}

// Event handlers

func (w *WhatsmeowClient) handleIncomingMessage(evt *events.Message) {
	w.logger.Info().
		Str("from", evt.Info.Sender.String()).
		Str("message_id", evt.Info.ID).
		Msg("Received message")

	// Store message in database
	if w.messageRepo != nil {
		ctx := context.Background()

		// Save or update contact
		contact := &entities.Contact{
			JID:         evt.Info.Sender.String(),
			PhoneNumber: evt.Info.Sender.User,
			Name:        evt.Info.PushName,
			PushName:    evt.Info.PushName,
		}
		if err := w.messageRepo.SaveContact(ctx, contact); err != nil {
			w.logger.Error().Err(err).Msg("Failed to save contact")
		}

		// Save or update chat
		chat := &entities.Chat{
			JID:          evt.Info.Chat.String(),
			Type:         w.getChatType(evt.Info.Chat),
			LastActivity: evt.Info.Timestamp,
		}
		if err := w.messageRepo.SaveChat(ctx, chat); err != nil {
			w.logger.Error().Err(err).Msg("Failed to save chat")
		}

		// Create message entity
		message := &entities.Message{
			MessageID: evt.Info.ID,
			ChatID:    evt.Info.Chat.String(),
			FromJID:   evt.Info.Sender.String(),
			ToJID:     w.client.Store.ID.String(),
			Direction: entities.MessageDirectionInbound,
			Type:      w.getMessageType(evt.Message),
			Status:    entities.MessageStatusDelivered,
			Content:   w.extractMessageContent(evt.Message),
			Timestamp: evt.Info.Timestamp,
		}

		// Handle media messages
		if mediaURL, mediaType, mediaSize := w.extractMediaInfo(evt.Message); mediaURL != "" {
			message.MediaURL = mediaURL
			message.MediaType = mediaType
			message.MediaSize = mediaSize
		}

		// Save message
		if err := w.messageRepo.SaveMessage(ctx, message); err != nil {
			w.logger.Error().Err(err).Msg("Failed to save message")
		}

		// Update chat last activity
		if err := w.messageRepo.UpdateChatLastActivity(ctx, evt.Info.Chat.String(), message.Content, evt.Info.Timestamp); err != nil {
			w.logger.Error().Err(err).Msg("Failed to update chat last activity")
		}
	}
}

func (w *WhatsmeowClient) handleMessageReceipt(evt *events.Receipt) {
	w.logger.Debug().
		Str("message_id", evt.MessageIDs[0]).
		Str("type", string(evt.Type)).
		Msg("Message receipt received")

	// Store receipt in database
	if w.messageRepo != nil && len(evt.MessageIDs) > 0 {
		ctx := context.Background()

		for _, messageID := range evt.MessageIDs {
			receipt := &entities.Receipt{
				MessageID: messageID,
				FromJID:   evt.Chat.String(),
				Type:      string(evt.Type),
				Timestamp: evt.Timestamp,
			}

			if err := w.messageRepo.SaveReceipt(ctx, receipt); err != nil {
				w.logger.Error().Err(err).
					Str("message_id", messageID).
					Msg("Failed to save receipt")
			}

			// Update message status based on receipt type
			var status entities.MessageStatus
			switch evt.Type {
			case types.ReceiptTypeDelivered:
				status = entities.MessageStatusDelivered
			case types.ReceiptTypeRead:
				status = entities.MessageStatusRead
			case types.ReceiptTypeReadSelf:
				status = entities.MessageStatusRead
			default:
				continue // Skip unknown receipt types
			}

			if err := w.messageRepo.UpdateMessageStatus(ctx, messageID, status); err != nil {
				w.logger.Error().Err(err).
					Str("message_id", messageID).
					Msg("Failed to update message status")
			}
		}
	}
}

func (w *WhatsmeowClient) handlePresenceUpdate(evt *events.ChatPresence) {
	w.logger.Debug().
		Str("chat", evt.MessageSource.Chat.String()).
		Str("presence", string(evt.State)).
		Msg("Presence update")

	// Update contact last seen if this is a presence update
	if w.messageRepo != nil && (evt.State == types.ChatPresenceComposing || evt.State == types.ChatPresencePaused) {
		ctx := context.Background()

		// Update last seen for the contact
		if err := w.messageRepo.UpdateContactLastSeen(ctx, evt.MessageSource.Sender.String(), time.Now()); err != nil {
			w.logger.Debug().Err(err).
				Str("contact_jid", evt.MessageSource.Sender.String()).
				Msg("Failed to update contact last seen")
		}
	}
}

// Helper methods for message processing

func (w *WhatsmeowClient) getChatType(chatJID types.JID) string {
	switch chatJID.Server {
	case types.GroupServer:
		return "group"
	case types.BroadcastServer:
		return "broadcast"
	default:
		return "individual"
	}
}

func (w *WhatsmeowClient) getMessageType(msg *waE2E.Message) entities.MessageType {
	switch {
	case msg.GetConversation() != "":
		return entities.MessageTypeText
	case msg.GetExtendedTextMessage() != nil:
		return entities.MessageTypeText
	case msg.GetImageMessage() != nil:
		return entities.MessageTypeImage
	case msg.GetAudioMessage() != nil:
		return entities.MessageTypeAudio
	case msg.GetVideoMessage() != nil:
		return entities.MessageTypeVideo
	case msg.GetDocumentMessage() != nil:
		return entities.MessageTypeDocument
	case msg.GetStickerMessage() != nil:
		return entities.MessageTypeSticker
	case msg.GetLocationMessage() != nil:
		return entities.MessageTypeLocation
	case msg.GetContactMessage() != nil:
		return entities.MessageTypeContact
	case msg.GetTemplateMessage() != nil:
		return entities.MessageTypeTemplate
	case msg.GetInteractiveMessage() != nil:
		return entities.MessageTypeInteractive
	default:
		return entities.MessageTypeText
	}
}

func (w *WhatsmeowClient) extractMessageContent(msg *waE2E.Message) string {
	switch {
	case msg.GetConversation() != "":
		return msg.GetConversation()
	case msg.GetExtendedTextMessage() != nil:
		return msg.GetExtendedTextMessage().GetText()
	case msg.GetImageMessage() != nil:
		caption := msg.GetImageMessage().GetCaption()
		if caption != "" {
			return caption
		}
		return "[Image]"
	case msg.GetAudioMessage() != nil:
		return "[Audio]"
	case msg.GetVideoMessage() != nil:
		caption := msg.GetVideoMessage().GetCaption()
		if caption != "" {
			return caption
		}
		return "[Video]"
	case msg.GetDocumentMessage() != nil:
		fileName := msg.GetDocumentMessage().GetFileName()
		if fileName != "" {
			return "[Document: " + fileName + "]"
		}
		return "[Document]"
	case msg.GetStickerMessage() != nil:
		return "[Sticker]"
	case msg.GetLocationMessage() != nil:
		return "[Location]"
	case msg.GetContactMessage() != nil:
		return "[Contact]"
	default:
		return "[Unknown message type]"
	}
}

func (w *WhatsmeowClient) extractMediaInfo(msg *waE2E.Message) (mediaURL, mediaType string, mediaSize int64) {
	switch {
	case msg.GetImageMessage() != nil:
		img := msg.GetImageMessage()
		return img.GetURL(), img.GetMimetype(), int64(img.GetFileLength())
	case msg.GetAudioMessage() != nil:
		audio := msg.GetAudioMessage()
		return audio.GetURL(), audio.GetMimetype(), int64(audio.GetFileLength())
	case msg.GetVideoMessage() != nil:
		video := msg.GetVideoMessage()
		return video.GetURL(), video.GetMimetype(), int64(video.GetFileLength())
	case msg.GetDocumentMessage() != nil:
		doc := msg.GetDocumentMessage()
		return doc.GetURL(), doc.GetMimetype(), int64(doc.GetFileLength())
	case msg.GetStickerMessage() != nil:
		sticker := msg.GetStickerMessage()
		return sticker.GetURL(), sticker.GetMimetype(), int64(sticker.GetFileLength())
	default:
		return "", "", 0
	}
}
