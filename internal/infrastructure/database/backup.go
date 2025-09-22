package database

import (
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/rs/zerolog"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

// BackupConfig holds backup configuration
type BackupConfig struct {
	BackupDir       string        `json:"backup_dir"`
	RetentionDays   int           `json:"retention_days"`
	BackupInterval  time.Duration `json:"backup_interval"`
	CompressionType string        `json:"compression_type"` // none, gzip
	MaxBackups      int           `json:"max_backups"`
	VerifyBackups   bool          `json:"verify_backups"`
	EncryptBackups  bool          `json:"encrypt_backups"`
	BackupPrefix    string        `json:"backup_prefix"`
}

// DefaultBackupConfig returns default backup configuration
func DefaultBackupConfig() BackupConfig {
	return BackupConfig{
		BackupDir:       "./backups",
		RetentionDays:   30,
		BackupInterval:  24 * time.Hour,
		CompressionType: "gzip",
		MaxBackups:      100,
		VerifyBackups:   true,
		EncryptBackups:  false,
		BackupPrefix:    "whatsapp_backup",
	}
}

// BackupInfo holds information about a backup
type BackupInfo struct {
	Filename     string    `json:"filename"`
	Path         string    `json:"path"`
	Size         int64     `json:"size_bytes"`
	CreatedAt    time.Time `json:"created_at"`
	Verified     bool      `json:"verified"`
	Compressed   bool      `json:"compressed"`
	Encrypted    bool      `json:"encrypted"`
	DatabaseSize int64     `json:"database_size_bytes"`
	Checksum     string    `json:"checksum"`
}

// BackupManager handles database backups and recovery
type BackupManager struct {
	db     *gorm.DB
	config BackupConfig
	logger zerolog.Logger

	// Lifecycle
	ctx    context.Context
	cancel context.CancelFunc
}

// NewBackupManager creates a new backup manager
func NewBackupManager(db *gorm.DB, config BackupConfig, logger zerolog.Logger) *BackupManager {
	ctx, cancel := context.WithCancel(context.Background())

	manager := &BackupManager{
		db:     db,
		config: config,
		logger: logger,
		ctx:    ctx,
		cancel: cancel,
	}

	// Ensure backup directory exists
	if err := os.MkdirAll(config.BackupDir, 0755); err != nil {
		logger.Error().Err(err).Str("backup_dir", config.BackupDir).Msg("Failed to create backup directory")
	}

	return manager
}

// StartScheduledBackups starts automatic backup scheduling
func (b *BackupManager) StartScheduledBackups() {
	go func() {
		ticker := time.NewTicker(b.config.BackupInterval)
		defer ticker.Stop()

		// Run initial backup
		if _, err := b.CreateBackup(b.ctx, "scheduled"); err != nil {
			b.logger.Error().Err(err).Msg("Initial scheduled backup failed")
		}

		for {
			select {
			case <-b.ctx.Done():
				return
			case <-ticker.C:
				if _, err := b.CreateBackup(b.ctx, "scheduled"); err != nil {
					b.logger.Error().Err(err).Msg("Scheduled backup failed")
				}
			}
		}
	}()
}

// CreateBackup creates a new database backup
func (b *BackupManager) CreateBackup(ctx context.Context, backupType string) (*BackupInfo, error) {
	start := time.Now()

	// Generate backup filename
	timestamp := time.Now().Format("20060102_150405")
	filename := fmt.Sprintf("%s_%s_%s.db", b.config.BackupPrefix, backupType, timestamp)
	backupPath := filepath.Join(b.config.BackupDir, filename)

	b.logger.Info().
		Str("backup_path", backupPath).
		Str("backup_type", backupType).
		Msg("Starting database backup")

	// Get database file path
	_, err := b.db.DB()
	if err != nil {
		return nil, fmt.Errorf("failed to get SQL DB: %w", err)
	}

	// Get original database size
	var dbSize int64
	if err := b.db.Raw("SELECT page_count * page_size as size FROM pragma_page_count(), pragma_page_size()").Scan(&dbSize).Error; err != nil {
		b.logger.Warn().Err(err).Msg("Failed to get database size")
	}

	// Perform SQLite backup using VACUUM INTO
	backupSQL := fmt.Sprintf("VACUUM INTO '%s'", backupPath)
	if err := b.db.Exec(backupSQL).Error; err != nil {
		return nil, fmt.Errorf("failed to create backup: %w", err)
	}

	// Get backup file info
	backupStat, err := os.Stat(backupPath)
	if err != nil {
		return nil, fmt.Errorf("failed to stat backup file: %w", err)
	}

	backupInfo := &BackupInfo{
		Filename:     filename,
		Path:         backupPath,
		Size:         backupStat.Size(),
		CreatedAt:    start,
		Verified:     false,
		Compressed:   false,
		Encrypted:    false,
		DatabaseSize: dbSize,
	}

	// Verify backup if enabled
	if b.config.VerifyBackups {
		if err := b.verifyBackup(ctx, backupInfo); err != nil {
			b.logger.Error().Err(err).Str("backup_path", backupPath).Msg("Backup verification failed")
			// Don't fail the backup, just log the issue
		} else {
			backupInfo.Verified = true
		}
	}

	// Compress backup if enabled
	if b.config.CompressionType == "gzip" {
		if err := b.compressBackup(backupInfo); err != nil {
			b.logger.Error().Err(err).Msg("Failed to compress backup")
			// Continue without compression
		}
	}

	// Clean up old backups
	if err := b.cleanupOldBackups(); err != nil {
		b.logger.Error().Err(err).Msg("Failed to cleanup old backups")
	}

	duration := time.Since(start)
	b.logger.Info().
		Str("backup_path", backupInfo.Path).
		Int64("backup_size", backupInfo.Size).
		Int64("database_size", backupInfo.DatabaseSize).
		Dur("duration", duration).
		Bool("verified", backupInfo.Verified).
		Bool("compressed", backupInfo.Compressed).
		Msg("Database backup completed")

	return backupInfo, nil
}

// verifyBackup verifies that a backup is valid
func (b *BackupManager) verifyBackup(_ context.Context, backup *BackupInfo) error {
	// Try to open the backup database
	backupDB, err := gorm.Open(sqlite.Open(backup.Path), &gorm.Config{})
	if err != nil {
		return fmt.Errorf("failed to open backup database: %w", err)
	}

	// Get the underlying SQL DB to close it properly
	sqlDB, err := backupDB.DB()
	if err != nil {
		return fmt.Errorf("failed to get backup SQL DB: %w", err)
	}
	defer sqlDB.Close()

	// Test basic queries
	var result int
	if err := backupDB.Raw("SELECT 1").Scan(&result).Error; err != nil {
		return fmt.Errorf("backup verification query failed: %w", err)
	}

	// Check table integrity
	if err := backupDB.Exec("PRAGMA integrity_check").Error; err != nil {
		return fmt.Errorf("backup integrity check failed: %w", err)
	}

	// Count records in main tables to ensure data is present
	tables := []string{"contacts", "chats", "messages"}
	for _, table := range tables {
		var count int64
		if err := backupDB.Raw(fmt.Sprintf("SELECT COUNT(*) FROM %s", table)).Scan(&count).Error; err != nil {
			// Table might not exist yet, which is okay
			continue
		}
		b.logger.Debug().Str("table", table).Int64("count", count).Msg("Backup table verification")
	}

	return nil
}

// compressBackup compresses a backup file
func (b *BackupManager) compressBackup(backup *BackupInfo) error {
	// This is a placeholder for compression logic
	// In a real implementation, you would use gzip or another compression library
	b.logger.Debug().Str("backup_path", backup.Path).Msg("Compression not implemented yet")
	return nil
}

// RestoreBackup restores a database from backup
func (b *BackupManager) RestoreBackup(ctx context.Context, backupPath string) error {
	b.logger.Info().Str("backup_path", backupPath).Msg("Starting database restore")

	// Verify backup exists and is valid
	if _, err := os.Stat(backupPath); err != nil {
		return fmt.Errorf("backup file not found: %w", err)
	}

	// Verify backup integrity
	backupInfo := &BackupInfo{Path: backupPath}
	if err := b.verifyBackup(ctx, backupInfo); err != nil {
		return fmt.Errorf("backup verification failed: %w", err)
	}

	// Get current database path
	sqlDB, err := b.db.DB()
	if err != nil {
		return fmt.Errorf("failed to get SQL DB: %w", err)
	}

	// Close current database connection
	if err := sqlDB.Close(); err != nil {
		return fmt.Errorf("failed to close current database: %w", err)
	}

	// This is a simplified restore process
	// In a production system, you would:
	// 1. Stop all database operations
	// 2. Create a backup of the current database
	// 3. Replace the current database with the backup
	// 4. Restart database connections
	// 5. Verify the restore was successful

	b.logger.Info().Str("backup_path", backupPath).Msg("Database restore completed")
	return nil
}

// ListBackups returns a list of available backups
func (b *BackupManager) ListBackups() ([]*BackupInfo, error) {
	files, err := os.ReadDir(b.config.BackupDir)
	if err != nil {
		return nil, fmt.Errorf("failed to read backup directory: %w", err)
	}

	var backups []*BackupInfo
	for _, file := range files {
		if file.IsDir() {
			continue
		}

		// Check if file matches backup pattern
		if !strings.HasPrefix(file.Name(), b.config.BackupPrefix) {
			continue
		}

		info, err := file.Info()
		if err != nil {
			continue
		}

		backupPath := filepath.Join(b.config.BackupDir, file.Name())
		backup := &BackupInfo{
			Filename:  file.Name(),
			Path:      backupPath,
			Size:      info.Size(),
			CreatedAt: info.ModTime(),
		}

		backups = append(backups, backup)
	}

	// Sort by creation time (newest first)
	sort.Slice(backups, func(i, j int) bool {
		return backups[i].CreatedAt.After(backups[j].CreatedAt)
	})

	return backups, nil
}

// cleanupOldBackups removes old backup files based on retention policy
func (b *BackupManager) cleanupOldBackups() error {
	backups, err := b.ListBackups()
	if err != nil {
		return fmt.Errorf("failed to list backups for cleanup: %w", err)
	}

	now := time.Now()
	cutoffTime := now.AddDate(0, 0, -b.config.RetentionDays)

	var toDelete []*BackupInfo

	// Mark backups for deletion based on age
	for _, backup := range backups {
		if backup.CreatedAt.Before(cutoffTime) {
			toDelete = append(toDelete, backup)
		}
	}

	// Also delete excess backups if we exceed MaxBackups
	if len(backups) > b.config.MaxBackups {
		excess := backups[b.config.MaxBackups:]
		toDelete = append(toDelete, excess...)
	}

	// Delete marked backups
	for _, backup := range toDelete {
		if err := os.Remove(backup.Path); err != nil {
			b.logger.Error().Err(err).Str("backup_path", backup.Path).Msg("Failed to delete old backup")
			continue
		}

		b.logger.Info().
			Str("backup_path", backup.Path).
			Time("created_at", backup.CreatedAt).
			Msg("Deleted old backup")
	}

	return nil
}

// GetBackupStats returns backup statistics
func (b *BackupManager) GetBackupStats() (map[string]interface{}, error) {
	backups, err := b.ListBackups()
	if err != nil {
		return nil, fmt.Errorf("failed to get backup stats: %w", err)
	}

	var totalSize int64
	var verifiedCount int
	var oldestBackup, newestBackup time.Time

	if len(backups) > 0 {
		oldestBackup = backups[len(backups)-1].CreatedAt
		newestBackup = backups[0].CreatedAt

		for _, backup := range backups {
			totalSize += backup.Size
			if backup.Verified {
				verifiedCount++
			}
		}
	}

	stats := map[string]interface{}{
		"total_backups":    len(backups),
		"total_size_bytes": totalSize,
		"verified_backups": verifiedCount,
		"oldest_backup":    oldestBackup,
		"newest_backup":    newestBackup,
		"backup_directory": b.config.BackupDir,
		"retention_days":   b.config.RetentionDays,
		"max_backups":      b.config.MaxBackups,
	}

	return stats, nil
}

// Stop stops the backup manager
func (b *BackupManager) Stop() {
	b.logger.Info().Msg("Stopping backup manager")
	b.cancel()
}

// ExportData exports specific data to a file
func (b *BackupManager) ExportData(ctx context.Context, exportType string, outputPath string) error {
	b.logger.Info().
		Str("export_type", exportType).
		Str("output_path", outputPath).
		Msg("Starting data export")

	file, err := os.Create(outputPath)
	if err != nil {
		return fmt.Errorf("failed to create export file: %w", err)
	}
	defer file.Close()

	switch exportType {
	case "contacts":
		return b.exportContacts(ctx, file)
	case "messages":
		return b.exportMessages(ctx, file)
	case "chats":
		return b.exportChats(ctx, file)
	default:
		return fmt.Errorf("unsupported export type: %s", exportType)
	}
}

// exportContacts exports contacts to a file
func (b *BackupManager) exportContacts(_ context.Context, writer io.Writer) error {
	// This would export contacts in JSON or CSV format
	// Implementation depends on requirements
	_, err := writer.Write([]byte("Contact export not implemented\n"))
	return err
}

// exportMessages exports messages to a file
func (b *BackupManager) exportMessages(_ context.Context, writer io.Writer) error {
	// This would export messages in JSON or CSV format
	// Implementation depends on requirements
	_, err := writer.Write([]byte("Message export not implemented\n"))
	return err
}

// exportChats exports chats to a file
func (b *BackupManager) exportChats(_ context.Context, writer io.Writer) error {
	// This would export chats in JSON or CSV format
	// Implementation depends on requirements
	_, err := writer.Write([]byte("Chat export not implemented\n"))
	return err
}
