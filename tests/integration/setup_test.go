//go:build integration
// +build integration

package integration

import (
	"context"
	"os"
	"testing"
	"time"

	"go-backend/internal/application/services"
	"go-backend/internal/infrastructure/cache"
	"go-backend/internal/infrastructure/config"
	"go-backend/internal/infrastructure/database"
	"go-backend/internal/infrastructure/events"
	"go-backend/internal/infrastructure/logging"
)

// TestSuite 集成测试套件
type TestSuite struct {
	// Infrastructure
	DB             *database.Database
	Cache          *cache.CacheManager
	Logger         logging.Logger
	EventPublisher events.EventPublisher
	Config         *config.Config

	// Application Services
	UserService      *services.UserApplicationService
	WarehouseService *services.WarehouseApplicationService
	MachineService   *services.MachineApplicationService
	HealthService    *services.HealthService

	// Test Context
	Ctx context.Context
}

// SetupTestSuite 设置测试套件
func SetupTestSuite(t *testing.T) *TestSuite {
	t.Helper()

	// 创建测试上下文
	ctx := context.Background()

	// 设置测试配置
	cfg := &config.Config{
		Server: config.ServerConfig{
			Port: "8080",
			Mode: "test",
		},
		Database: config.DatabaseConfig{
			URL: ":memory:", // SQLite 内存数据库用于测试
		},
		Logger: config.LoggerConfig{
			Level:  "debug",
			Format: "text",
			Output: "stdout",
		},
		Cache: config.CacheConfig{
			Type: "memory",
			TTL:  60,
		},
	}

	// 初始化基础设施
	logger, err := logging.NewLogger(&cfg.Logger)
	if err != nil {
		t.Fatalf("Failed to create logger: %v", err)
	}

	db, err := database.NewDatabase(&cfg.Database, logger)
	if err != nil {
		t.Fatalf("Failed to create database: %v", err)
	}

	cacheManager, err := cache.NewCacheManager(&cfg.Cache, logger)
	if err != nil {
		t.Fatalf("Failed to create cache manager: %v", err)
	}

	eventPublisher := events.NewInMemoryEventPublisher(logger)

	// 创建事务管理器
	transactionManager := database.NewTransactionManager(db)

	// 初始化应用服务
	userService := services.NewUserApplicationService(
		logger,
		eventPublisher,
		transactionManager,
	)

	warehouseService := services.NewWarehouseApplicationService(
		logger,
		eventPublisher,
		transactionManager,
	)

	machineService := services.NewMachineApplicationService(
		logger,
		eventPublisher,
		transactionManager,
	)

	healthService := services.NewHealthService(
		db,
		cacheManager,
		nil, // PLC Manager - 测试中可为空
		nil, // WMS Manager - 测试中可为空
		logger,
	)

	return &TestSuite{
		DB:               db,
		Cache:            cacheManager,
		Logger:           logger,
		EventPublisher:   eventPublisher,
		Config:           cfg,
		UserService:      userService,
		WarehouseService: warehouseService,
		MachineService:   machineService,
		HealthService:    healthService,
		Ctx:              ctx,
	}
}

// TeardownTestSuite 清理测试套件
func (suite *TestSuite) TeardownTestSuite(t *testing.T) {
	t.Helper()

	if suite.DB != nil {
		if err := suite.DB.Close(); err != nil {
			t.Errorf("Failed to close database: %v", err)
		}
	}

	if suite.Cache != nil {
		suite.Cache.Close()
	}
}

// TestMain 测试主函数
func TestMain(m *testing.M) {
	// 设置测试环境变量
	os.Setenv("ENV", "test")

	// 运行测试
	code := m.Run()

	// 清理
	os.Exit(code)
}

// waitForEvents 等待事件处理完成
func (suite *TestSuite) waitForEvents(timeout time.Duration) {
	// 给事件处理一些时间
	time.Sleep(timeout)
}

// createTestContext 创建带有测试信息的上下文
func (suite *TestSuite) createTestContext(testName string) context.Context {
	ctx := context.WithValue(suite.Ctx, "test_name", testName)
	ctx = context.WithValue(ctx, "request_id", generateTestRequestID())
	return ctx
}

// generateTestRequestID 生成测试请求ID
func generateTestRequestID() string {
	return "test_" + time.Now().Format("20060102150405") + "_" + randomString(8)
}

// randomString 生成随机字符串
func randomString(length int) string {
	const charset = "abcdefghijklmnopqrstuvwxyz0123456789"
	b := make([]byte, length)
	for i := range b {
		b[i] = charset[time.Now().UnixNano()%int64(len(charset))]
	}
	return string(b)
}
