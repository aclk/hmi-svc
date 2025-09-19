//go:build wireinject
// +build wireinject

package main

import (
	"github.com/google/wire"

	"go-backend/internal/application/services"
	"go-backend/internal/domain/auth/service"
	"go-backend/internal/domain/machine/service"
	"go-backend/internal/domain/warehouse/service"
	"go-backend/internal/domain/integration/service"
	"go-backend/internal/domain/system/service"
	"go-backend/internal/infrastructure/config"
	"go-backend/internal/infrastructure/database"
	"go-backend/internal/infrastructure/http/handlers"
	"go-backend/internal/infrastructure/http/router"
	"go-backend/internal/infrastructure/container"
	"go-backend/pkg/logger"
	"go-backend/pkg/validator"
)

// 配置提供者集合
var ConfigSet = wire.NewSet(
	config.NewConfig,
	wire.Bind(new(types.Config), new(*config.AppConfig)),
)

// 基础设施提供者集合
var InfrastructureSet = wire.NewSet(
	// 数据库
	database.NewDatabase,
	wire.Bind(new(types.Database), new(*database.DB)),

	// 日志
	logger.NewLogger,
	wire.Bind(new(types.Logger), new(*logger.Logger)),

	// 验证器
	validator.NewValidator,
	wire.Bind(new(types.ValidatorService), new(*validator.Service)),

	// 容器
	container.NewContainer,
	container.NewServiceRegistry,
)

// 领域服务提供者集合
var DomainServiceSet = wire.NewSet(
	// 认证领域
	authservice.NewAuthService,
	wire.Bind(new(types.AuthService), new(*authservice.Service)),

	// 机器控制领域
	machineservice.NewMachineService,

	// 仓储管理领域
	warehouseservice.NewWarehouseService,

	// 第三方集成领域
	integrationservice.NewIntegrationService,

	// 系统管理领域
	systemservice.NewSystemService,
)

// 应用服务提供者集合
var ApplicationServiceSet = wire.NewSet(
	services.NewCommandBus,
	services.NewQueryBus,
	services.NewEventBus,
)

// HTTP处理器提供者集合
var HandlerSet = wire.NewSet(
	// 认证处理器
	handlers.NewAuthHandler,

	// 机器控制处理器
	handlers.NewMachineHandler,

	// 仓储管理处理器
	handlers.NewWarehouseHandler,

	// 第三方集成处理器
	handlers.NewIntegrationHandler,

	// 系统管理处理器
	handlers.NewSystemHandler,

	// 健康检查处理器
	handlers.NewHealthHandler,
)

// 路由提供者集合
var RouterSet = wire.NewSet(
	router.NewRouter,
)

// 应用程序提供者集合
var AppSet = wire.NewSet(
	ConfigSet,
	InfrastructureSet,
	DomainServiceSet,
	ApplicationServiceSet,
	HandlerSet,
	RouterSet,
	NewApplication,
)

// Application 应用程序结构
type Application struct {
	Config   types.Config
	Router   *router.Router
	Registry *container.ServiceRegistry
	Logger   types.Logger
}

// NewApplication 创建新的应用程序实例
func NewApplication(
	config types.Config,
	router *router.Router,
	registry *container.ServiceRegistry,
	logger types.Logger,
) *Application {
	return &Application{
		Config:   config,
		Router:   router,
		Registry: registry,
		Logger:   logger,
	}
}

// InitializeApplication 初始化应用程序
func InitializeApplication() (*Application, error) {
	wire.Build(AppSet)
	return &Application{}, nil
}

// 提供者函数

// ProvideAuthHandler 提供认证处理器
func ProvideAuthHandler(authService types.AuthService, logger types.Logger) *handlers.AuthHandler {
	return handlers.NewAuthHandler(authService, logger)
}

// ProvideMachineHandler 提供机器控制处理器
func ProvideMachineHandler(machineService *machineservice.Service, logger types.Logger) *handlers.MachineHandler {
	return handlers.NewMachineHandler(machineService, logger)
}

// ProvideWarehouseHandler 提供仓储管理处理器
func ProvideWarehouseHandler(warehouseService *warehouseservice.Service, logger types.Logger) *handlers.WarehouseHandler {
	return handlers.NewWarehouseHandler(warehouseService, logger)
}

// ProvideIntegrationHandler 提供第三方集成处理器
func ProvideIntegrationHandler(integrationService *integrationservice.Service, logger types.Logger) *handlers.IntegrationHandler {
	return handlers.NewIntegrationHandler(integrationService, logger)
}

// ProvideSystemHandler 提供系统管理处理器
func ProvideSystemHandler(systemService *systemservice.Service, logger types.Logger) *handlers.SystemHandler {
	return handlers.NewSystemHandler(systemService, logger)
}

// ProvideHealthHandler 提供健康检查处理器
func ProvideHealthHandler(registry *container.ServiceRegistry, logger types.Logger) *handlers.HealthHandler {
	return handlers.NewHealthHandler(registry, logger)
}

// ProvideRouter 提供路由器
func ProvideRouter(
	authHandler *handlers.AuthHandler,
	machineHandler *handlers.MachineHandler,
	warehouseHandler *handlers.WarehouseHandler,
	integrationHandler *handlers.IntegrationHandler,
	systemHandler *handlers.SystemHandler,
	healthHandler *handlers.HealthHandler,
	config types.Config,
	logger types.Logger,
) *router.Router {
	return router.NewRouter(
		[]types.Handler{
			authHandler,
			machineHandler,
			warehouseHandler,
			integrationHandler,
			systemHandler,
			healthHandler,
		},
		config,
		logger,
	)
}

// ProvideServiceRegistry 提供服务注册表
func ProvideServiceRegistry(
	container *container.Container,
	config types.Config,
	database types.Database,
	logger types.Logger,
	validator types.ValidatorService,
	authService types.AuthService,
) *container.ServiceRegistry {
	registry := container.NewServiceRegistry(container)

	// 注册所有服务到容器
	registry.RegisterService("config", config)
	registry.RegisterService("database", database)
	registry.RegisterService("logger", logger)
	registry.RegisterService("validator", validator)
	registry.RegisterService("auth_service", authService)

	return registry
}

// 高级依赖注入配置

// DatabaseProviderSet 数据库相关提供者
var DatabaseProviderSet = wire.NewSet(
	database.NewConnection,
	database.NewMigrator,
	database.NewDatabase,
)

// CacheProviderSet 缓存相关提供者
var CacheProviderSet = wire.NewSet(
	cache.NewRedisCache,
	wire.Bind(new(types.Cache), new(*cache.RedisCache)),
)

// MetricsProviderSet 指标相关提供者
var MetricsProviderSet = wire.NewSet(
	metrics.NewPrometheusMetrics,
	wire.Bind(new(types.Metrics), new(*metrics.PrometheusMetrics)),
)

// ExternalServiceProviderSet 外部服务提供者
var ExternalServiceProviderSet = wire.NewSet(
	external.NewPLCService,
	external.NewWMSService,
	external.NewWebSocketService,
)

// 完整的提供者集合（包含所有可选依赖）
var FullAppSet = wire.NewSet(
	ConfigSet,
	InfrastructureSet,
	DatabaseProviderSet,
	CacheProviderSet,
	MetricsProviderSet,
	ExternalServiceProviderSet,
	DomainServiceSet,
	ApplicationServiceSet,
	HandlerSet,
	RouterSet,
	NewApplication,
)

// InitializeFullApplication 初始化完整的应用程序（包含所有可选组件）
func InitializeFullApplication() (*Application, error) {
	wire.Build(FullAppSet)
	return &Application{}, nil
}

// 测试专用的提供者集合
var TestAppSet = wire.NewSet(
	config.NewTestConfig,
	database.NewTestDatabase,
	logger.NewTestLogger,
	validator.NewValidator,
	// 使用模拟服务
	mockservices.NewMockAuthService,
	mockservices.NewMockMachineService,
	// ... 其他模拟服务
	NewTestApplication,
)

// TestApplication 测试应用程序
type TestApplication struct {
	*Application
	// 测试专用字段
	TestDB types.Database
}

// NewTestApplication 创建测试应用程序
func NewTestApplication(app *Application, testDB types.Database) *TestApplication {
	return &TestApplication{
		Application: app,
		TestDB:      testDB,
	}
}

// InitializeTestApplication 初始化测试应用程序
func InitializeTestApplication() (*TestApplication, error) {
	wire.Build(TestAppSet)
	return &TestApplication{}, nil
}