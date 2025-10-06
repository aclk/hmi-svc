package handlers

import (
	"strconv"

	"github.com/gin-gonic/gin"

	"go-backend/internal/application/services"
	"go-backend/internal/infrastructure/http/helpers"
	"go-backend/internal/shared/types"
	"go-backend/pkg/response"
)

// TrayHandler 托盘管理接口处理器
type TrayHandler struct {
	logger        types.Logger
	configService *services.ConfigService
	trayService   *services.TrayCapabilityService
}

// NewTrayHandler 创建托盘管理处理器
func NewTrayHandler(logger types.Logger, configService *services.ConfigService, trayService *services.TrayCapabilityService) *TrayHandler {
	return &TrayHandler{
		logger:        logger,
		configService: configService,
		trayService:   trayService,
	}
}

// RegisterRoutes 注册路由
func (h *TrayHandler) RegisterRoutes(group types.RouteGroup) {
	// 新的REST风格API (与前端期望匹配)
	tray := group.Group("/tray")
	{
		// 托盘规格
		tray.GET("/specs", h.GetTraySpecs)

		// 托盘列表
		tray.GET("/list", h.GetTrayList)

		// 单个托盘信息
		tray.GET("/:trayId", h.GetTray)

		// 托盘位置相关
		tray.GET("/:trayId/positions", h.GetTrayPositions)
		tray.POST("/:trayId/positions/:positionId", h.UpdateTrayPosition)
		tray.POST("/:trayId/positions/batch", h.BatchUpdateTrayPositions)

		// 托盘统计
		tray.GET("/stats", h.GetTrayStats)
		tray.GET("/:trayId/stats", h.GetTrayStatsById)

		// 搜索库位
		tray.GET("/positions/search", h.SearchTrayPositions)
	}

	// 兼容性路由（保持原有功能）
	trays := group.Group("/trays")
	{
		trays.POST("/list", h.TrayList)                   // 获取托盘列表
		trays.POST("/update", h.TrayUpdate)               // 更新托盘
		trays.POST("/delete", h.TrayDelete)               // 删除托盘
		trays.POST("/batch/set-type", h.TrayBatchSetType) // 批量设置类型
		trays.POST("/batch/move", h.TrayBatchMove)        // 批量移动
		trays.POST("/batch/delete", h.TrayBatchDelete)    // 批量删除
		trays.POST("/extract", h.TrayExtract)             // 取出托盘
		trays.POST("/return", h.TrayReturn)               // 归还托盘
		trays.POST("/cancel", h.TrayCancel)               // 取消操作
	}

	// 存储配置相关
	storage := group.Group("/storage")
	{
		storage.GET("/config", h.GetStorageConfig)        // 获取存储配置
		storage.POST("/config/save", h.SaveStorageConfig) // 保存存储配置
	}
}
func (h *TrayHandler) requireCapability(c *gin.Context) (map[string]interface{}, bool) {
	return helpers.RequireCapability(c, h.logger, h.configService, services.CapabilityTrayQueue)
}

func (h *TrayHandler) simulationFlag(config map[string]interface{}) bool {
	return helpers.SimulationEnabled(config)
}

func (h *TrayHandler) capabilityContext(c *gin.Context) (map[string]interface{}, bool, bool) {
	config, ok := h.requireCapability(c)
	if !ok {
		return nil, false, false
	}
	return config, h.simulationFlag(config), true
}

// 新的REST API处理器实现

// GetTraySpecs 获取托盘规格
func (h *TrayHandler) GetTraySpecs(c *gin.Context) {
	if _, _, ok := h.capabilityContext(c); !ok {
		return
	}
	h.logger.Info("Get tray specs")

	result := h.trayService.GetTraySpecs(c.Request.Context(), helpers.CustomerID(c))
	response.Success(c, result)
}

// GetTrayList 获取托盘列表
func (h *TrayHandler) GetTrayList(c *gin.Context) {
	if _, _, ok := h.capabilityContext(c); !ok {
		return
	}
	h.logger.Info("Get tray list")

	page := parseIntDefault(c.DefaultQuery("page", "1"), 1)
	size := parseIntDefault(c.DefaultQuery("size", "20"), 20)
	result := h.trayService.ListTrays(c.Request.Context(), helpers.CustomerID(c), page, size)

	response.Success(c, result)
}

// GetTray 获取单个托盘信息
func (h *TrayHandler) GetTray(c *gin.Context) {
	if _, _, ok := h.capabilityContext(c); !ok {
		return
	}
	trayID := c.Param("trayId")
	h.logger.Info("Get tray", map[string]interface{}{"trayId": trayID})

	tray := h.trayService.GetTray(c.Request.Context(), helpers.CustomerID(c), trayID)
	response.Success(c, tray)
}

// GetTrayPositions 获取托盘位置列表
func (h *TrayHandler) GetTrayPositions(c *gin.Context) {
	if _, _, ok := h.capabilityContext(c); !ok {
		return
	}
	trayID := c.Param("trayId")
	h.logger.Info("Get tray positions", map[string]interface{}{"trayId": trayID})

	page := parseIntDefault(c.DefaultQuery("page", "1"), 1)
	size := parseIntDefault(c.DefaultQuery("size", "50"), 50)
	result := h.trayService.GetTrayPositions(c.Request.Context(), helpers.CustomerID(c), trayID, page, size)
	response.Success(c, result)
}

// UpdateTrayPosition 更新托盘位置
func (h *TrayHandler) UpdateTrayPosition(c *gin.Context) {
	if _, _, ok := h.capabilityContext(c); !ok {
		return
	}
	trayID := c.Param("trayId")
	positionID := c.Param("positionId")

	var payload services.UpdatePositionRequest
	if err := c.ShouldBindJSON(&payload); err != nil {
		response.BadRequest(c, "Invalid request parameters")
		return
	}

	h.logger.Info("Update tray position", map[string]interface{}{
		"trayId":     trayID,
		"positionId": positionID,
		"payload":    payload,
	})

	updated := h.trayService.UpdateTrayPosition(c.Request.Context(), helpers.CustomerID(c), trayID, positionID, payload)
	response.Success(c, updated)
}

// BatchUpdateTrayPositions 批量更新托盘位置
func (h *TrayHandler) BatchUpdateTrayPositions(c *gin.Context) {
	_, simulation, ok := h.capabilityContext(c)
	if !ok {
		return
	}
	trayID := c.Param("trayId")

	var req struct {
		Updates []struct {
			PositionId string `json:"positionId"`
			services.UpdatePositionRequest
		} `json:"updates"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid request parameters")
		return
	}

	h.logger.Info("Batch update tray positions", map[string]interface{}{"trayId": trayID, "count": len(req.Updates)})

	updates := make([]services.UpdatePositionRequestItem, len(req.Updates))
	for i, item := range req.Updates {
		updates[i] = services.UpdatePositionRequestItem{
			PositionId:            item.PositionId,
			UpdatePositionRequest: item.UpdatePositionRequest,
		}
	}

	result := h.trayService.BatchUpdateTrayPositions(c.Request.Context(), helpers.CustomerID(c), trayID, updates)
	response.Success(c, gin.H{
		"items":      result,
		"updated":    len(result),
		"simulation": simulation,
	})
}

// GetTrayStats 获取托盘统计
func (h *TrayHandler) GetTrayStats(c *gin.Context) {
	if _, _, ok := h.capabilityContext(c); !ok {
		return
	}
	h.logger.Info("Get tray stats")

	stats := h.trayService.GetTrayStats(c.Request.Context(), helpers.CustomerID(c))
	response.Success(c, stats)
}

// GetTrayStatsById 获取单个托盘统计
func (h *TrayHandler) GetTrayStatsById(c *gin.Context) {
	if _, _, ok := h.capabilityContext(c); !ok {
		return
	}
	trayID := c.Param("trayId")
	h.logger.Info("Get tray stats by id", map[string]interface{}{"trayId": trayID})

	stats := h.trayService.GetTrayStatsByID(c.Request.Context(), helpers.CustomerID(c), trayID)
	response.Success(c, stats)
}

// SearchTrayPositions 搜索托盘位置
func (h *TrayHandler) SearchTrayPositions(c *gin.Context) {
	if _, _, ok := h.capabilityContext(c); !ok {
		return
	}

	criteria := services.TrayPositionSearchCriteria{
		Status:   c.Query("status"),
		ItemCode: c.Query("itemCode"),
		ItemName: c.Query("itemName"),
		Page:     parseIntDefault(c.DefaultQuery("page", "1"), 1),
		Size:     parseIntDefault(c.DefaultQuery("size", "50"), 50),
	}

	h.logger.Info("Search tray positions", map[string]interface{}{
		"status":   criteria.Status,
		"itemCode": criteria.ItemCode,
		"itemName": criteria.ItemName,
	})

	result := h.trayService.SearchTrayPositions(c.Request.Context(), helpers.CustomerID(c), criteria)
	response.Success(c, result)
}

// 兼容旧版接口实现

// TrayList 获取托盘列表（兼容）
func (h *TrayHandler) TrayList(c *gin.Context) {
	if _, _, ok := h.capabilityContext(c); !ok {
		return
	}
	h.logger.Info("Legacy tray list")

	result := h.trayService.LegacyList(c.Request.Context(), helpers.CustomerID(c))
	response.Success(c, result)
}

// TrayUpdate 更新托盘
func (h *TrayHandler) TrayUpdate(c *gin.Context) {
	if _, _, ok := h.capabilityContext(c); !ok {
		return
	}

	var req services.LegacyTrayUpdateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid request parameters")
		return
	}

	h.logger.Info("Update tray", map[string]interface{}{
		"trayCode": req.TrayCode,
		"trayType": req.TrayType,
		"weight":   req.Weight,
		"position": req.Position,
		"status":   req.Status,
	})

	result := h.trayService.LegacyUpdateTray(c.Request.Context(), helpers.CustomerID(c), req)
	response.Success(c, result)
}

// TrayDelete 删除托盘
func (h *TrayHandler) TrayDelete(c *gin.Context) {
	if _, _, ok := h.capabilityContext(c); !ok {
		return
	}

	var req services.LegacyTrayDeleteRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid request parameters")
		return
	}

	h.logger.Info("Delete tray", map[string]interface{}{"trayCode": req.TrayCode})

	result := h.trayService.LegacyDeleteTray(c.Request.Context(), helpers.CustomerID(c), req)
	response.Success(c, result)
}

// TrayBatchSetType 批量设置托盘类型
func (h *TrayHandler) TrayBatchSetType(c *gin.Context) {
	if _, _, ok := h.capabilityContext(c); !ok {
		return
	}

	var req services.LegacyTrayBatchSetTypeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid request parameters")
		return
	}

	h.logger.Info("Batch set tray type", map[string]interface{}{
		"trayCodes": req.TrayCodes,
		"trayType":  req.TrayType,
	})

	result := h.trayService.LegacyBatchSetType(c.Request.Context(), helpers.CustomerID(c), req)
	response.Success(c, result)
}

// TrayBatchMove 批量移动托盘
func (h *TrayHandler) TrayBatchMove(c *gin.Context) {
	if _, _, ok := h.capabilityContext(c); !ok {
		return
	}

	var req services.LegacyTrayBatchMoveRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid request parameters")
		return
	}

	h.logger.Info("Batch move trays", map[string]interface{}{
		"trayCodes": req.TrayCodes,
		"position":  req.Position,
	})

	result := h.trayService.LegacyBatchMove(c.Request.Context(), helpers.CustomerID(c), req)
	response.Success(c, result)
}

// TrayBatchDelete 批量删除托盘
func (h *TrayHandler) TrayBatchDelete(c *gin.Context) {
	if _, _, ok := h.capabilityContext(c); !ok {
		return
	}

	var req services.LegacyTrayBatchDeleteRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid request parameters")
		return
	}

	h.logger.Info("Batch delete trays", map[string]interface{}{"trayCodes": req.TrayCodes})

	result := h.trayService.LegacyBatchDelete(c.Request.Context(), helpers.CustomerID(c), req)
	response.Success(c, result)
}

// TrayExtract 取出托盘
func (h *TrayHandler) TrayExtract(c *gin.Context) {
	if _, _, ok := h.capabilityContext(c); !ok {
		return
	}

	h.logger.Info("Extract tray")
	result := h.trayService.LegacySimpleAction(c.Request.Context(), helpers.CustomerID(c), "Tray extraction queued")
	response.Success(c, result)
}

// TrayReturn 归还托盘
func (h *TrayHandler) TrayReturn(c *gin.Context) {
	if _, _, ok := h.capabilityContext(c); !ok {
		return
	}

	h.logger.Info("Return tray")
	result := h.trayService.LegacySimpleAction(c.Request.Context(), helpers.CustomerID(c), "Tray return queued")
	response.Success(c, result)
}

// TrayCancel 取消操作
func (h *TrayHandler) TrayCancel(c *gin.Context) {
	if _, _, ok := h.capabilityContext(c); !ok {
		return
	}

	h.logger.Info("Cancel tray operation")
	result := h.trayService.LegacySimpleAction(c.Request.Context(), helpers.CustomerID(c), "Tray operation cancelled")
	response.Success(c, result)
}

// 存储配置接口

// GetStorageConfig 获取存储配置
func (h *TrayHandler) GetStorageConfig(c *gin.Context) {
	if _, _, ok := h.capabilityContext(c); !ok {
		return
	}
	h.logger.Info("Get storage config")

	config := h.trayService.GetStorageConfig(c.Request.Context(), helpers.CustomerID(c))
	response.Success(c, config)
}

// SaveStorageConfig 保存存储配置

func (h *TrayHandler) SaveStorageConfig(c *gin.Context) {
	if _, _, ok := h.capabilityContext(c); !ok {
		return
	}

	var payload services.StorageConfig
	if err := c.ShouldBindJSON(&payload); err != nil {
		response.BadRequest(c, "Invalid request parameters")
		return
	}

	h.logger.Info("Save storage config")
	saved := h.trayService.SaveStorageConfig(c.Request.Context(), helpers.CustomerID(c), payload)

	response.Success(c, gin.H{
		"status":     "success",
		"message":    "Storage configuration saved",
		"config":     saved,
		"simulation": saved.Simulation,
	})
}

// 工具函数

func parseIntDefault(value string, defaultValue int) int {
	if v, err := strconv.Atoi(value); err == nil {
		return v
	}
	return defaultValue
}
