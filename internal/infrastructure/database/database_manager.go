package database

import (
	"fmt"
	"path/filepath"
	"sync"
	"time"

	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// DatabaseType 数据库类型
type DatabaseType string

const (
	DatabaseTypeSQLite     DatabaseType = "sqlite"
	DatabaseTypeMultiSQLite DatabaseType = "multi_sqlite"
	DatabaseTypeDuckDB     DatabaseType = "duckdb"
	DatabaseTypeBoltDB     DatabaseType = "boltdb"
)

// DatabaseManager 数据库管理器
type DatabaseManager struct {
	Type          DatabaseType           `json:"type"`
	Config        DatabaseConfig         `json:"config"`
	CentralDB     *gorm.DB              `json:"-"`                // 中央协调数据库
	DeviceDBs     map[string]*gorm.DB   `json:"-"`                // 设备专用数据库
	OfflineDBs    map[string]*gorm.DB   `json:"-"`                // 离线缓存数据库
	mutex         sync.RWMutex          `json:"-"`
}

// DatabaseConfig 数据库配置
type DatabaseConfig struct {
	// 通用配置
	Type            DatabaseType     `yaml:"type" json:"type"`
	DataDir         string          `yaml:"data_dir" json:"data_dir"`
	AutoMigrate     bool            `yaml:"auto_migrate" json:"auto_migrate"`
	LogLevel        string          `yaml:"log_level" json:"log_level"`

	// SQLite配置
	SQLiteConfig    SQLiteConfig    `yaml:"sqlite" json:"sqlite"`

	// 多SQLite配置
	MultiSQLiteConfig MultiSQLiteConfig `yaml:"multi_sqlite" json:"multi_sqlite"`

	// 性能配置
	PerformanceConfig PerformanceConfig `yaml:"performance" json:"performance"`
}

// SQLiteConfig SQLite数据库配置
type SQLiteConfig struct {
	DatabaseFile    string          `yaml:"database_file" json:"database_file"`
	JournalMode     string          `yaml:"journal_mode" json:"journal_mode"`       // WAL, DELETE, TRUNCATE, PERSIST, MEMORY, OFF
	Synchronous     string          `yaml:"synchronous" json:"synchronous"`         // OFF, NORMAL, FULL, EXTRA
	CacheSize       int             `yaml:"cache_size" json:"cache_size"`           // 页面缓存大小
	TempStore       string          `yaml:"temp_store" json:"temp_store"`           // DEFAULT, FILE, MEMORY
	BusyTimeout     time.Duration   `yaml:"busy_timeout" json:"busy_timeout"`       // 忙碌超时
	ForeignKeys     bool            `yaml:"foreign_keys" json:"foreign_keys"`       // 外键约束
	Optimizations   map[string]interface{} `yaml:"optimizations" json:"optimizations"` // 额外优化
}

// MultiSQLiteConfig 多SQLite配置
type MultiSQLiteConfig struct {
	CentralDBFile   string          `yaml:"central_db_file" json:"central_db_file"`     // 中央协调数据库文件
	DeviceDBPattern string          `yaml:"device_db_pattern" json:"device_db_pattern"` // 设备数据库文件模式
	OfflineDBPattern string         `yaml:"offline_db_pattern" json:"offline_db_pattern"` // 离线数据库文件模式
	MaxDeviceDBs    int             `yaml:"max_device_dbs" json:"max_device_dbs"`       // 最大设备数据库数量
	AutoCleanup     bool            `yaml:"auto_cleanup" json:"auto_cleanup"`          // 自动清理
	CleanupInterval time.Duration   `yaml:"cleanup_interval" json:"cleanup_interval"`   // 清理间隔
	RetentionDays   int             `yaml:"retention_days" json:"retention_days"`       // 数据保留天数
}

// PerformanceConfig 性能配置
type PerformanceConfig struct {
	MaxOpenConns    int             `yaml:"max_open_conns" json:"max_open_conns"`       // 最大打开连接数
	MaxIdleConns    int             `yaml:"max_idle_conns" json:"max_idle_conns"`       // 最大空闲连接数
	ConnMaxLifetime time.Duration   `yaml:"conn_max_lifetime" json:"conn_max_lifetime"` // 连接最大生命周期
	EnablePool      bool            `yaml:"enable_pool" json:"enable_pool"`            // 启用连接池
	PoolSize        int             `yaml:"pool_size" json:"pool_size"`                // 连接池大小
}

// NewDatabaseManager 创建数据库管理器
func NewDatabaseManager(config DatabaseConfig) (*DatabaseManager, error) {
	dm := &DatabaseManager{
		Type:       config.Type,
		Config:     config,
		DeviceDBs:  make(map[string]*gorm.DB),
		OfflineDBs: make(map[string]*gorm.DB),
	}

	// 根据类型初始化数据库
	switch config.Type {
	case DatabaseTypeSQLite:
		return dm.initSingleSQLite()
	case DatabaseTypeMultiSQLite:
		return dm.initMultiSQLite()
	default:
		return nil, fmt.Errorf("unsupported database type: %s", config.Type)
	}
}

// initSingleSQLite 初始化单SQLite数据库
func (dm *DatabaseManager) initSingleSQLite() (*DatabaseManager, error) {
	dbPath := filepath.Join(dm.Config.DataDir, dm.Config.SQLiteConfig.DatabaseFile)

	// 构建DSN
	dsn := dm.buildSQLiteDSN(dbPath, dm.Config.SQLiteConfig)

	// 打开数据库连接
	db, err := gorm.Open(sqlite.Open(dsn), &gorm.Config{
		Logger: dm.getLogger(),
	})
	if err != nil {
		return nil, fmt.Errorf("failed to connect to database: %w", err)
	}

	// 配置连接池
	dm.configureConnectionPool(db)

	dm.CentralDB = db
	return dm, nil
}

// initMultiSQLite 初始化多SQLite数据库
func (dm *DatabaseManager) initMultiSQLite() (*DatabaseManager, error) {
	// 初始化中央协调数据库
	centralPath := filepath.Join(dm.Config.DataDir, dm.Config.MultiSQLiteConfig.CentralDBFile)
	centralDSN := dm.buildSQLiteDSN(centralPath, dm.Config.SQLiteConfig)

	centralDB, err := gorm.Open(sqlite.Open(centralDSN), &gorm.Config{
		Logger: dm.getLogger(),
	})
	if err != nil {
		return nil, fmt.Errorf("failed to connect to central database: %w", err)
	}

	dm.configureConnectionPool(centralDB)
	dm.CentralDB = centralDB

	return dm, nil
}

// GetDeviceDB 获取设备专用数据库
func (dm *DatabaseManager) GetDeviceDB(deviceID string) (*gorm.DB, error) {
	dm.mutex.Lock()
	defer dm.mutex.Unlock()

	// 检查是否已存在
	if db, exists := dm.DeviceDBs[deviceID]; exists {
		return db, nil
	}

	// 对于单SQLite模式，返回中央数据库
	if dm.Type == DatabaseTypeSQLite {
		return dm.CentralDB, nil
	}

	// 创建设备数据库
	return dm.createDeviceDB(deviceID)
}

// GetOfflineDB 获取离线缓存数据库
func (dm *DatabaseManager) GetOfflineDB(deviceID string) (*gorm.DB, error) {
	dm.mutex.Lock()
	defer dm.mutex.Unlock()

	// 检查是否已存在
	if db, exists := dm.OfflineDBs[deviceID]; exists {
		return db, nil
	}

	// 对于单SQLite模式，返回中央数据库
	if dm.Type == DatabaseTypeSQLite {
		return dm.CentralDB, nil
	}

	// 创建离线数据库
	return dm.createOfflineDB(deviceID)
}

// createDeviceDB 创建设备数据库
func (dm *DatabaseManager) createDeviceDB(deviceID string) (*gorm.DB, error) {
	if len(dm.DeviceDBs) >= dm.Config.MultiSQLiteConfig.MaxDeviceDBs {
		return nil, fmt.Errorf("maximum device databases limit reached")
	}

	// 生成数据库文件路径
	dbFile := fmt.Sprintf(dm.Config.MultiSQLiteConfig.DeviceDBPattern, deviceID)
	dbPath := filepath.Join(dm.Config.DataDir, dbFile)

	// 构建DSN
	dsn := dm.buildSQLiteDSN(dbPath, dm.Config.SQLiteConfig)

	// 打开数据库连接
	db, err := gorm.Open(sqlite.Open(dsn), &gorm.Config{
		Logger: dm.getLogger(),
	})
	if err != nil {
		return nil, fmt.Errorf("failed to create device database for %s: %w", deviceID, err)
	}

	dm.configureConnectionPool(db)
	dm.DeviceDBs[deviceID] = db

	return db, nil
}

// createOfflineDB 创建离线数据库
func (dm *DatabaseManager) createOfflineDB(deviceID string) (*gorm.DB, error) {
	// 生成数据库文件路径
	dbFile := fmt.Sprintf(dm.Config.MultiSQLiteConfig.OfflineDBPattern, deviceID)
	dbPath := filepath.Join(dm.Config.DataDir, dbFile)

	// 构建DSN
	dsn := dm.buildSQLiteDSN(dbPath, dm.Config.SQLiteConfig)

	// 打开数据库连接
	db, err := gorm.Open(sqlite.Open(dsn), &gorm.Config{
		Logger: dm.getLogger(),
	})
	if err != nil {
		return nil, fmt.Errorf("failed to create offline database for %s: %w", deviceID, err)
	}

	dm.configureConnectionPool(db)
	dm.OfflineDBs[deviceID] = db

	return db, nil
}

// buildSQLiteDSN 构建SQLite DSN
func (dm *DatabaseManager) buildSQLiteDSN(dbPath string, config SQLiteConfig) string {
	dsn := dbPath + "?"

	// 添加优化参数
	params := []string{
		fmt.Sprintf("_journal_mode=%s", config.JournalMode),
		fmt.Sprintf("_synchronous=%s", config.Synchronous),
		fmt.Sprintf("_cache_size=%d", config.CacheSize),
		fmt.Sprintf("_temp_store=%s", config.TempStore),
		fmt.Sprintf("_busy_timeout=%d", int(config.BusyTimeout.Milliseconds())),
		fmt.Sprintf("_foreign_keys=%t", config.ForeignKeys),
	}

	for i, param := range params {
		if i > 0 {
			dsn += "&"
		}
		dsn += param
	}

	return dsn
}

// configureConnectionPool 配置连接池
func (dm *DatabaseManager) configureConnectionPool(db *gorm.DB) {
	if !dm.Config.PerformanceConfig.EnablePool {
		return
	}

	sqlDB, err := db.DB()
	if err != nil {
		return
	}

	sqlDB.SetMaxOpenConns(dm.Config.PerformanceConfig.MaxOpenConns)
	sqlDB.SetMaxIdleConns(dm.Config.PerformanceConfig.MaxIdleConns)
	sqlDB.SetConnMaxLifetime(dm.Config.PerformanceConfig.ConnMaxLifetime)
}

// getLogger 获取日志器
func (dm *DatabaseManager) getLogger() logger.Interface {
	level := logger.Silent
	switch dm.Config.LogLevel {
	case "info":
		level = logger.Info
	case "warn":
		level = logger.Warn
	case "error":
		level = logger.Error
	}

	return logger.Default.LogMode(level)
}

// GetCentralDB 获取中央数据库
func (dm *DatabaseManager) GetCentralDB() *gorm.DB {
	return dm.CentralDB
}

// Close 关闭所有数据库连接
func (dm *DatabaseManager) Close() error {
	dm.mutex.Lock()
	defer dm.mutex.Unlock()

	var errors []error

	// 关闭中央数据库
	if dm.CentralDB != nil {
		if sqlDB, err := dm.CentralDB.DB(); err == nil {
			if err := sqlDB.Close(); err != nil {
				errors = append(errors, fmt.Errorf("failed to close central database: %w", err))
			}
		}
	}

	// 关闭设备数据库
	for deviceID, db := range dm.DeviceDBs {
		if sqlDB, err := db.DB(); err == nil {
			if err := sqlDB.Close(); err != nil {
				errors = append(errors, fmt.Errorf("failed to close device database %s: %w", deviceID, err))
			}
		}
	}

	// 关闭离线数据库
	for deviceID, db := range dm.OfflineDBs {
		if sqlDB, err := db.DB(); err == nil {
			if err := sqlDB.Close(); err != nil {
				errors = append(errors, fmt.Errorf("failed to close offline database %s: %w", deviceID, err))
			}
		}
	}

	if len(errors) > 0 {
		return fmt.Errorf("multiple errors occurred while closing databases: %v", errors)
	}

	return nil
}

// GetDefaultConfig 获取默认配置
func GetDefaultConfig() DatabaseConfig {
	return DatabaseConfig{
		Type:        DatabaseTypeSQLite,
		DataDir:     "./data",
		AutoMigrate: true,
		LogLevel:    "warn",
		SQLiteConfig: SQLiteConfig{
			DatabaseFile: "vlm_device.db",
			JournalMode:  "WAL",
			Synchronous:  "NORMAL",
			CacheSize:    10000,
			TempStore:    "MEMORY",
			BusyTimeout:  time.Second * 30,
			ForeignKeys:  true,
			Optimizations: map[string]interface{}{
				"mmap_size":     268435456, // 256MB
				"page_size":     4096,
				"auto_vacuum":   "INCREMENTAL",
			},
		},
		MultiSQLiteConfig: MultiSQLiteConfig{
			CentralDBFile:    "vlm_central.db",
			DeviceDBPattern:  "vlm_device_%s.db",
			OfflineDBPattern: "vlm_offline_%s.db",
			MaxDeviceDBs:     50,
			AutoCleanup:      true,
			CleanupInterval:  time.Hour * 24,
			RetentionDays:    30,
		},
		PerformanceConfig: PerformanceConfig{
			MaxOpenConns:    25,
			MaxIdleConns:    10,
			ConnMaxLifetime: time.Hour,
			EnablePool:      true,
			PoolSize:        10,
		},
	}
}

// GetMultiSQLiteConfig 获取多SQLite配置
func GetMultiSQLiteConfig() DatabaseConfig {
	config := GetDefaultConfig()
	config.Type = DatabaseTypeMultiSQLite
	return config
}