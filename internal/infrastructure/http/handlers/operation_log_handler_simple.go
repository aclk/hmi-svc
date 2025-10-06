package handlers

import (
	"strconv"
	"time"

	"github.com/gin-gonic/gin"

	"go-backend/internal/shared/types"
	"go-backend/pkg/response"
)

// SimpleOperationLogHandler 简化的操作日志处理器
type SimpleOperationLogHandler struct {
	logger types.Logger
}

// NewSimpleOperationLogHandler 创建简化的操作日志处理器
func NewSimpleOperationLogHandler(logger types.Logger) *SimpleOperationLogHandler {
	return &SimpleOperationLogHandler{
		logger: logger,
	}
}

// RegisterRoutes 注册路由
func (h *SimpleOperationLogHandler) RegisterRoutes(rg types.RouteGroup) {
	// 操作日志相关路由
	rg.GET("/operationLogs", h.GetOperationLogs)
	rg.GET("/logStats", h.GetLogStats)

	// 兼容性路由
	rg.POST("/trayList", h.TrayList)
	rg.GET("/storageConfig", h.GetStorageConfig)
	rg.GET("/machineStatus", h.GetMachineStatus)
	rg.GET("/getBottomDistance", h.GetBottomDistance)
	rg.GET("/getLaserInfo", h.GetLaserInfo)
}

// GetOperationLogs 获取操作日志列表
func (h *SimpleOperationLogHandler) GetOperationLogs(c *gin.Context) {
	// 解析查询参数
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("pageSize", "20"))

	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 || pageSize > 100 {
		pageSize = 20
	}

	h.logger.Info("获取操作日志列表", "page", page, "pageSize", pageSize)

	// 生成模拟数据
	logs := h.generateMockLogs(page, pageSize)
	total := int64(1256)

	response.Success(c, gin.H{
		"data": logs,
		"pagination": gin.H{
			"page":      page,
			"pageSize":  pageSize,
			"total":     total,
			"totalPage": (total + int64(pageSize) - 1) / int64(pageSize),
		},
	})
}

// GetLogStats 获取日志统计
func (h *SimpleOperationLogHandler) GetLogStats(c *gin.Context) {
	h.logger.Info("获取日志统计数据")

	stats := gin.H{
		"total_count":   1256,
		"today_count":   89,
		"success_count": 1189,
		"failure_count": 67,
		"success_rate":  94.67,
		"top_operations": []gin.H{
			{"operation_type": "tray.move", "count": 456, "percentage": 36.3},
			{"operation_type": "device.start", "count": 234, "percentage": 18.6},
			{"operation_type": "user.login", "count": 189, "percentage": 15.0},
		},
		"top_users": []gin.H{
			{"username": "operator01", "display_name": "操作员001", "count": 534, "percentage": 42.5},
			{"username": "admin", "display_name": "系统管理员", "count": 289, "percentage": 23.0},
		},
	}

	response.Success(c, stats)
}

// TrayList 托盘列表（兼容性接口）
func (h *SimpleOperationLogHandler) TrayList(c *gin.Context) {
	h.logger.Info("托盘列表请求")
	c.JSON(200, gin.H{"message": "请使用 /api/tray/list"})
}

// GetStorageConfig 获取存储配置（兼容性接口）
func (h *SimpleOperationLogHandler) GetStorageConfig(c *gin.Context) {
	h.logger.Info("获取存储配置")

	config := gin.H{
		"max_capacity":     10000,
		"current_usage":    6543,
		"usage_percentage": 65.43,
		"auto_backup":      true,
		"backup_interval":  24,
		"retention_days":   30,
		"last_backup":      time.Now().Add(-2 * time.Hour).Format("2006-01-02 15:04:05"),
	}

	response.Success(c, config)
}

// GetMachineStatus 获取机器状态（兼容性接口）
func (h *SimpleOperationLogHandler) GetMachineStatus(c *gin.Context) {
	h.logger.Info("获取机器状态")

	status := gin.H{
		"machine_id":    "VLM_001",
		"machine_name":  "主控VLM设备",
		"status":        "running",
		"online":        true,
		"temperature":   28.5,
		"humidity":      65.2,
		"uptime":        48.5,
		"total_operations": 15432,
		"operations_today": 234,
	}

	response.Success(c, status)
}

// GetBottomDistance 获取底部距离（兼容性接口）
func (h *SimpleOperationLogHandler) GetBottomDistance(c *gin.Context) {
	h.logger.Info("获取底部距离")

	distance := gin.H{
		"current_distance": 125.8,
		"min_distance":     10.0,
		"max_distance":     2000.0,
		"unit":            "mm",
		"accuracy":        "±0.1mm",
		"sensor_status":   "normal",
		"signal_quality":  98.5,
	}

	response.Success(c, distance)
}

// GetLaserInfo 获取激光信息（兼容性接口）
func (h *SimpleOperationLogHandler) GetLaserInfo(c *gin.Context) {
	h.logger.Info("获取激光信息")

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
	}

	response.Success(c, laserInfo)
}

// generateMockLogs 生成模拟日志数据
func (h *SimpleOperationLogHandler) generateMockLogs(page, pageSize int) []gin.H {
	logs := []gin.H{}

	operationTypes := []string{
		"device.start", "device.stop", "tray.move", "tray.extract", "user.login",
	}

	users := []gin.H{
		{"username": "admin", "display_name": "系统管理员"},
		{"username": "operator01", "display_name": "操作员001"},
		{"username": "operator02", "display_name": "操作员002"},
	}

	devices := []gin.H{
		{"id": "vlm_001", "name": "VLM设备1号"},
		{"id": "vlm_002", "name": "VLM设备2号"},
		{"id": "plc_main", "name": "主控PLC"},
	}

	results := []string{"success", "failure"}

	start := (page - 1) * pageSize

	for i := 0; i < pageSize; i++ {
		logID := start + i + 1
		user := users[i%len(users)]
		device := devices[i%len(devices)]
		opType := operationTypes[i%len(operationTypes)]
		result := results[i%len(results)]

		log := gin.H{
			"id":              logID,
			"username":        user["username"],
			"user_display_name": user["display_name"],
			"device_id":       device["id"],
			"device_name":     device["name"],
			"operation_type":  opType,
			"operation_desc":  "操作描述" + strconv.Itoa(i+1),
			"target_object":   "目标对象" + strconv.Itoa(i+1),
			"result":          result,
			"client_ip":       "192.168.1." + strconv.Itoa(100+i%50),
			"created_at":      time.Now().Add(-time.Duration(i*30) * time.Minute).Format("2006-01-02 15:04:05"),
		}

		if result == "failure" {
			log["error_message"] = "操作执行失败：设备响应超时"
		}

		logs = append(logs, log)
	}

	return logs
}