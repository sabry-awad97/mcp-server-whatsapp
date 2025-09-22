package database

import (
	"context"
	"fmt"
	"sort"
	"time"

	"gorm.io/gorm"

	"github.com/sabry-awad97/mcp-server-whatsapp/internal/domain/entities"
)

// Migration represents a database migration
type Migration struct {
	ID           uint       `gorm:"primaryKey" json:"id"`
	Version      string     `gorm:"uniqueIndex;not null" json:"version"`
	Name         string     `gorm:"not null" json:"name"`
	Description  string     `gorm:"type:text" json:"description"`
	Applied      bool       `gorm:"default:false" json:"applied"`
	AppliedAt    *time.Time `json:"applied_at,omitempty"`
	RolledBack   bool       `gorm:"default:false" json:"rolled_back"`
	RolledBackAt *time.Time `json:"rolled_back_at,omitempty"`
	Checksum     string     `gorm:"not null" json:"checksum"`
	CreatedAt    time.Time  `json:"created_at"`
	UpdatedAt    time.Time  `json:"updated_at"`
}

// TableName returns the table name for migrations
func (Migration) TableName() string {
	return "schema_migrations"
}

// MigrationFunc represents a migration function
type MigrationFunc func(tx *gorm.DB) error

// MigrationDefinition defines a migration with up and down functions
type MigrationDefinition struct {
	Version     string
	Name        string
	Description string
	Up          MigrationFunc
	Down        MigrationFunc
}

// MigrationManager handles database migrations
type MigrationManager struct {
	db         *gorm.DB
	migrations []MigrationDefinition
}

// NewMigrationManager creates a new migration manager
func NewMigrationManager(db *gorm.DB) *MigrationManager {
	manager := &MigrationManager{
		db:         db,
		migrations: make([]MigrationDefinition, 0),
	}

	// Register all migrations
	manager.registerMigrations()

	return manager
}

// registerMigrations registers all available migrations
func (m *MigrationManager) registerMigrations() {
	// Migration 001: Initial schema
	m.AddMigration(MigrationDefinition{
		Version:     "001",
		Name:        "initial_schema",
		Description: "Create initial database schema with all tables",
		Up:          m.migration001Up,
		Down:        m.migration001Down,
	})

	// Migration 002: Add indexes
	m.AddMigration(MigrationDefinition{
		Version:     "002",
		Name:        "add_performance_indexes",
		Description: "Add performance indexes for better query performance",
		Up:          m.migration002Up,
		Down:        m.migration002Down,
	})

	// Migration 003: Add contact sync fields
	m.AddMigration(MigrationDefinition{
		Version:     "003",
		Name:        "contact_sync_enhancements",
		Description: "Add contact synchronization and grouping fields",
		Up:          m.migration003Up,
		Down:        m.migration003Down,
	})

	// Migration 004: Add backup and monitoring tables
	m.AddMigration(MigrationDefinition{
		Version:     "004",
		Name:        "backup_monitoring_tables",
		Description: "Add contact backup and sync monitoring tables",
		Up:          m.migration004Up,
		Down:        m.migration004Down,
	})
}

// AddMigration adds a migration to the manager
func (m *MigrationManager) AddMigration(migration MigrationDefinition) {
	m.migrations = append(m.migrations, migration)
}

// InitializeMigrationTable creates the migration tracking table
func (m *MigrationManager) InitializeMigrationTable() error {
	return m.db.AutoMigrate(&Migration{})
}

// GetPendingMigrations returns migrations that haven't been applied
func (m *MigrationManager) GetPendingMigrations() ([]MigrationDefinition, error) {
	// Get applied migrations
	var appliedMigrations []Migration
	if err := m.db.Where("applied = ?", true).Find(&appliedMigrations).Error; err != nil {
		return nil, fmt.Errorf("failed to get applied migrations: %w", err)
	}

	// Create map of applied versions
	appliedVersions := make(map[string]bool)
	for _, migration := range appliedMigrations {
		appliedVersions[migration.Version] = true
	}

	// Find pending migrations
	var pending []MigrationDefinition
	for _, migration := range m.migrations {
		if !appliedVersions[migration.Version] {
			pending = append(pending, migration)
		}
	}

	// Sort by version
	sort.Slice(pending, func(i, j int) bool {
		return pending[i].Version < pending[j].Version
	})

	return pending, nil
}

// Migrate runs all pending migrations
func (m *MigrationManager) Migrate(ctx context.Context) error {
	// Initialize migration table
	if err := m.InitializeMigrationTable(); err != nil {
		return fmt.Errorf("failed to initialize migration table: %w", err)
	}

	// Get pending migrations
	pending, err := m.GetPendingMigrations()
	if err != nil {
		return fmt.Errorf("failed to get pending migrations: %w", err)
	}

	if len(pending) == 0 {
		return nil // No migrations to run
	}

	// Run each migration in a transaction
	for _, migration := range pending {
		if err := m.runMigration(ctx, migration); err != nil {
			return fmt.Errorf("failed to run migration %s: %w", migration.Version, err)
		}
	}

	return nil
}

// runMigration runs a single migration
func (m *MigrationManager) runMigration(ctx context.Context, migration MigrationDefinition) error {
	return m.db.Transaction(func(tx *gorm.DB) error {
		// Check if migration is already applied
		var existing Migration
		if err := tx.Where("version = ?", migration.Version).First(&existing).Error; err == nil {
			if existing.Applied {
				return nil // Already applied
			}
		}

		// Run the migration
		if err := migration.Up(tx); err != nil {
			return fmt.Errorf("migration up function failed: %w", err)
		}

		// Record the migration
		now := time.Now()
		migrationRecord := Migration{
			Version:     migration.Version,
			Name:        migration.Name,
			Description: migration.Description,
			Applied:     true,
			AppliedAt:   &now,
			Checksum:    m.calculateChecksum(migration),
		}

		if err := tx.Create(&migrationRecord).Error; err != nil {
			return fmt.Errorf("failed to record migration: %w", err)
		}

		return nil
	})
}

// Rollback rolls back the last applied migration
func (m *MigrationManager) Rollback(ctx context.Context) error {
	// Get the last applied migration
	var lastMigration Migration
	if err := m.db.Where("applied = ?", true).Order("applied_at DESC").First(&lastMigration).Error; err != nil {
		return fmt.Errorf("no migrations to rollback: %w", err)
	}

	// Find the migration definition
	var migrationDef *MigrationDefinition
	for _, migration := range m.migrations {
		if migration.Version == lastMigration.Version {
			migrationDef = &migration
			break
		}
	}

	if migrationDef == nil {
		return fmt.Errorf("migration definition not found for version %s", lastMigration.Version)
	}

	// Run rollback in transaction
	return m.db.Transaction(func(tx *gorm.DB) error {
		// Run the down migration
		if err := migrationDef.Down(tx); err != nil {
			return fmt.Errorf("migration down function failed: %w", err)
		}

		// Update the migration record
		now := time.Now()
		if err := tx.Model(&lastMigration).Updates(Migration{
			Applied:      false,
			RolledBack:   true,
			RolledBackAt: &now,
		}).Error; err != nil {
			return fmt.Errorf("failed to update migration record: %w", err)
		}

		return nil
	})
}

// GetMigrationStatus returns the status of all migrations
func (m *MigrationManager) GetMigrationStatus() ([]Migration, error) {
	var migrations []Migration
	if err := m.db.Order("version ASC").Find(&migrations).Error; err != nil {
		return nil, fmt.Errorf("failed to get migration status: %w", err)
	}
	return migrations, nil
}

// calculateChecksum calculates a checksum for a migration
func (m *MigrationManager) calculateChecksum(migration MigrationDefinition) string {
	// Simple checksum based on version and name
	// In a real implementation, you might want to hash the actual migration code
	return fmt.Sprintf("%s_%s", migration.Version, migration.Name)
}

// Migration implementations

// migration001Up creates the initial schema
func (m *MigrationManager) migration001Up(tx *gorm.DB) error {
	// Create all tables
	return tx.AutoMigrate(
		&entities.Contact{},
		&entities.Chat{},
		&entities.Message{},
		&entities.Participant{},
		&entities.Receipt{},
		&entities.Reaction{},
	)
}

// migration001Down drops the initial schema
func (m *MigrationManager) migration001Down(tx *gorm.DB) error {
	// Drop tables in reverse order
	tables := []string{
		"reactions",
		"receipts",
		"participants",
		"messages",
		"chats",
		"contacts",
	}

	for _, table := range tables {
		if err := tx.Migrator().DropTable(table); err != nil {
			return err
		}
	}

	return nil
}

// migration002Up adds performance indexes
func (m *MigrationManager) migration002Up(tx *gorm.DB) error {
	indexes := []string{
		"CREATE INDEX IF NOT EXISTS idx_messages_chat_timestamp ON messages(chat_id, timestamp DESC)",
		"CREATE INDEX IF NOT EXISTS idx_messages_from_timestamp ON messages(from_jid, timestamp DESC)",
		"CREATE INDEX IF NOT EXISTS idx_messages_type_timestamp ON messages(type, timestamp DESC)",
		"CREATE INDEX IF NOT EXISTS idx_messages_status_timestamp ON messages(status, timestamp DESC)",
		"CREATE INDEX IF NOT EXISTS idx_messages_direction_timestamp ON messages(direction, timestamp DESC)",
		"CREATE INDEX IF NOT EXISTS idx_chats_type_activity ON chats(type, last_activity DESC)",
		"CREATE INDEX IF NOT EXISTS idx_chats_activity ON chats(last_activity DESC)",
		"CREATE INDEX IF NOT EXISTS idx_contacts_name ON contacts(name)",
		"CREATE INDEX IF NOT EXISTS idx_contacts_phone ON contacts(phone_number)",
		"CREATE INDEX IF NOT EXISTS idx_receipts_message_type ON receipts(message_id, type)",
		"CREATE INDEX IF NOT EXISTS idx_receipts_timestamp ON receipts(timestamp DESC)",
		"CREATE INDEX IF NOT EXISTS idx_reactions_message ON reactions(message_id)",
		"CREATE INDEX IF NOT EXISTS idx_participants_chat_active ON participants(chat_jid, left_at)",
	}

	for _, indexSQL := range indexes {
		if err := tx.Exec(indexSQL).Error; err != nil {
			return fmt.Errorf("failed to create index: %s, error: %w", indexSQL, err)
		}
	}

	return nil
}

// migration002Down drops performance indexes
func (m *MigrationManager) migration002Down(tx *gorm.DB) error {
	indexes := []string{
		"DROP INDEX IF EXISTS idx_messages_chat_timestamp",
		"DROP INDEX IF EXISTS idx_messages_from_timestamp",
		"DROP INDEX IF EXISTS idx_messages_type_timestamp",
		"DROP INDEX IF EXISTS idx_messages_status_timestamp",
		"DROP INDEX IF EXISTS idx_messages_direction_timestamp",
		"DROP INDEX IF EXISTS idx_chats_type_activity",
		"DROP INDEX IF EXISTS idx_chats_activity",
		"DROP INDEX IF EXISTS idx_contacts_name",
		"DROP INDEX IF EXISTS idx_contacts_phone",
		"DROP INDEX IF EXISTS idx_receipts_message_type",
		"DROP INDEX IF EXISTS idx_receipts_timestamp",
		"DROP INDEX IF EXISTS idx_reactions_message",
		"DROP INDEX IF EXISTS idx_participants_chat_active",
	}

	for _, indexSQL := range indexes {
		if err := tx.Exec(indexSQL).Error; err != nil {
			return fmt.Errorf("failed to drop index: %s, error: %w", indexSQL, err)
		}
	}

	return nil
}

// migration003Up adds contact sync enhancements
func (m *MigrationManager) migration003Up(tx *gorm.DB) error {
	// Add new columns to contacts table
	alterStatements := []string{
		"ALTER TABLE contacts ADD COLUMN IF NOT EXISTS last_sync_at TIMESTAMP",
		"ALTER TABLE contacts ADD COLUMN IF NOT EXISTS sync_status VARCHAR(20) DEFAULT 'pending'",
		"ALTER TABLE contacts ADD COLUMN IF NOT EXISTS contact_hash VARCHAR(32)",
		"ALTER TABLE contacts ADD COLUMN IF NOT EXISTS tags TEXT",
		"ALTER TABLE contacts ADD COLUMN IF NOT EXISTS notes TEXT",
		"ALTER TABLE contacts ADD COLUMN IF NOT EXISTS is_favorite BOOLEAN DEFAULT FALSE",
		"ALTER TABLE contacts ADD COLUMN IF NOT EXISTS custom_name VARCHAR(255)",
		"ALTER TABLE contacts ADD COLUMN IF NOT EXISTS group_id INTEGER",
	}

	for _, stmt := range alterStatements {
		if err := tx.Exec(stmt).Error; err != nil {
			return fmt.Errorf("failed to execute: %s, error: %w", stmt, err)
		}
	}

	// Add indexes for new columns
	indexes := []string{
		"CREATE INDEX IF NOT EXISTS idx_contacts_sync_status ON contacts(sync_status)",
		"CREATE INDEX IF NOT EXISTS idx_contacts_last_sync ON contacts(last_sync_at)",
		"CREATE INDEX IF NOT EXISTS idx_contacts_hash ON contacts(contact_hash)",
		"CREATE INDEX IF NOT EXISTS idx_contacts_group ON contacts(group_id)",
		"CREATE INDEX IF NOT EXISTS idx_contacts_favorite ON contacts(is_favorite)",
	}

	for _, indexSQL := range indexes {
		if err := tx.Exec(indexSQL).Error; err != nil {
			return fmt.Errorf("failed to create index: %s, error: %w", indexSQL, err)
		}
	}

	return nil
}

// migration003Down removes contact sync enhancements
func (m *MigrationManager) migration003Down(tx *gorm.DB) error {
	// Drop indexes
	indexes := []string{
		"DROP INDEX IF EXISTS idx_contacts_sync_status",
		"DROP INDEX IF EXISTS idx_contacts_last_sync",
		"DROP INDEX IF EXISTS idx_contacts_hash",
		"DROP INDEX IF EXISTS idx_contacts_group",
		"DROP INDEX IF EXISTS idx_contacts_favorite",
	}

	for _, indexSQL := range indexes {
		if err := tx.Exec(indexSQL).Error; err != nil {
			return fmt.Errorf("failed to drop index: %s, error: %w", indexSQL, err)
		}
	}

	// Drop columns
	columns := []string{
		"ALTER TABLE contacts DROP COLUMN IF EXISTS last_sync_at",
		"ALTER TABLE contacts DROP COLUMN IF EXISTS sync_status",
		"ALTER TABLE contacts DROP COLUMN IF EXISTS contact_hash",
		"ALTER TABLE contacts DROP COLUMN IF EXISTS tags",
		"ALTER TABLE contacts DROP COLUMN IF EXISTS notes",
		"ALTER TABLE contacts DROP COLUMN IF EXISTS is_favorite",
		"ALTER TABLE contacts DROP COLUMN IF EXISTS custom_name",
		"ALTER TABLE contacts DROP COLUMN IF EXISTS group_id",
	}

	for _, stmt := range columns {
		if err := tx.Exec(stmt).Error; err != nil {
			return fmt.Errorf("failed to execute: %s, error: %w", stmt, err)
		}
	}

	return nil
}

// migration004Up creates backup and monitoring tables
func (m *MigrationManager) migration004Up(tx *gorm.DB) error {
	return tx.AutoMigrate(
		&entities.ContactGroup{},
		&entities.ContactBackup{},
		&entities.ContactSyncLog{},
	)
}

// migration004Down drops backup and monitoring tables
func (m *MigrationManager) migration004Down(tx *gorm.DB) error {
	tables := []string{
		"contact_sync_logs",
		"contact_backups",
		"contact_groups",
	}

	for _, table := range tables {
		if err := tx.Migrator().DropTable(table); err != nil {
			return err
		}
	}

	return nil
}
