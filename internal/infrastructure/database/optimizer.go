package database

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/rs/zerolog"
	"gorm.io/gorm"
)

// QueryOptimizer handles database query optimization and analysis
type QueryOptimizer struct {
	db     *gorm.DB
	logger zerolog.Logger
}

// NewQueryOptimizer creates a new query optimizer
func NewQueryOptimizer(db *gorm.DB, logger zerolog.Logger) *QueryOptimizer {
	return &QueryOptimizer{
		db:     db,
		logger: logger,
	}
}

// OptimizationResult holds the result of query optimization
type OptimizationResult struct {
	Query                string            `json:"query"`
	OriginalPlan         string            `json:"original_plan"`
	OptimizedPlan        string            `json:"optimized_plan"`
	Suggestions          []string          `json:"suggestions"`
	IndexSuggestions     []IndexSuggestion `json:"index_suggestions"`
	EstimatedImprovement float64           `json:"estimated_improvement_percent"`
}

// IndexSuggestion represents a suggested database index
type IndexSuggestion struct {
	Table         string   `json:"table"`
	Columns       []string `json:"columns"`
	IndexType     string   `json:"index_type"` // btree, hash, etc.
	Reason        string   `json:"reason"`
	CreateSQL     string   `json:"create_sql"`
	EstimatedCost float64  `json:"estimated_cost"`
}

// QueryStats holds statistics about query performance
type QueryStats struct {
	Query          string        `json:"query"`
	ExecutionCount int64         `json:"execution_count"`
	TotalTime      time.Duration `json:"total_time"`
	AverageTime    time.Duration `json:"average_time"`
	MinTime        time.Duration `json:"min_time"`
	MaxTime        time.Duration `json:"max_time"`
	LastExecuted   time.Time     `json:"last_executed"`
	RowsExamined   int64         `json:"rows_examined"`
	RowsReturned   int64         `json:"rows_returned"`
	IndexesUsed    []string      `json:"indexes_used"`
	TableScans     int64         `json:"table_scans"`
}

// AnalyzeQuery analyzes a query and provides optimization suggestions
func (o *QueryOptimizer) AnalyzeQuery(ctx context.Context, query string) (*OptimizationResult, error) {
	o.logger.Debug().Str("query", query).Msg("Analyzing query for optimization")

	result := &OptimizationResult{
		Query:            query,
		Suggestions:      make([]string, 0),
		IndexSuggestions: make([]IndexSuggestion, 0),
	}

	// Get query plan
	plan, err := o.getQueryPlan(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("failed to get query plan: %w", err)
	}
	result.OriginalPlan = plan

	// Analyze the query for common issues
	o.analyzeQueryStructure(query, result)

	// Suggest indexes based on WHERE clauses
	o.suggestIndexes(query, result)

	// Check for table scans
	o.checkForTableScans(plan, result)

	return result, nil
}

// getQueryPlan gets the execution plan for a query
func (o *QueryOptimizer) getQueryPlan(ctx context.Context, query string) (string, error) {
	explainQuery := "EXPLAIN QUERY PLAN " + query

	var plans []struct {
		ID      int    `json:"id"`
		Parent  int    `json:"parent"`
		NotUsed int    `json:"notused"`
		Detail  string `json:"detail"`
	}

	if err := o.db.WithContext(ctx).Raw(explainQuery).Scan(&plans).Error; err != nil {
		return "", err
	}

	var planText strings.Builder
	for _, plan := range plans {
		planText.WriteString(fmt.Sprintf("%d|%d|%d|%s\n", plan.ID, plan.Parent, plan.NotUsed, plan.Detail))
	}

	return planText.String(), nil
}

// analyzeQueryStructure analyzes the structure of a query for common issues
func (o *QueryOptimizer) analyzeQueryStructure(query string, result *OptimizationResult) {
	queryLower := strings.ToLower(query)

	// Check for SELECT *
	if strings.Contains(queryLower, "select *") {
		result.Suggestions = append(result.Suggestions,
			"Avoid SELECT * - specify only needed columns to reduce I/O")
	}

	// Check for missing WHERE clause in UPDATE/DELETE
	if (strings.Contains(queryLower, "update ") || strings.Contains(queryLower, "delete ")) &&
		!strings.Contains(queryLower, "where ") {
		result.Suggestions = append(result.Suggestions,
			"UPDATE/DELETE without WHERE clause can be dangerous and slow")
	}

	// Check for LIKE with leading wildcard
	if strings.Contains(queryLower, "like '%") {
		result.Suggestions = append(result.Suggestions,
			"LIKE with leading wildcard prevents index usage - consider full-text search")
	}

	// Check for OR conditions
	if strings.Contains(queryLower, " or ") {
		result.Suggestions = append(result.Suggestions,
			"OR conditions can prevent index usage - consider UNION or separate queries")
	}

	// Check for functions in WHERE clause
	if strings.Contains(queryLower, "where ") {
		functions := []string{"upper(", "lower(", "substr(", "date(", "datetime("}
		for _, fn := range functions {
			if strings.Contains(queryLower, fn) {
				result.Suggestions = append(result.Suggestions,
					fmt.Sprintf("Function %s in WHERE clause prevents index usage", fn))
				break
			}
		}
	}

	// Check for ORDER BY without LIMIT
	if strings.Contains(queryLower, "order by") && !strings.Contains(queryLower, "limit") {
		result.Suggestions = append(result.Suggestions,
			"ORDER BY without LIMIT can be expensive - consider adding LIMIT if possible")
	}
}

// suggestIndexes suggests indexes based on query analysis
func (o *QueryOptimizer) suggestIndexes(query string, result *OptimizationResult) {
	queryLower := strings.ToLower(query)

	// Simple pattern matching for common index opportunities
	// In a real implementation, you'd use a proper SQL parser

	// Look for WHERE clauses
	if whereIdx := strings.Index(queryLower, "where "); whereIdx != -1 {
		whereClause := queryLower[whereIdx+6:]

		// Look for equality conditions
		if strings.Contains(whereClause, "=") {
			result.IndexSuggestions = append(result.IndexSuggestions, IndexSuggestion{
				Table:     "detected_table", // Would need proper parsing
				Columns:   []string{"detected_column"},
				IndexType: "btree",
				Reason:    "Equality condition in WHERE clause",
				CreateSQL: "CREATE INDEX idx_table_column ON table(column)",
			})
		}

		// Look for range conditions
		rangeOps := []string{">", "<", ">=", "<=", "between"}
		for _, op := range rangeOps {
			if strings.Contains(whereClause, op) {
				result.IndexSuggestions = append(result.IndexSuggestions, IndexSuggestion{
					Table:     "detected_table",
					Columns:   []string{"detected_column"},
					IndexType: "btree",
					Reason:    fmt.Sprintf("Range condition (%s) in WHERE clause", op),
					CreateSQL: "CREATE INDEX idx_table_column ON table(column)",
				})
				break
			}
		}
	}

	// Look for JOIN conditions
	if strings.Contains(queryLower, "join ") && strings.Contains(queryLower, "on ") {
		result.IndexSuggestions = append(result.IndexSuggestions, IndexSuggestion{
			Table:     "join_table",
			Columns:   []string{"join_column"},
			IndexType: "btree",
			Reason:    "JOIN condition detected",
			CreateSQL: "CREATE INDEX idx_join_table_column ON join_table(join_column)",
		})
	}

	// Look for ORDER BY
	if orderIdx := strings.Index(queryLower, "order by "); orderIdx != -1 {
		result.IndexSuggestions = append(result.IndexSuggestions, IndexSuggestion{
			Table:     "order_table",
			Columns:   []string{"order_column"},
			IndexType: "btree",
			Reason:    "ORDER BY clause detected",
			CreateSQL: "CREATE INDEX idx_order_table_column ON order_table(order_column)",
		})
	}
}

// checkForTableScans checks if the query plan contains table scans
func (o *QueryOptimizer) checkForTableScans(plan string, result *OptimizationResult) {
	if strings.Contains(strings.ToLower(plan), "scan table") {
		result.Suggestions = append(result.Suggestions,
			"Query uses table scan - consider adding appropriate indexes")
		result.EstimatedImprovement = 50.0 // Rough estimate
	}
}

// OptimizeDatabase runs comprehensive database optimization
func (o *QueryOptimizer) OptimizeDatabase(ctx context.Context) error {
	o.logger.Info().Msg("Starting comprehensive database optimization")

	optimizations := []struct {
		name string
		fn   func(context.Context) error
	}{
		{"Update Statistics", o.updateStatistics},
		{"Rebuild Indexes", o.rebuildIndexes},
		{"Analyze Tables", o.analyzeTables},
		{"Vacuum Database", o.vacuumDatabase},
		{"Optimize Pragma Settings", o.optimizePragmaSettings},
	}

	for _, opt := range optimizations {
		o.logger.Info().Str("optimization", opt.name).Msg("Running optimization")
		start := time.Now()

		if err := opt.fn(ctx); err != nil {
			o.logger.Error().Err(err).Str("optimization", opt.name).Msg("Optimization failed")
			return fmt.Errorf("optimization %s failed: %w", opt.name, err)
		}

		duration := time.Since(start)
		o.logger.Info().
			Str("optimization", opt.name).
			Dur("duration", duration).
			Msg("Optimization completed")
	}

	o.logger.Info().Msg("Database optimization completed")
	return nil
}

// updateStatistics updates database statistics
func (o *QueryOptimizer) updateStatistics(ctx context.Context) error {
	return o.db.WithContext(ctx).Exec("ANALYZE").Error
}

// rebuildIndexes rebuilds database indexes
func (o *QueryOptimizer) rebuildIndexes(ctx context.Context) error {
	// Get all indexes
	var indexes []struct {
		Name string `json:"name"`
		SQL  string `json:"sql"`
	}

	if err := o.db.WithContext(ctx).Raw("SELECT name, sql FROM sqlite_master WHERE type='index' AND sql IS NOT NULL").Scan(&indexes).Error; err != nil {
		return err
	}

	// Rebuild each index
	for _, index := range indexes {
		// Drop and recreate index
		dropSQL := fmt.Sprintf("DROP INDEX IF EXISTS %s", index.Name)
		if err := o.db.WithContext(ctx).Exec(dropSQL).Error; err != nil {
			o.logger.Warn().Err(err).Str("index", index.Name).Msg("Failed to drop index")
			continue
		}

		if err := o.db.WithContext(ctx).Exec(index.SQL).Error; err != nil {
			o.logger.Warn().Err(err).Str("index", index.Name).Msg("Failed to recreate index")
			continue
		}

		o.logger.Debug().Str("index", index.Name).Msg("Rebuilt index")
	}

	return nil
}

// analyzeTables analyzes all tables
func (o *QueryOptimizer) analyzeTables(ctx context.Context) error {
	// Get all tables
	var tables []struct {
		Name string `json:"name"`
	}

	if err := o.db.WithContext(ctx).Raw("SELECT name FROM sqlite_master WHERE type='table'").Scan(&tables).Error; err != nil {
		return err
	}

	// Analyze each table
	for _, table := range tables {
		analyzeSQL := fmt.Sprintf("ANALYZE %s", table.Name)
		if err := o.db.WithContext(ctx).Exec(analyzeSQL).Error; err != nil {
			o.logger.Warn().Err(err).Str("table", table.Name).Msg("Failed to analyze table")
			continue
		}
	}

	return nil
}

// vacuumDatabase runs VACUUM to reclaim space and defragment
func (o *QueryOptimizer) vacuumDatabase(ctx context.Context) error {
	return o.db.WithContext(ctx).Exec("VACUUM").Error
}

// optimizePragmaSettings optimizes SQLite pragma settings
func (o *QueryOptimizer) optimizePragmaSettings(ctx context.Context) error {
	pragmas := map[string]string{
		"cache_size": "-64000",    // 64MB cache
		"temp_store": "MEMORY",    // Use memory for temp tables
		"mmap_size":  "268435456", // 256MB mmap
		"optimize":   "",          // Run optimize
	}

	for pragma, value := range pragmas {
		pragmaSQL := fmt.Sprintf("PRAGMA %s = %s", pragma, value)
		if value == "" {
			pragmaSQL = fmt.Sprintf("PRAGMA %s", pragma)
		}

		if err := o.db.WithContext(ctx).Exec(pragmaSQL).Error; err != nil {
			o.logger.Warn().Err(err).Str("pragma", pragma).Msg("Failed to set pragma")
			continue
		}

		o.logger.Debug().Str("pragma", pragma).Str("value", value).Msg("Set pragma")
	}

	return nil
}

// GetSlowQueries returns queries that are performing poorly
func (o *QueryOptimizer) GetSlowQueries(ctx context.Context, limit int) ([]*QueryStats, error) {
	// This would require query logging to be enabled
	// For now, return empty slice as this would need integration with query logging
	return []*QueryStats{}, nil
}

// CreateOptimalIndexes creates indexes based on query patterns
func (o *QueryOptimizer) CreateOptimalIndexes(ctx context.Context) error {
	o.logger.Info().Msg("Creating optimal indexes for WhatsApp data")

	// Predefined optimal indexes for WhatsApp use case
	indexes := []struct {
		name string
		sql  string
	}{
		{
			"idx_messages_chat_timestamp",
			"CREATE INDEX IF NOT EXISTS idx_messages_chat_timestamp ON messages(chat_id, timestamp DESC)",
		},
		{
			"idx_messages_from_timestamp",
			"CREATE INDEX IF NOT EXISTS idx_messages_from_timestamp ON messages(from_jid, timestamp DESC)",
		},
		{
			"idx_messages_content_search",
			"CREATE INDEX IF NOT EXISTS idx_messages_content_search ON messages(content)",
		},
		{
			"idx_contacts_phone_name",
			"CREATE INDEX IF NOT EXISTS idx_contacts_phone_name ON contacts(phone_number, name)",
		},
		{
			"idx_chats_activity_type",
			"CREATE INDEX IF NOT EXISTS idx_chats_activity_type ON chats(last_activity DESC, type)",
		},
		{
			"idx_receipts_message_timestamp",
			"CREATE INDEX IF NOT EXISTS idx_receipts_message_timestamp ON receipts(message_id, timestamp DESC)",
		},
	}

	for _, index := range indexes {
		if err := o.db.WithContext(ctx).Exec(index.sql).Error; err != nil {
			o.logger.Error().Err(err).Str("index", index.name).Msg("Failed to create index")
			return fmt.Errorf("failed to create index %s: %w", index.name, err)
		}

		o.logger.Info().Str("index", index.name).Msg("Created optimal index")
	}

	return nil
}

// GetDatabaseStats returns comprehensive database statistics
func (o *QueryOptimizer) GetDatabaseStats(ctx context.Context) (map[string]interface{}, error) {
	stats := make(map[string]interface{})

	// Basic database info
	var pageCount, pageSize, freePages int64
	o.db.WithContext(ctx).Raw("PRAGMA page_count").Scan(&pageCount)
	o.db.WithContext(ctx).Raw("PRAGMA page_size").Scan(&pageSize)
	o.db.WithContext(ctx).Raw("PRAGMA freelist_count").Scan(&freePages)

	stats["page_count"] = pageCount
	stats["page_size"] = pageSize
	stats["database_size_bytes"] = pageCount * pageSize
	stats["free_pages"] = freePages
	stats["free_space_bytes"] = freePages * pageSize

	// Table statistics
	var tables []struct {
		Name string `json:"name"`
	}
	o.db.WithContext(ctx).Raw("SELECT name FROM sqlite_master WHERE type='table' AND name NOT LIKE 'sqlite_%'").Scan(&tables)

	tableStats := make(map[string]interface{})
	for _, table := range tables {
		var count int64
		o.db.WithContext(ctx).Raw(fmt.Sprintf("SELECT COUNT(*) FROM %s", table.Name)).Scan(&count)
		tableStats[table.Name] = count
	}
	stats["table_counts"] = tableStats

	// Index statistics
	var indexes []struct {
		Name string `json:"name"`
	}
	o.db.WithContext(ctx).Raw("SELECT name FROM sqlite_master WHERE type='index' AND name NOT LIKE 'sqlite_%'").Scan(&indexes)
	stats["index_count"] = len(indexes)

	return stats, nil
}
