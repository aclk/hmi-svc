package handlers

import (
	"context"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"

	"go-backend/internal/application/services"
	"go-backend/internal/infrastructure/http/helpers"
	"go-backend/internal/shared/types"
	"go-backend/pkg/response"
)

// WarehouseServiceInterface 仓储服务接口
type WarehouseServiceInterface interface {
	ProcessInbound(ctx context.Context, cmd *services.GridInboundCommand) (*services.GridInboundResult, error)
	ProcessOutbound(ctx context.Context, cmd *services.GridOutboundCommand) (*services.GridOutboundResult, error)
	ClearGrid(ctx context.Context, cmd *services.ClearGridCommand) (*services.ClearGridResult, error)
	GetGridStatus(ctx context.Context, query *services.GetGridStatusQuery) (*services.GridStatusDTO, error)
	CallTray(ctx context.Context, cmd *services.CallTrayCommand) (*services.CallTrayResult, error)
	CallInventoryItem(ctx context.Context, cmd *services.CallInventoryItemCommand) (*services.CallInventoryItemResult, error)
}

// WarehouseHandler 仓储管理处理器
type WarehouseHandler struct {
	warehouseService WarehouseServiceInterface
	logger           types.Logger
	configService    *services.ConfigService
}

// NewWarehouseHandler 创建仓储管理处理器
func NewWarehouseHandler(warehouseService interface{}, logger types.Logger, configService *services.ConfigService) *WarehouseHandler {
	// 尝试类型断言
	var svc WarehouseServiceInterface
	if appSvc, ok := warehouseService.(*services.WarehouseApplicationService); ok {
		svc = appSvc
	} else {
		// 如果是其他实现，创建一个适配器
		svc = &warehouseServiceAdapter{service: warehouseService}
	}

	return &WarehouseHandler{
		warehouseService: svc,
		logger:           logger,
		configService:    configService,
	}
}

// warehouseServiceAdapter 适配器，将任何服务转换为接口
type warehouseServiceAdapter struct {
	service interface{}
}

func (a *warehouseServiceAdapter) ProcessInbound(ctx context.Context, cmd *services.GridInboundCommand) (*services.GridInboundResult, error) {
	// 暂时返回模拟数据，待实际服务实现后替换
	return &services.GridInboundResult{
		GridID:        cmd.GridID,
		ExportID:      cmd.ExportID,
		InboundQty:    cmd.InboundQty,
		ItemCode:      cmd.ItemCode,
		Status:        "queued",
		Message:       "Inbound operation queued (adapter mode)",
		QueueID:       "Q-ADAPTER-" + cmd.GridID,
		EstimatedTime: "30s",
		ProcessedAt:   time.Now(),
	}, nil
}

func (a *warehouseServiceAdapter) ProcessOutbound(ctx context.Context, cmd *services.GridOutboundCommand) (*services.GridOutboundResult, error) {
	return &services.GridOutboundResult{
		GridID:        cmd.GridID,
		ExportID:      cmd.ExportID,
		OutboundQty:   cmd.OutboundQty,
		Status:        "queued",
		Message:       "Outbound operation queued (adapter mode)",
		QueueID:       "Q-ADAPTER-" + cmd.GridID,
		EstimatedTime: "30s",
		ProcessedAt:   time.Now(),
	}, nil
}

func (a *warehouseServiceAdapter) ClearGrid(ctx context.Context, cmd *services.ClearGridCommand) (*services.ClearGridResult, error) {
	return &services.ClearGridResult{
		GridID:       cmd.GridID,
		Status:       "completed",
		Reason:       cmd.Reason,
		Message:      "Grid cleared (adapter mode)",
		ClearedAt:    time.Now(),
		PrevQuantity: 0,
	}, nil
}

func (a *warehouseServiceAdapter) GetGridStatus(ctx context.Context, query *services.GetGridStatusQuery) (*services.GridStatusDTO, error) {
	return &services.GridStatusDTO{
		GridID:      1,
		GridCode:    "A1-01",
		Status:      "occupied",
		TrayCode:    "T001",
		ItemCode:    "ITEM001",
		ItemName:    "Sample Item (adapter)",
		Quantity:    10,
		Capacity:    100,
		Utilization: 10.0,
		LastUpdated: time.Now().Format(time.RFC3339),
		Metadata:    map[string]interface{}{"mode": "adapter"},
	}, nil
}

func (a *warehouseServiceAdapter) CallTray(ctx context.Context, cmd *services.CallTrayCommand) (*services.CallTrayResult, error) {
	return &services.CallTrayResult{
		TrayCode:       cmd.TrayCode,
		TargetLocation: cmd.TargetLocation,
		ExportID:       cmd.ExportID,
		Priority:       cmd.Priority,
		Status:         "queued",
		Message:        "Tray call queued (adapter mode)",
		QueueID:        "Q-ADAPTER-" + cmd.TrayCode,
		EstimatedTime:  "30s",
		CalledAt:       time.Now(),
	}, nil
}

func (a *warehouseServiceAdapter) CallInventoryItem(ctx context.Context, cmd *services.CallInventoryItemCommand) (*services.CallInventoryItemResult, error) {
	return &services.CallInventoryItemResult{
		ItemCode:      cmd.ItemCode,
		UserID:        cmd.UserID,
		ExportID:      cmd.ExportID,
		Quantity:      cmd.Quantity,
		Status:        "queued",
		Message:       "Item call queued (adapter mode)",
		TrayCode:      "T001",
		GridCode:      "A1-01",
		QueueID:       "Q-ADAPTER-" + cmd.ItemCode,
		EstimatedTime: "45s",
		CalledAt:      time.Now(),
	}, nil
}

func (h *WarehouseHandler) capabilityContext(c *gin.Context) (map[string]interface{}, bool, bool) {
	config, ok := helpers.RequireCapability(c, h.logger, h.configService, services.CapabilityInventory)
	if !ok {
		return nil, false, false
	}
	return config, helpers.SimulationEnabled(config), true
}

func (h *WarehouseHandler) withSimulation(c *gin.Context, fn func(simulation bool)) {
	_, simulation, ok := h.capabilityContext(c)
	if !ok {
		return
	}
	fn(simulation)
}

// RegisterRoutes 注册路由
func (h *WarehouseHandler) RegisterRoutes(group types.RouteGroup) {
	// 网格管理路由
	grids := group.Group("/grids")
	grids.GET("", h.ListGrids)                // 获取网格列表
	grids.POST("", h.CreateGrid)              // 创建网格
	grids.GET("/:id", h.GetGrid)              // 获取单个网格
	grids.PUT("/:id", h.UpdateGrid)           // 更新网格
	grids.DELETE("/:id", h.DeleteGrid)        // 删除网格
	grids.POST("/:id/occupy", h.OccupyGrid)   // 占用网格
	grids.POST("/:id/release", h.ReleaseGrid) // 释放网格

	// Phase 1 新增：库位出入库操作
	grids.POST("/:id/inbound", h.GridInbound)   // 库位入库
	grids.POST("/:id/outbound", h.GridOutbound) // 库位出库
	grids.POST("/:id/clear", h.ClearGrid)       // 库位清空
	grids.GET("/:id/status", h.GetGridStatus)   // 库位状态查询

	// 托盘管理路由
	trays := group.Group("/trays")
	trays.GET("", h.ListTrays)            // 获取托盘列表
	trays.POST("", h.CreateTray)          // 创建托盘
	trays.GET("/:code", h.GetTray)        // 获取单个托盘
	trays.PUT("/:code", h.UpdateTray)     // 更新托盘
	trays.DELETE("/:code", h.DeleteTray)  // 删除托盘
	trays.POST("/:code/move", h.MoveTray) // 移动托盘

	// Phase 1 新增：托盘呼叫
	trays.POST("/:code/call", h.CallTray) // 呼叫托盘到指定位置

	// 库存管理路由
	inventory := group.Group("/inventory")
	inventory.GET("", h.ListInventory)                     // 获取库存列表
	inventory.GET("/:itemCode", h.GetInventoryItem)        // 获取库存项目
	inventory.POST("/:itemCode/adjust", h.AdjustInventory) // 调整库存
	inventory.GET("/reports", h.GetInventoryReports)       // 获取库存报告

	// Phase 1 新增：货物呼叫
	inventory.POST("/:itemCode/call", h.CallInventoryItem) // 呼叫货物

}

// Grid 网格模型
type Grid struct {
	ID         uint   `json:"id" example:"1"`
	Code       string `json:"code" example:"A1-01"`
	Level      int    `json:"level" example:"1"`
	Position   int    `json:"position" example:"1"`
	Status     string `json:"status" example:"empty"`
	TrayCode   string `json:"tray_code,omitempty" example:"T001"`
	Capacity   int    `json:"capacity" example:"100"`
	Width      int    `json:"width" example:"600"`
	Height     int    `json:"height" example:"400"`
	Depth      int    `json:"depth" example:"800"`
	Weight     int    `json:"weight" example:"50"`
	MaxWeight  int    `json:"max_weight" example:"500"`
	CreatedAt  string `json:"created_at" example:"2023-01-01T00:00:00Z"`
	UpdatedAt  string `json:"updated_at" example:"2023-01-01T00:00:00Z"`
	Simulation bool   `json:"simulation"`
}

// Tray 托盘模型
type Tray struct {
	Code        string                 `json:"code" example:"T001"`
	Type        string                 `json:"type" example:"standard"`
	Status      string                 `json:"status" example:"active"`
	GridCode    string                 `json:"grid_code,omitempty" example:"A1-01"`
	Items       []InventoryItem        `json:"items"`
	Weight      int                    `json:"weight" example:"25"`
	MaxWeight   int                    `json:"max_weight" example:"100"`
	Dimensions  map[string]int         `json:"dimensions"`
	Metadata    map[string]interface{} `json:"metadata,omitempty"`
	CreatedAt   string                 `json:"created_at" example:"2023-01-01T00:00:00Z"`
	UpdatedAt   string                 `json:"updated_at" example:"2023-01-01T00:00:00Z"`
	LastMovedAt *string                `json:"last_moved_at,omitempty" example:"2023-01-01T01:00:00Z"`
	Simulation  bool                   `json:"simulation"`
}

// InventoryItem 库存项目
type InventoryItem struct {
	ItemCode    string                 `json:"item_code" example:"ITEM001"`
	Name        string                 `json:"name" example:"Sample Item"`
	Quantity    int                    `json:"quantity" example:"10"`
	Unit        string                 `json:"unit" example:"pcs"`
	BatchNumber string                 `json:"batch_number,omitempty" example:"B20230101"`
	ExpiryDate  *string                `json:"expiry_date,omitempty" example:"2024-01-01"`
	Metadata    map[string]interface{} `json:"metadata,omitempty"`
	Simulation  bool                   `json:"simulation"`
}

// TrayListResult 托盘列表响应
type TrayListResult struct {
	Items      []Tray `json:"items"`
	Total      int    `json:"total"`
	Page       int    `json:"page"`
	Size       int    `json:"size"`
	Simulation bool   `json:"simulation"`
}

// CreateTrayRequest 创建托盘请求
type CreateTrayRequest struct {
	Code       string          `json:"code" binding:"required"`
	Type       string          `json:"type" binding:"required"`
	Status     string          `json:"status" binding:"required"`
	GridCode   string          `json:"grid_code"`
	Weight     int             `json:"weight"`
	MaxWeight  int             `json:"max_weight"`
	Dimensions map[string]int  `json:"dimensions"`
	Items      []InventoryItem `json:"items"`
}

// UpdateTrayRequest 更新托盘请求
type UpdateTrayRequest struct {
	Type       *string         `json:"type"`
	Status     *string         `json:"status"`
	GridCode   *string         `json:"grid_code"`
	Weight     *int            `json:"weight"`
	MaxWeight  *int            `json:"max_weight"`
	Dimensions map[string]int  `json:"dimensions"`
	Items      []InventoryItem `json:"items"`
}

// InventoryItemResponse 库存项目响应
type InventoryItemResponse struct {
	ID                string                 `json:"id" example:"inv_001"`
	ItemCode          string                 `json:"item_code" example:"SKU001"`
	ItemName          string                 `json:"item_name" example:"钢材原料A型"`
	ItemType          string                 `json:"item_type" example:"material"`
	Category          string                 `json:"category" example:"material"`
	Unit              string                 `json:"unit" example:"kg"`
	TotalQuantity     int                    `json:"total_quantity" example:"100"`
	AvailableQuantity int                    `json:"available_quantity" example:"80"`
	ReservedQuantity  int                    `json:"reserved_quantity" example:"20"`
	Location          string                 `json:"location" example:"A区"`
	Position          string                 `json:"position" example:"A-01-05"`
	BatchNumber       string                 `json:"batch_number,omitempty" example:"B20240101"`
	ExpiryDate        string                 `json:"expiry_date,omitempty" example:"2024-12-31"`
	Supplier          string                 `json:"supplier,omitempty" example:"供应商A"`
	Cost              float64                `json:"cost,omitempty" example:"150.50"`
	LastUpdated       string                 `json:"last_updated" example:"2024-09-22T10:30:00Z"`
	CreatedAt         string                 `json:"created_at" example:"2024-09-20T08:00:00Z"`
	Metadata          map[string]interface{} `json:"metadata,omitempty"`
	Simulation        bool                   `json:"simulation"`
}

// InventoryListResponse 库存列表响应
type InventoryListResponse struct {
	Items      []InventoryItemResponse `json:"items"`
	Total      int                     `json:"total" example:"5"`
	Page       int                     `json:"page" example:"1"`
	Size       int                     `json:"size" example:"20"`
	Simulation bool                    `json:"simulation"`
}

// CreateGridRequest 创建网格请求
type CreateGridRequest struct {
	Code      string `json:"code" binding:"required,min=3,max=20" example:"A1-01"`
	Level     int    `json:"level" binding:"required,min=1,max=50" example:"1"`
	Position  int    `json:"position" binding:"required,min=1,max=100" example:"1"`
	Capacity  int    `json:"capacity" binding:"required,min=1" example:"100"`
	Width     int    `json:"width" binding:"required,min=1" example:"600"`
	Height    int    `json:"height" binding:"required,min=1" example:"400"`
	Depth     int    `json:"depth" binding:"required,min=1" example:"800"`
	MaxWeight int    `json:"max_weight" binding:"required,min=1" example:"500"`
}

// UpdateGridRequest 更新网格请求
type UpdateGridRequest struct {
	Capacity  *int `json:"capacity,omitempty" binding:"omitempty,min=1" example:"120"`
	MaxWeight *int `json:"max_weight,omitempty" binding:"omitempty,min=1" example:"600"`
}

// OccupyGridRequest 占用网格请求
type OccupyGridRequest struct {
	TrayCode string `json:"tray_code" binding:"required" example:"T001"`
}

// MoveTrayRequest 移动托盘请求
type MoveTrayRequest struct {
	FromGrid string `json:"from_grid" binding:"required" example:"A1-01"`
	ToGrid   string `json:"to_grid" binding:"required" example:"A1-02"`
}

// AdjustInventoryRequest 调整库存请求
type AdjustInventoryRequest struct {
	Type        string `json:"type" binding:"required,oneof=increase decrease" example:"increase"`
	Quantity    int    `json:"quantity" binding:"required,min=1" example:"5"`
	Reason      string `json:"reason" binding:"required,max=200" example:"Stock adjustment"`
	BatchNumber string `json:"batch_number,omitempty" example:"B20230101"`
}

// Phase 1: 出入库相关请求模型

// GridInboundRequest 库位入库请求
type GridInboundRequest struct {
	ExportID     int64  `json:"export_id" binding:"required" example:"3132906821853696"`
	InboundQty   int    `json:"inbound_quantity" binding:"required,min=1" example:"20"`
	ItemCode     string `json:"item_code,omitempty" example:"ITEM001"`
	BatchNumber  string `json:"batch_number,omitempty" example:"B20230101"`
	ExpiryDate   string `json:"expiry_date,omitempty" example:"2024-12-31"`
	ProductionDate string `json:"production_date,omitempty" example:"2023-01-01"`
}

// GridOutboundRequest 库位出库请求
type GridOutboundRequest struct {
	ExportID    int64 `json:"export_id" binding:"required" example:"3132906821853696"`
	OutboundQty int   `json:"outbound_quantity" binding:"required,min=1" example:"10"`
}

// ClearGridRequest 清空库位请求
type ClearGridRequest struct {
	Reason string `json:"reason,omitempty" example:"Inventory recount"`
}

// CallTrayRequest 呼叫托盘请求
type CallTrayRequest struct {
	TargetLocation string `json:"target_location" binding:"required" example:"EXIT_A"`
	ExportID       int64  `json:"export_id,omitempty" example:"3132906821853696"`
	Priority       int    `json:"priority,omitempty" example:"1"`
}

// CallInventoryItemRequest 呼叫货物请求
type CallInventoryItemRequest struct {
	UserID   int64 `json:"user_id" binding:"required" example:"123"`
	ExportID int64 `json:"export_id" binding:"required" example:"3132906821853696"`
	Quantity int   `json:"quantity,omitempty" example:"5"`
}

// GridStatusResponse 库位状态响应
type GridStatusResponse struct {
	GridID         uint                   `json:"grid_id" example:"1"`
	GridCode       string                 `json:"grid_code" example:"A1-01"`
	Status         string                 `json:"status" example:"occupied"`
	TrayCode       string                 `json:"tray_code,omitempty" example:"T001"`
	ItemCode       string                 `json:"item_code,omitempty" example:"ITEM001"`
	ItemName       string                 `json:"item_name,omitempty" example:"Sample Item"`
	Quantity       int                    `json:"quantity" example:"10"`
	Capacity       int                    `json:"capacity" example:"100"`
	Utilization    float64                `json:"utilization" example:"10.0"`
	LastUpdated    string                 `json:"last_updated" example:"2023-01-01T00:00:00Z"`
	Metadata       map[string]interface{} `json:"metadata,omitempty"`
	Simulation     bool                   `json:"simulation"`
}

func (h *WarehouseHandler) ListGrids(c *gin.Context) {
	h.withSimulation(c, func(simulation bool) {
		page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
		size, _ := strconv.Atoi(c.DefaultQuery("size", "10"))
		status := c.Query("status")
		levelStr := c.Query("level")

		if page < 1 {
			page = 1
		}
		if size < 1 || size > 100 {
			size = 10
		}

		grids := []Grid{
			{
				ID:        1,
				Code:      "A1-01",
				Level:     1,
				Position:  1,
				Status:    "occupied",
				TrayCode:  "T001",
				Capacity:  100,
				Width:     600,
				Height:    400,
				Depth:     800,
				Weight:    50,
				MaxWeight: 500,
				CreatedAt: "2023-01-01T00:00:00Z",
				UpdatedAt: "2023-01-01T00:00:00Z",
			},
			{
				ID:        2,
				Code:      "A1-02",
				Level:     1,
				Position:  2,
				Status:    "empty",
				Capacity:  100,
				Width:     600,
				Height:    400,
				Depth:     800,
				Weight:    0,
				MaxWeight: 500,
				CreatedAt: "2023-01-01T00:00:00Z",
				UpdatedAt: "2023-01-01T00:00:00Z",
			},
		}

		var filteredGrids []Grid
		for _, grid := range grids {
			if status != "" && grid.Status != status {
				continue
			}
			if levelStr != "" {
				level, err := strconv.Atoi(levelStr)
				if err == nil && grid.Level != level {
					continue
				}
			}
			grid.Simulation = simulation
			filteredGrids = append(filteredGrids, grid)
		}

		total := len(filteredGrids)
		start := (page - 1) * size
		end := start + size

		if start >= total {
			filteredGrids = []Grid{}
		} else {
			if end > total {
				end = total
			}
			filteredGrids = filteredGrids[start:end]
		}

		payload := struct {
			Items      []Grid `json:"items"`
			Simulation bool   `json:"simulation"`
		}{filteredGrids, simulation}

		builder := response.NewBuilder(c).Success()
		builder.SetPagination(page, size, int64(total))
		builder.Data(payload).OK()
	})
}

// GetGrid 获取单个网格
// @Summary 获取网格详情
// @Description 根据ID获取网格的详细信息
// @Tags 仓储管理
// @Security ApiKeyAuth
// @Produce json
// @Param id path int true "网格ID"
// @Success 200 {object} response.Response{data=Grid} "获取成功"
// @Failure 400 {object} response.Response "请求参数错误"
// @Failure 404 {object} response.Response "网格不存在"
// @Failure 500 {object} response.Response "内部错误"
// @Router /api/v1/grids/{id} [get]
func (h *WarehouseHandler) GetGrid(c *gin.Context) {
	h.withSimulation(c, func(simulation bool) {
		idStr := c.Param("id")
		id, err := strconv.ParseUint(idStr, 10, 32)
		if err != nil {
			response.BadRequest(c, "Invalid grid ID", "Grid ID must be a positive integer")
			return
		}

		if id == 1 {
			grid := Grid{
				ID:        1,
				Code:      "A1-01",
				Level:     1,
				Position:  1,
				Status:    "occupied",
				TrayCode:  "T001",
				Capacity:  100,
				Width:     600,
				Height:    400,
				Depth:     800,
				Weight:    50,
				MaxWeight: 500,
				CreatedAt: "2023-01-01T00:00:00Z",
				UpdatedAt: "2023-01-01T00:00:00Z",
			}
			grid.Simulation = simulation
			grid.Simulation = simulation
			response.Success(c, grid)
			return
		}

		response.NotFound(c, "Grid not found")
	})
}

// CreateGrid 创建网格
// @Summary 创建新网格
// @Description 在仓库中创建新的存储网格
// @Tags 仓储管理
// @Security ApiKeyAuth
// @Accept json
// @Produce json
// @Param request body CreateGridRequest true "创建网格请求"
// @Success 201 {object} response.Response{data=Grid} "创建成功"
// @Failure 400 {object} response.Response "请求参数错误"
// @Failure 409 {object} response.Response "网格已存在"
// @Failure 500 {object} response.Response "内部错误"
// @Router /api/v1/grids [post]
func (h *WarehouseHandler) CreateGrid(c *gin.Context) {
	h.withSimulation(c, func(simulation bool) {
		var req CreateGridRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			response.BadRequest(c, "Invalid request parameters", err.Error())
			return
		}

		grid := Grid{
			ID:         3,
			Code:       req.Code,
			Level:      req.Level,
			Position:   req.Position,
			Status:     "empty",
			Capacity:   req.Capacity,
			Width:      req.Width,
			Height:     req.Height,
			Depth:      req.Depth,
			Weight:     0,
			MaxWeight:  req.MaxWeight,
			CreatedAt:  "2023-01-01T00:00:00Z",
			UpdatedAt:  "2023-01-01T00:00:00Z",
			Simulation: simulation,
		}

		h.logger.Info("Grid created successfully", map[string]interface{}{
			"grid_id":   grid.ID,
			"grid_code": grid.Code,
			"level":     grid.Level,
			"position":  grid.Position,
		})

		response.Created(c, grid)
	})
}

// UpdateGrid 更新网格
func (h *WarehouseHandler) UpdateGrid(c *gin.Context) {
	h.withSimulation(c, func(simulation bool) {
		idStr := c.Param("id")
		id, err := strconv.ParseUint(idStr, 10, 32)
		if err != nil {
			response.BadRequest(c, "Invalid grid ID", "Grid ID must be a positive integer")
			return
		}

		var req UpdateGridRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			response.BadRequest(c, "Invalid request parameters", err.Error())
			return
		}

		// 模拟更新网格
		grid := Grid{
			ID:        uint(id),
			Code:      "A1-01",
			Level:     1,
			Position:  1,
			Status:    "empty",
			Capacity:  100,
			Width:     600,
			Height:    400,
			Depth:     800,
			Weight:    0,
			MaxWeight: 500,
			CreatedAt: "2023-01-01T00:00:00Z",
			UpdatedAt: "2023-01-01T01:00:00Z",
		}

		// 应用更新
		if req.Capacity != nil {
			grid.Capacity = *req.Capacity
		}
		if req.MaxWeight != nil {
			grid.MaxWeight = *req.MaxWeight
		}

		grid.Simulation = simulation
		response.Success(c, grid)
	})
}

// DeleteGrid 删除网格
func (h *WarehouseHandler) DeleteGrid(c *gin.Context) {
	h.withSimulation(c, func(simulation bool) {
		idStr := c.Param("id")
		id, err := strconv.ParseUint(idStr, 10, 32)
		if err != nil {
			response.BadRequest(c, "Invalid grid ID", "Grid ID must be a positive integer")
			return
		}

		// 检查网格是否为空
		// if grid.Status != "empty" {
		//     response.Conflict(c, "Cannot delete occupied grid. Please move the tray first.")
		//     return
		// }

		h.logger.Info("Grid deleted successfully", map[string]interface{}{
			"grid_id": id,
		})

		response.Success(c, gin.H{
			"grid_id":    id,
			"status":     "deleted",
			"simulation": simulation,
		})
	})
}

// OccupyGrid 占用网格
func (h *WarehouseHandler) OccupyGrid(c *gin.Context) {
	h.withSimulation(c, func(simulation bool) {
		idStr := c.Param("id")
		id, err := strconv.ParseUint(idStr, 10, 32)
		if err != nil {
			response.BadRequest(c, "Invalid grid ID", "Grid ID must be a positive integer")
			return
		}

		var req OccupyGridRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			response.BadRequest(c, "Invalid request parameters", err.Error())
			return
		}

		h.logger.Info("Grid occupied successfully", map[string]interface{}{
			"grid_id":   id,
			"tray_code": req.TrayCode,
		})

		response.Success(c, gin.H{
			"grid_id":    id,
			"tray_code":  req.TrayCode,
			"status":     "occupied",
			"simulation": simulation,
		})
	})
}

// ReleaseGrid 释放网格
func (h *WarehouseHandler) ReleaseGrid(c *gin.Context) {
	h.withSimulation(c, func(simulation bool) {
		idStr := c.Param("id")
		id, err := strconv.ParseUint(idStr, 10, 32)
		if err != nil {
			response.BadRequest(c, "Invalid grid ID", "Grid ID must be a positive integer")
			return
		}

		response.Success(c, gin.H{
			"grid_id":    id,
			"status":     "empty",
			"simulation": simulation,
		})
	})
}

// ListTrays 获取托盘列表
func (h *WarehouseHandler) ListTrays(c *gin.Context) {
	h.withSimulation(c, func(simulation bool) {
		page := parseInt(c.DefaultQuery("page", "1"), 1)
		size := parseInt(c.DefaultQuery("size", "20"), 20)
		status := c.Query("status")
		grid := c.Query("grid_code")

		trays := []Tray{
			{
				Code:       "T001",
				Type:       "standard",
				Status:     "active",
				GridCode:   "A1-01",
				Weight:     25,
				MaxWeight:  100,
				Dimensions: map[string]int{"width": 500, "height": 300, "depth": 700},
				Items:      []InventoryItem{{ItemCode: "ITEM001", Name: "Sample Item", Quantity: 10, Unit: "pcs", BatchNumber: "B20230101"}},
				CreatedAt:  "2023-01-01T00:00:00Z",
				UpdatedAt:  "2023-01-01T00:00:00Z",
			},
			{
				Code:       "T002",
				Type:       "standard",
				Status:     "inactive",
				GridCode:   "A1-02",
				Weight:     12,
				MaxWeight:  80,
				Dimensions: map[string]int{"width": 450, "height": 280, "depth": 680},
				Items:      []InventoryItem{},
				CreatedAt:  "2023-02-01T00:00:00Z",
				UpdatedAt:  "2023-03-01T00:00:00Z",
			},
		}

		filtered := make([]Tray, 0, len(trays))
		for _, tray := range trays {
			if status != "" && tray.Status != status {
				continue
			}
			if grid != "" && tray.GridCode != grid {
				continue
			}
			tray.Simulation = simulation
			for i := range tray.Items {
				tray.Items[i].Simulation = simulation
			}
			filtered = append(filtered, tray)
		}

		total := len(filtered)
		start := (page - 1) * size
		end := start + size
		if start >= total {
			filtered = []Tray{}
		} else {
			if end > total {
				end = total
			}
			filtered = filtered[start:end]
		}

		result := TrayListResult{
			Items:      filtered,
			Total:      total,
			Page:       page,
			Size:       size,
			Simulation: simulation,
		}

		builder := response.NewBuilder(c).Success()
		builder.SetPagination(page, size, int64(total))
		builder.Data(result).OK()
	})
}

// GetTray 获取单个托盘
func (h *WarehouseHandler) GetTray(c *gin.Context) {
	h.withSimulation(c, func(simulation bool) {
		code := c.Param("code")
		if code == "" {
			response.BadRequest(c, "Invalid tray code", "Tray code is required")
			return
		}

		if code == "T001" {
			tray := Tray{
				Code:      "T001",
				Type:      "standard",
				Status:    "active",
				GridCode:  "A1-01",
				Weight:    25,
				MaxWeight: 100,
				Dimensions: map[string]int{
					"width":  500,
					"height": 300,
					"depth":  700,
				},
				Items: []InventoryItem{
					{
						ItemCode:    "ITEM001",
						Name:        "Sample Item",
						Quantity:    10,
						Unit:        "pcs",
						BatchNumber: "B20230101",
					},
				},
				CreatedAt: "2023-01-01T00:00:00Z",
				UpdatedAt: "2023-01-01T00:00:00Z",
			}
			tray.Simulation = simulation
			for i := range tray.Items {
				tray.Items[i].Simulation = simulation
			}
			response.Success(c, tray)
			return
		}

		response.NotFound(c, "Tray not found")
	})
}

// CreateTray 创建托盘

func (h *WarehouseHandler) CreateTray(c *gin.Context) {
	h.withSimulation(c, func(simulation bool) {
		var req CreateTrayRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			response.BadRequest(c, "Invalid request parameters", err.Error())
			return
		}

		tray := Tray{
			Code:       req.Code,
			Type:       req.Type,
			Status:     req.Status,
			GridCode:   req.GridCode,
			Weight:     req.Weight,
			MaxWeight:  req.MaxWeight,
			Dimensions: req.Dimensions,
			Items:      req.Items,
			CreatedAt:  "2023-01-01T00:00:00Z",
			UpdatedAt:  "2023-01-01T00:00:00Z",
			Simulation: simulation,
		}
		for i := range tray.Items {
			tray.Items[i].Simulation = simulation
		}

		h.logger.Info("Tray created", map[string]interface{}{"tray_code": req.Code})

		response.Created(c, gin.H{
			"tray":       tray,
			"simulation": simulation,
		})
	})
}

// UpdateTray 更新托盘
func (h *WarehouseHandler) UpdateTray(c *gin.Context) {
	h.withSimulation(c, func(simulation bool) {
		code := c.Param("code")
		if code == "" {
			response.BadRequest(c, "Invalid tray code", "Tray code is required")
			return
		}

		var req UpdateTrayRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			response.BadRequest(c, "Invalid request parameters", err.Error())
			return
		}

		tray := Tray{
			Code:       code,
			Type:       "standard",
			Status:     "active",
			GridCode:   "A1-01",
			Weight:     25,
			MaxWeight:  100,
			Dimensions: map[string]int{"width": 500, "height": 300, "depth": 700},
			Items:      []InventoryItem{},
			CreatedAt:  "2023-01-01T00:00:00Z",
			UpdatedAt:  "2023-02-01T00:00:00Z",
			Simulation: simulation,
		}

		if req.Type != nil {
			tray.Type = *req.Type
		}
		if req.Status != nil {
			tray.Status = *req.Status
		}
		if req.GridCode != nil {
			tray.GridCode = *req.GridCode
		}
		if req.Weight != nil {
			tray.Weight = *req.Weight
		}
		if req.MaxWeight != nil {
			tray.MaxWeight = *req.MaxWeight
		}
		if req.Dimensions != nil {
			tray.Dimensions = req.Dimensions
		}
		if req.Items != nil {
			tray.Items = req.Items
			for i := range tray.Items {
				tray.Items[i].Simulation = simulation
			}
		}

		h.logger.Info("Tray updated", map[string]interface{}{"tray_code": code})

		response.Success(c, gin.H{
			"tray":       tray,
			"simulation": simulation,
		})
	})
}

// DeleteTray 删除托盘
func (h *WarehouseHandler) DeleteTray(c *gin.Context) {
	h.withSimulation(c, func(simulation bool) {
		code := c.Param("code")
		if code == "" {
			response.BadRequest(c, "Invalid tray code", "Tray code is required")
			return
		}

		h.logger.Info("Tray deleted", map[string]interface{}{"tray_code": code})

		response.Success(c, gin.H{
			"tray_code":  code,
			"status":     "deleted",
			"simulation": simulation,
		})
	})
}

// MoveTray 移动托盘
func (h *WarehouseHandler) MoveTray(c *gin.Context) {
	h.withSimulation(c, func(simulation bool) {
		code := c.Param("code")
		if code == "" {
			response.BadRequest(c, "Invalid tray code", "Tray code is required")
			return
		}

		var req MoveTrayRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			response.BadRequest(c, "Invalid request parameters", err.Error())
			return
		}

		h.logger.Info("Tray move initiated", map[string]interface{}{
			"tray_code": code,
			"from_grid": req.FromGrid,
			"to_grid":   req.ToGrid,
		})

		response.Success(c, gin.H{
			"tray_code":  code,
			"from_grid":  req.FromGrid,
			"to_grid":    req.ToGrid,
			"status":     "moving",
			"simulation": simulation,
		})
	})
}

// ListInventory 获取库存列表
func (h *WarehouseHandler) ListInventory(c *gin.Context) {
	h.withSimulation(c, func(simulation bool) {
		// 解析查询参数
		page := parseInt(c.DefaultQuery("page", "1"), 1)
		size := parseInt(c.DefaultQuery("size", "20"), 20)
		if size > 100 {
			size = 100
		}

		// 模拟库存数据
		allItems := []InventoryItemResponse{
			{
				ID:                "inv_001",
				ItemCode:          "SKU001",
				ItemName:          "钢材原料A型",
				ItemType:          "material",
				Category:          "material",
				Unit:              "kg",
				TotalQuantity:     100,
				AvailableQuantity: 80,
				ReservedQuantity:  20,
				Location:          "A区",
				Position:          "A-01-05",
				BatchNumber:       "B20240101",
				ExpiryDate:        "",
				Supplier:          "供应商A",
				Cost:              150.50,
				LastUpdated:       "2024-09-22T10:30:00Z",
				CreatedAt:         "2024-09-20T08:00:00Z",
				Metadata: map[string]interface{}{
					"remarks": "高强度钢材，注意防潮",
				},
			},
			{
				ID:                "inv_002",
				ItemCode:          "SKU002",
				ItemName:          "塑料部件B型",
				ItemType:          "component",
				Category:          "semi_finished",
				Unit:              "pcs",
				TotalQuantity:     500,
				AvailableQuantity: 450,
				ReservedQuantity:  50,
				Location:          "A区",
				Position:          "A-03-12",
				BatchNumber:       "B20240102",
				ExpiryDate:        "",
				Supplier:          "供应商B",
				Cost:              25.30,
				LastUpdated:       "2024-09-22T09:15:00Z",
				CreatedAt:         "2024-09-19T14:30:00Z",
				Metadata: map[string]interface{}{
					"remarks": "",
				},
			},
			{
				ID:                "inv_003",
				ItemCode:          "SKU003",
				ItemName:          "成品包装箱",
				ItemType:          "packaging",
				Category:          "packaging",
				Unit:              "box",
				TotalQuantity:     200,
				AvailableQuantity: 150,
				ReservedQuantity:  50,
				Location:          "C区",
				Position:          "C-05-01",
				BatchNumber:       "B20240103",
				ExpiryDate:        "2024-12-31",
				Supplier:          "供应商C",
				Cost:              12.80,
				LastUpdated:       "2024-09-22T08:45:00Z",
				CreatedAt:         "2024-09-18T11:20:00Z",
				Metadata: map[string]interface{}{
					"remarks": "待出库",
				},
			},
			{
				ID:                "inv_004",
				ItemCode:          "SKU004",
				ItemName:          "电子元件D型",
				ItemType:          "electronic",
				Category:          "finished",
				Unit:              "pcs",
				TotalQuantity:     1000,
				AvailableQuantity: 800,
				ReservedQuantity:  200,
				Location:          "B区",
				Position:          "B-02-08",
				BatchNumber:       "B20240104",
				ExpiryDate:        "",
				Supplier:          "供应商D",
				Cost:              89.99,
				LastUpdated:       "2024-09-21T16:20:00Z",
				CreatedAt:         "2024-09-17T09:00:00Z",
				Metadata: map[string]interface{}{
					"remarks": "静电敏感器件",
				},
			},
			{
				ID:                "inv_005",
				ItemCode:          "SKU005",
				ItemName:          "铝合金配件E型",
				ItemType:          "component",
				Category:          "material",
				Unit:              "kg",
				TotalQuantity:     300,
				AvailableQuantity: 280,
				ReservedQuantity:  20,
				Location:          "A区",
				Position:          "A-04-15",
				BatchNumber:       "B20240105",
				ExpiryDate:        "",
				Supplier:          "供应商E",
				Cost:              45.20,
				LastUpdated:       "2024-09-21T14:10:00Z",
				CreatedAt:         "2024-09-16T13:40:00Z",
				Metadata: map[string]interface{}{
					"remarks": "轻量化材料",
				},
			},
		}

		// 应用过滤器
		itemCode := c.Query("item_code")
		itemName := c.Query("item_name")
		category := c.Query("category")
		location := c.Query("location")

		filteredItems := make([]InventoryItemResponse, 0)
		for _, item := range allItems {
			if itemCode != "" && item.ItemCode != itemCode {
				continue
			}
			if itemName != "" && !contains(item.ItemName, itemName) {
				continue
			}
			if category != "" && item.Category != category {
				continue
			}
			if location != "" && item.Location != location {
				continue
			}
			filteredItems = append(filteredItems, item)
		}

		// 分页
		total := len(filteredItems)
		start := (page - 1) * size
		end := start + size
		if start >= total {
			filteredItems = []InventoryItemResponse{}
		} else {
			if end > total {
				end = total
			}
			filteredItems = filteredItems[start:end]
		}

		for i := range filteredItems {
			filteredItems[i].Simulation = simulation
		}

		result := InventoryListResponse{
			Items:      filteredItems,
			Total:      total,
			Page:       page,
			Size:       size,
			Simulation: simulation,
		}

		builder := response.NewBuilder(c).Success()
		builder.SetPagination(page, size, int64(total))
		builder.Data(result).OK()
	})
}

// GetInventoryItem 获取库存项目
func (h *WarehouseHandler) GetInventoryItem(c *gin.Context) {
	h.withSimulation(c, func(simulation bool) {
		itemCode := c.Param("itemCode")
		if itemCode == "" {
			response.BadRequest(c, "Invalid item code", "Item code is required")
			return
		}

		item := InventoryItemResponse{
			ID:                "inv_detail_" + itemCode,
			ItemCode:          itemCode,
			ItemName:          "示例物料",
			ItemType:          "material",
			Category:          "material",
			Unit:              "pcs",
			TotalQuantity:     120,
			AvailableQuantity: 100,
			ReservedQuantity:  20,
			Location:          "A区",
			Position:          "A-01-01",
			BatchNumber:       "BATCH-DEMO",
			ExpiryDate:        "",
			Supplier:          "示例供应商",
			Cost:              42.50,
			LastUpdated:       "2024-09-22T10:30:00Z",
			CreatedAt:         "2024-09-20T08:00:00Z",
			Metadata: map[string]interface{}{
				"remarks": "示例返回结构，替换为真实仓储数据",
			},
			Simulation: simulation,
		}

		response.Success(c, gin.H{
			"item":       item,
			"simulation": simulation,
		})
	})
}

// AdjustInventory 调整库存
func (h *WarehouseHandler) AdjustInventory(c *gin.Context) {
	h.withSimulation(c, func(simulation bool) {
		itemCode := c.Param("itemCode")
		if itemCode == "" {
			response.BadRequest(c, "Invalid item code", "Item code is required")
			return
		}

		var req AdjustInventoryRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			response.BadRequest(c, "Invalid request parameters", err.Error())
			return
		}

		h.logger.Info("Adjust inventory", map[string]interface{}{
			"item_code": itemCode,
			"type":      req.Type,
			"quantity":  req.Quantity,
			"reason":    req.Reason,
		})

		response.Success(c, gin.H{
			"status":     "success",
			"message":    "Inventory adjustment accepted",
			"item_code":  itemCode,
			"adjustment": req,
			"simulation": simulation,
		})
	})
}

// GetInventoryReports 获取库存报告
func (h *WarehouseHandler) GetInventoryReports(c *gin.Context) {
	h.withSimulation(c, func(simulation bool) {
		reports := []gin.H{
			{
				"report_id": "stock-summary",
				"title":     "库存总览",
				"generated": "2024-09-22T10:30:00Z",
				"totals": gin.H{
					"items":     5,
					"quantity":  2100,
					"reserved":  340,
					"available": 1760,
				},
			},
		}

		response.Success(c, gin.H{
			"reports":    reports,
			"simulation": simulation,
		})
	})
}

// Phase 1: 新增处理器实现

// GridInbound 库位入库
// @Summary 库位入库
// @Description 将货物入库到指定库位
// @Tags 仓储管理
// @Security ApiKeyAuth
// @Accept json
// @Produce json
// @Param id path string true "库位ID"
// @Param request body GridInboundRequest true "入库请求"
// @Success 200 {object} response.Response "入库成功"
// @Failure 400 {object} response.Response "请求参数错误"
// @Failure 404 {object} response.Response "库位不存在"
// @Failure 500 {object} response.Response "内部错误"
// @Router /api/v1/grids/{id}/inbound [post]
func (h *WarehouseHandler) GridInbound(c *gin.Context) {
	h.withSimulation(c, func(simulation bool) {
		gridID := c.Param("id")

		var req GridInboundRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			response.BadRequest(c, "Invalid request parameters", err.Error())
			return
		}

		h.logger.Info("Grid inbound operation", map[string]interface{}{
			"grid_id":    gridID,
			"export_id":  req.ExportID,
			"quantity":   req.InboundQty,
			"item_code":  req.ItemCode,
			"simulation": simulation,
		})

		// 调用 warehouse_service 执行入库逻辑
		cmd := &services.GridInboundCommand{
			GridID:         gridID,
			ExportID:       req.ExportID,
			InboundQty:     req.InboundQty,
			ItemCode:       req.ItemCode,
			BatchNumber:    req.BatchNumber,
			ExpiryDate:     req.ExpiryDate,
			ProductionDate: req.ProductionDate,
		}

		result, err := h.warehouseService.ProcessInbound(c.Request.Context(), cmd)
		if err != nil {
			h.logger.Error("Failed to process inbound operation", map[string]interface{}{"error": err.Error()})
			response.NewBuilder(c).AddError("INBOUND_FAILED", "Failed to process inbound operation").Code(500).JSON(500)
			return
		}

		response.Success(c, gin.H{
			"grid_id":          result.GridID,
			"operation":        "inbound",
			"export_id":        result.ExportID,
			"inbound_quantity": result.InboundQty,
			"item_code":        result.ItemCode,
			"status":           result.Status,
			"message":          result.Message,
			"queue_id":         result.QueueID,
			"estimated_time":   result.EstimatedTime,
			"processed_at":     result.ProcessedAt,
			"simulation":       simulation,
		})
	})
}

// GridOutbound 库位出库
// @Summary 库位出库
// @Description 从指定库位出库货物
// @Tags 仓储管理
// @Security ApiKeyAuth
// @Accept json
// @Produce json
// @Param id path string true "库位ID"
// @Param request body GridOutboundRequest true "出库请求"
// @Success 200 {object} response.Response "出库成功"
// @Failure 400 {object} response.Response "请求参数错误"
// @Failure 404 {object} response.Response "库位不存在"
// @Failure 500 {object} response.Response "内部错误"
// @Router /api/v1/grids/{id}/outbound [post]
func (h *WarehouseHandler) GridOutbound(c *gin.Context) {
	h.withSimulation(c, func(simulation bool) {
		gridID := c.Param("id")

		var req GridOutboundRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			response.BadRequest(c, "Invalid request parameters", err.Error())
			return
		}

		h.logger.Info("Grid outbound operation", map[string]interface{}{
			"grid_id":    gridID,
			"export_id":  req.ExportID,
			"quantity":   req.OutboundQty,
			"simulation": simulation,
		})

		// 调用 warehouse_service 执行出库逻辑
		cmd := &services.GridOutboundCommand{
			GridID:      gridID,
			ExportID:    req.ExportID,
			OutboundQty: req.OutboundQty,
		}

		result, err := h.warehouseService.ProcessOutbound(c.Request.Context(), cmd)
		if err != nil {
			h.logger.Error("Failed to process outbound operation", map[string]interface{}{"error": err.Error()})
			response.NewBuilder(c).AddError("OUTBOUND_FAILED", "Failed to process outbound operation").Code(500).JSON(500)
			return
		}

		response.Success(c, gin.H{
			"grid_id":           result.GridID,
			"operation":         "outbound",
			"export_id":         result.ExportID,
			"outbound_quantity": result.OutboundQty,
			"status":            result.Status,
			"message":           result.Message,
			"queue_id":          result.QueueID,
			"estimated_time":    result.EstimatedTime,
			"processed_at":      result.ProcessedAt,
			"simulation":        simulation,
		})
	})
}

// ClearGrid 清空库位
// @Summary 清空库位
// @Description 清空指定库位的所有货物
// @Tags 仓储管理
// @Security ApiKeyAuth
// @Accept json
// @Produce json
// @Param id path string true "库位ID"
// @Param request body ClearGridRequest true "清空请求"
// @Success 200 {object} response.Response "清空成功"
// @Failure 400 {object} response.Response "请求参数错误"
// @Failure 404 {object} response.Response "库位不存在"
// @Failure 500 {object} response.Response "内部错误"
// @Router /api/v1/grids/{id}/clear [post]
func (h *WarehouseHandler) ClearGrid(c *gin.Context) {
	h.withSimulation(c, func(simulation bool) {
		gridID := c.Param("id")

		var req ClearGridRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			response.BadRequest(c, "Invalid request parameters", err.Error())
			return
		}

		h.logger.Info("Clear grid operation", map[string]interface{}{
			"grid_id":    gridID,
			"reason":     req.Reason,
			"simulation": simulation,
		})

		// 调用 warehouse_service 执行清空逻辑
		cmd := &services.ClearGridCommand{
			GridID: gridID,
			Reason: req.Reason,
		}

		result, err := h.warehouseService.ClearGrid(c.Request.Context(), cmd)
		if err != nil {
			h.logger.Error("Failed to clear grid", map[string]interface{}{"error": err.Error()})
			response.NewBuilder(c).AddError("CLEAR_GRID_FAILED", "Failed to clear grid").Code(500).JSON(500)
			return
		}

		response.Success(c, gin.H{
			"grid_id":         result.GridID,
			"operation":       "clear",
			"status":          result.Status,
			"reason":          result.Reason,
			"message":         result.Message,
			"cleared_at":      result.ClearedAt,
			"previous_quantity": result.PrevQuantity,
			"simulation":      simulation,
		})
	})
}

// GetGridStatus 获取库位状态
// @Summary 获取库位状态
// @Description 获取库位的详细状态信息
// @Tags 仓储管理
// @Security ApiKeyAuth
// @Produce json
// @Param id path string true "库位ID"
// @Success 200 {object} response.Response{data=GridStatusResponse} "获取成功"
// @Failure 400 {object} response.Response "请求参数错误"
// @Failure 404 {object} response.Response "库位不存在"
// @Failure 500 {object} response.Response "内部错误"
// @Router /api/v1/grids/{id}/status [get]
func (h *WarehouseHandler) GetGridStatus(c *gin.Context) {
	h.withSimulation(c, func(simulation bool) {
		gridID := c.Param("id")

		h.logger.Info("Get grid status", map[string]interface{}{
			"grid_id":    gridID,
			"simulation": simulation,
		})

		// 调用 warehouse_service 获取库位状态
		query := &services.GetGridStatusQuery{
			GridID: gridID,
		}

		statusDTO, err := h.warehouseService.GetGridStatus(c.Request.Context(), query)
		if err != nil {
			h.logger.Error("Failed to get grid status", map[string]interface{}{"error": err.Error()})
			response.NewBuilder(c).AddError("GET_STATUS_FAILED", "Failed to get grid status").Code(500).JSON(500)
			return
		}

		// 转换为响应格式
		status := GridStatusResponse{
			GridID:      statusDTO.GridID,
			GridCode:    statusDTO.GridCode,
			Status:      statusDTO.Status,
			TrayCode:    statusDTO.TrayCode,
			ItemCode:    statusDTO.ItemCode,
			ItemName:    statusDTO.ItemName,
			Quantity:    statusDTO.Quantity,
			Capacity:    statusDTO.Capacity,
			Utilization: statusDTO.Utilization,
			LastUpdated: statusDTO.LastUpdated,
			Metadata:    statusDTO.Metadata,
			Simulation:  simulation,
		}

		response.Success(c, status)
	})
}

// CallTray 呼叫托盘
// @Summary 呼叫托盘
// @Description 呼叫托盘到指定出口位置
// @Tags 仓储管理
// @Security ApiKeyAuth
// @Accept json
// @Produce json
// @Param code path string true "托盘编码"
// @Param request body CallTrayRequest true "呼叫请求"
// @Success 200 {object} response.Response "呼叫成功"
// @Failure 400 {object} response.Response "请求参数错误"
// @Failure 404 {object} response.Response "托盘不存在"
// @Failure 500 {object} response.Response "内部错误"
// @Router /api/v1/trays/{code}/call [post]
func (h *WarehouseHandler) CallTray(c *gin.Context) {
	h.withSimulation(c, func(simulation bool) {
		trayCode := c.Param("code")

		var req CallTrayRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			response.BadRequest(c, "Invalid request parameters", err.Error())
			return
		}

		h.logger.Info("Call tray operation", map[string]interface{}{
			"tray_code":       trayCode,
			"target_location": req.TargetLocation,
			"export_id":       req.ExportID,
			"priority":        req.Priority,
			"simulation":      simulation,
		})

		// 调用 warehouse_service 触发托盘呼叫
		cmd := &services.CallTrayCommand{
			TrayCode:       trayCode,
			TargetLocation: req.TargetLocation,
			ExportID:       req.ExportID,
			Priority:       req.Priority,
		}

		result, err := h.warehouseService.CallTray(c.Request.Context(), cmd)
		if err != nil {
			h.logger.Error("Failed to call tray", map[string]interface{}{"error": err.Error()})
			response.NewBuilder(c).AddError("CALL_TRAY_FAILED", "Failed to call tray").Code(500).JSON(500)
			return
		}

		response.Success(c, gin.H{
			"tray_code":       result.TrayCode,
			"operation":       "call",
			"target_location": result.TargetLocation,
			"export_id":       result.ExportID,
			"priority":        result.Priority,
			"status":          result.Status,
			"message":         result.Message,
			"queue_id":        result.QueueID,
			"estimated_time":  result.EstimatedTime,
			"called_at":       result.CalledAt,
			"simulation":      simulation,
		})
	})
}

// CallInventoryItem 呼叫货物
// @Summary 呼叫货物
// @Description 呼叫货物所在的托盘到出口
// @Tags 仓储管理
// @Security ApiKeyAuth
// @Accept json
// @Produce json
// @Param itemCode path string true "货物编码"
// @Param request body CallInventoryItemRequest true "呼叫请求"
// @Success 200 {object} response.Response "呼叫成功"
// @Failure 400 {object} response.Response "请求参数错误"
// @Failure 404 {object} response.Response "货物不存在"
// @Failure 500 {object} response.Response "内部错误"
// @Router /api/v1/inventory/{itemCode}/call [post]
func (h *WarehouseHandler) CallInventoryItem(c *gin.Context) {
	h.withSimulation(c, func(simulation bool) {
		itemCode := c.Param("itemCode")

		var req CallInventoryItemRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			response.BadRequest(c, "Invalid request parameters", err.Error())
			return
		}

		h.logger.Info("Call inventory item operation", map[string]interface{}{
			"item_code":  itemCode,
			"user_id":    req.UserID,
			"export_id":  req.ExportID,
			"quantity":   req.Quantity,
			"simulation": simulation,
		})

		// 调用 warehouse_service 呼叫货物
		cmd := &services.CallInventoryItemCommand{
			ItemCode: itemCode,
			UserID:   req.UserID,
			ExportID: req.ExportID,
			Quantity: req.Quantity,
		}

		result, err := h.warehouseService.CallInventoryItem(c.Request.Context(), cmd)
		if err != nil {
			h.logger.Error("Failed to call inventory item", map[string]interface{}{"error": err.Error()})
			response.NewBuilder(c).AddError("CALL_ITEM_FAILED", "Failed to call inventory item").Code(500).JSON(500)
			return
		}

		response.Success(c, gin.H{
			"item_code":      result.ItemCode,
			"operation":      "call",
			"user_id":        result.UserID,
			"export_id":      result.ExportID,
			"quantity":       result.Quantity,
			"status":         result.Status,
			"message":        result.Message,
			"tray_code":      result.TrayCode,
			"grid_code":      result.GridCode,
			"queue_id":       result.QueueID,
			"estimated_time": result.EstimatedTime,
			"called_at":      result.CalledAt,
			"simulation":     simulation,
		})
	})
}

// 辅助函数

// parseInt 解析整数参数
func parseInt(s string, defaultVal int) int {
	if val, err := strconv.Atoi(s); err == nil {
		return val
	}
	return defaultVal
}

// contains 检查字符串是否包含子字符串
func contains(s, substr string) bool {
	if len(substr) == 0 {
		return true
	}
	return len(s) >= len(substr) && indexOf(s, substr) >= 0
}

// indexOf 查找子字符串的位置
func indexOf(s, substr string) int {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return i
		}
	}
	return -1
}
