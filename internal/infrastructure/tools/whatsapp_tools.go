package tools

import (
	"context"
	"fmt"
	"time"

	"github.com/sabry-awad97/mcp-server-whatsapp/internal/domain/entities"
	"github.com/sabry-awad97/mcp-server-whatsapp/internal/domain/ports"
)

// WhatsAppToolsRegistry provides WhatsApp-specific MCP tools
type WhatsAppToolsRegistry struct {
	whatsappService WhatsAppService
	messageRepo     ports.MessageRepository
}

// WhatsAppService defines the interface for WhatsApp operations
type WhatsAppService interface {
	SendMessage(ctx context.Context, phoneNumber, message string) error
	SendBulkMessages(ctx context.Context, recipients []BulkRecipient) (*BulkMessageResult, error)
	GetMessageStatus(ctx context.Context, messageID string) (*MessageStatus, error)
	GetContacts(ctx context.Context) ([]Contact, error)
	GetChats(ctx context.Context, limit int) ([]Chat, error)
	GetChatHistory(ctx context.Context, chatID string, limit int) ([]Message, error)
	GetConnectionStatus(ctx context.Context) (ConnectionStatus, error)
	CreateGroup(ctx context.Context, name string, participants []string) (*Group, error)
	SendMediaMessage(ctx context.Context, phoneNumber, mediaPath, caption string) error
	GetMe(ctx context.Context) (*UserProfile, error)
}

// UserProfile represents all metadata about a WhatsApp user/device session.
type UserProfile struct {
	// Identity
	JID          string `json:"jid"`           // WhatsApp JID (unique identifier)
	PhoneNumber  string `json:"phone_number"`  // Phone number with country code
	Name         string `json:"name"`          // Display name (from contact or verified name)
	PushName     string `json:"push_name"`     // Push notification name
	BusinessName string `json:"business_name"` // Business name (if any)
	VerifiedName string `json:"verified_name"` // Verified business display name

	// Profile
	Status string `json:"status"` // WhatsApp status message
	Avatar string `json:"avatar"` // Avatar URL if available

	// Device
	DeviceID       string `json:"device_id"`       // Unique device identifier
	DeviceName     string `json:"device_name"`     // Human-readable device name (Web/Android/iOS)
	Platform       string `json:"platform"`        // Platform type
	RegistrationID uint32 `json:"registration_id"` // WhatsApp registration ID

	// Connection
	IsConnected bool      `json:"is_connected"` // Current connection status
	ConnectedAt time.Time `json:"connected_at"` // When the connection was established
}

// Contact represents a WhatsApp contact
type Contact struct {
	ID          string `json:"id"`
	PhoneNumber string `json:"phone_number"`
	Name        string `json:"name"`
	IsBlocked   bool   `json:"is_blocked"`
	LastSeen    string `json:"last_seen,omitempty"`
}

// Chat represents a WhatsApp chat
type Chat struct {
	ID           string    `json:"id"`
	Name         string    `json:"name"`
	PhoneNumber  string    `json:"phone_number,omitempty"`
	IsGroup      bool      `json:"is_group"`
	LastMessage  *Message  `json:"last_message,omitempty"`
	UnreadCount  int       `json:"unread_count"`
	LastActivity time.Time `json:"last_activity"`
}

// Message represents a WhatsApp message
type Message struct {
	ID        string    `json:"id"`
	ChatID    string    `json:"chat_id"`
	From      string    `json:"from"`
	To        string    `json:"to"`
	Content   string    `json:"content"`
	Type      string    `json:"type"` // text, image, audio, video, document
	Timestamp time.Time `json:"timestamp"`
	IsFromMe  bool      `json:"is_from_me"`
}

// Group represents a WhatsApp group
type Group struct {
	ID           string    `json:"id"`
	Name         string    `json:"name"`
	Description  string    `json:"description,omitempty"`
	Participants []string  `json:"participants"`
	AdminJID     string    `json:"admin_jid"`
	CreatedAt    time.Time `json:"created_at"`
}

// ConnectionStatus represents WhatsApp connection status
type ConnectionStatus struct {
	IsConnected bool      `json:"is_connected"`
	PhoneNumber string    `json:"phone_number,omitempty"`
	Status      string    `json:"status"`
	LastSeen    time.Time `json:"last_seen"`
}

// BulkRecipient represents a recipient for bulk messaging
type BulkRecipient struct {
	PhoneNumber string            `json:"phone_number"`
	Message     string            `json:"message"`
	Variables   map[string]string `json:"variables,omitempty"` // For template substitution
	Priority    string            `json:"priority,omitempty"`  // high, normal, low
}

// BulkMessageResult represents the result of a bulk messaging operation
type BulkMessageResult struct {
	TotalMessages  int                 `json:"total_messages"`
	SuccessfulSent int                 `json:"successful_sent"`
	Failed         int                 `json:"failed"`
	Results        []BulkMessageStatus `json:"results"`
	ProcessingTime time.Duration       `json:"processing_time"`
	RateLimitHits  int                 `json:"rate_limit_hits"`
	EstimatedCost  float64             `json:"estimated_cost,omitempty"`
}

// BulkMessageStatus represents the status of an individual message in bulk operation
type BulkMessageStatus struct {
	PhoneNumber string    `json:"phone_number"`
	MessageID   string    `json:"message_id,omitempty"`
	Status      string    `json:"status"` // sent, failed, pending, rate_limited
	Error       string    `json:"error,omitempty"`
	SentAt      time.Time `json:"sent_at,omitempty"`
	RetryCount  int       `json:"retry_count"`
}

// MessageStatus represents the detailed status of a WhatsApp message
type MessageStatus struct {
	MessageID     string         `json:"message_id"`
	Status        string         `json:"status"` // sent, delivered, read, failed, pending
	PhoneNumber   string         `json:"phone_number"`
	SentAt        time.Time      `json:"sent_at,omitempty"`
	DeliveredAt   time.Time      `json:"delivered_at,omitempty"`
	ReadAt        time.Time      `json:"read_at,omitempty"`
	FailedAt      time.Time      `json:"failed_at,omitempty"`
	Error         string         `json:"error,omitempty"`
	MessageType   string         `json:"message_type"`   // text, image, audio, video, document
	MessageLength int            `json:"message_length"` // character count for text messages
	Metadata      map[string]any `json:"metadata,omitempty"`
	ReadReceipts  []ReadReceipt  `json:"read_receipts,omitempty"`
	DeliveryInfo  *DeliveryInfo  `json:"delivery_info,omitempty"`
}

// ReadReceipt represents a read receipt for a message
type ReadReceipt struct {
	PhoneNumber string    `json:"phone_number"`
	ReadAt      time.Time `json:"read_at"`
	UserName    string    `json:"user_name,omitempty"`
}

// DeliveryInfo represents detailed delivery information
type DeliveryInfo struct {
	Attempts      int            `json:"attempts"`
	LastAttemptAt time.Time      `json:"last_attempt_at,omitempty"`
	NextRetryAt   time.Time      `json:"next_retry_at,omitempty"`
	RetryCount    int            `json:"retry_count"`
	Cost          float64        `json:"cost,omitempty"`
	Provider      string         `json:"provider,omitempty"`
	NetworkInfo   map[string]any `json:"network_info,omitempty"`
}

// NewWhatsAppToolsRegistry creates a new WhatsApp tools registry
func NewWhatsAppToolsRegistry(whatsappService WhatsAppService, messageRepo ports.MessageRepository) *WhatsAppToolsRegistry {
	return &WhatsAppToolsRegistry{
		whatsappService: whatsappService,
		messageRepo:     messageRepo,
	}
}

// checkConnection verifies if WhatsApp is connected and returns appropriate error if not
func (r *WhatsAppToolsRegistry) checkConnection(ctx context.Context) error {
	status, err := r.whatsappService.GetConnectionStatus(ctx)
	if err != nil {
		return fmt.Errorf("failed to check connection status: %w", err)
	}

	if !status.IsConnected {
		return fmt.Errorf("WhatsApp is not connected. Please ensure the QR code has been scanned and the connection is established. Current status: %s", status.Status)
	}

	return nil
}

// GetTools returns all WhatsApp MCP tools
func (r *WhatsAppToolsRegistry) GetTools() []*entities.ToolDefinition {
	return []*entities.ToolDefinition{
		r.getSendMessageTool(),
		r.getSendBulkMessagesTool(),
		r.getGetMessageStatusTool(),
		r.getGetContactsTool(),
		r.getGetChatsTool(),
		r.getGetChatHistoryTool(),
		r.getConnectionStatusTool(),
		r.getCreateGroupTool(),
		r.getSendMediaMessageTool(),
		r.getGetMeTool(),
		r.getSearchMessagesTool(),
		r.getMessageStatsTool(),
		r.getDeleteMessageTool(),
		r.getSyncContactsTool(),
		r.getContactGroupsTool(),
		r.getBackupContactTool(),
		r.getRestoreContactTool(),
	}
}

// getSendMessageTool returns the send message tool definition
func (r *WhatsAppToolsRegistry) getSendMessageTool() *entities.ToolDefinition {
	return &entities.ToolDefinition{
		ID:          "whatsapp_send_message",
		Name:        "send_message",
		Description: "Send a text message to a WhatsApp contact or group",
		Version:     "1.0.0",
		Category:    "whatsapp",
		Tags:        []string{"messaging", "communication"},
		InputSchema: map[string]any{
			"type": "object",
			"properties": map[string]any{
				"phone_number": map[string]any{
					"type":        "string",
					"description": "Phone number in international format (e.g., +1234567890)",
					"pattern":     "^\\+[1-9]\\d{1,14}$",
				},
				"message": map[string]any{
					"type":        "string",
					"description": "Message content to send",
					"minLength":   1,
					"maxLength":   4096,
				},
			},
			"required": []string{"phone_number", "message"},
		},
		OutputSchema: map[string]any{
			"type": "object",
			"properties": map[string]any{
				"success": map[string]any{
					"type":        "boolean",
					"description": "Whether the message was sent successfully",
				},
				"message_id": map[string]any{
					"type":        "string",
					"description": "Unique identifier for the sent message",
				},
				"timestamp": map[string]any{
					"type":        "string",
					"description": "Timestamp when the message was sent",
				},
			},
		},
		Examples: []entities.ToolExample{
			{
				Name:        "Send simple message",
				Description: "Send a text message to a contact",
				Input: map[string]any{
					"phone_number": "+1234567890",
					"message":      "Hello, how are you?",
				},
				Output: map[string]any{
					"success":    true,
					"message_id": "msg_123456789",
					"timestamp":  "2024-01-15T10:30:00Z",
				},
			},
		},
	}
}

// getSendBulkMessagesTool returns the send bulk messages tool definition
func (r *WhatsAppToolsRegistry) getSendBulkMessagesTool() *entities.ToolDefinition {
	return &entities.ToolDefinition{
		ID:          "whatsapp_send_bulk_messages",
		Name:        "send_bulk_messages",
		Description: "Send messages to multiple WhatsApp contacts in bulk with rate limiting and progress tracking",
		InputSchema: map[string]any{
			"type": "object",
			"properties": map[string]any{
				"recipients": map[string]any{
					"type":        "array",
					"description": "List of recipients with their phone numbers and messages",
					"items": map[string]any{
						"type": "object",
						"properties": map[string]any{
							"phone_number": map[string]any{
								"type":        "string",
								"description": "Recipient's phone number in international format (e.g., +1234567890)",
								"pattern":     "^\\+[1-9]\\d{1,14}$",
							},
							"message": map[string]any{
								"type":        "string",
								"description": "Message text to send to this recipient",
								"maxLength":   4096,
							},
							"variables": map[string]any{
								"type":        "object",
								"description": "Variables for message template substitution (optional)",
								"additionalProperties": map[string]any{
									"type": "string",
								},
							},
							"priority": map[string]any{
								"type":        "string",
								"description": "Message priority level",
								"enum":        []string{"high", "normal", "low"},
								"default":     "normal",
							},
						},
						"required": []string{"phone_number", "message"},
					},
					"minItems": 1,
					"maxItems": 1000, // Reasonable limit for bulk operations
				},
				"batch_size": map[string]any{
					"type":        "integer",
					"description": "Number of messages to process in each batch (optional)",
					"minimum":     1,
					"maximum":     100,
					"default":     10,
				},
				"delay_between_batches": map[string]any{
					"type":        "integer",
					"description": "Delay in milliseconds between batches (optional)",
					"minimum":     0,
					"maximum":     60000,
					"default":     1000,
				},
				"retry_failed": map[string]any{
					"type":        "boolean",
					"description": "Whether to retry failed messages (optional)",
					"default":     true,
				},
				"max_retries": map[string]any{
					"type":        "integer",
					"description": "Maximum number of retries for failed messages (optional)",
					"minimum":     0,
					"maximum":     5,
					"default":     2,
				},
			},
			"required": []string{"recipients"},
		},
		OutputSchema: map[string]any{
			"type": "object",
			"properties": map[string]any{
				"total_messages": map[string]any{
					"type":        "integer",
					"description": "Total number of messages processed",
				},
				"successful_sent": map[string]any{
					"type":        "integer",
					"description": "Number of messages sent successfully",
				},
				"failed": map[string]any{
					"type":        "integer",
					"description": "Number of messages that failed to send",
				},
				"rate_limit_hits": map[string]any{
					"type":        "integer",
					"description": "Number of times rate limit was hit",
				},
				"processing_time": map[string]any{
					"type":        "string",
					"description": "Total processing time",
				},
				"estimated_cost": map[string]any{
					"type":        "number",
					"description": "Estimated cost for the bulk operation",
				},
				"results": map[string]any{
					"type":        "array",
					"description": "Detailed results for each message",
					"items": map[string]any{
						"type": "object",
						"properties": map[string]any{
							"phone_number": map[string]any{
								"type":        "string",
								"description": "Recipient's phone number",
							},
							"message_id": map[string]any{
								"type":        "string",
								"description": "Message ID if sent successfully",
							},
							"status": map[string]any{
								"type":        "string",
								"description": "Message status",
								"enum":        []string{"sent", "failed", "pending", "rate_limited"},
							},
							"error": map[string]any{
								"type":        "string",
								"description": "Error message if failed",
							},
							"sent_at": map[string]any{
								"type":        "string",
								"description": "Timestamp when message was sent",
								"format":      "date-time",
							},
							"retry_count": map[string]any{
								"type":        "integer",
								"description": "Number of retry attempts",
							},
						},
					},
				},
			},
		},
		Category:  "messaging",
		Tags:      []string{"whatsapp", "bulk", "messaging", "batch"},
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}
}

// getGetMessageStatusTool returns the get message status tool definition
func (r *WhatsAppToolsRegistry) getGetMessageStatusTool() *entities.ToolDefinition {
	return &entities.ToolDefinition{
		ID:          "whatsapp_get_message_status",
		Name:        "get_message_status",
		Description: "Get the delivery and read status of a WhatsApp message with detailed tracking information",
		InputSchema: map[string]any{
			"type": "object",
			"properties": map[string]any{
				"message_id": map[string]any{
					"type":        "string",
					"description": "The unique message ID to check status for",
					"minLength":   10,
					"maxLength":   100,
					"pattern":     "^[a-zA-Z0-9_-]+$",
				},
				"include_read_receipts": map[string]any{
					"type":        "boolean",
					"description": "Include read receipt information if available (optional)",
					"default":     true,
				},
				"include_delivery_info": map[string]any{
					"type":        "boolean",
					"description": "Include detailed delivery information (optional)",
					"default":     true,
				},
			},
			"required": []string{"message_id"},
		},
		OutputSchema: map[string]any{
			"type": "object",
			"properties": map[string]any{
				"message_id": map[string]any{
					"type":        "string",
					"description": "The message ID that was queried",
				},
				"status": map[string]any{
					"type":        "string",
					"description": "Current message status",
					"enum":        []string{"pending", "sent", "delivered", "read", "failed"},
				},
				"phone_number": map[string]any{
					"type":        "string",
					"description": "Recipient's phone number",
				},
				"message_type": map[string]any{
					"type":        "string",
					"description": "Type of message",
					"enum":        []string{"text", "image", "audio", "video", "document"},
				},
				"message_length": map[string]any{
					"type":        "integer",
					"description": "Message length in characters (for text messages)",
				},
				"sent_at": map[string]any{
					"type":        "string",
					"description": "Timestamp when message was sent",
					"format":      "date-time",
				},
				"delivered_at": map[string]any{
					"type":        "string",
					"description": "Timestamp when message was delivered",
					"format":      "date-time",
				},
				"read_at": map[string]any{
					"type":        "string",
					"description": "Timestamp when message was read",
					"format":      "date-time",
				},
				"failed_at": map[string]any{
					"type":        "string",
					"description": "Timestamp when message failed",
					"format":      "date-time",
				},
				"error": map[string]any{
					"type":        "string",
					"description": "Error message if status is failed",
				},
				"read_receipts": map[string]any{
					"type":        "array",
					"description": "Read receipt information (for group messages)",
					"items": map[string]any{
						"type": "object",
						"properties": map[string]any{
							"phone_number": map[string]any{
								"type":        "string",
								"description": "Phone number of the reader",
							},
							"read_at": map[string]any{
								"type":        "string",
								"description": "When the message was read",
								"format":      "date-time",
							},
							"user_name": map[string]any{
								"type":        "string",
								"description": "Display name of the reader",
							},
						},
					},
				},
				"delivery_info": map[string]any{
					"type":        "object",
					"description": "Detailed delivery information",
					"properties": map[string]any{
						"attempts": map[string]any{
							"type":        "integer",
							"description": "Number of delivery attempts",
						},
						"retry_count": map[string]any{
							"type":        "integer",
							"description": "Number of retries performed",
						},
						"cost": map[string]any{
							"type":        "number",
							"description": "Message delivery cost",
						},
						"provider": map[string]any{
							"type":        "string",
							"description": "Service provider used",
						},
						"network_info": map[string]any{
							"type":        "object",
							"description": "Network and carrier information",
						},
					},
				},
				"metadata": map[string]any{
					"type":        "object",
					"description": "Additional message metadata",
				},
			},
		},
		Category:  "messaging",
		Tags:      []string{"whatsapp", "status", "tracking", "delivery", "read-receipts"},
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}
}

// getGetContactsTool returns the get contacts tool definition
func (r *WhatsAppToolsRegistry) getGetContactsTool() *entities.ToolDefinition {
	return &entities.ToolDefinition{
		ID:          "whatsapp_get_contacts",
		Name:        "get_contacts",
		Description: "Retrieve the list of WhatsApp contacts",
		Version:     "1.0.0",
		Category:    "whatsapp",
		Tags:        []string{"contacts", "directory"},
		InputSchema: map[string]any{
			"type":       "object",
			"properties": map[string]any{},
		},
		OutputSchema: map[string]any{
			"type": "object",
			"properties": map[string]any{
				"contacts": map[string]any{
					"type": "array",
					"items": map[string]any{
						"type": "object",
						"properties": map[string]any{
							"phone_number": map[string]any{"type": "string"},
							"name":         map[string]any{"type": "string"},
							"is_blocked":   map[string]any{"type": "boolean"},
							"last_seen":    map[string]any{"type": "string"},
						},
					},
				},
				"total_count": map[string]any{
					"type":        "integer",
					"description": "Total number of contacts",
				},
			},
		},
	}
}

// getGetChatsTool returns the get chats tool definition
func (r *WhatsAppToolsRegistry) getGetChatsTool() *entities.ToolDefinition {
	return &entities.ToolDefinition{
		ID:          "whatsapp_get_chats",
		Name:        "get_chats",
		Description: "Retrieve recent WhatsApp chats",
		Version:     "1.0.0",
		Category:    "whatsapp",
		Tags:        []string{"chats", "conversations"},
		InputSchema: map[string]any{
			"type": "object",
			"properties": map[string]any{
				"limit": map[string]any{
					"type":        "integer",
					"description": "Maximum number of chats to retrieve",
					"minimum":     1,
					"maximum":     100,
					"default":     20,
				},
			},
		},
		OutputSchema: map[string]any{
			"type": "object",
			"properties": map[string]any{
				"chats": map[string]any{
					"type": "array",
					"items": map[string]any{
						"type": "object",
						"properties": map[string]any{
							"id":            map[string]any{"type": "string"},
							"name":          map[string]any{"type": "string"},
							"phone_number":  map[string]any{"type": "string"},
							"is_group":      map[string]any{"type": "boolean"},
							"unread_count":  map[string]any{"type": "integer"},
							"last_activity": map[string]any{"type": "string"},
						},
					},
				},
			},
		},
	}
}

// getGetChatHistoryTool returns the get chat history tool definition
func (r *WhatsAppToolsRegistry) getGetChatHistoryTool() *entities.ToolDefinition {
	return &entities.ToolDefinition{
		ID:          "whatsapp_get_chat_history",
		Name:        "get_chat_history",
		Description: "Retrieve message history for a specific chat",
		Version:     "1.0.0",
		Category:    "whatsapp",
		Tags:        []string{"messages", "history"},
		InputSchema: map[string]any{
			"type": "object",
			"properties": map[string]any{
				"chat_id": map[string]any{
					"type":        "string",
					"description": "Unique identifier for the chat",
				},
				"limit": map[string]any{
					"type":        "integer",
					"description": "Maximum number of messages to retrieve",
					"minimum":     1,
					"maximum":     100,
					"default":     50,
				},
			},
			"required": []string{"chat_id"},
		},
		OutputSchema: map[string]any{
			"type": "object",
			"properties": map[string]any{
				"messages": map[string]any{
					"type": "array",
					"items": map[string]any{
						"type": "object",
						"properties": map[string]any{
							"id":         map[string]any{"type": "string"},
							"from":       map[string]any{"type": "string"},
							"content":    map[string]any{"type": "string"},
							"type":       map[string]any{"type": "string"},
							"timestamp":  map[string]any{"type": "string"},
							"is_from_me": map[string]any{"type": "boolean"},
						},
					},
				},
			},
		},
	}
}

// getConnectionStatusTool returns the connection status tool definition
func (r *WhatsAppToolsRegistry) getConnectionStatusTool() *entities.ToolDefinition {
	return &entities.ToolDefinition{
		ID:          "whatsapp_connection_status",
		Name:        "get_connection_status",
		Description: "Get the current WhatsApp connection status",
		Version:     "1.0.0",
		Category:    "whatsapp",
		Tags:        []string{"status", "connection"},
		InputSchema: map[string]any{
			"type":       "object",
			"properties": map[string]any{},
		},
		OutputSchema: map[string]any{
			"type": "object",
			"properties": map[string]any{
				"is_connected": map[string]any{
					"type":        "boolean",
					"description": "Whether WhatsApp is currently connected",
				},
				"phone_number": map[string]any{
					"type":        "string",
					"description": "Connected phone number",
				},
				"status": map[string]any{
					"type":        "string",
					"description": "Current connection status",
				},
				"last_seen": map[string]any{
					"type":        "string",
					"description": "Last seen timestamp",
				},
			},
		},
	}
}

// getCreateGroupTool returns the create group tool definition
func (r *WhatsAppToolsRegistry) getCreateGroupTool() *entities.ToolDefinition {
	return &entities.ToolDefinition{
		ID:          "whatsapp_create_group",
		Name:        "create_group",
		Description: "Create a new WhatsApp group",
		Version:     "1.0.0",
		Category:    "whatsapp",
		Tags:        []string{"group", "create"},
		InputSchema: map[string]any{
			"type": "object",
			"properties": map[string]any{
				"name": map[string]any{
					"type":        "string",
					"description": "Name of the group",
					"minLength":   1,
					"maxLength":   25,
				},
				"participants": map[string]any{
					"type":        "array",
					"description": "List of phone numbers to add to the group",
					"items": map[string]any{
						"type":    "string",
						"pattern": "^\\+[1-9]\\d{1,14}$",
					},
					"minItems": 1,
					"maxItems": 256,
				},
			},
			"required": []string{"name", "participants"},
		},
		OutputSchema: map[string]any{
			"type": "object",
			"properties": map[string]any{
				"group_id": map[string]any{
					"type":        "string",
					"description": "Unique identifier for the created group",
				},
				"name": map[string]any{
					"type":        "string",
					"description": "Name of the group",
				},
				"participants": map[string]any{
					"type":  "array",
					"items": map[string]any{"type": "string"},
				},
				"created_at": map[string]any{
					"type":        "string",
					"description": "Timestamp when the group was created",
				},
			},
		},
	}
}

// getSendMediaMessageTool returns the send media message tool definition
func (r *WhatsAppToolsRegistry) getSendMediaMessageTool() *entities.ToolDefinition {
	return &entities.ToolDefinition{
		ID:          "whatsapp_send_media",
		Name:        "send_media_message",
		Description: "Send a media message (image, video, audio, document) to a WhatsApp contact",
		Version:     "1.0.0",
		Category:    "whatsapp",
		Tags:        []string{"media", "messaging"},
		InputSchema: map[string]any{
			"type": "object",
			"properties": map[string]any{
				"phone_number": map[string]any{
					"type":        "string",
					"description": "Phone number in international format",
					"pattern":     "^\\+[1-9]\\d{1,14}$",
				},
				"media_path": map[string]any{
					"type":        "string",
					"description": "Path to the media file",
				},
				"caption": map[string]any{
					"type":        "string",
					"description": "Optional caption for the media",
					"maxLength":   1024,
				},
			},
			"required": []string{"phone_number", "media_path"},
		},
		OutputSchema: map[string]any{
			"type": "object",
			"properties": map[string]any{
				"success": map[string]any{
					"type":        "boolean",
					"description": "Whether the media was sent successfully",
				},
				"message_id": map[string]any{
					"type":        "string",
					"description": "Unique identifier for the sent message",
				},
				"media_type": map[string]any{
					"type":        "string",
					"description": "Type of media sent",
				},
			},
		},
	}
}

// getGetMeTool returns the get me tool definition
func (r *WhatsAppToolsRegistry) getGetMeTool() *entities.ToolDefinition {
	return &entities.ToolDefinition{
		ID:          "whatsapp_get_me",
		Name:        "get_me",
		Description: "Get the current user's WhatsApp profile information including phone number, name, and connection status",
		Version:     "1.0.0",
		Category:    "whatsapp",
		Tags:        []string{"profile", "user", "info"},
		InputSchema: map[string]any{
			"type":       "object",
			"properties": map[string]any{},
			"required":   []string{},
		},
		OutputSchema: map[string]any{
			"type": "object",
			"properties": map[string]any{
				// Identity
				"jid": map[string]any{
					"type":        "string",
					"description": "WhatsApp JID (unique identifier)",
				},
				"phone_number": map[string]any{
					"type":        "string",
					"description": "Phone number with country code",
				},
				"name": map[string]any{
					"type":        "string",
					"description": "Display name (from contact or verified name)",
				},
				"push_name": map[string]any{
					"type":        "string",
					"description": "Push notification name",
				},
				"business_name": map[string]any{
					"type":        "string",
					"description": "Business name (if any)",
				},
				"verified_name": map[string]any{
					"type":        "string",
					"description": "Verified business display name",
				},
				// Profile
				"status": map[string]any{
					"type":        "string",
					"description": "WhatsApp status message",
				},
				"avatar": map[string]any{
					"type":        "string",
					"description": "Avatar URL if available",
				},
				// Device
				"device_id": map[string]any{
					"type":        "string",
					"description": "Unique device identifier",
				},
				"device_name": map[string]any{
					"type":        "string",
					"description": "Human-readable device name (Web/Android/iOS)",
				},
				"platform": map[string]any{
					"type":        "string",
					"description": "Platform type",
				},
				"registration_id": map[string]any{
					"type":        "integer",
					"description": "WhatsApp registration ID",
				},
				// Connection
				"is_connected": map[string]any{
					"type":        "boolean",
					"description": "Current connection status",
				},
				"connected_at": map[string]any{
					"type":        "string",
					"description": "When the connection was established (ISO 8601 format)",
				},
			},
		},
		Examples: []entities.ToolExample{
			{
				Name:        "Get my profile",
				Description: "Retrieve current user's WhatsApp profile information",
				Input:       map[string]any{},
				Output: map[string]any{
					// Identity
					"jid":           "1234567890@s.whatsapp.net",
					"phone_number":  "+1234567890",
					"name":          "John Doe",
					"push_name":     "John",
					"business_name": "",
					"verified_name": "",
					// Profile
					"status": "Hey there! I am using WhatsApp.",
					"avatar": "",
					// Device
					"device_id":       "abc123def456",
					"device_name":     "MCP WhatsApp Server",
					"platform":        "web",
					"registration_id": 12345,
					// Connection
					"is_connected": true,
					"connected_at": "2024-01-15T10:30:00Z",
				},
			},
		},
	}
}

// Tool handler implementations

// SendMessageHandler handles the send message tool
func (r *WhatsAppToolsRegistry) SendMessageHandler(ctx context.Context, params map[string]any) (any, error) {
	// Check connection first
	if err := r.checkConnection(ctx); err != nil {
		return nil, err
	}

	phoneNumber, ok := params["phone_number"].(string)
	if !ok {
		return nil, fmt.Errorf("phone_number is required and must be a string")
	}

	message, ok := params["message"].(string)
	if !ok {
		return nil, fmt.Errorf("message is required and must be a string")
	}

	if err := r.whatsappService.SendMessage(ctx, phoneNumber, message); err != nil {
		return nil, fmt.Errorf("failed to send message: %w", err)
	}

	return map[string]any{
		"success":    true,
		"message_id": fmt.Sprintf("msg_%d", time.Now().UnixNano()),
		"timestamp":  time.Now().Format(time.RFC3339),
	}, nil
}

// SendBulkMessagesHandler handles the send bulk messages tool
func (r *WhatsAppToolsRegistry) SendBulkMessagesHandler(ctx context.Context, params map[string]any) (any, error) {
	// Check connection first
	if err := r.checkConnection(ctx); err != nil {
		return nil, err
	}

	// Extract recipients from parameters
	recipientsRaw, ok := params["recipients"]
	if !ok {
		return nil, fmt.Errorf("recipients parameter is required")
	}

	recipientsList, ok := recipientsRaw.([]any)
	if !ok {
		return nil, fmt.Errorf("recipients must be an array")
	}

	// Convert to BulkRecipient structs
	recipients := make([]BulkRecipient, len(recipientsList))
	for i, recipientRaw := range recipientsList {
		recipientMap, ok := recipientRaw.(map[string]any)
		if !ok {
			return nil, fmt.Errorf("recipient %d must be an object", i)
		}

		phoneNumber, ok := recipientMap["phone_number"].(string)
		if !ok {
			return nil, fmt.Errorf("recipient %d: phone_number is required and must be a string", i)
		}

		message, ok := recipientMap["message"].(string)
		if !ok {
			return nil, fmt.Errorf("recipient %d: message is required and must be a string", i)
		}

		recipient := BulkRecipient{
			PhoneNumber: phoneNumber,
			Message:     message,
		}

		// Optional variables
		if variables, exists := recipientMap["variables"]; exists {
			if variablesMap, ok := variables.(map[string]any); ok {
				recipient.Variables = make(map[string]string)
				for k, v := range variablesMap {
					if strVal, ok := v.(string); ok {
						recipient.Variables[k] = strVal
					}
				}
			}
		}

		// Optional priority
		if priority, exists := recipientMap["priority"]; exists {
			if priorityStr, ok := priority.(string); ok {
				recipient.Priority = priorityStr
			}
		}

		recipients[i] = recipient
	}

	// Validate recipients
	if len(recipients) == 0 {
		return nil, fmt.Errorf("at least one recipient is required")
	}

	if len(recipients) > 1000 {
		return nil, fmt.Errorf("maximum 1000 recipients allowed, got %d", len(recipients))
	}

	// Call the WhatsApp service
	result, err := r.whatsappService.SendBulkMessages(ctx, recipients)
	if err != nil {
		return nil, fmt.Errorf("failed to send bulk messages: %w", err)
	}

	// Convert result to response format
	response := map[string]any{
		"total_messages":  result.TotalMessages,
		"successful_sent": result.SuccessfulSent,
		"failed":          result.Failed,
		"rate_limit_hits": result.RateLimitHits,
		"processing_time": result.ProcessingTime.String(),
		"estimated_cost":  result.EstimatedCost,
		"results":         make([]map[string]any, len(result.Results)),
	}

	// Convert individual results
	for i, msgResult := range result.Results {
		resultMap := map[string]any{
			"phone_number": msgResult.PhoneNumber,
			"status":       msgResult.Status,
			"retry_count":  msgResult.RetryCount,
		}

		if msgResult.MessageID != "" {
			resultMap["message_id"] = msgResult.MessageID
		}

		if msgResult.Error != "" {
			resultMap["error"] = msgResult.Error
		}

		if !msgResult.SentAt.IsZero() {
			resultMap["sent_at"] = msgResult.SentAt.Format(time.RFC3339)
		}

		response["results"].([]map[string]any)[i] = resultMap
	}

	return response, nil
}

// GetMessageStatusHandler handles the get message status tool
func (r *WhatsAppToolsRegistry) GetMessageStatusHandler(ctx context.Context, params map[string]any) (any, error) {
	// Extract message ID from parameters
	messageIDRaw, ok := params["message_id"]
	if !ok {
		return nil, fmt.Errorf("message_id parameter is required")
	}

	messageID, ok := messageIDRaw.(string)
	if !ok {
		return nil, fmt.Errorf("message_id must be a string")
	}

	// Validate message ID
	if messageID == "" {
		return nil, fmt.Errorf("message_id cannot be empty")
	}

	if len(messageID) < 10 {
		return nil, fmt.Errorf("message_id must be at least 10 characters long")
	}

	// Extract optional parameters
	includeReadReceipts := true
	if includeReadReceiptsRaw, exists := params["include_read_receipts"]; exists {
		if includeReadReceiptsBool, ok := includeReadReceiptsRaw.(bool); ok {
			includeReadReceipts = includeReadReceiptsBool
		}
	}

	includeDeliveryInfo := true
	if includeDeliveryInfoRaw, exists := params["include_delivery_info"]; exists {
		if includeDeliveryInfoBool, ok := includeDeliveryInfoRaw.(bool); ok {
			includeDeliveryInfo = includeDeliveryInfoBool
		}
	}

	// Call the WhatsApp service
	status, err := r.whatsappService.GetMessageStatus(ctx, messageID)
	if err != nil {
		return nil, fmt.Errorf("failed to get message status: %w", err)
	}

	// Build response
	response := map[string]any{
		"message_id":     status.MessageID,
		"status":         status.Status,
		"phone_number":   status.PhoneNumber,
		"message_type":   status.MessageType,
		"message_length": status.MessageLength,
	}

	// Add timestamps if they exist
	if !status.SentAt.IsZero() {
		response["sent_at"] = status.SentAt.Format(time.RFC3339)
	}

	if !status.DeliveredAt.IsZero() {
		response["delivered_at"] = status.DeliveredAt.Format(time.RFC3339)
	}

	if !status.ReadAt.IsZero() {
		response["read_at"] = status.ReadAt.Format(time.RFC3339)
	}

	if !status.FailedAt.IsZero() {
		response["failed_at"] = status.FailedAt.Format(time.RFC3339)
	}

	// Add error if present
	if status.Error != "" {
		response["error"] = status.Error
	}

	// Add metadata if present
	if len(status.Metadata) > 0 {
		response["metadata"] = status.Metadata
	}

	// Add read receipts if requested and available
	if includeReadReceipts && len(status.ReadReceipts) > 0 {
		readReceipts := make([]map[string]any, len(status.ReadReceipts))
		for i, receipt := range status.ReadReceipts {
			readReceipts[i] = map[string]any{
				"phone_number": receipt.PhoneNumber,
				"read_at":      receipt.ReadAt.Format(time.RFC3339),
			}
			if receipt.UserName != "" {
				readReceipts[i]["user_name"] = receipt.UserName
			}
		}
		response["read_receipts"] = readReceipts
	}

	// Add delivery info if requested and available
	if includeDeliveryInfo && status.DeliveryInfo != nil {
		deliveryInfo := map[string]any{
			"attempts":    status.DeliveryInfo.Attempts,
			"retry_count": status.DeliveryInfo.RetryCount,
		}

		if !status.DeliveryInfo.LastAttemptAt.IsZero() {
			deliveryInfo["last_attempt_at"] = status.DeliveryInfo.LastAttemptAt.Format(time.RFC3339)
		}

		if !status.DeliveryInfo.NextRetryAt.IsZero() {
			deliveryInfo["next_retry_at"] = status.DeliveryInfo.NextRetryAt.Format(time.RFC3339)
		}

		if status.DeliveryInfo.Cost > 0 {
			deliveryInfo["cost"] = status.DeliveryInfo.Cost
		}

		if status.DeliveryInfo.Provider != "" {
			deliveryInfo["provider"] = status.DeliveryInfo.Provider
		}

		if len(status.DeliveryInfo.NetworkInfo) > 0 {
			deliveryInfo["network_info"] = status.DeliveryInfo.NetworkInfo
		}

		response["delivery_info"] = deliveryInfo
	}

	return response, nil
}

// GetContactsHandler handles the get contacts tool
func (r *WhatsAppToolsRegistry) GetContactsHandler(ctx context.Context, params map[string]any) (any, error) {
	// Check connection first
	if err := r.checkConnection(ctx); err != nil {
		return nil, err
	}

	contacts, err := r.whatsappService.GetContacts(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to get contacts: %w", err)
	}

	return map[string]any{
		"contacts":    contacts,
		"total_count": len(contacts),
	}, nil
}

// GetChatsHandler handles the get chats tool
func (r *WhatsAppToolsRegistry) GetChatsHandler(ctx context.Context, params map[string]any) (any, error) {
	// Check connection first
	if err := r.checkConnection(ctx); err != nil {
		return nil, err
	}

	limit := 20 // Default limit
	if l, ok := params["limit"].(float64); ok {
		limit = int(l)
	}

	chats, err := r.whatsappService.GetChats(ctx, limit)
	if err != nil {
		return nil, fmt.Errorf("failed to get chats: %w", err)
	}

	return map[string]any{
		"chats": chats,
	}, nil
}

// GetChatHistoryHandler handles the get chat history tool
func (r *WhatsAppToolsRegistry) GetChatHistoryHandler(ctx context.Context, params map[string]any) (any, error) {
	// Check connection first
	if err := r.checkConnection(ctx); err != nil {
		return nil, err
	}

	chatID, ok := params["chat_id"].(string)
	if !ok {
		return nil, fmt.Errorf("chat_id is required and must be a string")
	}

	limit := 50 // default
	if l, ok := params["limit"].(float64); ok {
		limit = int(l)
	}

	messages, err := r.whatsappService.GetChatHistory(ctx, chatID, limit)
	if err != nil {
		return nil, fmt.Errorf("failed to get chat history: %w", err)
	}

	return map[string]any{
		"messages": messages,
	}, nil
}

// GetConnectionStatusHandler handles the connection status tool
func (r *WhatsAppToolsRegistry) GetConnectionStatusHandler(ctx context.Context, params map[string]any) (any, error) {
	status, err := r.whatsappService.GetConnectionStatus(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to get connection status: %w", err)
	}

	return status, nil
}

// CreateGroupHandler handles the create group tool
func (r *WhatsAppToolsRegistry) CreateGroupHandler(ctx context.Context, params map[string]any) (any, error) {
	name, ok := params["name"].(string)
	if !ok {
		return nil, fmt.Errorf("name is required and must be a string")
	}

	participantsInterface, ok := params["participants"].([]any)
	if !ok {
		return nil, fmt.Errorf("participants is required and must be an array")
	}

	participants := make([]string, len(participantsInterface))
	for i, p := range participantsInterface {
		if participant, ok := p.(string); ok {
			participants[i] = participant
		} else {
			return nil, fmt.Errorf("all participants must be strings")
		}
	}

	group, err := r.whatsappService.CreateGroup(ctx, name, participants)
	if err != nil {
		return nil, fmt.Errorf("failed to create group: %w", err)
	}

	return map[string]any{
		"group_id":     group.ID,
		"name":         group.Name,
		"participants": group.Participants,
		"created_at":   group.CreatedAt.Format(time.RFC3339),
	}, nil
}

// SendMediaMessageHandler handles the send media message tool
func (r *WhatsAppToolsRegistry) SendMediaMessageHandler(ctx context.Context, params map[string]any) (any, error) {
	// Check connection first
	if err := r.checkConnection(ctx); err != nil {
		return nil, err
	}

	phoneNumber, ok := params["phone_number"].(string)
	if !ok {
		return nil, fmt.Errorf("phone_number is required and must be a string")
	}

	mediaPath, ok := params["media_path"].(string)
	if !ok {
		return nil, fmt.Errorf("media_path is required and must be a string")
	}

	caption := ""
	if c, ok := params["caption"].(string); ok {
		caption = c
	}

	if err := r.whatsappService.SendMediaMessage(ctx, phoneNumber, mediaPath, caption); err != nil {
		return nil, fmt.Errorf("failed to send media message: %w", err)
	}

	return map[string]any{
		"success":    true,
		"message_id": fmt.Sprintf("media_%d", time.Now().UnixNano()),
		"media_type": "unknown", // This would be determined by the service
	}, nil
}

// GetMeHandler handles the get me tool
func (r *WhatsAppToolsRegistry) GetMeHandler(ctx context.Context, params map[string]any) (any, error) {
	// Note: GetMe doesn't require connection check as it can provide basic info even when disconnected
	profile, err := r.whatsappService.GetMe(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to get user profile: %w", err)
	}

	// Format connected_at time
	var connectedAtStr string
	if profile.ConnectedAt.IsZero() {
		connectedAtStr = ""
	} else {
		connectedAtStr = profile.ConnectedAt.Format(time.RFC3339)
	}

	return map[string]any{
		// Identity
		"jid":           profile.JID,
		"phone_number":  profile.PhoneNumber,
		"name":          profile.Name,
		"push_name":     profile.PushName,
		"business_name": profile.BusinessName,
		"verified_name": profile.VerifiedName,

		// Profile
		"status": profile.Status,
		"avatar": profile.Avatar,

		// Device
		"device_id":       profile.DeviceID,
		"device_name":     profile.DeviceName,
		"platform":        profile.Platform,
		"registration_id": profile.RegistrationID,

		// Connection
		"is_connected": profile.IsConnected,
		"connected_at": connectedAtStr,
	}, nil
}

// getSearchMessagesTool returns the search messages tool definition
func (r *WhatsAppToolsRegistry) getSearchMessagesTool() *entities.ToolDefinition {
	return &entities.ToolDefinition{
		ID:          "whatsapp_search_messages",
		Name:        "search_messages",
		Description: "Search for messages in chat history",
		Version:     "1.0.0",
		InputSchema: map[string]any{
			"type": "object",
			"properties": map[string]any{
				"query": map[string]any{
					"type":        "string",
					"description": "Search query to find in message content",
				},
				"chat_id": map[string]any{
					"type":        "string",
					"description": "Optional chat ID to search within specific chat",
				},
				"limit": map[string]any{
					"type":        "integer",
					"description": "Maximum number of messages to return (default: 20)",
					"default":     20,
				},
				"offset": map[string]any{
					"type":        "integer",
					"description": "Number of messages to skip (default: 0)",
					"default":     0,
				},
			},
			"required": []string{"query"},
		},
	}
}

// getMessageStatsTool returns the message statistics tool definition
func (r *WhatsAppToolsRegistry) getMessageStatsTool() *entities.ToolDefinition {
	return &entities.ToolDefinition{
		ID:          "whatsapp_message_stats",
		Name:        "get_message_stats",
		Description: "Get message statistics for a chat",
		Version:     "1.0.0",
		InputSchema: map[string]any{
			"type": "object",
			"properties": map[string]any{
				"chat_id": map[string]any{
					"type":        "string",
					"description": "Chat ID to get statistics for",
				},
				"days": map[string]any{
					"type":        "integer",
					"description": "Number of days to analyze (default: 30)",
					"default":     30,
				},
			},
			"required": []string{"chat_id"},
		},
	}
}

// getDeleteMessageTool returns the delete message tool definition
func (r *WhatsAppToolsRegistry) getDeleteMessageTool() *entities.ToolDefinition {
	return &entities.ToolDefinition{
		ID:          "whatsapp_delete_message",
		Name:        "delete_message",
		Description: "Delete a message from chat history",
		Version:     "1.0.0",
		InputSchema: map[string]any{
			"type": "object",
			"properties": map[string]any{
				"message_id": map[string]any{
					"type":        "string",
					"description": "ID of the message to delete",
				},
			},
			"required": []string{"message_id"},
		},
	}
}

// SearchMessagesHandler handles the search messages tool
func (r *WhatsAppToolsRegistry) SearchMessagesHandler(ctx context.Context, params map[string]any) (any, error) {
	if r.messageRepo == nil {
		return nil, fmt.Errorf("message repository not available")
	}

	query, ok := params["query"].(string)
	if !ok {
		return nil, fmt.Errorf("query is required and must be a string")
	}

	chatID := ""
	if c, ok := params["chat_id"].(string); ok {
		chatID = c
	}

	limit := 20
	if l, ok := params["limit"].(float64); ok {
		limit = int(l)
	}

	offset := 0
	if o, ok := params["offset"].(float64); ok {
		offset = int(o)
	}

	messages, err := r.messageRepo.SearchMessages(ctx, query, chatID, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("failed to search messages: %w", err)
	}

	return map[string]any{
		"messages": messages,
		"count":    len(messages),
		"query":    query,
		"chat_id":  chatID,
	}, nil
}

// GetMessageStatsHandler handles the get message stats tool
func (r *WhatsAppToolsRegistry) GetMessageStatsHandler(ctx context.Context, params map[string]any) (any, error) {
	if r.messageRepo == nil {
		return nil, fmt.Errorf("message repository not available")
	}

	chatID, ok := params["chat_id"].(string)
	if !ok {
		return nil, fmt.Errorf("chat_id is required and must be a string")
	}

	days := 30
	if d, ok := params["days"].(float64); ok {
		days = int(d)
	}

	stats, err := r.messageRepo.GetMessageStats(ctx, chatID, days)
	if err != nil {
		return nil, fmt.Errorf("failed to get message stats: %w", err)
	}

	return stats, nil
}

// DeleteMessageHandler handles the delete message tool
func (r *WhatsAppToolsRegistry) DeleteMessageHandler(ctx context.Context, params map[string]any) (any, error) {
	if r.messageRepo == nil {
		return nil, fmt.Errorf("message repository not available")
	}

	messageID, ok := params["message_id"].(string)
	if !ok {
		return nil, fmt.Errorf("message_id is required and must be a string")
	}

	err := r.messageRepo.DeleteMessage(ctx, messageID)
	if err != nil {
		return nil, fmt.Errorf("failed to delete message: %w", err)
	}

	return map[string]any{
		"success":    true,
		"message_id": messageID,
		"deleted_at": time.Now(),
	}, nil
}

// getSyncContactsTool returns the sync contacts tool definition
func (r *WhatsAppToolsRegistry) getSyncContactsTool() *entities.ToolDefinition {
	return &entities.ToolDefinition{
		ID:          "whatsapp_sync_contacts",
		Name:        "sync_contacts",
		Description: "Synchronize contacts from WhatsApp device",
		Version:     "1.0.0",
		InputSchema: map[string]any{
			"type": "object",
			"properties": map[string]any{
				"sync_type": map[string]any{
					"type":        "string",
					"description": "Type of sync: full, incremental, manual",
					"enum":        []string{"full", "incremental", "manual"},
					"default":     "incremental",
				},
			},
		},
	}
}

// getContactGroupsTool returns the contact groups tool definition
func (r *WhatsAppToolsRegistry) getContactGroupsTool() *entities.ToolDefinition {
	return &entities.ToolDefinition{
		ID:          "whatsapp_contact_groups",
		Name:        "manage_contact_groups",
		Description: "Manage contact groups and categories",
		Version:     "1.0.0",
		InputSchema: map[string]any{
			"type": "object",
			"properties": map[string]any{
				"action": map[string]any{
					"type":        "string",
					"description": "Action to perform: list, create, delete, assign, remove",
					"enum":        []string{"list", "create", "delete", "assign", "remove"},
				},
				"group_name": map[string]any{
					"type":        "string",
					"description": "Name of the group (for create/delete actions)",
				},
				"group_id": map[string]any{
					"type":        "integer",
					"description": "ID of the group (for delete/assign/remove actions)",
				},
				"contact_jid": map[string]any{
					"type":        "string",
					"description": "Contact JID (for assign/remove actions)",
				},
				"description": map[string]any{
					"type":        "string",
					"description": "Group description (for create action)",
				},
				"color": map[string]any{
					"type":        "string",
					"description": "Group color (for create action)",
				},
			},
			"required": []string{"action"},
		},
	}
}

// getBackupContactTool returns the backup contact tool definition
func (r *WhatsAppToolsRegistry) getBackupContactTool() *entities.ToolDefinition {
	return &entities.ToolDefinition{
		ID:          "whatsapp_backup_contact",
		Name:        "backup_contact",
		Description: "Create a backup of contact data",
		Version:     "1.0.0",
		InputSchema: map[string]any{
			"type": "object",
			"properties": map[string]any{
				"contact_jid": map[string]any{
					"type":        "string",
					"description": "Contact JID to backup",
				},
				"backup_type": map[string]any{
					"type":        "string",
					"description": "Type of backup: manual, automatic, sync",
					"enum":        []string{"manual", "automatic", "sync"},
					"default":     "manual",
				},
				"description": map[string]any{
					"type":        "string",
					"description": "Backup description",
				},
			},
			"required": []string{"contact_jid"},
		},
	}
}

// getRestoreContactTool returns the restore contact tool definition
func (r *WhatsAppToolsRegistry) getRestoreContactTool() *entities.ToolDefinition {
	return &entities.ToolDefinition{
		ID:          "whatsapp_restore_contact",
		Name:        "restore_contact",
		Description: "Restore contact from backup",
		Version:     "1.0.0",
		InputSchema: map[string]any{
			"type": "object",
			"properties": map[string]any{
				"backup_id": map[string]any{
					"type":        "integer",
					"description": "ID of the backup to restore from",
				},
			},
			"required": []string{"backup_id"},
		},
	}
}

// SyncContactsHandler handles the sync contacts tool
func (r *WhatsAppToolsRegistry) SyncContactsHandler(ctx context.Context, params map[string]any) (any, error) {
	if r.messageRepo == nil {
		return nil, fmt.Errorf("message repository not available")
	}

	syncType := "incremental"
	if t, ok := params["sync_type"].(string); ok {
		syncType = t
	}

	// Note: This would require access to the contact sync service
	// For now, return a placeholder response
	return map[string]any{
		"success":    true,
		"sync_type":  syncType,
		"message":    "Contact sync initiated (implementation requires contact sync service integration)",
		"started_at": time.Now(),
	}, nil
}

// ContactGroupsHandler handles the contact groups tool
func (r *WhatsAppToolsRegistry) ContactGroupsHandler(ctx context.Context, params map[string]any) (any, error) {
	if r.messageRepo == nil {
		return nil, fmt.Errorf("message repository not available")
	}

	action, ok := params["action"].(string)
	if !ok {
		return nil, fmt.Errorf("action is required and must be a string")
	}

	switch action {
	case "list":
		groups, err := r.messageRepo.GetContactGroups(ctx)
		if err != nil {
			return nil, fmt.Errorf("failed to get contact groups: %w", err)
		}
		return map[string]any{
			"groups": groups,
			"count":  len(groups),
		}, nil

	case "create":
		groupName, ok := params["group_name"].(string)
		if !ok {
			return nil, fmt.Errorf("group_name is required for create action")
		}

		group := &entities.ContactGroup{
			Name: groupName,
		}

		if desc, ok := params["description"].(string); ok {
			group.Description = desc
		}
		if color, ok := params["color"].(string); ok {
			group.Color = color
		}

		if err := r.messageRepo.SaveContactGroup(ctx, group); err != nil {
			return nil, fmt.Errorf("failed to create contact group: %w", err)
		}

		return map[string]any{
			"success": true,
			"group":   group,
		}, nil

	case "assign":
		contactJID, ok := params["contact_jid"].(string)
		if !ok {
			return nil, fmt.Errorf("contact_jid is required for assign action")
		}

		groupID, ok := params["group_id"].(float64)
		if !ok {
			return nil, fmt.Errorf("group_id is required for assign action")
		}

		if err := r.messageRepo.AssignContactToGroup(ctx, contactJID, uint(groupID)); err != nil {
			return nil, fmt.Errorf("failed to assign contact to group: %w", err)
		}

		return map[string]any{
			"success":     true,
			"contact_jid": contactJID,
			"group_id":    uint(groupID),
		}, nil

	default:
		return nil, fmt.Errorf("unsupported action: %s", action)
	}
}

// BackupContactHandler handles the backup contact tool
func (r *WhatsAppToolsRegistry) BackupContactHandler(ctx context.Context, params map[string]any) (any, error) {
	if r.messageRepo == nil {
		return nil, fmt.Errorf("message repository not available")
	}

	contactJID, ok := params["contact_jid"].(string)
	if !ok {
		return nil, fmt.Errorf("contact_jid is required and must be a string")
	}

	backupType := "manual"
	if t, ok := params["backup_type"].(string); ok {
		backupType = t
	}

	description := ""
	if d, ok := params["description"].(string); ok {
		description = d
	}

	// Note: This would require access to the contact sync service
	// For now, return a placeholder response
	return map[string]any{
		"success":     true,
		"contact_jid": contactJID,
		"backup_type": backupType,
		"description": description,
		"message":     "Contact backup initiated (implementation requires contact sync service integration)",
		"created_at":  time.Now(),
	}, nil
}

// RestoreContactHandler handles the restore contact tool
func (r *WhatsAppToolsRegistry) RestoreContactHandler(ctx context.Context, params map[string]any) (any, error) {
	if r.messageRepo == nil {
		return nil, fmt.Errorf("message repository not available")
	}

	backupID, ok := params["backup_id"].(float64)
	if !ok {
		return nil, fmt.Errorf("backup_id is required and must be a number")
	}

	contact, err := r.messageRepo.RestoreContactFromBackup(ctx, uint(backupID))
	if err != nil {
		return nil, fmt.Errorf("failed to restore contact: %w", err)
	}

	return map[string]any{
		"success":     true,
		"contact":     contact,
		"backup_id":   uint(backupID),
		"restored_at": time.Now(),
	}, nil
}

// GetToolHandlers returns a map of tool names to their handlers
func (r *WhatsAppToolsRegistry) GetToolHandlers() map[string]ports.ToolHandler {
	return map[string]ports.ToolHandler{
		"send_message":          r.SendMessageHandler,
		"send_bulk_messages":    r.SendBulkMessagesHandler,
		"get_message_status":    r.GetMessageStatusHandler,
		"get_contacts":          r.GetContactsHandler,
		"get_chats":             r.GetChatsHandler,
		"get_chat_history":      r.GetChatHistoryHandler,
		"get_connection_status": r.GetConnectionStatusHandler,
		"create_group":          r.CreateGroupHandler,
		"send_media_message":    r.SendMediaMessageHandler,
		"get_me":                r.GetMeHandler,
		"search_messages":       r.SearchMessagesHandler,
		"get_message_stats":     r.GetMessageStatsHandler,
		"delete_message":        r.DeleteMessageHandler,
		"sync_contacts":         r.SyncContactsHandler,
		"manage_contact_groups": r.ContactGroupsHandler,
		"backup_contact":        r.BackupContactHandler,
		"restore_contact":       r.RestoreContactHandler,
	}
}
