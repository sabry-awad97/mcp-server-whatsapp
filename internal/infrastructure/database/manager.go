package database

import (
	"context"
	"fmt"
	"time"

	"github.com/rs/zerolog"
	"gorm.io/gorm"

	"github.com/sabry-awad97/mcp-server-whatsapp/internal/domain/entities"
)

// DatabaseManager provides a unified interface for all database operations
type DatabaseManager struct {
	pool       *DatabasePool
	migrations *MigrationManager
	backup     *BackupManager
	optimizer  *QueryOptimizer
	logger     zerolog.Logger
	config     DatabaseConfig
}

// DatabaseConfig holds comprehensive database configuration
type DatabaseConfig struct {
	Pool     PoolConfig    `json:"pool"`
	Backup   BackupConfig  `json:"backup"`
	Features FeatureConfig `json:"features"`
}

// FeatureConfig holds feature-specific configuration
type FeatureConfig struct {
	EnableMigrations     bool          `json:"enable_migrations"`
	EnableBackups        bool          `json:"enable_backups"`
	EnableOptimization   bool          `json:"enable_optimization"`
	EnableMonitoring     bool          `json:"enable_monitoring"`
	AutoOptimizeInterval time.Duration `json:"auto_optimize_interval"`
}

// DefaultDatabaseConfig returns default database configuration
func DefaultDatabaseConfig() DatabaseConfig {
	return DatabaseConfig{
		Pool:   DefaultPoolConfig(),
		Backup: DefaultBackupConfig(),
		Features: FeatureConfig{
			EnableMigrations:     true,
			EnableBackups:        true,
			EnableOptimization:   true,
			EnableMonitoring:     true,
			AutoOptimizeInterval: 24 * time.Hour,
		},
	}
}

// NewDatabaseManager creates a new database manager with all features
func NewDatabaseManager(config DatabaseConfig, logger zerolog.Logger) (*DatabaseManager, error) {
	// Create database pool
	pool, err := NewDatabasePool(config.Pool, logger)
	if err != nil {
		return nil, fmt.Errorf("failed to create database pool: %w", err)
	}

	db := pool.GetDB()

	// Create managers
	migrations := NewMigrationManager(db)
	backup := NewBackupManager(db, config.Backup, logger)
	optimizer := NewQueryOptimizer(db, logger)

	manager := &DatabaseManager{
		pool:       pool,
		migrations: migrations,
		backup:     backup,
		optimizer:  optimizer,
		logger:     logger,
		config:     config,
	}

	// Initialize database
	if err := manager.Initialize(); err != nil {
		pool.Close()
		return nil, fmt.Errorf("failed to initialize database: %w", err)
	}

	return manager, nil
}

// Initialize initializes the database with migrations and optimizations
func (dm *DatabaseManager) Initialize() error {
	ctx := context.Background()

	dm.logger.Info().Msg("Initializing database manager")

	// Run migrations if enabled
	if dm.config.Features.EnableMigrations {
		dm.logger.Info().Msg("Running database migrations")
		if err := dm.migrations.Migrate(ctx); err != nil {
			return fmt.Errorf("migration failed: %w", err)
		}
	}

	// Ensure schema is up to date first
	if err := dm.EnsureSchema(ctx); err != nil {
		return fmt.Errorf("failed to ensure schema: %w", err)
	}

	// Create optimal indexes if optimization is enabled (after schema is ready)
	if dm.config.Features.EnableOptimization {
		dm.logger.Info().Msg("Creating optimal indexes")
		if err := dm.optimizer.CreateOptimalIndexes(ctx); err != nil {
			dm.logger.Warn().Err(err).Msg("Failed to create optimal indexes")
			// Don't fail initialization for index creation
		}
	}

	// Start scheduled backups if enabled
	if dm.config.Features.EnableBackups {
		dm.logger.Info().Msg("Starting scheduled backups")
		dm.backup.StartScheduledBackups()
	}

	// Start auto-optimization if enabled
	if dm.config.Features.EnableOptimization && dm.config.Features.AutoOptimizeInterval > 0 {
		go dm.startAutoOptimization()
	}

	dm.logger.Info().Msg("Database manager initialized successfully")
	return nil
}

// GetDB returns the GORM database instance
func (dm *DatabaseManager) GetDB() *gorm.DB {
	return dm.pool.GetDB()
}

// GetPool returns the database pool
func (dm *DatabaseManager) GetPool() *DatabasePool {
	return dm.pool
}

// GetMigrations returns the migration manager
func (dm *DatabaseManager) GetMigrations() *MigrationManager {
	return dm.migrations
}

// GetBackup returns the backup manager
func (dm *DatabaseManager) GetBackup() *BackupManager {
	return dm.backup
}

// GetOptimizer returns the query optimizer
func (dm *DatabaseManager) GetOptimizer() *QueryOptimizer {
	return dm.optimizer
}

// HealthCheck performs a comprehensive database health check
func (dm *DatabaseManager) HealthCheck(ctx context.Context) (*HealthCheckResult, error) {
	result := &HealthCheckResult{
		Timestamp: time.Now(),
		Checks:    make(map[string]CheckResult),
	}

	// Pool health check
	if err := dm.pool.HealthCheck(ctx); err != nil {
		result.Checks["pool"] = CheckResult{
			Status: "failed",
			Error:  err.Error(),
		}
		result.Overall = "failed"
	} else {
		result.Checks["pool"] = CheckResult{Status: "healthy"}
	}

	// Database connectivity check
	db := dm.pool.GetDB()
	var testResult int
	if err := db.WithContext(ctx).Raw("SELECT 1").Scan(&testResult).Error; err != nil {
		result.Checks["connectivity"] = CheckResult{
			Status: "failed",
			Error:  err.Error(),
		}
		result.Overall = "failed"
	} else {
		result.Checks["connectivity"] = CheckResult{Status: "healthy"}
	}

	// Migration status check
	if dm.config.Features.EnableMigrations {
		pending, err := dm.migrations.GetPendingMigrations()
		if err != nil {
			result.Checks["migrations"] = CheckResult{
				Status: "failed",
				Error:  err.Error(),
			}
		} else if len(pending) > 0 {
			result.Checks["migrations"] = CheckResult{
				Status:  "warning",
				Message: fmt.Sprintf("%d pending migrations", len(pending)),
			}
		} else {
			result.Checks["migrations"] = CheckResult{Status: "healthy"}
		}
	}

	// Backup status check
	if dm.config.Features.EnableBackups {
		backups, err := dm.backup.ListBackups()
		if err != nil {
			result.Checks["backups"] = CheckResult{
				Status: "failed",
				Error:  err.Error(),
			}
		} else if len(backups) == 0 {
			result.Checks["backups"] = CheckResult{
				Status:  "warning",
				Message: "No backups found",
			}
		} else {
			lastBackup := backups[0].CreatedAt
			if time.Since(lastBackup) > 48*time.Hour {
				result.Checks["backups"] = CheckResult{
					Status:  "warning",
					Message: "Last backup is older than 48 hours",
				}
			} else {
				result.Checks["backups"] = CheckResult{Status: "healthy"}
			}
		}
	}

	// Set overall status if not already failed
	if result.Overall == "" {
		hasWarnings := false
		for _, check := range result.Checks {
			if check.Status == "warning" {
				hasWarnings = true
				break
			}
		}
		if hasWarnings {
			result.Overall = "warning"
		} else {
			result.Overall = "healthy"
		}
	}

	return result, nil
}

// GetMetrics returns comprehensive database metrics
func (dm *DatabaseManager) GetMetrics(ctx context.Context) (*DatabaseMetrics, error) {
	metrics := &DatabaseMetrics{
		Timestamp: time.Now(),
	}

	// Pool metrics
	if poolMetrics := dm.pool.GetMetrics(); poolMetrics != nil {
		metrics.Pool = *poolMetrics
	}

	// Database statistics
	if stats, err := dm.optimizer.GetDatabaseStats(ctx); err == nil {
		metrics.Database = stats
	}

	// Backup statistics
	if dm.config.Features.EnableBackups {
		if backupStats, err := dm.backup.GetBackupStats(); err == nil {
			metrics.Backup = backupStats
		}
	}

	return metrics, nil
}

// Optimize runs comprehensive database optimization
func (dm *DatabaseManager) Optimize(ctx context.Context) error {
	dm.logger.Info().Msg("Starting comprehensive database optimization")

	// Run pool optimization
	if err := dm.pool.OptimizeDatabase(ctx); err != nil {
		return fmt.Errorf("pool optimization failed: %w", err)
	}

	// Run query optimization
	if err := dm.optimizer.OptimizeDatabase(ctx); err != nil {
		return fmt.Errorf("query optimization failed: %w", err)
	}

	dm.logger.Info().Msg("Database optimization completed")
	return nil
}

// CreateBackup creates a manual backup
func (dm *DatabaseManager) CreateBackup(ctx context.Context) (*BackupInfo, error) {
	if !dm.config.Features.EnableBackups {
		return nil, fmt.Errorf("backups are disabled")
	}
	return dm.backup.CreateBackup(ctx, "manual")
}

// Close closes the database manager and all its components
func (dm *DatabaseManager) Close() error {
	dm.logger.Info().Msg("Closing database manager")

	// Stop backup manager
	if dm.backup != nil {
		dm.backup.Stop()
	}

	// Close pool
	if dm.pool != nil {
		return dm.pool.Close()
	}

	return nil
}

// startAutoOptimization starts automatic database optimization
func (dm *DatabaseManager) startAutoOptimization() {
	ticker := time.NewTicker(dm.config.Features.AutoOptimizeInterval)
	defer ticker.Stop()

	for range ticker.C {
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Minute)
		if err := dm.Optimize(ctx); err != nil {
			dm.logger.Error().Err(err).Msg("Auto-optimization failed")
		}
		cancel()
	}
}

// HealthCheckResult holds the result of a health check
type HealthCheckResult struct {
	Timestamp time.Time              `json:"timestamp"`
	Overall   string                 `json:"overall"` // healthy, warning, failed
	Checks    map[string]CheckResult `json:"checks"`
}

// CheckResult holds the result of an individual check
type CheckResult struct {
	Status  string `json:"status"` // healthy, warning, failed
	Message string `json:"message,omitempty"`
	Error   string `json:"error,omitempty"`
}

// DatabaseMetrics holds comprehensive database metrics
type DatabaseMetrics struct {
	Timestamp time.Time              `json:"timestamp"`
	Pool      PoolMetrics            `json:"pool"`
	Database  map[string]interface{} `json:"database"`
	Backup    map[string]interface{} `json:"backup"`
}

// EnsureSchema ensures all required tables and indexes exist
func (dm *DatabaseManager) EnsureSchema(ctx context.Context) error {
	dm.logger.Info().Msg("Ensuring database schema is up to date")

	db := dm.GetDB()

	// Auto-migrate all entities
	entities := []interface{}{
		&entities.Contact{},
		&entities.Chat{},
		&entities.Message{},
		&entities.Participant{},
		&entities.Receipt{},
		&entities.Reaction{},
		&entities.ContactGroup{},
		&entities.ContactBackup{},
		&entities.ContactSyncLog{},
	}

	for _, entity := range entities {
		if err := db.WithContext(ctx).AutoMigrate(entity); err != nil {
			return fmt.Errorf("failed to migrate %T: %w", entity, err)
		}
	}

	// Create optimal indexes
	if dm.config.Features.EnableOptimization {
		if err := dm.optimizer.CreateOptimalIndexes(ctx); err != nil {
			dm.logger.Warn().Err(err).Msg("Failed to create optimal indexes during schema update")
		}
	}

	dm.logger.Info().Msg("Database schema is up to date")
	return nil
}
