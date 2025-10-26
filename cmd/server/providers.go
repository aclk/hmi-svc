package main

import (
	"context"
	"time"

	appservices "go-backend/internal/application/services"
	"go-backend/internal/infrastructure/http/handler"
	"go-backend/internal/infrastructure/http/handlers"
	"go-backend/internal/infrastructure/http/router"
	"go-backend/internal/shared/types"
	// "go-backend/internal/application/service" // 暂时禁用
	integrationservice "go-backend/internal/domain/integration/service"
	machineservice "go-backend/internal/domain/machine/service"
	operatorservice "go-backend/internal/domain/operator/service"
	systemservice "go-backend/internal/domain/system/service"
	taskservice "go-backend/internal/domain/task/service"
	warehouserepository "go-backend/internal/domain/warehouse/repository"
	warehouseservice "go-backend/internal/domain/warehouse/service"
	wmsrepository "go-backend/internal/domain/wms/repository"
	workflowservice "go-backend/internal/domain/workflow/service"
	// orderservice "go-backend/internal/domain/order/service" // 暂时禁用

	// 新的审计模块
	auditservice "go-backend/internal/domain/audit/service"
	auditpersistence "go-backend/internal/infrastructure/persistence/audit"

	// PLC模块
	plcservice "go-backend/internal/domain/plc/service"

	// 多设备通信管理器
	devicemanager "go-backend/internal/infrastructure/external/device"

	"go-backend/internal/infrastructure/config"
	"go-backend/internal/infrastructure/container"
	"go-backend/internal/infrastructure/websocket"
	"gorm.io/gorm"
)

// ProvideAuditComponents 提供审计组件
func ProvideAuditComponents(
	db types.Database,
	logger types.Logger,
) (*auditservice.AuditService, *auditservice.AuditQueryService, *auditservice.BufferedLogWriter, *auditservice.InMemoryEventBus) {
	// 创建repository（暂时使用mock实现）
	auditRepo := auditpersistence.NewMockOperationLogRepository(logger)

	// 创建事件总线
	eventBus := auditservice.NewInMemoryEventBus(logger)

	// 创建缓冲日志写入器（缓冲区大小100，刷新间隔5秒）
	bufferedWriter := auditservice.NewBufferedLogWriter(auditRepo, logger, 100, 5*time.Second)

	// 创建查询服务
	queryService := auditservice.NewAuditQueryService(auditRepo, logger)

	// 创建审计服务
	auditService := auditservice.NewAuditService(eventBus, bufferedWriter, auditRepo, logger)

	// 启动日志消费者
	ctx := context.Background()
	auditService.StartLogConsumer(ctx, eventBus)

	return auditService, queryService, bufferedWriter, eventBus
}

// ProvidePLCComponents 提供PLC组件
func ProvidePLCComponents(
	db types.Database,
	logger types.Logger,
) *plcservice.PLCService {
	// 使用 types.Database 接口，通过 GORM 适配器
	plcService := plcservice.NewPLCService(db, logger)
	return plcService
}

// ProvideDeviceManager 提供多设备通信管理器
func ProvideDeviceManager(
	logger types.Logger,
) *devicemanager.DeviceManager {
	// 创建设备管理器配置
	config := devicemanager.DeviceManagerConfig{
		HealthCheckInterval: 30 * time.Second,
		ReconnectInterval:   5 * time.Second,
		MaxRetries:          3,
		AutoReconnect:       true,
	}

	// 创建设备管理器
	deviceManager := devicemanager.NewDeviceManager(config, logger)

	return deviceManager
}

// ProvideHandlers 提供处理器列表
func ProvideHandlers(
	authService types.AuthService,
	machineService *machineservice.Service,
	warehouseService *warehouseservice.Service,
	integrationService *integrationservice.Service,
	systemService *systemservice.Service,
	taskService taskservice.TaskService,
	// inventoryService service.InventoryService, // 暂时禁用
	operatorService operatorservice.OperatorService,
	workloadBalancerService operatorservice.WorkloadBalancerService,
	workflowService workflowservice.WorkflowService,
	// orderService orderservice.OrderService, // 暂时禁用
	registry *container.ServiceRegistry,
	wsHub *websocket.Hub,
	containerSvc *container.Container,
	db types.Database,
	logger types.Logger,
	configService *appservices.ConfigService,
	gormDB *gorm.DB,
	// V2 Application Services
	authenticationService *appservices.AuthenticationService,
	userManagementService *appservices.UserManagementService,
	instructionProcessingService *appservices.InstructionProcessingService,
	systemConfigService *appservices.SystemConfigService,
	plcMonitoringService *appservices.PLCMonitoringService,
	alarmManagementService *appservices.AlarmManagementService,
	permissionService *appservices.PermissionService,
	gridRepository warehouserepository.GridRepository,
	inventoryRepository warehouserepository.InventoryRepository,
	wmsItemRepository wmsrepository.WMSItemRepository,
) []types.Handler {
	// 创建审计组件
	auditService, queryService, _, _ := ProvideAuditComponents(db, logger)

	// 创建PLC组件
	plcService := ProvidePLCComponents(db, logger)

	// 创建多设备通信管理器
	deviceManager := ProvideDeviceManager(logger)

	// 创建架构优化组件（简化版本，暂不集成到处理器中）
	// TODO: 后续添加监控和追踪处理器

	trayStore, err := appservices.NewGormTrayStore(gormDB)
	if err != nil {
		logger.Warn("init tray store failed", err)
		trayStore = nil
	}
	trayCapabilityService := appservices.NewTrayCapabilityService(configService, trayStore)
	machineCapabilityService := appservices.NewMachineCapabilityService(configService)

	// 创建WebSocket管理器 (暂时简化)
	/*
	wsConfig := &websocket.Config{
		MaxConnections:       1000,
		MaxGroupSize:         100,
		SessionTimeout:       24 * time.Hour,
		HeartbeatInterval:    30 * time.Second,
		MetricsUpdateInterval: 60 * time.Second,
		EnableMetrics:        true,
		EnableHeartbeat:      true,
	}
	wsManager := websocket.NewManager(wsHub, wsConfig)
	*/

	handlerList := []types.Handler{
		handlers.NewConfigHandler(configService, logger),
		handlers.NewAuthHandler(authService, logger),
		handlers.NewMachineHandler(machineService, logger, configService, machineCapabilityService),
		handlers.NewWarehouseHandler(warehouseService, logger, configService),
		handlers.NewIntegrationHandler(integrationService, logger),
		handlers.NewSystemHandler(containerSvc, logger, wsHub),
		handlers.NewHealthHandler(registry, logger),
		handlers.NewWebSocketHandler(wsHub, logger),
		// WebSocket高级功能处理器 (暂时禁用)
		// handlers.NewEnhancedWebSocketHandler(wsHub, wsManager, logger),
		handlers.NewTrayHandler(logger, configService, trayCapabilityService),
		// 使用新的审计处理器替换简单的操作日志处理器
		handlers.NewAuditHandler(queryService, auditService, logger),
		// PLC数据访问处理器
		handlers.NewPLCHandler(plcService, logger, configService),
		// 多设备通信管理处理器
		handlers.NewMultiDeviceHandler(deviceManager, logger),
		handler.NewTaskHandler(taskService, logger),
		// handler.NewInventoryHandler(inventoryService, logger), // 暂时禁用
		// handler.NewOperatorHandler(operatorService, workloadBalancerService, logger), // 暂时禁用
		handler.NewWorkflowHandler(workflowService, logger),
		// handler.NewOrderHandler(orderService, logger), // 暂时禁用
		// V2 API Handlers
		handlers.NewAuthV2Handler(authenticationService),
		handlers.NewUserHandler(userManagementService),
		handlers.NewInstructionHandler(instructionProcessingService),
		handlers.NewSystemConfigV2Handler(systemConfigService),
		handlers.NewPLCMonitoringHandler(plcMonitoringService),
		handlers.NewAlarmV2Handler(alarmManagementService),
		// Permission System Handlers (暂时禁用)
		// handlers.NewPermissionHandler(permissionService, logger),
		handlers.NewQueueHandler(instructionProcessingService, logger),
		handlers.NewWMSIntegrationHandler(logger, gridRepository, inventoryRepository, wmsItemRepository),
	}

	return handlerList
}

// ProvideRouter 提供路由器
func ProvideRouter(
	handlers []types.Handler,
	config *config.AppConfig,
	logger types.Logger,
) *router.Router {
	return router.NewRouter(handlers, config, logger)
}
