package handlers

import (
	"strconv"

	"github.com/gin-gonic/gin"

	"go-backend/internal/shared/types"
	"go-backend/pkg/response"
)

// WarehouseHandler 仓储管理处理器
type WarehouseHandler struct {
	warehouseService interface{} // 临时使用interface{}，实际应该是具体的仓储服务接口
	logger           types.Logger
}

// NewWarehouseHandler 创建仓储管理处理器
func NewWarehouseHandler(warehouseService interface{}, logger types.Logger) *WarehouseHandler {
	return &WarehouseHandler{
		warehouseService: warehouseService,
		logger:           logger,
	}
}

// RegisterRoutes 注册路由
func (h *WarehouseHandler) RegisterRoutes(group types.RouteGroup) {
	// 网格管理路由
	grids := group.Group("/grids")
	grids.GET("", h.ListGrids)                    // 获取网格列表
	grids.POST("", h.CreateGrid)                  // 创建网格
	grids.GET("/:id", h.GetGrid)                  // 获取单个网格
	grids.PUT("/:id", h.UpdateGrid)               // 更新网格
	grids.DELETE("/:id", h.DeleteGrid)            // 删除网格
	grids.POST("/:id/occupy", h.OccupyGrid)       // 占用网格
	grids.POST("/:id/release", h.ReleaseGrid)     // 释放网格

	// 托盘管理路由
	trays := group.Group("/trays")
	trays.GET("", h.ListTrays)                    // 获取托盘列表
	trays.POST("", h.CreateTray)                  // 创建托盘
	trays.GET("/:code", h.GetTray)                // 获取单个托盘
	trays.PUT("/:code", h.UpdateTray)             // 更新托盘
	trays.DELETE("/:code", h.DeleteTray)          // 删除托盘
	trays.POST("/:code/move", h.MoveTray)         // 移动托盘

	// 库存管理路由
	inventory := group.Group("/inventory")
	inventory.GET("", h.ListInventory)            // 获取库存列表
	inventory.GET("/:itemCode", h.GetInventoryItem) // 获取库存项目
	inventory.POST("/:itemCode/adjust", h.AdjustInventory) // 调整库存
	inventory.GET("/reports", h.GetInventoryReports) // 获取库存报告

	// 兼容性路由（保持与原系统兼容）
	legacy := group.Group("")
	legacy.GET("/rest/v2/api/grid/list", h.LegacyListGrids)
	legacy.POST("/rest/v2/api/grid/occupy", h.LegacyOccupyGrid)
	legacy.GET("/api/tray/list", h.LegacyListTrays)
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

// ListGrids 获取网格列表
// @Summary 获取网格列表
// @Description 获取仓库中所有网格的列表，支持分页和筛选
// @Tags 仓储管理
// @Security ApiKeyAuth
// @Produce json
// @Param page query int false "页码" default(1)
// @Param size query int false "每页大小" default(10)
// @Param status query string false "网格状态筛选" Enums(empty,occupied,reserved,maintenance)
// @Param level query int false "层级筛选"
// @Success 200 {object} response.Response{data=[]Grid} "获取成功"
// @Failure 400 {object} response.Response "请求参数错误"
// @Failure 500 {object} response.Response "内部错误"
// @Router /api/v1/grids [get]
func (h *WarehouseHandler) ListGrids(c *gin.Context) {
	// 解析查询参数
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	size, _ := strconv.Atoi(c.DefaultQuery("size", "10"))
	status := c.Query("status")
	levelStr := c.Query("level")

	// 验证分页参数
	if page < 1 {
		page = 1
	}
	if size < 1 || size > 100 {
		size = 10
	}

	// 模拟数据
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

	// 应用筛选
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
		filteredGrids = append(filteredGrids, grid)
	}

	// 计算分页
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

	// 构建分页响应
	builder := response.NewBuilder(c).Success()
	builder.WithPagination(page, size, total)
	builder.JSON(200, filteredGrids, "Grids retrieved successfully")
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
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		response.BadRequest(c, "Invalid grid ID", "Grid ID must be a positive integer")
		return
	}

	// 模拟从数据库获取网格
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
		response.Success(c, grid, "Grid retrieved successfully")
		return
	}

	response.NotFound(c, "Grid not found")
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
	var req CreateGridRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid request parameters", err.Error())
		return
	}

	// 模拟创建网格
	grid := Grid{
		ID:        3, // 模拟生成的ID
		Code:      req.Code,
		Level:     req.Level,
		Position:  req.Position,
		Status:    "empty", // 新创建的网格默认为空
		Capacity:  req.Capacity,
		Width:     req.Width,
		Height:    req.Height,
		Depth:     req.Depth,
		Weight:    0,
		MaxWeight: req.MaxWeight,
		CreatedAt: "2023-01-01T00:00:00Z",
		UpdatedAt: "2023-01-01T00:00:00Z",
	}

	h.logger.Info("Grid created successfully", map[string]interface{}{
		"grid_id":   grid.ID,
		"grid_code": grid.Code,
		"level":     grid.Level,
		"position":  grid.Position,
	})

	response.Created(c, grid, "Grid created successfully")
}

// UpdateGrid 更新网格
func (h *WarehouseHandler) UpdateGrid(c *gin.Context) {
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

	response.Success(c, grid, "Grid updated successfully")
}

// DeleteGrid 删除网格
func (h *WarehouseHandler) DeleteGrid(c *gin.Context) {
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

	response.NoContent(c, "Grid deleted successfully")
}

// OccupyGrid 占用网格
func (h *WarehouseHandler) OccupyGrid(c *gin.Context) {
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
		"grid_id":   id,
		"tray_code": req.TrayCode,
		"status":    "occupied",
	}, "Grid occupied successfully")
}

// ReleaseGrid 释放网格
func (h *WarehouseHandler) ReleaseGrid(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		response.BadRequest(c, "Invalid grid ID", "Grid ID must be a positive integer")
		return
	}

	response.Success(c, gin.H{
		"grid_id": id,
		"status":  "empty",
	}, "Grid released successfully")
}

// ListTrays 获取托盘列表
func (h *WarehouseHandler) ListTrays(c *gin.Context) {
	// 模拟托盘数据
	trays := []Tray{
		{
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
		},
	}

	response.Success(c, trays, "Trays retrieved successfully")
}

// GetTray 获取单个托盘
func (h *WarehouseHandler) GetTray(c *gin.Context) {
	code := c.Param("code")
	if code == "" {
		response.BadRequest(c, "Invalid tray code", "Tray code is required")
		return
	}

	// 模拟托盘数据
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
		response.Success(c, tray, "Tray retrieved successfully")
		return
	}

	response.NotFound(c, "Tray not found")
}

// CreateTray 创建托盘
func (h *WarehouseHandler) CreateTray(c *gin.Context) {
	response.Success(c, nil, "Feature not implemented")
}

// UpdateTray 更新托盘
func (h *WarehouseHandler) UpdateTray(c *gin.Context) {
	response.Success(c, nil, "Feature not implemented")
}

// DeleteTray 删除托盘
func (h *WarehouseHandler) DeleteTray(c *gin.Context) {
	response.Success(c, nil, "Feature not implemented")
}

// MoveTray 移动托盘
func (h *WarehouseHandler) MoveTray(c *gin.Context) {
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
		"tray_code": code,
		"from_grid": req.FromGrid,
		"to_grid":   req.ToGrid,
		"status":    "moving",
	}, "Tray move initiated successfully")
}

// ListInventory 获取库存列表
func (h *WarehouseHandler) ListInventory(c *gin.Context) {
	response.Success(c, nil, "Feature not implemented")
}

// GetInventoryItem 获取库存项目
func (h *WarehouseHandler) GetInventoryItem(c *gin.Context) {
	response.Success(c, nil, "Feature not implemented")
}

// AdjustInventory 调整库存
func (h *WarehouseHandler) AdjustInventory(c *gin.Context) {
	response.Success(c, nil, "Feature not implemented")
}

// GetInventoryReports 获取库存报告
func (h *WarehouseHandler) GetInventoryReports(c *gin.Context) {
	response.Success(c, nil, "Feature not implemented")
}

// LegacyListGrids 兼容旧版网格列表接口
func (h *WarehouseHandler) LegacyListGrids(c *gin.Context) {
	c.JSON(200, gin.H{
		"success": true,
		"data": []gin.H{
			{
				"id":        1,
				"code":      "A1-01",
				"status":    "occupied",
				"tray_code": "T001",
			},
			{
				"id":     2,
				"code":   "A1-02",
				"status": "empty",
			},
		},
	})
}

// LegacyOccupyGrid 兼容旧版占用网格接口
func (h *WarehouseHandler) LegacyOccupyGrid(c *gin.Context) {
	c.JSON(200, gin.H{
		"success": true,
		"message": "Grid occupied successfully",
	})
}

// LegacyListTrays 兼容旧版托盘列表接口
func (h *WarehouseHandler) LegacyListTrays(c *gin.Context) {
	c.JSON(200, gin.H{
		"success": true,
		"data": []gin.H{
			{
				"code":      "T001",
				"status":    "active",
				"grid_code": "A1-01",
				"weight":    25,
			},
		},
	})
}