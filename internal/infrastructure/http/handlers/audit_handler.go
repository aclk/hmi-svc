package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"go-backend/internal/domain/audit/dto"
	"go-backend/internal/domain/audit/service"
	"go-backend/internal/shared/types"
	"go-backend/pkg/response"
)

// AuditHandler 审计处理器
type AuditHandler struct {
	queryService *service.AuditQueryService
	auditService *service.AuditService
	logger       types.Logger
}

// NewAuditHandler 创建审计处理器
func NewAuditHandler(
	queryService *service.AuditQueryService,
	auditService *service.AuditService,
	logger types.Logger,
) *AuditHandler {
	return &AuditHandler{
		queryService: queryService,
		auditService: auditService,
		logger:       logger,
	}
}

// RegisterRoutes 注册路由
func (h *AuditHandler) RegisterRoutes(rg types.RouteGroup) {
	// 操作日志查询路由
	rg.GET("/operationLogs", h.GetOperationLogs)
	rg.GET("/logStats", h.GetLogStats)
	rg.GET("/operationLogs/:id", h.GetOperationLogByID)

	// 兼容性路由（保持与旧系统兼容）
	rg.POST("/trayList", h.TrayList)
	rg.GET("/storageConfig", h.GetStorageConfig)
	rg.GET("/machineStatus", h.GetMachineStatus)
	rg.GET("/getBottomDistance", h.GetBottomDistance)
	rg.GET("/getLaserInfo", h.GetLaserInfo)
}

// GetOperationLogs 获取操作日志列表
func (h *AuditHandler) GetOperationLogs(c *gin.Context) {
	var req dto.QueryOperationLogsRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		h.logger.Warn("操作日志查询参数绑定失败", "error", err)
		response.BadRequest(c, "查询参数格式错误")
		return
	}

	result, err := h.queryService.GetOperationLogs(c.Request.Context(), &req)
	if err != nil {
		h.logger.Error("获取操作日志列表失败", "error", err)
		c.JSON(500, gin.H{"error": "获取操作日志列表失败"})
		return
	}

	c.JSON(http.StatusOK, result)
}

// GetLogStats 获取日志统计信息
func (h *AuditHandler) GetLogStats(c *gin.Context) {
	h.logger.Info("获取日志统计数据")

	result, err := h.queryService.GetLogStats(c.Request.Context())
	if err != nil {
		h.logger.Error("获取日志统计失败", "error", err)
		c.JSON(500, gin.H{"error": "获取日志统计失败"})
		return
	}

	c.JSON(http.StatusOK, result)
}

// GetOperationLogByID 根据ID获取操作日志
func (h *AuditHandler) GetOperationLogByID(c *gin.Context) {
	id := c.Param("id")
	if id == "" {
		response.BadRequest(c, "日志ID不能为空")
		return
	}

	h.logger.Info("根据ID获取操作日志", "id", id)

	result, err := h.queryService.GetOperationLogByID(c.Request.Context(), id)
	if err != nil {
		h.logger.Error("获取操作日志失败", "error", err, "id", id)
		c.JSON(500, gin.H{"error": "获取操作日志失败"})
		return
	}

	c.JSON(http.StatusOK, result)
}

// TrayList 托盘列表（兼容性接口）
func (h *AuditHandler) TrayList(c *gin.Context) {
	h.logger.Info("托盘列表请求（兼容性接口）")

	// 记录操作日志
	userID := c.GetString("user_id")
	username := c.GetString("username")
	displayName := c.GetString("display_name")
	clientIP := c.ClientIP()
	userAgent := c.GetHeader("User-Agent")

	if userID != "" && username != "" {
		_ = h.auditService.LogDeviceOperation(
			userID, username, displayName, clientIP, userAgent,
			"", "", "tray.list", "托盘列表查询",
		)
	}

	response.Success(c, gin.H{
		"message": "请使用 /api/tray/list",
		"redirect": "/api/tray/list",
	})
}

// GetStorageConfig 获取存储配置（兼容性接口）
func (h *AuditHandler) GetStorageConfig(c *gin.Context) {
	h.logger.Info("获取存储配置")

	// 记录操作日志
	userID := c.GetString("user_id")
	username := c.GetString("username")
	displayName := c.GetString("display_name")
	clientIP := c.ClientIP()
	userAgent := c.GetHeader("User-Agent")

	if userID != "" && username != "" {
		_ = h.auditService.LogDeviceOperation(
			userID, username, displayName, clientIP, userAgent,
			"storage", "存储系统", "system.config", "存储配置查询",
		)
	}

	config := gin.H{
		"max_capacity":     10000,
		"current_usage":    6543,
		"usage_percentage": 65.43,
		"auto_backup":      true,
		"backup_interval":  24,
		"retention_days":   30,
		"compression":      true,
		"encryption":       true,
		"storage_path":     "/data/vlm/storage",
		"temp_path":        "/tmp/vlm",
		"last_backup":      "2023-09-22 10:30:00",
		"next_backup":      "2023-09-23 10:30:00",
		"topStorage":       150,
		"bottomStorage":    200,
	}

	response.Success(c, config)
}

// GetMachineStatus 获取机器状态（兼容性接口）
func (h *AuditHandler) GetMachineStatus(c *gin.Context) {
	h.logger.Info("获取机器状态")

	// 记录操作日志
	userID := c.GetString("user_id")
	username := c.GetString("username")
	displayName := c.GetString("display_name")
	clientIP := c.ClientIP()
	userAgent := c.GetHeader("User-Agent")

	if userID != "" && username != "" {
		_ = h.auditService.LogDeviceOperation(
			userID, username, displayName, clientIP, userAgent,
			"vlm_001", "VLM设备1号", "device.status", "设备状态查询",
		)
	}

	status := gin.H{
		"machine_id":       "VLM_001",
		"machine_name":     "主控VLM设备",
		"status":           "running",
		"online":           true,
		"temperature":      28.5,
		"humidity":         65.2,
		"power_status":     "normal",
		"error_count":      0,
		"last_error":       "",
		"uptime":           48.5,
		"total_operations": 15432,
		"operations_today": 234,
		"last_maintenance": "2023-09-15",
		"next_maintenance": "2023-10-15",
		"firmware_version": "v2.1.3",
		"hardware_version": "v1.8.2",
	}

	response.Success(c, status)
}

// GetBottomDistance 获取底部距离（兼容性接口）
func (h *AuditHandler) GetBottomDistance(c *gin.Context) {
	h.logger.Info("获取底部距离")

	// 记录操作日志
	userID := c.GetString("user_id")
	username := c.GetString("username")
	displayName := c.GetString("display_name")
	clientIP := c.ClientIP()
	userAgent := c.GetHeader("User-Agent")

	if userID != "" && username != "" {
		_ = h.auditService.LogDeviceOperation(
			userID, username, displayName, clientIP, userAgent,
			"distance_sensor", "距离传感器", "device.read", "底部距离读取",
		)
	}

	distance := gin.H{
		"current_distance":  125.8,
		"min_distance":      10.0,
		"max_distance":      2000.0,
		"unit":              "mm",
		"accuracy":          "±0.1mm",
		"sensor_status":     "normal",
		"last_calibration":  "2023-08-22",
		"calibration_due":   "2024-08-22",
		"measurement_count": 98432,
		"error_count":       12,
		"signal_quality":    98.5,
	}

	response.Success(c, distance)
}

// GetLaserInfo 获取激光信息（兼容性接口）
func (h *AuditHandler) GetLaserInfo(c *gin.Context) {
	h.logger.Info("获取激光信息")

	// 记录操作日志
	userID := c.GetString("user_id")
	username := c.GetString("username")
	displayName := c.GetString("display_name")
	clientIP := c.ClientIP()
	userAgent := c.GetHeader("User-Agent")

	if userID != "" && username != "" {
		_ = h.auditService.LogDeviceOperation(
			userID, username, displayName, clientIP, userAgent,
			"laser_001", "主激光定位系统", "laser.read", "激光信息读取",
		)
	}

	laserInfo := gin.H{
		"laser_id":       "LASER_001",
		"laser_name":     "主激光定位系统",
		"status":         "active",
		"power_level":    85.2,
		"temperature":    32.1,
		"working_hours":  15248,
		"target_count":   6,
		"detected_targets": 4,
		"accuracy":       "±0.1mm",
		"working_range": gin.H{
			"x_max": 3000,
			"y_max": 2000,
			"z_max": 1500,
		},
		"current_position": gin.H{
			"x": 1250.5,
			"y": 890.2,
			"z": 425.8,
		},
		"measurement_frequency": 1000,
		"signal_quality":       96.8,
		"last_calibration":     "2023-09-07",
		"next_calibration":     "2023-12-07",
	}

	response.Success(c, laserInfo)
}