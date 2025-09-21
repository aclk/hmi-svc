package main

import (
	"go-backend/internal/infrastructure/http/handlers"
	"go-backend/internal/infrastructure/http/handler"
	"go-backend/internal/infrastructure/http/router"
	"go-backend/internal/shared/types"
	// "go-backend/internal/application/service" // 暂时禁用
	machineservice "go-backend/internal/domain/machine/service"
	warehouseservice "go-backend/internal/domain/warehouse/service"
	integrationservice "go-backend/internal/domain/integration/service"
	systemservice "go-backend/internal/domain/system/service"
	taskservice "go-backend/internal/domain/task/service"
	operatorservice "go-backend/internal/domain/operator/service"
	workflowservice "go-backend/internal/domain/workflow/service"
	// orderservice "go-backend/internal/domain/order/service" // 暂时禁用
	"go-backend/internal/infrastructure/container"
	"go-backend/internal/infrastructure/websocket"
	"go-backend/internal/infrastructure/config"
)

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
	logger types.Logger,
) []types.Handler {
	return []types.Handler{
		handlers.NewAuthHandler(authService, logger),
		handlers.NewMachineHandler(machineService, logger),
		handlers.NewWarehouseHandler(warehouseService, logger),
		handlers.NewIntegrationHandler(integrationService, logger),
		handlers.NewSystemHandler(containerSvc, logger, wsHub),
		handlers.NewHealthHandler(registry, logger),
		handlers.NewWebSocketHandler(wsHub, logger),
		handler.NewTaskHandler(taskService, logger),
		// handler.NewInventoryHandler(inventoryService, logger), // 暂时禁用
		// handler.NewOperatorHandler(operatorService, workloadBalancerService, logger), // 暂时禁用
		handler.NewWorkflowHandler(workflowService, logger),
		// handler.NewOrderHandler(orderService, logger), // 暂时禁用
	}
}

// ProvideRouter 提供路由器
func ProvideRouter(
	handlers []types.Handler,
	config *config.AppConfig,
	logger types.Logger,
) *router.Router {
	return router.NewRouter(handlers, config, logger)
}