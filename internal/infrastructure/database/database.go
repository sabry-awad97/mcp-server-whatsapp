package database

import (
	"fmt"
	"time"

	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"

	"github.com/sabry-awad97/mcp-server-whatsapp/internal/domain/entities"
	"github.com/sabry-awad97/mcp-server-whatsapp/internal/infrastructure/config"
)

// DatabaseService manages database connections and operations
type DatabaseService struct {
	db     *gorm.DB
	config config.DatabaseConfig
}

// NewDatabaseService creates a new database service
func NewDatabaseService(cfg config.DatabaseConfig) (*DatabaseService, error) {
	db, err := initializeDatabase(cfg)
	if err != nil {
		return nil, fmt.Errorf("failed to initialize database: %w", err)
	}

	service := &DatabaseService{
		db:     db,
		config: cfg,
	}

	// Run migrations if enabled
	if cfg.AutoMigrate {
		if err := service.Migrate(); err != nil {
			return nil, fmt.Errorf("failed to run migrations: %w", err)
		}
	}

	return service, nil
}

// initializeDatabase initializes the database connection
func initializeDatabase(cfg config.DatabaseConfig) (*gorm.DB, error) {
	var dialector gorm.Dialector

	switch cfg.Type {
	case "sqlite":
		dialector = sqlite.Open(cfg.DSN)
	default:
		return nil, fmt.Errorf("unsupported database type: %s", cfg.Type)
	}

	// Configure GORM logger
	gormConfig := &gorm.Config{
		Logger: logger.Default.LogMode(logger.Silent),
	}

	db, err := gorm.Open(dialector, gormConfig)
	if err != nil {
		return nil, fmt.Errorf("failed to connect to database: %w", err)
	}

	// Configure connection pool
	sqlDB, err := db.DB()
	if err != nil {
		return nil, fmt.Errorf("failed to get underlying sql.DB: %w", err)
	}

	sqlDB.SetMaxOpenConns(cfg.MaxOpenConns)
	sqlDB.SetMaxIdleConns(cfg.MaxIdleConns)

	if cfg.MaxLifetime != "" {
		maxLifetime, err := time.ParseDuration(cfg.MaxLifetime)
		if err != nil {
			return nil, fmt.Errorf("invalid max_lifetime duration: %w", err)
		}
		sqlDB.SetConnMaxLifetime(maxLifetime)
	}

	return db, nil
}

// GetDB returns the database instance
func (s *DatabaseService) GetDB() *gorm.DB {
	return s.db
}

// Migrate runs database migrations
func (s *DatabaseService) Migrate() error {
	// Auto-migrate all models
	err := s.db.AutoMigrate(
		&entities.Contact{},
		&entities.Chat{},
		&entities.Message{},
		&entities.Participant{},
		&entities.Receipt{},
		&entities.Reaction{},
		&entities.ContactGroup{},
		&entities.ContactBackup{},
		&entities.ContactSyncLog{},
	)
	if err != nil {
		return fmt.Errorf("failed to auto-migrate: %w", err)
	}

	// Create indexes for better performance
	if err := s.createIndexes(); err != nil {
		return fmt.Errorf("failed to create indexes: %w", err)
	}

	return nil
}

// createIndexes creates additional database indexes for performance
func (s *DatabaseService) createIndexes() error {
	indexes := []string{
		// Message indexes
		"CREATE INDEX IF NOT EXISTS idx_messages_chat_timestamp ON messages(chat_id, timestamp DESC)",
		"CREATE INDEX IF NOT EXISTS idx_messages_from_timestamp ON messages(from_jid, timestamp DESC)",
		"CREATE INDEX IF NOT EXISTS idx_messages_type_timestamp ON messages(type, timestamp DESC)",
		"CREATE INDEX IF NOT EXISTS idx_messages_status_timestamp ON messages(status, timestamp DESC)",
		"CREATE INDEX IF NOT EXISTS idx_messages_direction_timestamp ON messages(direction, timestamp DESC)",

		// Chat indexes
		"CREATE INDEX IF NOT EXISTS idx_chats_type_activity ON chats(type, last_activity DESC)",
		"CREATE INDEX IF NOT EXISTS idx_chats_activity ON chats(last_activity DESC)",

		// Contact indexes
		"CREATE INDEX IF NOT EXISTS idx_contacts_name ON contacts(name)",
		"CREATE INDEX IF NOT EXISTS idx_contacts_phone ON contacts(phone_number)",
		"CREATE INDEX IF NOT EXISTS idx_contacts_sync_status ON contacts(sync_status)",
		"CREATE INDEX IF NOT EXISTS idx_contacts_last_sync ON contacts(last_sync_at)",
		"CREATE INDEX IF NOT EXISTS idx_contacts_hash ON contacts(contact_hash)",
		"CREATE INDEX IF NOT EXISTS idx_contacts_group ON contacts(group_id)",
		"CREATE INDEX IF NOT EXISTS idx_contacts_favorite ON contacts(is_favorite)",

		// Receipt indexes
		"CREATE INDEX IF NOT EXISTS idx_receipts_message_type ON receipts(message_id, type)",
		"CREATE INDEX IF NOT EXISTS idx_receipts_timestamp ON receipts(timestamp DESC)",

		// Reaction indexes
		"CREATE INDEX IF NOT EXISTS idx_reactions_message ON reactions(message_id)",

		// Participant indexes
		"CREATE INDEX IF NOT EXISTS idx_participants_chat_active ON participants(chat_jid, left_at)",

		// Contact group indexes
		"CREATE INDEX IF NOT EXISTS idx_contact_groups_name ON contact_groups(name)",
		"CREATE INDEX IF NOT EXISTS idx_contact_groups_system ON contact_groups(is_system)",

		// Contact backup indexes
		"CREATE INDEX IF NOT EXISTS idx_contact_backups_contact ON contact_backups(contact_id)",
		"CREATE INDEX IF NOT EXISTS idx_contact_backups_type ON contact_backups(backup_type)",
		"CREATE INDEX IF NOT EXISTS idx_contact_backups_created ON contact_backups(created_at DESC)",

		// Contact sync log indexes
		"CREATE INDEX IF NOT EXISTS idx_contact_sync_logs_type ON contact_sync_logs(sync_type)",
		"CREATE INDEX IF NOT EXISTS idx_contact_sync_logs_status ON contact_sync_logs(status)",
		"CREATE INDEX IF NOT EXISTS idx_contact_sync_logs_started ON contact_sync_logs(started_at DESC)",
	}

	for _, indexSQL := range indexes {
		if err := s.db.Exec(indexSQL).Error; err != nil {
			return fmt.Errorf("failed to create index: %s, error: %w", indexSQL, err)
		}
	}

	return nil
}

// Close closes the database connection
func (s *DatabaseService) Close() error {
	sqlDB, err := s.db.DB()
	if err != nil {
		return err
	}
	return sqlDB.Close()
}

// Health checks the database connection health
func (s *DatabaseService) Health() error {
	sqlDB, err := s.db.DB()
	if err != nil {
		return err
	}
	return sqlDB.Ping()
}

// Stats returns database statistics
func (s *DatabaseService) Stats() (map[string]interface{}, error) {
	sqlDB, err := s.db.DB()
	if err != nil {
		return nil, err
	}

	stats := sqlDB.Stats()

	// Get table counts
	var messageCount, chatCount, contactCount int64
	s.db.Model(&entities.Message{}).Count(&messageCount)
	s.db.Model(&entities.Chat{}).Count(&chatCount)
	s.db.Model(&entities.Contact{}).Count(&contactCount)

	return map[string]interface{}{
		"max_open_connections": stats.MaxOpenConnections,
		"open_connections":     stats.OpenConnections,
		"in_use":               stats.InUse,
		"idle":                 stats.Idle,
		"wait_count":           stats.WaitCount,
		"wait_duration":        stats.WaitDuration,
		"max_idle_closed":      stats.MaxIdleClosed,
		"max_idle_time_closed": stats.MaxIdleTimeClosed,
		"max_lifetime_closed":  stats.MaxLifetimeClosed,
		"message_count":        messageCount,
		"chat_count":           chatCount,
		"contact_count":        contactCount,
	}, nil
}

// Vacuum performs database maintenance
func (s *DatabaseService) Vacuum() error {
	return s.db.Exec("VACUUM").Error
}

// Backup creates a database backup (SQLite specific)
func (s *DatabaseService) Backup(backupPath string) error {
	if s.config.Type != "sqlite" {
		return fmt.Errorf("backup is only supported for SQLite databases")
	}

	backupSQL := fmt.Sprintf("VACUUM INTO '%s'", backupPath)
	return s.db.Exec(backupSQL).Error
}
