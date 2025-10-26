//go:generate wire
//go:build wireinject
// +build wireinject

package main

import (
	"github.com/google/wire"

	appservices "go-backend/internal/application/services"
	integrationservice "go-backend/internal/domain/integration/service"
	inventoryservice "go-backend/internal/domain/inventory/service"
	machineservice "go-backend/internal/domain/machine/service"
	operatorservice "go-backend/internal/domain/operator/service"
	systemservice "go-backend/internal/domain/system/service"
	taskservice "go-backend/internal/domain/task/service"
	warehouseservice "go-backend/internal/domain/warehouse/service"
	workflowservice "go-backend/internal/domain/workflow/service"
	"go-backend/internal/infrastructure/config"
	"go-backend/internal/infrastructure/container"
	"go-backend/internal/infrastructure/database"
	"go-backend/internal/infrastructure/http/router"
	"go-backend/internal/infrastructure/persistence"
	"go-backend/internal/infrastructure/websocket"
	"go-backend/internal/shared/types"
	"go-backend/pkg/logger"
)

// 配置提供者集合
var ConfigSet = wire.NewSet(
	config.NewConfig,
	ProvideConfig,
	ProvideRawConfig,
)

// 基础设施提供者集合
var InfrastructureSet = wire.NewSet(
	database.NewDatabase,
	ProvideDatabase,
	ProvideGormDB,
	persistence.NewTaskRepository,
	ProvideEventBus,
	logger.NewLogger,
	container.NewContainer,
	container.NewServiceRegistry,
)

// Repository提供者集合
var RepositorySet = wire.NewSet(
	ProvideUserRepository,
	ProvideUserSessionRepository,
	ProvideUserTrayPermissionRepository,
	ProvideSystemSettingRepository,
	ProvideOperationLogRepository,
	ProvideDictionaryRepository,
	ProvideDictionaryItemRepository,
	ProvideHostInstructionRepository,
	ProvideWMSItemRepository,
	ProvideGridRepository,
	ProvideInventoryRepository,
	ProvidePLCTagRepository,
	ProvideSystemAlarmRepository,
	ProvidePLCTaskRepository,
	ProvidePermissionRepository,
)

// 应用服务提供者集合
var ApplicationServiceSet = wire.NewSet(
	ProvideEventPublisher,
	ProvideAuthenticationService,
	ProvideJWTAuthService,
	ProvideUserManagementService,
	ProvideInstructionProcessingService,
	ProvideSystemConfigService,
	ProvidePLCMonitoringService,
	ProvideAlarmManagementService,
	ProvideWarehousePLCService,
	ProvidePermissionService,
)

// 领域服务提供者集合
var DomainServiceSet = wire.NewSet(
	machineservice.NewMachineService,
	warehouseservice.NewWarehouseService,
	integrationservice.NewIntegrationService,
	systemservice.NewSystemService,
	taskservice.NewTaskService,
	inventoryservice.NewAllocationService,
	operatorservice.NewOperatorService,
	operatorservice.NewWorkloadBalancerService,
	workflowservice.NewWorkflowService,
	appservices.NewConfigService,
)

// HTTP处理器提供者集合
var HandlerSet = wire.NewSet(
	websocket.NewHub,
	ProvideHandlers,
)

// 路由提供者集合
var RouterSet = wire.NewSet(
	ProvideRouter,
)

// 应用程序提供者集合
var AppSet = wire.NewSet(
	ConfigSet,
	InfrastructureSet,
	RepositorySet,
	ApplicationServiceSet,
	DomainServiceSet,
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
