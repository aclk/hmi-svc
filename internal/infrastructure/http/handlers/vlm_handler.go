package handlers

import (
	"github.com/gin-gonic/gin"
	"go-backend/internal/application/services"
	"go-backend/internal/domain/vlm/entity"
	"go-backend/internal/infrastructure/http/helpers"
	"go-backend/internal/shared/types"
	"go-backend/pkg/response"
)

// VLMHandler VLM智能仓库系统处理器
type VLMHandler struct {
	vlmService    *services.VLMService
	logger        types.Logger
	configService *services.ConfigService
}

// NewVLMHandler 创建VLM处理器
func NewVLMHandler(vlmService *services.VLMService, logger types.Logger, configService *services.ConfigService) *VLMHandler {
	return &VLMHandler{
		vlmService:    vlmService,
		logger:        logger,
		configService: configService,
	}
}

func (h *VLMHandler) capabilityContext(c *gin.Context) (map[string]interface{}, bool, bool) {
	config, ok := helpers.RequireCapability(c, h.logger, h.configService, services.CapabilityVLMControl)
	if !ok {
		return nil, false, false
	}
	return config, helpers.SimulationEnabled(config), true
}

func (h *VLMHandler) withSimulation(c *gin.Context, fn func(simulation bool)) {
	_, simulation, ok := h.capabilityContext(c)
	if !ok {
		return
	}
	fn(simulation)
}

// RegisterRoutes 注册VLM相关路由
func (h *VLMHandler) RegisterRoutes(group types.RouteGroup) {
	// VLM系统控制
	system := group.Group("/vlm/system")
	{
		system.GET("/:systemId/status", h.GetSystemStatus)
		system.PUT("/:systemId/mode", h.SetOperationMode)
		system.POST("/:systemId/emergency-stop", h.EmergencyStop)
	}

	// 托盘控制
	trays := group.Group("/vlm/trays")
	{
		trays.GET("/list", h.GetTrayList)
		trays.POST("/:trayId/move-to-exit", h.MoveTrayToExit)
	}

	// 料盒组装
	assembly := group.Group("/vlm/assembly")
	{
		assembly.POST("/create", h.CreateAssemblyRequest)
		assembly.POST("/:requestId/execute", h.ExecuteAssemblyRequest)
	}

	// 光栅控制（新功能）
	grating := group.Group("/vlm/grating")
	{
		grating.POST("/measure-height", h.MeasureContentHeight)
	}

	// LED显示控制
	led := group.Group("/vlm/led")
	{
		led.POST("/display", h.DisplayMessage)
	}

	// 设备控制
	device := group.Group("/vlm/device")
	{
		device.POST("/control", h.DeviceControl)
	}

	// 告警管理
	alarms := group.Group("/vlm/alarms")
	{
		alarms.GET("/active", h.GetActiveAlarms)
		alarms.POST("/acknowledge", h.AcknowledgeAlarm)
	}

	// 数据收集
	data := group.Group("/vlm/data")
	{
		data.POST("/collect", h.CollectData)
		data.GET("/history", h.GetDataHistory)
	}
}

// VLM系统控制接口

// GetSystemStatus 获取VLM系统状态
func (h *VLMHandler) GetSystemStatus(c *gin.Context) {
	h.withSimulation(c, func(simulation bool) {
		systemID := c.Param("systemId")
		if systemID == "" {
			response.BadRequest(c, "Missing system ID")
			return
		}

		statusResp, err := h.vlmService.GetSystemStatus(c.Request.Context(), systemID)
		if err != nil {
			h.logger.Error("Failed to get system status", map[string]interface{}{
				"systemID": systemID,
				"error":    err.Error(),
			})
			response.InternalError(c, "Failed to get system status")
			return
		}

		statusResp.Simulation = simulation
		response.Success(c, statusResp)
	})
}

// SetOperationModeRequest 设置操作模式请求
type SetOperationModeRequest struct {
	Mode string `json:"mode" binding:"required"`
}

// SetOperationMode 设置操作模式
func (h *VLMHandler) SetOperationMode(c *gin.Context) {
	h.withSimulation(c, func(simulation bool) {
		systemID := c.Param("systemId")
		if systemID == "" {
			response.BadRequest(c, "Missing system ID")
			return
		}

		var req SetOperationModeRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			response.BadRequest(c, "Invalid request parameters")
			return
		}

		err := h.vlmService.SetOperationMode(c.Request.Context(), systemID, parseOperationMode(req.Mode))
		if err != nil {
			h.logger.Error("Failed to set operation mode", map[string]interface{}{
				"systemID": systemID,
				"mode":     req.Mode,
				"error":    err.Error(),
			})
			response.InternalError(c, "Failed to set operation mode")
			return
		}

		response.Success(c, gin.H{
			"status":     "success",
			"message":    "Operation mode updated successfully",
			"systemId":   systemID,
			"mode":       req.Mode,
			"simulation": simulation,
		})
	})
}

// EmergencyStop 紧急停止
func (h *VLMHandler) EmergencyStop(c *gin.Context) {
	h.withSimulation(c, func(simulation bool) {
		systemID := c.Param("systemId")
		if systemID == "" {
			response.BadRequest(c, "Missing system ID")
			return
		}

		err := h.vlmService.EmergencyStop(c.Request.Context(), systemID)
		if err != nil {
			h.logger.Error("Failed to execute emergency stop", map[string]interface{}{
				"systemID": systemID,
				"error":    err.Error(),
			})
			response.InternalError(c, "Failed to execute emergency stop")
			return
		}

		response.Success(c, gin.H{
			"status":     "success",
			"message":    "Emergency stop executed successfully",
			"systemId":   systemID,
			"simulation": simulation,
		})
	})
}

// 托盘控制接口

// GetTrayList 获取托盘列表
func (h *VLMHandler) GetTrayList(c *gin.Context) {
	h.withSimulation(c, func(simulation bool) {
		filter := services.TrayFilter{
			Status: c.Query("status"),
			Type:   c.Query("type"),
		}

		trayList, err := h.vlmService.GetTrayList(c.Request.Context(), filter)
		if err != nil {
			h.logger.Error("Failed to get tray list", map[string]interface{}{
				"filter": filter,
				"error":  err.Error(),
			})
			response.InternalError(c, "Failed to get tray list")
			return
		}

		trayList.Simulation = simulation
		trayList.Simulation = simulation
		response.Success(c, trayList)
	})
}

// MoveTrayToExitRequest 移动托盘到出口请求
type MoveTrayToExitRequest struct {
	SystemID  string `json:"systemId" binding:"required"`
	ExitLevel int    `json:"exitLevel" binding:"required"`
}

// MoveTrayToExit 移动托盘到出口
func (h *VLMHandler) MoveTrayToExit(c *gin.Context) {
	h.withSimulation(c, func(simulation bool) {
		trayID := c.Param("trayId")
		if trayID == "" {
			response.BadRequest(c, "Missing tray ID")
			return
		}

		var req MoveTrayToExitRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			response.BadRequest(c, "Invalid request parameters")
			return
		}

		moveRequest := services.MoveTrayRequest{
			SystemID:  req.SystemID,
			TrayID:    trayID,
			ExitLevel: req.ExitLevel,
		}

		err := h.vlmService.MoveTrayToExit(c.Request.Context(), moveRequest)
		if err != nil {
			h.logger.Error("Failed to move tray to exit", map[string]interface{}{
				"trayID":    trayID,
				"systemID":  req.SystemID,
				"exitLevel": req.ExitLevel,
				"error":     err.Error(),
			})
			response.InternalError(c, "Failed to move tray to exit")
			return
		}

		response.Success(c, gin.H{
			"status":     "success",
			"message":    "Tray moved to exit successfully",
			"trayId":     trayID,
			"exitLevel":  req.ExitLevel,
			"simulation": simulation,
		})
	})
}

// 料盒组装接口

// CreateAssemblyRequest 创建组装请求
func (h *VLMHandler) CreateAssemblyRequest(c *gin.Context) {
	h.withSimulation(c, func(simulation bool) {
		var req services.CreateAssemblyRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			response.BadRequest(c, "Invalid request parameters")
			return
		}

		assemblyResp, err := h.vlmService.CreateAssemblyRequest(c.Request.Context(), req)
		if err != nil {
			h.logger.Error("Failed to create assembly request", map[string]interface{}{
				"materialBoxIDs": req.MaterialBoxIDs,
				"targetTrayID":   req.TargetTrayID,
				"requestedBy":    req.RequestedBy,
				"error":          err.Error(),
			})
			response.InternalError(c, "Failed to create assembly request")
			return
		}

		assemblyResp.Simulation = simulation
		response.Success(c, assemblyResp)
	})
}

// ExecuteAssemblyRequest 执行组装请求
func (h *VLMHandler) ExecuteAssemblyRequest(c *gin.Context) {
	h.withSimulation(c, func(simulation bool) {
		requestID := c.Param("requestId")
		if requestID == "" {
			response.BadRequest(c, "Missing request ID")
			return
		}

		err := h.vlmService.ExecuteAssemblyRequest(c.Request.Context(), requestID)
		if err != nil {
			h.logger.Error("Failed to execute assembly request", map[string]interface{}{
				"requestID": requestID,
				"error":     err.Error(),
			})
			response.InternalError(c, "Failed to execute assembly request")
			return
		}

		response.Success(c, gin.H{
			"status":    "success",
			"message":   "Assembly request executed successfully",
			"requestId": requestID,
		})
	})
}

// 光栅控制接口（新功能）

// MeasureContentHeight 测量货物高度
func (h *VLMHandler) MeasureContentHeight(c *gin.Context) {
	h.withSimulation(c, func(simulation bool) {
		var req services.HeightMeasureRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			response.BadRequest(c, "Invalid request parameters")
			return
		}

		heightResp, err := h.vlmService.MeasureContentHeight(c.Request.Context(), req)
		if err != nil {
			h.logger.Error("Failed to measure content height", map[string]interface{}{
				"systemID":        req.SystemID,
				"gratingID":       req.GratingID,
				"referenceTrayID": req.ReferenceTrayID,
				"error":           err.Error(),
			})
			response.InternalError(c, "Failed to measure content height")
			return
		}

		heightResp.Simulation = simulation
		response.Success(c, heightResp)
	})
}

// LED显示控制接口

// DisplayMessage 在LED上显示消息
func (h *VLMHandler) DisplayMessage(c *gin.Context) {
	h.withSimulation(c, func(simulation bool) {
		var req services.LEDDisplayRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			response.BadRequest(c, "Invalid request parameters")
			return
		}

		err := h.vlmService.DisplayMessage(c.Request.Context(), req)
		if err != nil {
			h.logger.Error("Failed to display message on LED", map[string]interface{}{
				"systemID":  req.SystemID,
				"displayID": req.DisplayID,
				"content":   req.Content,
				"mode":      req.Mode,
				"error":     err.Error(),
			})
			response.InternalError(c, "Failed to display message on LED")
			return
		}

		response.Success(c, gin.H{
			"status":    "success",
			"message":   "LED message displayed successfully",
			"displayId": req.DisplayID,
			"content":   req.Content,
		})
	})
}

// 工具函数

// parseOperationMode 解析操作模式
func parseOperationMode(mode string) entity.VLMOperationMode {
	switch mode {
	case "local":
		return entity.VLMModeLocal
	case "remote":
		return entity.VLMModeRemote
	case "auto":
		return entity.VLMModeAuto
	default:
		return entity.VLMModeLocal
	}
}

// 设备控制接口

// DeviceControlRequest 设备控制请求
type DeviceControlRequest struct {
	DeviceID   string                 `json:"device_id" binding:"required"`
	Command    string                 `json:"command" binding:"required"`
	Parameters map[string]interface{} `json:"parameters,omitempty"`
}

// DeviceControl 设备控制
func (h *VLMHandler) DeviceControl(c *gin.Context) {
	h.withSimulation(c, func(simulation bool) {
		var req DeviceControlRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			response.BadRequest(c, "Invalid request parameters")
			return
		}

		h.logger.Info("Device control request", map[string]interface{}{
			"device_id":  req.DeviceID,
			"command":    req.Command,
			"parameters": req.Parameters,
		})

		// 模拟设备控制执行
		response.Success(c, gin.H{
			"status":    "success",
			"message":   "Device control executed successfully",
			"device_id": req.DeviceID,
			"command":   req.Command,
			"result":    "completed",
			"timestamp": "2023-12-01T10:30:00Z",
		})
	})
}

// 告警管理接口

// GetActiveAlarms 获取活动告警
func (h *VLMHandler) GetActiveAlarms(c *gin.Context) {
	h.withSimulation(c, func(simulation bool) {
		h.logger.Info("Get active alarms")

		// 模拟告警数据
		alarms := []gin.H{
			{
				"id":           "alarm-001",
				"type":         "warning",
				"level":        "medium",
				"source":       "vlm-system-01",
				"message":      "Temperature slightly elevated",
				"description":  "System temperature is 5°C above normal range",
				"timestamp":    "2023-12-01T10:25:00Z",
				"acknowledged": false,
			},
			{
				"id":           "alarm-002",
				"type":         "error",
				"level":        "high",
				"source":       "laser-positioning",
				"message":      "Laser positioning accuracy degraded",
				"description":  "Laser positioning accuracy is below 95%",
				"timestamp":    "2023-12-01T10:20:00Z",
				"acknowledged": false,
			},
		}

		response.Success(c, gin.H{
			"alarms": alarms,
			"total":  len(alarms),
			"count_by_level": gin.H{
				"high":   1,
				"medium": 1,
				"low":    0,
			},
		})
	})
}

// AcknowledgeAlarmRequest 确认告警请求
type AcknowledgeAlarmRequest struct {
	AlarmID string `json:"alarm_id" binding:"required"`
	UserID  string `json:"user_id" binding:"required"`
	Comment string `json:"comment,omitempty"`
}

// AcknowledgeAlarm 确认告警
func (h *VLMHandler) AcknowledgeAlarm(c *gin.Context) {
	h.withSimulation(c, func(simulation bool) {
		var req AcknowledgeAlarmRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			response.BadRequest(c, "Invalid request parameters")
			return
		}

		h.logger.Info("Acknowledge alarm", map[string]interface{}{
			"alarm_id": req.AlarmID,
			"user_id":  req.UserID,
			"comment":  req.Comment,
		})

		response.Success(c, gin.H{
			"status":          "success",
			"message":         "Alarm acknowledged successfully",
			"alarm_id":        req.AlarmID,
			"acknowledged_by": req.UserID,
			"timestamp":       "2023-12-01T10:30:00Z",
		})
	})
}

// 数据收集接口

// CollectDataRequest 数据收集请求
type CollectDataRequest struct {
	SystemID  string   `json:"system_id" binding:"required"`
	DataTypes []string `json:"data_types" binding:"required"`
	Duration  int      `json:"duration,omitempty"`
	Interval  int      `json:"interval,omitempty"`
}

// CollectData 收集数据
func (h *VLMHandler) CollectData(c *gin.Context) {
	h.withSimulation(c, func(simulation bool) {
		var req CollectDataRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			response.BadRequest(c, "Invalid request parameters")
			return
		}

		h.logger.Info("Collect data request", map[string]interface{}{
			"system_id":  req.SystemID,
			"data_types": req.DataTypes,
			"duration":   req.Duration,
			"interval":   req.Interval,
		})

		response.Success(c, gin.H{
			"status":               "success",
			"message":              "Data collection started",
			"system_id":            req.SystemID,
			"data_types":           req.DataTypes,
			"collection_id":        "collection-001",
			"start_time":           "2023-12-01T10:30:00Z",
			"estimated_completion": "2023-12-01T10:35:00Z",
		})
	})
}

// GetDataHistory 获取历史数据
func (h *VLMHandler) GetDataHistory(c *gin.Context) {
	h.withSimulation(c, func(simulation bool) {
		systemID := c.Query("system_id")
		dataType := c.Query("data_type")
		startTime := c.Query("start_time")
		endTime := c.Query("end_time")

		h.logger.Info("Get data history", map[string]interface{}{
			"system_id":  systemID,
			"data_type":  dataType,
			"start_time": startTime,
			"end_time":   endTime,
		})

		// 模拟历史数据
		historyData := []gin.H{}
		for i := 0; i < 10; i++ {
			historyData = append(historyData, gin.H{
				"timestamp": "2023-12-01T10:00:00Z",
				"value":     25.5 + float64(i)*0.5,
				"unit":      "°C",
				"quality":   "good",
			})
		}

		response.Success(c, gin.H{
			"system_id":  systemID,
			"data_type":  dataType,
			"start_time": startTime,
			"end_time":   endTime,
			"data":       historyData,
			"total":      len(historyData),
		})
	})
}

// Health 健康检查
func (h *VLMHandler) Health() error {
	return nil
}
