package handlers

import (
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"

	"go-backend/internal/shared/types"
	"go-backend/pkg/response"
)

// OperationLogHandler 操作日志处理器
type OperationLogHandler struct {
	logger types.Logger
}

// NewOperationLogHandler 创建操作日志处理器
func NewOperationLogHandler(logger types.Logger) *OperationLogHandler {
	return &OperationLogHandler{
		logger: logger,
	}
}

// RegisterRoutes 注册路由
func (h *OperationLogHandler) RegisterRoutes(rg types.RouteGroup) {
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

// OperationLog 操作日志结构
type OperationLog struct {
	ID            int64     `json:"id"`
	UserID        int64     `json:"user_id"`
	Username      string    `json:"username"`
	UserDisplayName string  `json:"user_display_name"`
	DeviceID      string    `json:"device_id"`
	DeviceName    string    `json:"device_name"`
	OperationType string    `json:"operation_type"`
	OperationDesc string    `json:"operation_desc"`
	TargetObject  string    `json:"target_object"`
	Result        string    `json:"result"`
	ErrorMessage  string    `json:"error_message"`
	ClientIP      string    `json:"client_ip"`
	UserAgent     string    `json:"user_agent"`
	CreatedAt     time.Time `json:"created_at"`
}

// LogStats 日志统计
type LogStats struct {
	TotalCount     int64             `json:"total_count"`
	TodayCount     int64             `json:"today_count"`
	SuccessCount   int64             `json:"success_count"`
	FailureCount   int64             `json:"failure_count"`
	SuccessRate    float64           `json:"success_rate"`
	TopOperations  []OperationStat   `json:"top_operations"`
	TopUsers       []UserStat        `json:"top_users"`
	HourlyStats    []HourlyStat      `json:"hourly_stats"`
	OperationTypes map[string]int64  `json:"operation_types"`
}

// OperationStat 操作统计
type OperationStat struct {
	OperationType string `json:"operation_type"`
	Count         int64  `json:"count"`
	Percentage    float64 `json:"percentage"`
}

// UserStat 用户统计
type UserStat struct {
	Username    string `json:"username"`
	DisplayName string `json:"display_name"`
	Count       int64  `json:"count"`
	Percentage  float64 `json:"percentage"`
}

// HourlyStat 小时统计
type HourlyStat struct {
	Hour         int   `json:"hour"`
	Count        int64 `json:"count"`
	SuccessCount int64 `json:"success_count"`
	FailureCount int64 `json:"failure_count"`
}

// GetOperationLogs 获取操作日志列表
func (h *OperationLogHandler) GetOperationLogs(c *gin.Context) {
	// 解析查询参数
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("pageSize", "20"))
	operation := c.Query("operation")
	result := c.Query("result")
	operator := c.Query("operator")
	ip := c.Query("ip")
	keyword := c.Query("keyword")

	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 || pageSize > 100 {
		pageSize = 20
	}

	h.logger.Info("获取操作日志列表",
		"page", page,
		"pageSize", pageSize,
		"operation", operation,
		"result", result,
		"operator", operator,
		"ip", ip,
		"keyword", keyword,
	)

	// 生成模拟数据
	logs := h.generateMockOperationLogs(page, pageSize, operation, result, operator, ip, keyword)
	total := h.getMockTotalCount(operation, result, operator, ip, keyword)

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
func (h *OperationLogHandler) GetLogStats(c *gin.Context) {
	h.logger.Info("获取日志统计数据")

	stats := h.generateMockLogStats()
	response.Success(c, stats)
}

// TrayList 托盘列表（兼容性接口）
func (h *OperationLogHandler) TrayList(c *gin.Context) {
	h.logger.Info("托盘列表请求")

	// 重定向到标准托盘API
	c.Redirect(http.StatusFound, "/api/tray/list")
}

// GetStorageConfig 获取存储配置（兼容性接口）
func (h *OperationLogHandler) GetStorageConfig(c *gin.Context) {
	h.logger.Info("获取存储配置")

	// 模拟存储配置数据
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
		"last_backup":      time.Now().Add(-2 * time.Hour).Format("2006-01-02 15:04:05"),
		"next_backup":      time.Now().Add(22 * time.Hour).Format("2006-01-02 15:04:05"),
	}

	response.Success(c, config)
}

// GetMachineStatus 获取机器状态（兼容性接口）
func (h *OperationLogHandler) GetMachineStatus(c *gin.Context) {
	h.logger.Info("获取机器状态")

	// 模拟机器状态数据
	status := gin.H{
		"machine_id":    "VLM_001",
		"machine_name":  "主控VLM设备",
		"status":        "running",
		"online":        true,
		"temperature":   28.5,
		"humidity":      65.2,
		"power_status":  "normal",
		"error_count":   0,
		"last_error":    "",
		"uptime":        time.Since(time.Now().Add(-48 * time.Hour)).Hours(),
		"total_operations": 15432,
		"operations_today": 234,
		"last_maintenance": time.Now().Add(-7 * 24 * time.Hour).Format("2006-01-02"),
		"next_maintenance": time.Now().Add(23 * 24 * time.Hour).Format("2006-01-02"),
		"firmware_version": "v2.1.3",
		"hardware_version": "v1.8.2",
	}

	response.Success(c, status)
}

// GetBottomDistance 获取底部距离（兼容性接口）
func (h *OperationLogHandler) GetBottomDistance(c *gin.Context) {
	h.logger.Info("获取底部距离")

	// 模拟距离数据
	distance := gin.H{
		"current_distance": 125.8,
		"min_distance":     10.0,
		"max_distance":     2000.0,
		"unit":            "mm",
		"accuracy":        "±0.1mm",
		"sensor_status":   "normal",
		"last_calibration": time.Now().Add(-30 * 24 * time.Hour).Format("2006-01-02"),
		"calibration_due":  time.Now().Add(335 * 24 * time.Hour).Format("2006-01-02"),
		"measurement_count": 98432,
		"error_count":     12,
		"signal_quality":  98.5,
	}

	response.Success(c, distance)
}

// GetLaserInfo 获取激光信息（兼容性接口）
func (h *OperationLogHandler) GetLaserInfo(c *gin.Context) {
	h.logger.Info("获取激光信息")

	// 模拟激光信息数据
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
		"last_calibration":     time.Now().Add(-15 * 24 * time.Hour).Format("2006-01-02"),
		"next_calibration":     time.Now().Add(75 * 24 * time.Hour).Format("2006-01-02"),
	}

	response.Success(c, laserInfo)
}

// generateMockOperationLogs 生成模拟操作日志
func (h *OperationLogHandler) generateMockOperationLogs(page, pageSize int, operation, result, operator, ip, keyword string) []OperationLog {
	logs := []OperationLog{}

	operationTypes := []string{
		"device.start", "device.stop", "device.reset", "device.maintain",
		"tray.move", "tray.extract", "tray.return", "tray.create", "tray.delete",
		"user.login", "user.logout", "user.create", "user.update", "user.delete",
		"system.backup", "system.restore", "system.config", "system.update",
		"plc.write", "plc.read", "laser.calibrate", "led.message",
	}

	users := []struct {
		id          int64
		username    string
		displayName string
	}{
		{1, "admin", "系统管理员"},
		{2, "operator01", "操作员001"},
		{3, "operator02", "操作员002"},
		{4, "maintenance", "维护人员"},
		{5, "supervisor", "主管"},
	}

	devices := []struct {
		id   string
		name string
	}{
		{"vlm_001", "VLM设备1号"},
		{"vlm_002", "VLM设备2号"},
		{"plc_main", "主控PLC"},
		{"laser_main", "激光定位系统"},
		{"led_main", "LED显示屏"},
	}

	results := []string{"success", "failure", "warning"}
	descriptions := map[string]string{
		"device.start":    "启动设备",
		"device.stop":     "停止设备",
		"device.reset":    "重置设备",
		"device.maintain": "设备维护",
		"tray.move":       "移动托盘",
		"tray.extract":    "取出托盘",
		"tray.return":     "归还托盘",
		"user.login":      "用户登录",
		"user.logout":     "用户登出",
		"system.backup":   "系统备份",
		"plc.write":       "PLC写入操作",
		"laser.calibrate": "激光校准",
		"led.message":     "LED消息发送",
	}

	// 计算起始索引
	start := (page - 1) * pageSize

	for i := 0; i < pageSize; i++ {
		logID := int64(start + i + 1)
		user := users[i%len(users)]
		device := devices[i%len(devices)]
		opType := operationTypes[i%len(operationTypes)]
		result := results[i%len(results)]

		// 应用过滤条件
		if operation != "" && opType != operation {
			continue
		}
		if result != "" && result != result {
			continue
		}
		if operator != "" && user.username != operator {
			continue
		}

		errorMsg := ""
		if result == "failure" {
			errorMsg = "操作执行失败：设备响应超时"
		}

		log := OperationLog{
			ID:              logID,
			UserID:          user.id,
			Username:        user.username,
			UserDisplayName: user.displayName,
			DeviceID:        device.id,
			DeviceName:      device.name,
			OperationType:   opType,
			OperationDesc:   descriptions[opType],
			TargetObject:    "目标对象" + strconv.Itoa(i+1),
			Result:          result,
			ErrorMessage:    errorMsg,
			ClientIP:        "192.168.1." + strconv.Itoa(100+i%50),
			UserAgent:       "VLM-HMI/1.0",
			CreatedAt:       time.Now().Add(-time.Duration(i*30) * time.Minute),
		}

		logs = append(logs, log)
	}

	return logs
}

// getMockTotalCount 获取模拟总数
func (h *OperationLogHandler) getMockTotalCount(operation, result, operator, ip, keyword string) int64 {
	// 根据过滤条件返回不同的总数
	baseCount := int64(1256)

	if operation != "" {
		baseCount = baseCount / 5
	}
	if result != "" {
		baseCount = baseCount / 2
	}
	if operator != "" {
		baseCount = baseCount / 3
	}

	return baseCount
}

// generateMockLogStats 生成模拟日志统计
func (h *OperationLogHandler) generateMockLogStats() LogStats {
	totalCount := int64(1256)
	todayCount := int64(89)
	successCount := int64(1189)
	failureCount := totalCount - successCount

	stats := LogStats{
		TotalCount:   totalCount,
		TodayCount:   todayCount,
		SuccessCount: successCount,
		FailureCount: failureCount,
		SuccessRate:  float64(successCount) / float64(totalCount) * 100,
		TopOperations: []OperationStat{
			{OperationType: "tray.move", Count: 456, Percentage: 36.3},
			{OperationType: "device.start", Count: 234, Percentage: 18.6},
			{OperationType: "user.login", Count: 189, Percentage: 15.0},
			{OperationType: "device.stop", Count: 156, Percentage: 12.4},
			{OperationType: "tray.extract", Count: 98, Percentage: 7.8},
		},
		TopUsers: []UserStat{
			{Username: "operator01", DisplayName: "操作员001", Count: 534, Percentage: 42.5},
			{Username: "admin", DisplayName: "系统管理员", Count: 289, Percentage: 23.0},
			{Username: "operator02", DisplayName: "操作员002", Count: 234, Percentage: 18.6},
			{Username: "maintenance", DisplayName: "维护人员", Count: 123, Percentage: 9.8},
			{Username: "supervisor", DisplayName: "主管", Count: 76, Percentage: 6.1},
		},
		HourlyStats: make([]HourlyStat, 24),
		OperationTypes: map[string]int64{
			"device":  542,
			"tray":    389,
			"user":    234,
			"system":  91,
		},
	}

	// 生成24小时统计
	for i := 0; i < 24; i++ {
		baseCount := int64(20 + i*2)
		if i >= 8 && i <= 18 { // 工作时间
			baseCount *= 3
		}
		failCount := baseCount / 20 // 5%失败率

		stats.HourlyStats[i] = HourlyStat{
			Hour:         i,
			Count:        baseCount,
			SuccessCount: baseCount - failCount,
			FailureCount: failCount,
		}
	}

	return stats
}