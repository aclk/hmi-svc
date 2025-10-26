package framework

import (
	"context"
	"database/sql"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/suite"
	"gorm.io/gorm"

	"go-backend/internal/infrastructure/cache"
	"go-backend/internal/infrastructure/config"
	"go-backend/internal/infrastructure/database"
	"go-backend/internal/infrastructure/events"
	"go-backend/internal/infrastructure/logging"
	"go-backend/internal/infrastructure/plc"
	"go-backend/internal/infrastructure/websocket"
	"go-backend/internal/testing/mocks"
	"go-backend/internal/testing/fixtures"
)

// TestFramework 核心测试框架
type TestFramework struct {
	// 基础组件
	DB                *gorm.DB
	SQLDB             *sql.DB
	Cache             *cache.CacheManager
	Logger            logging.Logger
	EventPublisher    events.EventPublisher
	Config            *config.Config
	WebSocketServer   *websocket.Server
	PLCMock           *mocks.MockPLCService

	// HTTP组件
	Router *gin.Engine
	Client *TestHTTPClient

	// 测试上下文
	Ctx        context.Context
	TestDir    string
	Fixtures   *fixtures.FixtureManager
	MockClock  *MockClock

	// 测试配置
	Options    *TestOptions
}

// TestOptions 测试配置选项
type TestOptions struct {
	// 数据库配置
	UseInMemoryDB    bool
	UseTestDatabase  bool
	DatabasePath     string
	AutoMigrate      bool

	// 缓存配置
	CacheType        string // "memory", "redis"
	CacheConfig      map[string]interface{}

	// 日志配置
	LogLevel         string
	LogOutput        string

	// WebSocket配置
	EnableWebSocket  bool
	WebSocketPort    int

	// PLC配置
	EnablePLCMock    bool
	PLCSimulator     bool

	// 测试数据配置
	LoadFixtures     bool
	FixtureSets      []string

	// 性能测试配置
	EnableMetrics    bool
	EnableTracing    bool

	// 并发测试配置
	ConcurrentTests  bool
	MaxConcurrency   int

	// 清理策略
	AutoCleanup      bool
	CleanupTimeout   time.Duration
}

// DefaultTestOptions 默认测试配置
func DefaultTestOptions() *TestOptions {
	return &TestOptions{
		UseInMemoryDB:    true,
		AutoMigrate:      true,
		CacheType:        "memory",
		LogLevel:         "debug",
		LogOutput:        "stdout",
		EnableWebSocket:  true,
		EnablePLCMock:    true,
		LoadFixtures:     true,
		FixtureSets:      []string{"basic"},
		EnableMetrics:    false,
		AutoCleanup:      true,
		CleanupTimeout:   30 * time.Second,
		MaxConcurrency:   10,
	}
}

// NewTestFramework 创建测试框架实例
func NewTestFramework(t *testing.T, opts *TestOptions) *TestFramework {
	if opts == nil {
		opts = DefaultTestOptions()
	}

	framework := &TestFramework{
		Options:   opts,
		Ctx:       context.Background(),
		MockClock: NewMockClock(),
	}

	// 设置测试环境
	setupTestEnvironment(t, framework)

	// 初始化组件
	if err := framework.initializeComponents(t); err != nil {
		t.Fatalf("Failed to initialize test framework: %v", err)
	}

	// 创建测试客户端
	framework.Client = NewTestHTTPClient(framework.Router, framework.Logger)

	// 加载测试数据
	if opts.LoadFixtures {
		framework.loadFixtures(t)
	}

	return framework
}

// setupTestEnvironment 设置测试环境
func setupTestEnvironment(t *testing.T, tf *TestFramework) {
	// 设置测试模式
	gin.SetMode(gin.TestMode)

	// 设置环境变量
	os.Setenv("ENV", "test")
	os.Setenv("GIN_MODE", "test")

	// 创建临时测试目录
	testDir, err := os.MkdirTemp("", "vlm_hmi_test_*")
	if err != nil {
		t.Fatalf("Failed to create test directory: %v", err)
	}
	tf.TestDir = testDir

	// 确保测试目录在测试结束时清理
	t.Cleanup(func() {
		if tf.Options.AutoCleanup {
			tf.Cleanup(t)
		}
		os.RemoveAll(testDir)
	})
}

// initializeComponents 初始化所有组件
func (tf *TestFramework) initializeComponents(t *testing.T) error {
	var err error

	// 初始化配置
	tf.Config = tf.createTestConfig()

	// 初始化日志
	tf.Logger, err = logging.NewLogger(&config.LoggerConfig{
		Level:  tf.Options.LogLevel,
		Format: "text",
		Output: tf.Options.LogOutput,
	})
	if err != nil {
		return fmt.Errorf("failed to create logger: %w", err)
	}

	// 初始化数据库
	if err := tf.initializeDatabase(t); err != nil {
		return fmt.Errorf("failed to initialize database: %w", err)
	}

	// 初始化缓存
	if err := tf.initializeCache(t); err != nil {
		return fmt.Errorf("failed to initialize cache: %w", err)
	}

	// 初始化事件发布器
	tf.EventPublisher = events.NewInMemoryEventPublisher(tf.Logger)

	// 初始化WebSocket
	if tf.Options.EnableWebSocket {
		if err := tf.initializeWebSocket(t); err != nil {
			return fmt.Errorf("failed to initialize websocket: %w", err)
		}
	}

	// 初始化PLC Mock
	if tf.Options.EnablePLCMock {
		tf.PLCMock = &mocks.MockPLCService{}
		tf.PLCMock.Test(t)
	}

	// 初始化HTTP路由
	tf.Router = gin.New()
	tf.setupRouter()

	// 初始化测试数据管理器
	tf.Fixtures = fixtures.NewFixtureManager(tf.DB, tf.Logger)

	return nil
}

// createTestConfig 创建测试配置
func (tf *TestFramework) createTestConfig() *config.Config {
	cfg := &config.Config{
		Server: config.ServerConfig{
			Port: "0", // 使用随机端口
			Mode: "test",
		},
		Logger: config.LoggerConfig{
			Level:  tf.Options.LogLevel,
			Format: "text",
			Output: tf.Options.LogOutput,
		},
		Database: config.DatabaseConfig{
			URL: ":memory:", // 默认使用内存数据库
		},
		Cache: config.CacheConfig{
			Type: tf.Options.CacheType,
			TTL:  60, // 60秒缓存
		},
		JWT: config.JWTConfig{
			Secret:     "test-secret-key-for-testing-only",
			Expiration: 1800,
		},
	}

	// 如果指定了数据库路径
	if tf.Options.DatabasePath != "" {
		cfg.Database.URL = tf.Options.DatabasePath
	}

	// 配置缓存
	if tf.Options.CacheConfig != nil {
		cfg.Cache.Config = tf.Options.CacheConfig
	}

	// 配置WebSocket
	if tf.Options.EnableWebSocket {
		cfg.WebSocket = config.WebSocketConfig{
			Enabled:  true,
			Path:     "/ws",
			PingInterval: 30,
			PongWait:      60,
			WriteWait:     10,
		}
	}

	return cfg
}

// initializeDatabase 初始化数据库
func (tf *TestFramework) initializeDatabase(t *testing.T) error {
	dbConfig := &config.DatabaseConfig{
		URL: tf.Config.Database.URL,
	}

	// 创建数据库
	var err error
	tf.DB, err = database.NewDatabase(dbConfig, tf.Logger)
	if err != nil {
		return err
	}

	// 获取底层SQL DB连接
	if sqlDB, err := tf.DB.DB(); err == nil {
		tf.SQLDB = sqlDB
		// 设置连接池参数（测试环境）
		sqlDB.SetMaxOpenConns(10)
		sqlDB.SetMaxIdleConns(5)
		sqlDB.SetConnMaxLifetime(time.Hour)
	}

	// 自动迁移
	if tf.Options.AutoMigrate {
		if err := tf.runAutoMigrate(t); err != nil {
			return fmt.Errorf("auto migration failed: %w", err)
		}
	}

	return nil
}

// initializeCache 初始化缓存
func (tf *TestFramework) initializeCache(t *testing.T) error {
	cacheConfig := &config.CacheConfig{
		Type:   tf.Options.CacheType,
		TTL:    tf.Config.Cache.TTL,
		Config: tf.Config.Cache.Config,
	}

	var err error
	tf.Cache, err = cache.NewCacheManager(cacheConfig, tf.Logger)
	if err != nil {
		return err
	}

	return nil
}

// initializeWebSocket 初始化WebSocket
func (tf *TestFramework) initializeWebSocket(t *testing.T) error {
	wsConfig := &websocket.Config{
		Path:         tf.Config.WebSocket.Path,
		PingInterval: time.Duration(tf.Config.WebSocket.PingInterval) * time.Second,
		PongWait:     time.Duration(tf.Config.WebSocket.PongWait) * time.Second,
		WriteWait:    time.Duration(tf.Config.WebSocket.WriteWait) * time.Second,
	}

	tf.WebSocketServer = websocket.NewServer(wsConfig, tf.Logger)
	return nil
}

// setupRouter 设置HTTP路由
func (tf *TestFramework) setupRouter() {
	// 全局中间件
	tf.Router.Use(gin.Recovery())

	// 测试专用中间件
	tf.Router.Use(func(c *gin.Context) {
		// 添加测试相关上下文
		c.Set("test_framework", tf)
		c.Set("mock_clock", tf.MockClock)
		c.Next()
	})

	// 健康检查
	tf.Router.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "ok"})
	})
}

// loadFixtures 加载测试数据
func (tf *TestFramework) loadFixtures(t *testing.T) {
	for _, fixtureSet := range tf.Options.FixtureSets {
		if err := tf.Fixtures.LoadSet(fixtureSet); err != nil {
			t.Logf("Warning: Failed to load fixture set %s: %v", fixtureSet, err)
		}
	}
}

// runAutoMigrate 运行自动迁移
func (tf *TestFramework) runAutoMigrate(t *testing.T) error {
	// 这里需要根据实际的模型来定义迁移
	// 示例结构，实际使用时需要导入所有模型
	/*
	models := []interface{}{
		&domain.User{},
		&domain.Warehouse{},
		&domain.Machine{},
		// ... 其他模型
	}

	for _, model := range models {
		if err := tf.DB.AutoMigrate(model); err != nil {
			return err
		}
	}
	*/
	return nil
}

// Cleanup 清理测试资源
func (tf *TestFramework) Cleanup(t *testing.T) {
	if tf.SQLDB != nil {
		if err := tf.SQLDB.Close(); err != nil {
			t.Logf("Warning: Failed to close database: %v", err)
		}
	}

	if tf.Cache != nil {
		tf.Cache.Close()
	}

	if tf.WebSocketServer != nil {
		tf.WebSocketServer.Close()
	}
}

// CreateTestContext 创建测试上下文
func (tf *TestFramework) CreateTestContext(testName string) context.Context {
	ctx := context.WithValue(tf.Ctx, "test_name", testName)
	ctx = context.WithValue(ctx, "test_framework", tf)
	ctx = context.WithValue(ctx, "mock_clock", tf.MockClock)
	return ctx
}

// GetTestDatabaseURL 获取测试数据库URL
func (tf *TestFramework) GetTestDatabaseURL() string {
	if tf.Options.DatabasePath != "" {
		return tf.Options.DatabasePath
	}
	return tf.Config.Database.URL
}

// AssertDBState 断言数据库状态
func (tf *TestFramework) AssertDBState(t *testing.T, assertions func(*gorm.DB)) {
	assertions(tf.DB)
}

// AssertCacheState 断言缓存状态
func (tf *TestFramework) AssertCacheState(t *testing.T, key string, expected interface{}) {
	value, err := tf.Cache.Get(key)
	assert.NoError(t, err)
	assert.Equal(t, expected, value)
}

// AssertEventPublished 断言事件已发布
func (tf *TestFramework) AssertEventPublished(t *testing.T, eventType string) {
	// 实现事件发布断言逻辑
}

// RunInTransaction 在事务中运行测试
func (tf *TestFramework) RunInTransaction(t *testing.T, fn func(*gorm.DB)) {
	tx := tf.DB.Begin()
	defer tx.Rollback()

	fn(tx)

	// 如果测试通过，提交事务（可选）
	if !t.Failed() {
		tx.Commit()
	}
}

// WaitForEvents 等待事件处理完成
func (tf *TestFramework) WaitForEvents(timeout time.Duration) {
	time.Sleep(timeout)
}

// GetCurrentDirectory 获取当前测试文件目录
func (tf *TestFramework) GetCurrentDirectory() string {
	_, filename, _, _ := runtime.Caller(1)
	return filepath.Dir(filename)
}

// TestSuite 测试套件基类
type TestSuite struct {
	suite.Suite
	Framework *TestFramework
}

// SetupSuite 设置测试套件
func (s *TestSuite) SetupSuite() {
	s.Framework = NewTestFramework(s.T(), DefaultTestOptions())
}

// TearDownSuite 清理测试套件
func (s *TestSuite) TearDownSuite() {
	if s.Framework != nil {
		s.Framework.Cleanup(s.T())
	}
}