package entities

import (
	"time"

	"gorm.io/gorm"
)

// MessageType represents the type of message
type MessageType string

const (
	MessageTypeText        MessageType = "text"
	MessageTypeImage       MessageType = "image"
	MessageTypeAudio       MessageType = "audio"
	MessageTypeVideo       MessageType = "video"
	MessageTypeDocument    MessageType = "document"
	MessageTypeSticker     MessageType = "sticker"
	MessageTypeLocation    MessageType = "location"
	MessageTypeContact     MessageType = "contact"
	MessageTypeTemplate    MessageType = "template"
	MessageTypeInteractive MessageType = "interactive"
	MessageTypeSystem      MessageType = "system"
)

// MessageDirection represents the direction of the message
type MessageDirection string

const (
	MessageDirectionInbound  MessageDirection = "inbound"
	MessageDirectionOutbound MessageDirection = "outbound"
)

// MessageStatus represents the delivery status of a message
type MessageStatus string

const (
	MessageStatusPending   MessageStatus = "pending"
	MessageStatusSent      MessageStatus = "sent"
	MessageStatusDelivered MessageStatus = "delivered"
	MessageStatusRead      MessageStatus = "read"
	MessageStatusFailed    MessageStatus = "failed"
)

// Message represents a WhatsApp message in the database
type Message struct {
	ID        uint             `gorm:"primaryKey" json:"id"`
	MessageID string           `gorm:"uniqueIndex;not null" json:"message_id"`
	ChatID    string           `gorm:"index;not null" json:"chat_id"`
	FromJID   string           `gorm:"index;not null" json:"from_jid"`
	ToJID     string           `gorm:"index;not null" json:"to_jid"`
	Direction MessageDirection `gorm:"index;not null" json:"direction"`
	Type      MessageType      `gorm:"index;not null" json:"type"`
	Status    MessageStatus    `gorm:"index;not null;default:'pending'" json:"status"`
	Content   string           `gorm:"type:text" json:"content"`
	MediaURL  string           `json:"media_url,omitempty"`
	MediaType string           `json:"media_type,omitempty"`
	MediaSize int64            `json:"media_size,omitempty"`
	Caption   string           `gorm:"type:text" json:"caption,omitempty"`
	Timestamp time.Time        `gorm:"index;not null" json:"timestamp"`
	EditedAt  *time.Time       `json:"edited_at,omitempty"`
	DeletedAt gorm.DeletedAt   `gorm:"index" json:"deleted_at,omitempty"`
	Metadata  string           `gorm:"type:json" json:"metadata,omitempty"`
	CreatedAt time.Time        `json:"created_at"`
	UpdatedAt time.Time        `json:"updated_at"`

	// Relationships
	Chat        *Chat      `gorm:"foreignKey:ChatID;references:JID" json:"chat,omitempty"`
	FromContact *Contact   `gorm:"foreignKey:FromJID;references:JID" json:"from_contact,omitempty"`
	ToContact   *Contact   `gorm:"foreignKey:ToJID;references:JID" json:"to_contact,omitempty"`
	Receipts    []Receipt  `gorm:"foreignKey:MessageID;references:MessageID" json:"receipts,omitempty"`
	Reactions   []Reaction `gorm:"foreignKey:MessageID;references:MessageID" json:"reactions,omitempty"`
}

// Chat represents a WhatsApp chat/conversation
type Chat struct {
	ID           uint           `gorm:"primaryKey" json:"id"`
	JID          string         `gorm:"uniqueIndex;not null" json:"jid"`
	Name         string         `json:"name"`
	Type         string         `gorm:"index;not null" json:"type"` // individual, group, broadcast
	Avatar       string         `json:"avatar,omitempty"`
	Description  string         `gorm:"type:text" json:"description,omitempty"`
	LastMessage  *string        `json:"last_message,omitempty"`
	LastActivity time.Time      `gorm:"index" json:"last_activity"`
	UnreadCount  int            `gorm:"default:0" json:"unread_count"`
	Muted        bool           `gorm:"default:false" json:"muted"`
	Archived     bool           `gorm:"default:false" json:"archived"`
	Pinned       bool           `gorm:"default:false" json:"pinned"`
	DeletedAt    gorm.DeletedAt `gorm:"index" json:"deleted_at,omitempty"`
	CreatedAt    time.Time      `json:"created_at"`
	UpdatedAt    time.Time      `json:"updated_at"`

	// Relationships
	Messages     []Message     `gorm:"foreignKey:ChatID;references:JID" json:"messages,omitempty"`
	Participants []Participant `gorm:"foreignKey:ChatJID;references:JID" json:"participants,omitempty"`
}

// Contact represents a WhatsApp contact
type Contact struct {
	ID          uint           `gorm:"primaryKey" json:"id"`
	JID         string         `gorm:"uniqueIndex;not null" json:"jid"`
	PhoneNumber string         `gorm:"index" json:"phone_number"`
	Name        string         `json:"name"`
	PushName    string         `json:"push_name,omitempty"`
	Avatar      string         `json:"avatar,omitempty"`
	Status      string         `gorm:"type:text" json:"status,omitempty"`
	IsBlocked   bool           `gorm:"default:false" json:"is_blocked"`
	IsBusiness  bool           `gorm:"default:false" json:"is_business"`
	LastSeen    *time.Time     `json:"last_seen,omitempty"`
	DeletedAt   gorm.DeletedAt `gorm:"index" json:"deleted_at,omitempty"`
	CreatedAt   time.Time      `json:"created_at"`
	UpdatedAt   time.Time      `json:"updated_at"`

	// Relationships
	SentMessages     []Message     `gorm:"foreignKey:FromJID;references:JID" json:"sent_messages,omitempty"`
	ReceivedMessages []Message     `gorm:"foreignKey:ToJID;references:JID" json:"received_messages,omitempty"`
	Participations   []Participant `gorm:"foreignKey:ContactJID;references:JID" json:"participations,omitempty"`
}

// Participant represents a participant in a group chat
type Participant struct {
	ID         uint           `gorm:"primaryKey" json:"id"`
	ChatJID    string         `gorm:"index;not null" json:"chat_jid"`
	ContactJID string         `gorm:"index;not null" json:"contact_jid"`
	Role       string         `gorm:"default:'member'" json:"role"` // admin, member
	JoinedAt   time.Time      `json:"joined_at"`
	LeftAt     *time.Time     `json:"left_at,omitempty"`
	DeletedAt  gorm.DeletedAt `gorm:"index" json:"deleted_at,omitempty"`
	CreatedAt  time.Time      `json:"created_at"`
	UpdatedAt  time.Time      `json:"updated_at"`

	// Relationships
	Chat    *Chat    `gorm:"foreignKey:ChatJID;references:JID" json:"chat,omitempty"`
	Contact *Contact `gorm:"foreignKey:ContactJID;references:JID" json:"contact,omitempty"`
}

// Receipt represents a message receipt (delivered, read)
type Receipt struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	MessageID string    `gorm:"index;not null" json:"message_id"`
	FromJID   string    `gorm:"index;not null" json:"from_jid"`
	Type      string    `gorm:"not null" json:"type"` // delivered, read, played
	Timestamp time.Time `gorm:"not null" json:"timestamp"`
	CreatedAt time.Time `json:"created_at"`

	// Relationships
	Message *Message `gorm:"foreignKey:MessageID;references:MessageID" json:"message,omitempty"`
	Contact *Contact `gorm:"foreignKey:FromJID;references:JID" json:"contact,omitempty"`
}

// Reaction represents a message reaction
type Reaction struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	MessageID string    `gorm:"index;not null" json:"message_id"`
	FromJID   string    `gorm:"index;not null" json:"from_jid"`
	Emoji     string    `gorm:"not null" json:"emoji"`
	Timestamp time.Time `gorm:"not null" json:"timestamp"`
	CreatedAt time.Time `json:"created_at"`

	// Relationships
	Message *Message `gorm:"foreignKey:MessageID;references:MessageID" json:"message,omitempty"`
	Contact *Contact `gorm:"foreignKey:FromJID;references:JID" json:"contact,omitempty"`
}

// TableName methods for custom table names
func (Message) TableName() string     { return "messages" }
func (Chat) TableName() string        { return "chats" }
func (Contact) TableName() string     { return "contacts" }
func (Participant) TableName() string { return "participants" }
func (Receipt) TableName() string     { return "receipts" }
func (Reaction) TableName() string    { return "reactions" }
