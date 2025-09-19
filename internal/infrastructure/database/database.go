package database

import (
	"context"
	"fmt"
	"log"
	"time"

	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"

	"go-backend/internal/infrastructure/config"
)

// Database 数据库管理器
type Database struct {
	db     *gorm.DB
	config *config.DatabaseConfig
}

// NewDatabase 创建数据库实例
func NewDatabase(cfg *config.Config) (*Database, error) {
	database := &Database{
		config: &cfg.Database,
	}

	if err := database.connect(); err != nil {
		return nil, err
	}

	if err := database.setupConnectionPool(); err != nil {
		return nil, err
	}

	return database, nil
}

// connect 连接数据库
func (d *Database) connect() error {
	var dialector gorm.Dialector

	switch d.config.Driver {
	case "sqlite":
		dialector = sqlite.Open(d.config.URL)
	default:
		return fmt.Errorf("unsupported database driver: %s", d.config.Driver)
	}

	// 配置日志级别
	logLevel := logger.Silent
	switch d.config.LogLevel {
	case "debug":
		logLevel = logger.Info
	case "info":
		logLevel = logger.Warn
	case "warn":
		logLevel = logger.Warn
	case "error":
		logLevel = logger.Error
	}

	gormConfig := &gorm.Config{
		Logger: logger.New(
			log.New(log.Writer(), "\r\n", log.LstdFlags),
			logger.Config{
				SlowThreshold:             time.Second,
				LogLevel:                  logLevel,
				IgnoreRecordNotFoundError: true,
				Colorful:                  false,
			},
		),
		DisableForeignKeyConstraintWhenMigrating: true,
	}

	db, err := gorm.Open(dialector, gormConfig)
	if err != nil {
		return fmt.Errorf("failed to connect to database: %w", err)
	}

	d.db = db
	return nil
}

// setupConnectionPool 设置连接池
func (d *Database) setupConnectionPool() error {
	sqlDB, err := d.db.DB()
	if err != nil {
		return fmt.Errorf("failed to get underlying sql.DB: %w", err)
	}

	// 设置连接池参数
	sqlDB.SetMaxOpenConns(d.config.MaxOpenConns)
	sqlDB.SetMaxIdleConns(d.config.MaxIdleConns)
	sqlDB.SetConnMaxLifetime(d.config.ConnMaxLifetime)

	return nil
}

// GetDB 获取数据库连接
func (d *Database) GetDB() *gorm.DB {
	return d.db
}

// Health 健康检查
func (d *Database) Health(ctx context.Context) error {
	sqlDB, err := d.db.DB()
	if err != nil {
		return fmt.Errorf("failed to get underlying sql.DB: %w", err)
	}

	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	if err := sqlDB.PingContext(ctx); err != nil {
		return fmt.Errorf("database ping failed: %w", err)
	}

	return nil
}

// Close 关闭数据库连接
func (d *Database) Close() error {
	sqlDB, err := d.db.DB()
	if err != nil {
		return fmt.Errorf("failed to get underlying sql.DB: %w", err)
	}

	return sqlDB.Close()
}

// Migrate 执行数据库迁移
func (d *Database) Migrate(models ...interface{}) error {
	if err := d.db.AutoMigrate(models...); err != nil {
		return fmt.Errorf("failed to migrate database: %w", err)
	}
	return nil
}

// Transaction 执行事务
func (d *Database) Transaction(fn func(*gorm.DB) error) error {
	return d.db.Transaction(fn)
}

// TransactionWithContext 在上下文中执行事务
func (d *Database) TransactionWithContext(ctx context.Context, fn func(*gorm.DB) error) error {
	return d.db.WithContext(ctx).Transaction(fn)
}

// GetStats 获取连接池统计信息
func (d *Database) GetStats() (DatabaseStats, error) {
	sqlDB, err := d.db.DB()
	if err != nil {
		return DatabaseStats{}, fmt.Errorf("failed to get underlying sql.DB: %w", err)
	}

	stats := sqlDB.Stats()

	return DatabaseStats{
		MaxOpenConnections: stats.MaxOpenConnections,
		OpenConnections:    stats.OpenConnections,
		InUse:              stats.InUse,
		Idle:               stats.Idle,
		WaitCount:          stats.WaitCount,
		WaitDuration:       stats.WaitDuration,
		MaxIdleClosed:      stats.MaxIdleClosed,
		MaxLifetimeClosed:  stats.MaxLifetimeClosed,
	}, nil
}

// DatabaseStats 数据库统计信息
type DatabaseStats struct {
	MaxOpenConnections int           `json:"max_open_connections"`
	OpenConnections    int           `json:"open_connections"`
	InUse              int           `json:"in_use"`
	Idle               int           `json:"idle"`
	WaitCount          int64         `json:"wait_count"`
	WaitDuration       time.Duration `json:"wait_duration"`
	MaxIdleClosed      int64         `json:"max_idle_closed"`
	MaxLifetimeClosed  int64         `json:"max_lifetime_closed"`
}

// TransactionManager 事务管理器实现
type TransactionManager struct {
	db *Database
}

// NewTransactionManager 创建事务管理器
func NewTransactionManager(db *Database) *TransactionManager {
	return &TransactionManager{
		db: db,
	}
}

// WithTransaction 在事务中执行操作
func (tm *TransactionManager) WithTransaction(ctx context.Context, fn func(ctx context.Context) error) error {
	return tm.db.TransactionWithContext(ctx, func(tx *gorm.DB) error {
		// 将事务数据库连接放入上下文
		txCtx := context.WithValue(ctx, "tx", tx)
		return fn(txCtx)
	})
}

// GetTransactionFromContext 从上下文获取事务连接
func GetTransactionFromContext(ctx context.Context) (*gorm.DB, bool) {
	tx, ok := ctx.Value("tx").(*gorm.DB)
	return tx, ok
}

// GetDBFromContext 从上下文获取数据库连接（事务或常规连接）
func GetDBFromContext(ctx context.Context, fallbackDB *gorm.DB) *gorm.DB {
	if tx, ok := GetTransactionFromContext(ctx); ok {
		return tx
	}
	return fallbackDB
}