package database

import (
	"context"
	"database/sql"
	"fmt"
	"sync"
	"time"

	"github.com/rs/zerolog"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// PoolConfig holds database connection pool configuration
type PoolConfig struct {
	// Connection settings
	DatabasePath    string        `json:"database_path"`
	MaxOpenConns    int           `json:"max_open_conns"`     // Maximum number of open connections
	MaxIdleConns    int           `json:"max_idle_conns"`     // Maximum number of idle connections
	ConnMaxLifetime time.Duration `json:"conn_max_lifetime"`  // Maximum lifetime of connections
	ConnMaxIdleTime time.Duration `json:"conn_max_idle_time"` // Maximum idle time for connections

	// Performance settings
	EnableWAL       bool          `json:"enable_wal"`       // Enable WAL mode for better concurrency
	CacheSize       int           `json:"cache_size"`       // SQLite cache size in KB
	BusyTimeout     time.Duration `json:"busy_timeout"`     // Busy timeout for locked database
	SynchronousMode string        `json:"synchronous_mode"` // FULL, NORMAL, OFF
	JournalMode     string        `json:"journal_mode"`     // WAL, DELETE, TRUNCATE, PERSIST, MEMORY, OFF

	// Monitoring settings
	EnableMetrics      bool          `json:"enable_metrics"`
	MetricsInterval    time.Duration `json:"metrics_interval"`
	SlowQueryThreshold time.Duration `json:"slow_query_threshold"`
}

// DefaultPoolConfig returns default pool configuration
func DefaultPoolConfig() PoolConfig {
	return PoolConfig{
		DatabasePath:       "whatsapp.db",
		MaxOpenConns:       25,
		MaxIdleConns:       5,
		ConnMaxLifetime:    30 * time.Minute,
		ConnMaxIdleTime:    5 * time.Minute,
		EnableWAL:          true,
		CacheSize:          64000, // 64MB cache
		BusyTimeout:        30 * time.Second,
		SynchronousMode:    "NORMAL",
		JournalMode:        "WAL",
		EnableMetrics:      true,
		MetricsInterval:    30 * time.Second,
		SlowQueryThreshold: 100 * time.Millisecond,
	}
}

// PoolMetrics holds database pool metrics
type PoolMetrics struct {
	// Connection metrics
	OpenConnections   int           `json:"open_connections"`
	InUseConnections  int           `json:"in_use_connections"`
	IdleConnections   int           `json:"idle_connections"`
	WaitCount         int64         `json:"wait_count"`
	WaitDuration      time.Duration `json:"wait_duration"`
	MaxIdleClosed     int64         `json:"max_idle_closed"`
	MaxLifetimeClosed int64         `json:"max_lifetime_closed"`

	// Query metrics
	TotalQueries     int64         `json:"total_queries"`
	SlowQueries      int64         `json:"slow_queries"`
	FailedQueries    int64         `json:"failed_queries"`
	AverageQueryTime time.Duration `json:"average_query_time"`

	// Database metrics
	DatabaseSize  int64 `json:"database_size_bytes"`
	WALSize       int64 `json:"wal_size_bytes"`
	PageCount     int64 `json:"page_count"`
	PageSize      int64 `json:"page_size"`
	FreelistCount int64 `json:"freelist_count"`

	// Timestamp
	CollectedAt time.Time `json:"collected_at"`
}

// DatabasePool manages database connections with monitoring
type DatabasePool struct {
	db      *gorm.DB
	sqlDB   *sql.DB
	config  PoolConfig
	logger  zerolog.Logger
	metrics *PoolMetrics
	mutex   sync.RWMutex

	// Monitoring
	queryCount       int64
	slowQueryCount   int64
	failedQueryCount int64
	totalQueryTime   time.Duration

	// Lifecycle
	ctx    context.Context
	cancel context.CancelFunc
	wg     sync.WaitGroup
}

// NewDatabasePool creates a new database pool with monitoring
func NewDatabasePool(config PoolConfig, logger zerolog.Logger) (*DatabasePool, error) {
	ctx, cancel := context.WithCancel(context.Background())

	pool := &DatabasePool{
		config:  config,
		logger:  logger,
		metrics: &PoolMetrics{},
		ctx:     ctx,
		cancel:  cancel,
	}

	if err := pool.initialize(); err != nil {
		cancel()
		return nil, fmt.Errorf("failed to initialize database pool: %w", err)
	}

	// Start monitoring if enabled
	if config.EnableMetrics {
		pool.startMonitoring()
	}

	return pool, nil
}

// initialize sets up the database connection and pool
func (p *DatabasePool) initialize() error {
	// Build DSN with optimizations
	dsn := p.buildDSN()

	// Create GORM logger that integrates with our monitoring
	gormLogger := logger.New(
		&gormLogWriter{pool: p},
		logger.Config{
			SlowThreshold:             p.config.SlowQueryThreshold,
			LogLevel:                  logger.Warn,
			IgnoreRecordNotFoundError: true,
			Colorful:                  false,
		},
	)

	// Open database connection
	db, err := gorm.Open(sqlite.Open(dsn), &gorm.Config{
		Logger: gormLogger,
		NowFunc: func() time.Time {
			return time.Now().UTC()
		},
	})
	if err != nil {
		return fmt.Errorf("failed to open database: %w", err)
	}

	// Get underlying SQL DB
	sqlDB, err := db.DB()
	if err != nil {
		return fmt.Errorf("failed to get SQL DB: %w", err)
	}

	// Configure connection pool
	sqlDB.SetMaxOpenConns(p.config.MaxOpenConns)
	sqlDB.SetMaxIdleConns(p.config.MaxIdleConns)
	sqlDB.SetConnMaxLifetime(p.config.ConnMaxLifetime)
	sqlDB.SetConnMaxIdleTime(p.config.ConnMaxIdleTime)

	// Test connection
	if err := sqlDB.Ping(); err != nil {
		return fmt.Errorf("failed to ping database: %w", err)
	}

	p.db = db
	p.sqlDB = sqlDB

	p.logger.Info().
		Str("database_path", p.config.DatabasePath).
		Int("max_open_conns", p.config.MaxOpenConns).
		Int("max_idle_conns", p.config.MaxIdleConns).
		Dur("conn_max_lifetime", p.config.ConnMaxLifetime).
		Msg("Database pool initialized")

	return nil
}

// buildDSN builds the SQLite DSN with performance optimizations
func (p *DatabasePool) buildDSN() string {
	dsn := p.config.DatabasePath + "?"

	params := []string{
		"_foreign_keys=on",
		fmt.Sprintf("_cache_size=-%d", p.config.CacheSize), // Negative value means KB
		fmt.Sprintf("_busy_timeout=%d", int(p.config.BusyTimeout.Milliseconds())),
		fmt.Sprintf("_synchronous=%s", p.config.SynchronousMode),
		fmt.Sprintf("_journal_mode=%s", p.config.JournalMode),
	}

	if p.config.EnableWAL {
		params = append(params, "_journal_mode=WAL")
	}

	for i, param := range params {
		if i > 0 {
			dsn += "&"
		}
		dsn += param
	}

	return dsn
}

// GetDB returns the GORM database instance
func (p *DatabasePool) GetDB() *gorm.DB {
	return p.db
}

// GetSQLDB returns the underlying SQL database instance
func (p *DatabasePool) GetSQLDB() *sql.DB {
	return p.sqlDB
}

// GetMetrics returns current pool metrics
func (p *DatabasePool) GetMetrics() *PoolMetrics {
	p.mutex.RLock()
	defer p.mutex.RUnlock()

	// Create a copy to avoid race conditions
	metrics := *p.metrics
	return &metrics
}

// Close closes the database pool and stops monitoring
func (p *DatabasePool) Close() error {
	p.logger.Info().Msg("Closing database pool")

	// Cancel monitoring
	p.cancel()
	p.wg.Wait()

	// Close database
	if p.sqlDB != nil {
		return p.sqlDB.Close()
	}

	return nil
}

// startMonitoring starts the metrics collection goroutine
func (p *DatabasePool) startMonitoring() {
	p.wg.Add(1)
	go func() {
		defer p.wg.Done()

		ticker := time.NewTicker(p.config.MetricsInterval)
		defer ticker.Stop()

		for {
			select {
			case <-p.ctx.Done():
				return
			case <-ticker.C:
				p.collectMetrics()
			}
		}
	}()
}

// collectMetrics collects current database metrics
func (p *DatabasePool) collectMetrics() {
	p.mutex.Lock()
	defer p.mutex.Unlock()

	// Get connection pool stats
	stats := p.sqlDB.Stats()

	// Update connection metrics
	p.metrics.OpenConnections = stats.OpenConnections
	p.metrics.InUseConnections = stats.InUse
	p.metrics.IdleConnections = stats.Idle
	p.metrics.WaitCount = stats.WaitCount
	p.metrics.WaitDuration = stats.WaitDuration
	p.metrics.MaxIdleClosed = stats.MaxIdleClosed
	p.metrics.MaxLifetimeClosed = stats.MaxLifetimeClosed

	// Update query metrics
	p.metrics.TotalQueries = p.queryCount
	p.metrics.SlowQueries = p.slowQueryCount
	p.metrics.FailedQueries = p.failedQueryCount
	if p.queryCount > 0 {
		p.metrics.AverageQueryTime = p.totalQueryTime / time.Duration(p.queryCount)
	}

	// Get database size information
	p.collectDatabaseStats()

	p.metrics.CollectedAt = time.Now()

	// Log metrics if they indicate issues
	if p.metrics.SlowQueries > 0 || p.metrics.FailedQueries > 0 {
		p.logger.Warn().
			Int64("slow_queries", p.metrics.SlowQueries).
			Int64("failed_queries", p.metrics.FailedQueries).
			Dur("avg_query_time", p.metrics.AverageQueryTime).
			Msg("Database performance issues detected")
	}
}

// collectDatabaseStats collects database-specific statistics
func (p *DatabasePool) collectDatabaseStats() {
	// Get database size
	var dbSize int64
	p.db.Raw("SELECT page_count * page_size as size FROM pragma_page_count(), pragma_page_size()").Scan(&dbSize)
	p.metrics.DatabaseSize = dbSize

	// Get WAL size if WAL mode is enabled
	if p.config.JournalMode == "WAL" {
		var walSize int64
		p.db.Raw("SELECT size FROM pragma_wal_checkpoint(PASSIVE)").Scan(&walSize)
		p.metrics.WALSize = walSize
	}

	// Get page statistics
	p.db.Raw("SELECT * FROM pragma_page_count()").Scan(&p.metrics.PageCount)
	p.db.Raw("SELECT * FROM pragma_page_size()").Scan(&p.metrics.PageSize)
	p.db.Raw("SELECT * FROM pragma_freelist_count()").Scan(&p.metrics.FreelistCount)
}

// recordQuery records query execution metrics
func (p *DatabasePool) recordQuery(duration time.Duration, err error) {
	p.mutex.Lock()
	defer p.mutex.Unlock()

	p.queryCount++
	p.totalQueryTime += duration

	if err != nil {
		p.failedQueryCount++
	}

	if duration > p.config.SlowQueryThreshold {
		p.slowQueryCount++
	}
}

// OptimizeDatabase runs database optimization operations
func (p *DatabasePool) OptimizeDatabase(ctx context.Context) error {
	p.logger.Info().Msg("Starting database optimization")

	operations := []struct {
		name string
		sql  string
	}{
		{"ANALYZE", "ANALYZE"},
		{"VACUUM", "VACUUM"},
		{"WAL Checkpoint", "PRAGMA wal_checkpoint(TRUNCATE)"},
		{"Optimize", "PRAGMA optimize"},
	}

	for _, op := range operations {
		start := time.Now()
		if err := p.db.Exec(op.sql).Error; err != nil {
			p.logger.Error().Err(err).Str("operation", op.name).Msg("Database optimization operation failed")
			return fmt.Errorf("failed to execute %s: %w", op.name, err)
		}

		duration := time.Since(start)
		p.logger.Info().
			Str("operation", op.name).
			Dur("duration", duration).
			Msg("Database optimization operation completed")
	}

	p.logger.Info().Msg("Database optimization completed")
	return nil
}

// HealthCheck performs a database health check
func (p *DatabasePool) HealthCheck(ctx context.Context) error {
	// Test basic connectivity
	if err := p.sqlDB.PingContext(ctx); err != nil {
		return fmt.Errorf("database ping failed: %w", err)
	}

	// Test query execution
	var result int
	if err := p.db.WithContext(ctx).Raw("SELECT 1").Scan(&result).Error; err != nil {
		return fmt.Errorf("test query failed: %w", err)
	}

	// Check if result is expected
	if result != 1 {
		return fmt.Errorf("unexpected test query result: %d", result)
	}

	return nil
}

// gormLogWriter implements GORM's logger interface for monitoring
type gormLogWriter struct {
	pool *DatabasePool
}

// Printf implements the GORM logger interface
func (w *gormLogWriter) Printf(format string, args ...interface{}) {
	// Extract timing information if available
	// This is a simplified implementation - in practice you might want more sophisticated parsing
	w.pool.logger.Debug().Msgf(format, args...)
}
