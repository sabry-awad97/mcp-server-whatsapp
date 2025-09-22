package database

import (
	"context"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"github.com/sabry-awad97/mcp-server-whatsapp/internal/domain/entities"
	"github.com/sabry-awad97/mcp-server-whatsapp/internal/domain/ports"
)

// GormMessageRepository implements the MessageRepository interface using GORM
type GormMessageRepository struct {
	db *gorm.DB
}

// NewGormMessageRepository creates a new GORM message repository
func NewGormMessageRepository(db *gorm.DB) ports.MessageRepository {
	return &GormMessageRepository{db: db}
}

// Message operations

func (r *GormMessageRepository) SaveMessage(ctx context.Context, message *entities.Message) error {
	return r.db.WithContext(ctx).
		Clauses(clause.OnConflict{
			Columns:   []clause.Column{{Name: "message_id"}},
			DoUpdates: clause.AssignmentColumns([]string{"status", "content", "edited_at", "updated_at"}),
		}).
		Create(message).Error
}

func (r *GormMessageRepository) GetMessage(ctx context.Context, messageID string) (*entities.Message, error) {
	var message entities.Message
	err := r.db.WithContext(ctx).
		Preload("Chat").
		Preload("FromContact").
		Preload("ToContact").
		Preload("Receipts").
		Preload("Reactions").
		Where("message_id = ?", messageID).
		First(&message).Error

	if err != nil {
		return nil, err
	}
	return &message, nil
}

func (r *GormMessageRepository) GetMessagesByChat(ctx context.Context, chatJID string, limit, offset int) ([]entities.Message, error) {
	var messages []entities.Message
	query := r.db.WithContext(ctx).
		Preload("FromContact").
		Preload("ToContact").
		Where("chat_id = ?", chatJID).
		Order("timestamp DESC")

	if limit > 0 {
		query = query.Limit(limit)
	}
	if offset > 0 {
		query = query.Offset(offset)
	}

	err := query.Find(&messages).Error
	return messages, err
}

func (r *GormMessageRepository) GetMessagesByTimeRange(ctx context.Context, chatJID string, start, end time.Time) ([]entities.Message, error) {
	var messages []entities.Message
	err := r.db.WithContext(ctx).
		Preload("FromContact").
		Preload("ToContact").
		Where("chat_id = ? AND timestamp BETWEEN ? AND ?", chatJID, start, end).
		Order("timestamp ASC").
		Find(&messages).Error
	return messages, err
}

func (r *GormMessageRepository) UpdateMessageStatus(ctx context.Context, messageID string, status entities.MessageStatus) error {
	return r.db.WithContext(ctx).
		Model(&entities.Message{}).
		Where("message_id = ?", messageID).
		Update("status", status).Error
}

func (r *GormMessageRepository) DeleteMessage(ctx context.Context, messageID string) error {
	return r.db.WithContext(ctx).
		Where("message_id = ?", messageID).
		Delete(&entities.Message{}).Error
}

func (r *GormMessageRepository) SearchMessages(ctx context.Context, query string, chatJID string, limit, offset int) ([]entities.Message, error) {
	var messages []entities.Message

	dbQuery := r.db.WithContext(ctx).
		Preload("FromContact").
		Preload("ToContact").
		Where("content LIKE ?", "%"+query+"%")

	if chatJID != "" {
		dbQuery = dbQuery.Where("chat_id = ?", chatJID)
	}

	if limit > 0 {
		dbQuery = dbQuery.Limit(limit)
	}
	if offset > 0 {
		dbQuery = dbQuery.Offset(offset)
	}

	err := dbQuery.Order("timestamp DESC").Find(&messages).Error
	return messages, err
}

func (r *GormMessageRepository) GetMessageCount(ctx context.Context, chatJID string) (int64, error) {
	var count int64
	err := r.db.WithContext(ctx).
		Model(&entities.Message{}).
		Where("chat_id = ?", chatJID).
		Count(&count).Error
	return count, err
}

// Chat operations

func (r *GormMessageRepository) SaveChat(ctx context.Context, chat *entities.Chat) error {
	return r.db.WithContext(ctx).
		Clauses(clause.OnConflict{
			Columns:   []clause.Column{{Name: "jid"}},
			DoUpdates: clause.AssignmentColumns([]string{"name", "avatar", "description", "last_message", "last_activity", "updated_at"}),
		}).
		Create(chat).Error
}

func (r *GormMessageRepository) GetChat(ctx context.Context, jid string) (*entities.Chat, error) {
	var chat entities.Chat
	err := r.db.WithContext(ctx).
		Preload("Participants.Contact").
		Where("jid = ?", jid).
		First(&chat).Error

	if err != nil {
		return nil, err
	}
	return &chat, nil
}

func (r *GormMessageRepository) GetChats(ctx context.Context, limit, offset int) ([]entities.Chat, error) {
	var chats []entities.Chat
	query := r.db.WithContext(ctx).Order("last_activity DESC")

	if limit > 0 {
		query = query.Limit(limit)
	}
	if offset > 0 {
		query = query.Offset(offset)
	}

	err := query.Find(&chats).Error
	return chats, err
}

func (r *GormMessageRepository) UpdateChatLastActivity(ctx context.Context, jid string, lastMessage string, timestamp time.Time) error {
	return r.db.WithContext(ctx).
		Model(&entities.Chat{}).
		Where("jid = ?", jid).
		Updates(map[string]interface{}{
			"last_message":  lastMessage,
			"last_activity": timestamp,
			"updated_at":    time.Now(),
		}).Error
}

func (r *GormMessageRepository) UpdateChatUnreadCount(ctx context.Context, jid string, count int) error {
	return r.db.WithContext(ctx).
		Model(&entities.Chat{}).
		Where("jid = ?", jid).
		Update("unread_count", count).Error
}

func (r *GormMessageRepository) DeleteChat(ctx context.Context, jid string) error {
	return r.db.WithContext(ctx).
		Where("jid = ?", jid).
		Delete(&entities.Chat{}).Error
}

func (r *GormMessageRepository) GetChatsByType(ctx context.Context, chatType string) ([]entities.Chat, error) {
	var chats []entities.Chat
	err := r.db.WithContext(ctx).
		Where("type = ?", chatType).
		Order("last_activity DESC").
		Find(&chats).Error
	return chats, err
}

// Contact operations

func (r *GormMessageRepository) SaveContact(ctx context.Context, contact *entities.Contact) error {
	return r.db.WithContext(ctx).
		Clauses(clause.OnConflict{
			Columns:   []clause.Column{{Name: "jid"}},
			DoUpdates: clause.AssignmentColumns([]string{"name", "push_name", "avatar", "status", "last_seen", "updated_at"}),
		}).
		Create(contact).Error
}

func (r *GormMessageRepository) GetContact(ctx context.Context, jid string) (*entities.Contact, error) {
	var contact entities.Contact
	err := r.db.WithContext(ctx).
		Where("jid = ?", jid).
		First(&contact).Error

	if err != nil {
		return nil, err
	}
	return &contact, nil
}

func (r *GormMessageRepository) GetContacts(ctx context.Context, limit, offset int) ([]entities.Contact, error) {
	var contacts []entities.Contact
	query := r.db.WithContext(ctx).Order("name ASC")

	if limit > 0 {
		query = query.Limit(limit)
	}
	if offset > 0 {
		query = query.Offset(offset)
	}

	err := query.Find(&contacts).Error
	return contacts, err
}

func (r *GormMessageRepository) UpdateContactLastSeen(ctx context.Context, jid string, lastSeen time.Time) error {
	return r.db.WithContext(ctx).
		Model(&entities.Contact{}).
		Where("jid = ?", jid).
		Update("last_seen", lastSeen).Error
}

func (r *GormMessageRepository) SearchContacts(ctx context.Context, query string, limit, offset int) ([]entities.Contact, error) {
	var contacts []entities.Contact

	dbQuery := r.db.WithContext(ctx).
		Where("name LIKE ? OR phone_number LIKE ? OR push_name LIKE ?",
			"%"+query+"%", "%"+query+"%", "%"+query+"%")

	if limit > 0 {
		dbQuery = dbQuery.Limit(limit)
	}
	if offset > 0 {
		dbQuery = dbQuery.Offset(offset)
	}

	err := dbQuery.Order("name ASC").Find(&contacts).Error
	return contacts, err
}

func (r *GormMessageRepository) DeleteContact(ctx context.Context, jid string) error {
	return r.db.WithContext(ctx).
		Where("jid = ?", jid).
		Delete(&entities.Contact{}).Error
}

// Participant operations

func (r *GormMessageRepository) SaveParticipant(ctx context.Context, participant *entities.Participant) error {
	return r.db.WithContext(ctx).
		Clauses(clause.OnConflict{
			Columns:   []clause.Column{{Name: "chat_jid"}, {Name: "contact_jid"}},
			DoUpdates: clause.AssignmentColumns([]string{"role", "updated_at"}),
		}).
		Create(participant).Error
}

func (r *GormMessageRepository) GetParticipants(ctx context.Context, chatJID string) ([]entities.Participant, error) {
	var participants []entities.Participant
	err := r.db.WithContext(ctx).
		Preload("Contact").
		Where("chat_jid = ? AND left_at IS NULL", chatJID).
		Find(&participants).Error
	return participants, err
}

func (r *GormMessageRepository) RemoveParticipant(ctx context.Context, chatJID, contactJID string) error {
	return r.db.WithContext(ctx).
		Model(&entities.Participant{}).
		Where("chat_jid = ? AND contact_jid = ?", chatJID, contactJID).
		Update("left_at", time.Now()).Error
}

func (r *GormMessageRepository) UpdateParticipantRole(ctx context.Context, chatJID, contactJID, role string) error {
	return r.db.WithContext(ctx).
		Model(&entities.Participant{}).
		Where("chat_jid = ? AND contact_jid = ?", chatJID, contactJID).
		Update("role", role).Error
}

// Receipt operations

func (r *GormMessageRepository) SaveReceipt(ctx context.Context, receipt *entities.Receipt) error {
	return r.db.WithContext(ctx).Create(receipt).Error
}

func (r *GormMessageRepository) GetReceipts(ctx context.Context, messageID string) ([]entities.Receipt, error) {
	var receipts []entities.Receipt
	err := r.db.WithContext(ctx).
		Preload("Contact").
		Where("message_id = ?", messageID).
		Order("timestamp ASC").
		Find(&receipts).Error
	return receipts, err
}

func (r *GormMessageRepository) GetReceiptsByMessage(ctx context.Context, messageID string, receiptType string) ([]entities.Receipt, error) {
	var receipts []entities.Receipt
	err := r.db.WithContext(ctx).
		Preload("Contact").
		Where("message_id = ? AND type = ?", messageID, receiptType).
		Order("timestamp ASC").
		Find(&receipts).Error
	return receipts, err
}

// Reaction operations

func (r *GormMessageRepository) SaveReaction(ctx context.Context, reaction *entities.Reaction) error {
	return r.db.WithContext(ctx).
		Clauses(clause.OnConflict{
			Columns:   []clause.Column{{Name: "message_id"}, {Name: "from_jid"}},
			DoUpdates: clause.AssignmentColumns([]string{"emoji", "timestamp"}),
		}).
		Create(reaction).Error
}

func (r *GormMessageRepository) GetReactions(ctx context.Context, messageID string) ([]entities.Reaction, error) {
	var reactions []entities.Reaction
	err := r.db.WithContext(ctx).
		Preload("Contact").
		Where("message_id = ?", messageID).
		Order("timestamp ASC").
		Find(&reactions).Error
	return reactions, err
}

func (r *GormMessageRepository) DeleteReaction(ctx context.Context, messageID, fromJID string) error {
	return r.db.WithContext(ctx).
		Where("message_id = ? AND from_jid = ?", messageID, fromJID).
		Delete(&entities.Reaction{}).Error
}

// Analytics and statistics

func (r *GormMessageRepository) GetMessageStats(ctx context.Context, chatJID string, days int) (*ports.MessageStats, error) {
	var stats ports.MessageStats
	stats.ChatJID = chatJID

	// Get total message count
	err := r.db.WithContext(ctx).
		Model(&entities.Message{}).
		Where("chat_id = ? AND timestamp > ?", chatJID, time.Now().AddDate(0, 0, -days)).
		Count(&stats.TotalMessages).Error
	if err != nil {
		return nil, err
	}

	// Get text messages count
	err = r.db.WithContext(ctx).
		Model(&entities.Message{}).
		Where("chat_id = ? AND type = ? AND timestamp > ?", chatJID, entities.MessageTypeText, time.Now().AddDate(0, 0, -days)).
		Count(&stats.TextMessages).Error
	if err != nil {
		return nil, err
	}

	// Get media messages count
	err = r.db.WithContext(ctx).
		Model(&entities.Message{}).
		Where("chat_id = ? AND type != ? AND timestamp > ?", chatJID, entities.MessageTypeText, time.Now().AddDate(0, 0, -days)).
		Count(&stats.MediaMessages).Error
	if err != nil {
		return nil, err
	}

	// Get sent messages count
	err = r.db.WithContext(ctx).
		Model(&entities.Message{}).
		Where("chat_id = ? AND direction = ? AND timestamp > ?", chatJID, entities.MessageDirectionOutbound, time.Now().AddDate(0, 0, -days)).
		Count(&stats.SentMessages).Error
	if err != nil {
		return nil, err
	}

	// Get received messages count
	err = r.db.WithContext(ctx).
		Model(&entities.Message{}).
		Where("chat_id = ? AND direction = ? AND timestamp > ?", chatJID, entities.MessageDirectionInbound, time.Now().AddDate(0, 0, -days)).
		Count(&stats.ReceivedMessages).Error
	if err != nil {
		return nil, err
	}

	// Get last activity
	var lastMessage entities.Message
	err = r.db.WithContext(ctx).
		Where("chat_id = ?", chatJID).
		Order("timestamp DESC").
		First(&lastMessage).Error
	if err == nil {
		stats.LastActivity = lastMessage.Timestamp
	}

	// Calculate average per day
	if days > 0 {
		stats.AveragePerDay = float64(stats.TotalMessages) / float64(days)
	}

	return &stats, nil
}

func (r *GormMessageRepository) GetChatActivity(ctx context.Context, chatJID string, days int) ([]ports.ChatActivity, error) {
	var activities []ports.ChatActivity

	query := `
		SELECT 
			DATE(timestamp) as date,
			COUNT(*) as message_count,
			COUNT(CASE WHEN type != 'text' THEN 1 END) as media_count,
			COUNT(DISTINCT from_jid) as participants
		FROM messages 
		WHERE chat_id = ? AND timestamp > ?
		GROUP BY DATE(timestamp)
		ORDER BY date DESC
	`

	err := r.db.WithContext(ctx).Raw(query, chatJID, time.Now().AddDate(0, 0, -days)).Scan(&activities).Error
	return activities, err
}

func (r *GormMessageRepository) GetTopContacts(ctx context.Context, limit int, days int) ([]ports.ContactActivity, error) {
	var activities []ports.ContactActivity

	query := `
		SELECT 
			c.jid as contact_jid,
			c.name,
			COUNT(m.id) as message_count,
			MAX(m.timestamp) as last_activity,
			COUNT(DISTINCT m.chat_id) as chat_count
		FROM contacts c
		JOIN messages m ON c.jid = m.from_jid
		WHERE m.timestamp > ?
		GROUP BY c.jid, c.name
		ORDER BY message_count DESC
		LIMIT ?
	`

	err := r.db.WithContext(ctx).Raw(query, time.Now().AddDate(0, 0, -days), limit).Scan(&activities).Error
	return activities, err
}

// Cleanup operations

func (r *GormMessageRepository) CleanupOldMessages(ctx context.Context, olderThan time.Time) (int64, error) {
	result := r.db.WithContext(ctx).
		Where("timestamp < ?", olderThan).
		Delete(&entities.Message{})
	return result.RowsAffected, result.Error
}

func (r *GormMessageRepository) CleanupDeletedChats(ctx context.Context) (int64, error) {
	result := r.db.WithContext(ctx).
		Unscoped().
		Where("deleted_at IS NOT NULL").
		Delete(&entities.Chat{})
	return result.RowsAffected, result.Error
}

func (r *GormMessageRepository) VacuumDatabase(ctx context.Context) error {
	return r.db.WithContext(ctx).Exec("VACUUM").Error
}

// Transaction support

func (r *GormMessageRepository) WithTransaction(ctx context.Context, fn func(ctx context.Context, repo ports.MessageRepository) error) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		txRepo := &GormMessageRepository{db: tx}
		return fn(ctx, txRepo)
	})
}
