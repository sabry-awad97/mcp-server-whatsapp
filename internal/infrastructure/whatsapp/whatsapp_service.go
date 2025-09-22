package whatsapp

import (
	"context"
	"fmt"
	"time"

	"github.com/rs/zerolog"

	"github.com/sabry-awad97/mcp-server-whatsapp/internal/domain/ports"
	"github.com/sabry-awad97/mcp-server-whatsapp/internal/infrastructure/tools"
)

// WhatsAppService implements the tools.WhatsAppService interface using whatsmeow
type WhatsAppService struct {
	client *WhatsmeowClient
	logger zerolog.Logger
}

// NewWhatsAppService creates a new WhatsApp service with whatsmeow client
func NewWhatsAppService(config WhatsmeowConfig, logger zerolog.Logger, messageRepo ports.MessageRepository) (*WhatsAppService, error) {
	client, err := NewWhatsmeowClient(config, logger, messageRepo)
	if err != nil {
		return nil, fmt.Errorf("failed to create whatsmeow client: %w", err)
	}

	return &WhatsAppService{
		client: client,
		logger: logger.With().Str("component", "whatsapp-service").Logger(),
	}, nil
}

// Connect establishes connection to WhatsApp
func (s *WhatsAppService) Connect(ctx context.Context) error {
	s.logger.Info().Msg("Connecting to WhatsApp...")
	return s.client.Connect(ctx)
}

// Disconnect closes the WhatsApp connection
func (s *WhatsAppService) Disconnect() {
	s.logger.Info().Msg("Disconnecting from WhatsApp...")
	s.client.Disconnect()
}

// IsConnected returns the connection status
func (s *WhatsAppService) IsConnected() bool {
	return s.client.IsConnected()
}

// SendMessage sends a text message to a phone number
func (s *WhatsAppService) SendMessage(ctx context.Context, phoneNumber, message string) error {
	s.logger.Info().
		Str("phone_number", phoneNumber).
		Int("message_length", len(message)).
		Msg("Sending message")

	err := s.client.SendMessage(ctx, phoneNumber, message)
	if err != nil {
		s.logger.Error().
			Err(err).
			Str("phone_number", phoneNumber).
			Msg("Failed to send message")
		return err
	}

	s.logger.Info().
		Str("phone_number", phoneNumber).
		Msg("Message sent successfully")
	return nil
}

// SendBulkMessages sends messages to multiple recipients
func (s *WhatsAppService) SendBulkMessages(ctx context.Context, recipients []tools.BulkRecipient) (*tools.BulkMessageResult, error) {
	s.logger.Info().
		Int("recipient_count", len(recipients)).
		Msg("Starting bulk message operation")

	result, err := s.client.SendBulkMessages(ctx, recipients)
	if err != nil {
		s.logger.Error().
			Err(err).
			Int("recipient_count", len(recipients)).
			Msg("Bulk message operation failed")
		return nil, err
	}

	s.logger.Info().
		Int("total_messages", result.TotalMessages).
		Int("successful_sent", result.SuccessfulSent).
		Int("failed", result.Failed).
		Int("rate_limit_hits", result.RateLimitHits).
		Dur("processing_time", result.ProcessingTime).
		Msg("Bulk message operation completed")

	return result, nil
}

// GetMessageStatus retrieves the status of a message
func (s *WhatsAppService) GetMessageStatus(ctx context.Context, messageID string) (*tools.MessageStatus, error) {
	s.logger.Debug().
		Str("message_id", messageID).
		Msg("Getting message status")

	status, err := s.client.GetMessageStatus(ctx, messageID)
	if err != nil {
		s.logger.Error().
			Err(err).
			Str("message_id", messageID).
			Msg("Failed to get message status")
		return nil, err
	}

	s.logger.Debug().
		Str("message_id", messageID).
		Str("status", status.Status).
		Msg("Message status retrieved")

	return status, nil
}

// GetContacts retrieves WhatsApp contacts
func (s *WhatsAppService) GetContacts(ctx context.Context) ([]tools.Contact, error) {
	s.logger.Info().Msg("Getting WhatsApp contacts")

	contacts, err := s.client.GetContacts(ctx)
	if err != nil {
		s.logger.Error().
			Err(err).
			Msg("Failed to get contacts")
		return nil, err
	}

	s.logger.Info().
		Int("contact_count", len(contacts)).
		Msg("Contacts retrieved successfully")

	return contacts, nil
}

// GetChats retrieves recent chat conversations
func (s *WhatsAppService) GetChats(ctx context.Context, limit int) ([]tools.Chat, error) {
	s.logger.Info().
		Int("limit", limit).
		Msg("Getting recent chats")

	chats, err := s.client.GetChats(ctx, limit)
	if err != nil {
		s.logger.Error().
			Err(err).
			Int("limit", limit).
			Msg("Failed to get chats")
		return nil, err
	}

	s.logger.Info().
		Int("chat_count", len(chats)).
		Msg("Chats retrieved successfully")

	return chats, nil
}

// GetChatHistory retrieves message history for a chat
func (s *WhatsAppService) GetChatHistory(ctx context.Context, chatID string, limit int) ([]tools.Message, error) {
	s.logger.Info().
		Str("chat_id", chatID).
		Int("limit", limit).
		Msg("Getting chat history")

	messages, err := s.client.GetChatHistory(ctx, chatID, limit)
	if err != nil {
		s.logger.Error().
			Err(err).
			Str("chat_id", chatID).
			Int("limit", limit).
			Msg("Failed to get chat history")
		return nil, err
	}

	s.logger.Info().
		Str("chat_id", chatID).
		Int("message_count", len(messages)).
		Msg("Chat history retrieved successfully")

	return messages, nil
}

// GetConnectionStatus returns the current connection status
func (s *WhatsAppService) GetConnectionStatus(ctx context.Context) (tools.ConnectionStatus, error) {
	s.logger.Debug().Msg("Getting connection status")

	status, err := s.client.GetConnectionStatus(ctx)
	if err != nil {
		s.logger.Error().
			Err(err).
			Msg("Failed to get connection status")
		return tools.ConnectionStatus{}, err
	}

	s.logger.Debug().
		Bool("is_connected", status.IsConnected).
		Str("phone_number", status.PhoneNumber).
		Str("status", status.Status).
		Msg("Connection status retrieved")

	return status, nil
}

// CreateGroup creates a new WhatsApp group
func (s *WhatsAppService) CreateGroup(ctx context.Context, name string, participants []string) (*tools.Group, error) {
	s.logger.Info().
		Str("group_name", name).
		Int("participant_count", len(participants)).
		Msg("Creating WhatsApp group")

	group, err := s.client.CreateGroup(ctx, name, participants)
	if err != nil {
		s.logger.Error().
			Err(err).
			Str("group_name", name).
			Int("participant_count", len(participants)).
			Msg("Failed to create group")
		return nil, err
	}

	s.logger.Info().
		Str("group_id", group.ID).
		Str("group_name", name).
		Int("participant_count", len(participants)).
		Msg("Group created successfully")

	return group, nil
}

// SendMediaMessage sends a media message (image, video, document, etc.)
func (s *WhatsAppService) SendMediaMessage(ctx context.Context, phoneNumber, mediaPath, caption string) error {
	s.logger.Info().
		Str("phone_number", phoneNumber).
		Str("media_path", mediaPath).
		Int("caption_length", len(caption)).
		Msg("Sending media message")

	err := s.client.SendMediaMessage(ctx, phoneNumber, mediaPath, caption)
	if err != nil {
		s.logger.Error().
			Err(err).
			Str("phone_number", phoneNumber).
			Str("media_path", mediaPath).
			Msg("Failed to send media message")
		return err
	}

	s.logger.Info().
		Str("phone_number", phoneNumber).
		Str("media_path", mediaPath).
		Msg("Media message sent successfully")

	return nil
}

// GetClient returns the underlying whatsmeow client for advanced operations
func (s *WhatsAppService) GetClient() *WhatsmeowClient {
	return s.client
}

// HealthCheck performs a health check on the WhatsApp service
func (s *WhatsAppService) HealthCheck(ctx context.Context) error {
	if !s.client.IsConnected() {
		return fmt.Errorf("WhatsApp client is not connected")
	}

	// Try to get connection status as a health check
	_, err := s.client.GetConnectionStatus(ctx)
	if err != nil {
		return fmt.Errorf("health check failed: %w", err)
	}

	return nil
}

// GetMe returns the current user's WhatsApp profile information
func (s *WhatsAppService) GetMe(ctx context.Context) (*tools.UserProfile, error) {
	s.logger.Debug().Msg("Getting current user profile")

	profile, err := s.client.GetMe(ctx)
	if err != nil {
		s.logger.Error().
			Err(err).
			Msg("Failed to get user profile")
		return nil, err
	}

	s.logger.Debug().
		Str("jid", profile.JID).
		Str("phone_number", profile.PhoneNumber).
		Str("name", profile.Name).
		Msg("User profile retrieved")

	return profile, nil
}

// GetStats returns service statistics
func (s *WhatsAppService) GetStats() map[string]any {
	return map[string]any{
		"connected":   s.client.IsConnected(),
		"uptime":      time.Since(time.Now()), // Would track actual uptime
		"last_check":  time.Now(),
		"client_type": "whatsmeow",
		"version":     "1.0.0",
	}
}
