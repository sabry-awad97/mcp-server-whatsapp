package ports

import (
	"context"
	"time"

	"github.com/sabry-awad97/mcp-server-whatsapp/internal/domain/entities"
)

// MessageRepository defines the interface for message storage operations
type MessageRepository interface {
	// Message operations
	SaveMessage(ctx context.Context, message *entities.Message) error
	GetMessage(ctx context.Context, messageID string) (*entities.Message, error)
	GetMessagesByChat(ctx context.Context, chatJID string, limit, offset int) ([]entities.Message, error)
	GetMessagesByTimeRange(ctx context.Context, chatJID string, start, end time.Time) ([]entities.Message, error)
	UpdateMessageStatus(ctx context.Context, messageID string, status entities.MessageStatus) error
	DeleteMessage(ctx context.Context, messageID string) error
	SearchMessages(ctx context.Context, query string, chatJID string, limit, offset int) ([]entities.Message, error)
	GetMessageCount(ctx context.Context, chatJID string) (int64, error)

	// Chat operations
	SaveChat(ctx context.Context, chat *entities.Chat) error
	GetChat(ctx context.Context, jid string) (*entities.Chat, error)
	GetChats(ctx context.Context, limit, offset int) ([]entities.Chat, error)
	UpdateChatLastActivity(ctx context.Context, jid string, lastMessage string, timestamp time.Time) error
	UpdateChatUnreadCount(ctx context.Context, jid string, count int) error
	DeleteChat(ctx context.Context, jid string) error
	GetChatsByType(ctx context.Context, chatType string) ([]entities.Chat, error)

	// Contact operations
	SaveContact(ctx context.Context, contact *entities.Contact) error
	GetContact(ctx context.Context, jid string) (*entities.Contact, error)
	GetContacts(ctx context.Context, limit, offset int) ([]entities.Contact, error)
	UpdateContactLastSeen(ctx context.Context, jid string, lastSeen time.Time) error
	SearchContacts(ctx context.Context, query string, limit, offset int) ([]entities.Contact, error)
	DeleteContact(ctx context.Context, jid string) error
	BulkUpsertContacts(ctx context.Context, contacts []entities.Contact) error
	GetContactsByStatus(ctx context.Context, status string) ([]entities.Contact, error)
	UpdateContactSyncStatus(ctx context.Context, jid string, status string, syncTime time.Time) error
	GetOutdatedContacts(ctx context.Context, threshold time.Time) ([]entities.Contact, error)

	// Participant operations
	SaveParticipant(ctx context.Context, participant *entities.Participant) error
	GetParticipants(ctx context.Context, chatJID string) ([]entities.Participant, error)
	RemoveParticipant(ctx context.Context, chatJID, contactJID string) error
	UpdateParticipantRole(ctx context.Context, chatJID, contactJID, role string) error

	// Receipt operations
	SaveReceipt(ctx context.Context, receipt *entities.Receipt) error
	GetReceipts(ctx context.Context, messageID string) ([]entities.Receipt, error)
	GetReceiptsByMessage(ctx context.Context, messageID string, receiptType string) ([]entities.Receipt, error)

	// Reaction operations
	SaveReaction(ctx context.Context, reaction *entities.Reaction) error
	GetReactions(ctx context.Context, messageID string) ([]entities.Reaction, error)
	DeleteReaction(ctx context.Context, messageID, fromJID string) error

	// Analytics and statistics
	GetMessageStats(ctx context.Context, chatJID string, days int) (*MessageStats, error)
	GetChatActivity(ctx context.Context, chatJID string, days int) ([]ChatActivity, error)
	GetTopContacts(ctx context.Context, limit int, days int) ([]ContactActivity, error)

	// Contact group operations
	SaveContactGroup(ctx context.Context, group *entities.ContactGroup) error
	GetContactGroup(ctx context.Context, id uint) (*entities.ContactGroup, error)
	GetContactGroups(ctx context.Context) ([]entities.ContactGroup, error)
	DeleteContactGroup(ctx context.Context, id uint) error
	AssignContactToGroup(ctx context.Context, contactJID string, groupID uint) error
	RemoveContactFromGroup(ctx context.Context, contactJID string) error

	// Contact backup operations
	CreateContactBackup(ctx context.Context, backup *entities.ContactBackup) error
	GetContactBackups(ctx context.Context, contactID uint) ([]entities.ContactBackup, error)
	RestoreContactFromBackup(ctx context.Context, backupID uint) (*entities.Contact, error)
	CleanupOldBackups(ctx context.Context, olderThan time.Time, keepCount int) (int64, error)

	// Contact sync operations
	LogContactSync(ctx context.Context, syncLog *entities.ContactSyncLog) error
	GetContactSyncLogs(ctx context.Context, limit int) ([]entities.ContactSyncLog, error)
	UpdateContactHash(ctx context.Context, jid string, hash string) error
	GetContactsNeedingSync(ctx context.Context) ([]entities.Contact, error)

	// Cleanup operations
	CleanupOldMessages(ctx context.Context, olderThan time.Time) (int64, error)
	CleanupDeletedChats(ctx context.Context) (int64, error)
	VacuumDatabase(ctx context.Context) error

	// Transaction support
	WithTransaction(ctx context.Context, fn func(ctx context.Context, repo MessageRepository) error) error
}

// MessageStats represents message statistics for a chat
type MessageStats struct {
	ChatJID          string    `json:"chat_jid"`
	TotalMessages    int64     `json:"total_messages"`
	TextMessages     int64     `json:"text_messages"`
	MediaMessages    int64     `json:"media_messages"`
	SentMessages     int64     `json:"sent_messages"`
	ReceivedMessages int64     `json:"received_messages"`
	LastActivity     time.Time `json:"last_activity"`
	AveragePerDay    float64   `json:"average_per_day"`
}

// ChatActivity represents daily chat activity
type ChatActivity struct {
	Date         time.Time `json:"date"`
	MessageCount int64     `json:"message_count"`
	MediaCount   int64     `json:"media_count"`
	Participants int64     `json:"participants"`
}

// ContactActivity represents contact activity statistics
type ContactActivity struct {
	ContactJID   string    `json:"contact_jid"`
	Name         string    `json:"name"`
	MessageCount int64     `json:"message_count"`
	LastActivity time.Time `json:"last_activity"`
	ChatCount    int64     `json:"chat_count"`
}

// MessageSearchOptions represents search options for messages
type MessageSearchOptions struct {
	Query       string                    `json:"query"`
	ChatJID     string                    `json:"chat_jid,omitempty"`
	FromJID     string                    `json:"from_jid,omitempty"`
	MessageType entities.MessageType      `json:"message_type,omitempty"`
	Direction   entities.MessageDirection `json:"direction,omitempty"`
	StartDate   *time.Time                `json:"start_date,omitempty"`
	EndDate     *time.Time                `json:"end_date,omitempty"`
	Limit       int                       `json:"limit"`
	Offset      int                       `json:"offset"`
}

// MessageFilter represents filtering options for message queries
type MessageFilter struct {
	ChatJID     string                    `json:"chat_jid,omitempty"`
	FromJID     string                    `json:"from_jid,omitempty"`
	ToJID       string                    `json:"to_jid,omitempty"`
	MessageType entities.MessageType      `json:"message_type,omitempty"`
	Direction   entities.MessageDirection `json:"direction,omitempty"`
	Status      entities.MessageStatus    `json:"status,omitempty"`
	StartDate   *time.Time                `json:"start_date,omitempty"`
	EndDate     *time.Time                `json:"end_date,omitempty"`
	HasMedia    *bool                     `json:"has_media,omitempty"`
}
