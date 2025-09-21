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
}

// WhatsAppService defines the interface for WhatsApp operations
type WhatsAppService interface {
	SendMessage(ctx context.Context, phoneNumber, message string) error
	SendBulkMessages(ctx context.Context, recipients []BulkRecipient) (*BulkMessageResult, error)
	GetContacts(ctx context.Context) ([]Contact, error)
	GetChats(ctx context.Context, limit int) ([]Chat, error)
	GetChatHistory(ctx context.Context, chatID string, limit int) ([]Message, error)
	GetConnectionStatus(ctx context.Context) (ConnectionStatus, error)
	CreateGroup(ctx context.Context, name string, participants []string) (*Group, error)
	SendMediaMessage(ctx context.Context, phoneNumber, mediaPath, caption string) error
}

// Contact represents a WhatsApp contact
type Contact struct {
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

// NewWhatsAppToolsRegistry creates a new WhatsApp tools registry
func NewWhatsAppToolsRegistry(whatsappService WhatsAppService) *WhatsAppToolsRegistry {
	return &WhatsAppToolsRegistry{
		whatsappService: whatsappService,
	}
}

// GetTools returns all WhatsApp MCP tools
func (r *WhatsAppToolsRegistry) GetTools() []*entities.ToolDefinition {
	return []*entities.ToolDefinition{
		r.getSendMessageTool(),
		r.getSendBulkMessagesTool(),
		r.getGetContactsTool(),
		r.getGetChatsTool(),
		r.getGetChatHistoryTool(),
		r.getConnectionStatusTool(),
		r.getCreateGroupTool(),
		r.getSendMediaMessageTool(),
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
		InputSchema: map[string]interface{}{
			"type": "object",
			"properties": map[string]interface{}{
				"recipients": map[string]interface{}{
					"type":        "array",
					"description": "List of recipients with their phone numbers and messages",
					"items": map[string]interface{}{
						"type": "object",
						"properties": map[string]interface{}{
							"phone_number": map[string]interface{}{
								"type":        "string",
								"description": "Recipient's phone number in international format (e.g., +1234567890)",
								"pattern":     "^\\+[1-9]\\d{1,14}$",
							},
							"message": map[string]interface{}{
								"type":        "string",
								"description": "Message text to send to this recipient",
								"maxLength":   4096,
							},
							"variables": map[string]interface{}{
								"type":        "object",
								"description": "Variables for message template substitution (optional)",
								"additionalProperties": map[string]interface{}{
									"type": "string",
								},
							},
							"priority": map[string]interface{}{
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
				"batch_size": map[string]interface{}{
					"type":        "integer",
					"description": "Number of messages to process in each batch (optional)",
					"minimum":     1,
					"maximum":     100,
					"default":     10,
				},
				"delay_between_batches": map[string]interface{}{
					"type":        "integer",
					"description": "Delay in milliseconds between batches (optional)",
					"minimum":     0,
					"maximum":     60000,
					"default":     1000,
				},
				"retry_failed": map[string]interface{}{
					"type":        "boolean",
					"description": "Whether to retry failed messages (optional)",
					"default":     true,
				},
				"max_retries": map[string]interface{}{
					"type":        "integer",
					"description": "Maximum number of retries for failed messages (optional)",
					"minimum":     0,
					"maximum":     5,
					"default":     2,
				},
			},
			"required": []string{"recipients"},
		},
		OutputSchema: map[string]interface{}{
			"type": "object",
			"properties": map[string]interface{}{
				"total_messages": map[string]interface{}{
					"type":        "integer",
					"description": "Total number of messages processed",
				},
				"successful_sent": map[string]interface{}{
					"type":        "integer",
					"description": "Number of messages sent successfully",
				},
				"failed": map[string]interface{}{
					"type":        "integer",
					"description": "Number of messages that failed to send",
				},
				"rate_limit_hits": map[string]interface{}{
					"type":        "integer",
					"description": "Number of times rate limit was hit",
				},
				"processing_time": map[string]interface{}{
					"type":        "string",
					"description": "Total processing time",
				},
				"estimated_cost": map[string]interface{}{
					"type":        "number",
					"description": "Estimated cost for the bulk operation",
				},
				"results": map[string]interface{}{
					"type":        "array",
					"description": "Detailed results for each message",
					"items": map[string]interface{}{
						"type": "object",
						"properties": map[string]interface{}{
							"phone_number": map[string]interface{}{
								"type":        "string",
								"description": "Recipient's phone number",
							},
							"message_id": map[string]interface{}{
								"type":        "string",
								"description": "Message ID if sent successfully",
							},
							"status": map[string]interface{}{
								"type":        "string",
								"description": "Message status",
								"enum":        []string{"sent", "failed", "pending", "rate_limited"},
							},
							"error": map[string]interface{}{
								"type":        "string",
								"description": "Error message if failed",
							},
							"sent_at": map[string]interface{}{
								"type":        "string",
								"description": "Timestamp when message was sent",
								"format":      "date-time",
							},
							"retry_count": map[string]interface{}{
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

// Tool handler implementations

// SendMessageHandler handles the send message tool
func (r *WhatsAppToolsRegistry) SendMessageHandler(ctx context.Context, params map[string]any) (any, error) {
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
	// Extract recipients from parameters
	recipientsRaw, ok := params["recipients"]
	if !ok {
		return nil, fmt.Errorf("recipients parameter is required")
	}

	recipientsList, ok := recipientsRaw.([]interface{})
	if !ok {
		return nil, fmt.Errorf("recipients must be an array")
	}

	// Convert to BulkRecipient structs
	recipients := make([]BulkRecipient, len(recipientsList))
	for i, recipientRaw := range recipientsList {
		recipientMap, ok := recipientRaw.(map[string]interface{})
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
			if variablesMap, ok := variables.(map[string]interface{}); ok {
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

// GetContactsHandler handles the get contacts tool
func (r *WhatsAppToolsRegistry) GetContactsHandler(ctx context.Context, params map[string]any) (any, error) {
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
	limit := 20 // default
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

// GetToolHandlers returns a map of tool names to their handlers
func (r *WhatsAppToolsRegistry) GetToolHandlers() map[string]ports.ToolHandler {
	return map[string]ports.ToolHandler{
		"send_message":          r.SendMessageHandler,
		"send_bulk_messages":    r.SendBulkMessagesHandler,
		"get_contacts":          r.GetContactsHandler,
		"get_chats":             r.GetChatsHandler,
		"get_chat_history":      r.GetChatHistoryHandler,
		"get_connection_status": r.GetConnectionStatusHandler,
		"create_group":          r.CreateGroupHandler,
		"send_media_message":    r.SendMediaMessageHandler,
	}
}
