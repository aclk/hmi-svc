package handlers

import (
	"strconv"

	"github.com/gin-gonic/gin"

	"go-backend/internal/infrastructure/external/device"
	"go-backend/internal/infrastructure/external/grating"
	"go-backend/internal/infrastructure/external/laser"
	"go-backend/internal/infrastructure/external/led"
	"go-backend/internal/infrastructure/external/plc"
	"go-backend/internal/shared/types"
	"go-backend/pkg/response"
)

// MultiDeviceHandler 多设备通信管理处理器
type MultiDeviceHandler struct {
	deviceManager *device.DeviceManager
	logger        types.Logger
}

// NewMultiDeviceHandler 创建多设备通信管理处理器
func NewMultiDeviceHandler(deviceManager *device.DeviceManager, logger types.Logger) *MultiDeviceHandler {
	return &MultiDeviceHandler{
		deviceManager: deviceManager,
		logger:        logger,
	}
}

// RegisterRoutes 注册路由
func (h *MultiDeviceHandler) RegisterRoutes(rg types.RouteGroup) {
	// 设备管理路由
	devices := rg.Group("/multi-devices")
	{
		devices.GET("", h.GetAllDevices)
		devices.GET("/:deviceId", h.GetDevice)
		devices.GET("/type/:deviceType", h.GetDevicesByType)
		devices.POST("/:deviceId/connect", h.ConnectDevice)
		devices.POST("/:deviceId/disconnect", h.DisconnectDevice)

		// 设备注册路由
		devices.POST("/plc/register", h.RegisterPLC)
		devices.POST("/laser/register", h.RegisterLaser)
		devices.POST("/led/register", h.RegisterLED)
		devices.POST("/grating/register", h.RegisterGrating)

		// 激光设备操作路由
		laser := devices.Group("/laser/:deviceId")
		{
			laser.GET("/measurement", h.GetLaserMeasurement)
			laser.GET("/status", h.GetLaserStatus)
			laser.POST("/start-measurement", h.StartLaserMeasurement)
			laser.POST("/stop-measurement", h.StopLaserMeasurement)
			laser.POST("/set-power", h.SetLaserPower)
			laser.POST("/calibrate", h.CalibrateLaser)
		}

		// LED显示屏操作路由
		led := devices.Group("/led/:deviceId")
		{
			led.GET("/status", h.GetLEDStatus)
			led.POST("/display-text", h.DisplayLEDText)
			led.POST("/display-message", h.DisplayLEDMessage)
			led.POST("/display-scrolling", h.DisplayScrollingText)
			led.POST("/clear", h.ClearLEDScreen)
			led.POST("/brightness", h.SetLEDBrightness)
			led.POST("/power-on", h.PowerOnLED)
			led.POST("/power-off", h.PowerOffLED)
		}

		// 光栅测量设备操作路由
		grating := devices.Group("/grating/:deviceId")
		{
			grating.GET("/data", h.GetGratingData)
			grating.GET("/register/:address", h.GetGratingRegister)
			grating.GET("/registers/:startAddress/:quantity", h.GetGratingRegisters)
		}

		// PLC设备操作路由 (VLM专用控制通过现有PLC处理器处理)
	}
}

// GetAllDevices 获取所有设备
func (h *MultiDeviceHandler) GetAllDevices(c *gin.Context) {
	devices := h.deviceManager.GetAllDevices()
	response.Success(c, gin.H{
		"total":   len(devices),
		"devices": devices,
	})
}

// GetDevice 获取设备信息
func (h *MultiDeviceHandler) GetDevice(c *gin.Context) {
	deviceID := c.Param("deviceId")
	if deviceID == "" {
		response.BadRequest(c, "设备ID不能为空")
		return
	}

	device, err := h.deviceManager.GetDevice(deviceID)
	if err != nil {
		h.logger.Error("获取设备信息失败", "device_id", deviceID, "error", err)
		response.NotFound(c, err.Error())
		return
	}

	response.Success(c, device)
}

// GetDevicesByType 根据类型获取设备
func (h *MultiDeviceHandler) GetDevicesByType(c *gin.Context) {
	deviceType := device.DeviceType(c.Param("deviceType"))
	if deviceType == "" {
		response.BadRequest(c, "设备类型不能为空")
		return
	}

	devices := h.deviceManager.GetDevicesByType(deviceType)
	response.Success(c, gin.H{
		"type":    deviceType,
		"total":   len(devices),
		"devices": devices,
	})
}

// ConnectDevice 连接设备
func (h *MultiDeviceHandler) ConnectDevice(c *gin.Context) {
	deviceID := c.Param("deviceId")
	if deviceID == "" {
		response.BadRequest(c, "设备ID不能为空")
		return
	}

	err := h.deviceManager.ConnectDevice(c.Request.Context(), deviceID)
	if err != nil {
		h.logger.Error("连接设备失败", "device_id", deviceID, "error", err)
		response.InternalError(c, "连接设备失败: "+err.Error())
		return
	}

	response.Success(c, gin.H{"message": "设备连接成功"})
}

// DisconnectDevice 断开设备连接
func (h *MultiDeviceHandler) DisconnectDevice(c *gin.Context) {
	deviceID := c.Param("deviceId")
	if deviceID == "" {
		response.BadRequest(c, "设备ID不能为空")
		return
	}

	err := h.deviceManager.DisconnectDevice(deviceID)
	if err != nil {
		h.logger.Error("断开设备连接失败", "device_id", deviceID, "error", err)
		response.InternalError(c, "断开设备连接失败: "+err.Error())
		return
	}

	response.Success(c, gin.H{"message": "设备断开连接成功"})
}

// RegisterPLC 注册PLC设备
func (h *MultiDeviceHandler) RegisterPLC(c *gin.Context) {
	var req struct {
		ID     string `json:"id" binding:"required"`
		Name   string `json:"name" binding:"required"`
		Config plc.VLMPLCConfig `json:"config" binding:"required"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "参数绑定失败: "+err.Error())
		return
	}

	err := h.deviceManager.RegisterPLC(req.ID, req.Name, req.Config)
	if err != nil {
		h.logger.Error("注册PLC设备失败", "error", err)
		response.InternalError(c, "注册PLC设备失败: "+err.Error())
		return
	}

	response.Success(c, gin.H{"message": "PLC设备注册成功"})
}

// RegisterLaser 注册激光设备
func (h *MultiDeviceHandler) RegisterLaser(c *gin.Context) {
	var req struct {
		ID     string `json:"id" binding:"required"`
		Name   string `json:"name" binding:"required"`
		Config laser.LaserConfig `json:"config" binding:"required"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "参数绑定失败: "+err.Error())
		return
	}

	err := h.deviceManager.RegisterLaser(req.ID, req.Name, req.Config)
	if err != nil {
		h.logger.Error("注册激光设备失败", "error", err)
		response.InternalError(c, "注册激光设备失败: "+err.Error())
		return
	}

	response.Success(c, gin.H{"message": "激光设备注册成功"})
}

// RegisterLED 注册LED显示屏
func (h *MultiDeviceHandler) RegisterLED(c *gin.Context) {
	var req struct {
		ID     string `json:"id" binding:"required"`
		Name   string `json:"name" binding:"required"`
		Config led.LEDConfig `json:"config" binding:"required"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "参数绑定失败: "+err.Error())
		return
	}

	err := h.deviceManager.RegisterLED(req.ID, req.Name, req.Config)
	if err != nil {
		h.logger.Error("注册LED设备失败", "error", err)
		response.InternalError(c, "注册LED设备失败: "+err.Error())
		return
	}

	response.Success(c, gin.H{"message": "LED设备注册成功"})
}

// RegisterGrating 注册光栅测量设备
func (h *MultiDeviceHandler) RegisterGrating(c *gin.Context) {
	var req struct {
		ID     string `json:"id" binding:"required"`
		Name   string `json:"name" binding:"required"`
		Config grating.GratingConfig `json:"config" binding:"required"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "参数绑定失败: "+err.Error())
		return
	}

	err := h.deviceManager.RegisterGrating(req.ID, req.Name, req.Config)
	if err != nil {
		h.logger.Error("注册光栅设备失败", "error", err)
		response.InternalError(c, "注册光栅设备失败: "+err.Error())
		return
	}

	response.Success(c, gin.H{"message": "光栅设备注册成功"})
}

// ===== 激光设备操作 =====

// GetLaserMeasurement 获取激光测量数据
func (h *MultiDeviceHandler) GetLaserMeasurement(c *gin.Context) {
	deviceID := c.Param("deviceId")
	client, err := h.deviceManager.GetLaserClient(deviceID)
	if err != nil {
		response.NotFound(c, err.Error())
		return
	}

	measurement, err := client.GetMeasurement(c.Request.Context())
	if err != nil {
		h.logger.Error("获取激光测量数据失败", "device_id", deviceID, "error", err)
		response.InternalError(c, "获取激光测量数据失败: "+err.Error())
		return
	}

	response.Success(c, measurement)
}

// GetLaserStatus 获取激光设备状态
func (h *MultiDeviceHandler) GetLaserStatus(c *gin.Context) {
	deviceID := c.Param("deviceId")
	client, err := h.deviceManager.GetLaserClient(deviceID)
	if err != nil {
		response.NotFound(c, err.Error())
		return
	}

	status, err := client.GetStatus(c.Request.Context())
	if err != nil {
		h.logger.Error("获取激光设备状态失败", "device_id", deviceID, "error", err)
		response.InternalError(c, "获取激光设备状态失败: "+err.Error())
		return
	}

	response.Success(c, status)
}

// StartLaserMeasurement 启动激光测量
func (h *MultiDeviceHandler) StartLaserMeasurement(c *gin.Context) {
	deviceID := c.Param("deviceId")
	client, err := h.deviceManager.GetLaserClient(deviceID)
	if err != nil {
		response.NotFound(c, err.Error())
		return
	}

	var params map[string]interface{}
	if err := c.ShouldBindJSON(&params); err != nil {
		response.BadRequest(c, "参数绑定失败: "+err.Error())
		return
	}

	err = client.StartMeasurement(c.Request.Context(), params)
	if err != nil {
		h.logger.Error("启动激光测量失败", "device_id", deviceID, "error", err)
		response.InternalError(c, "启动激光测量失败: "+err.Error())
		return
	}

	response.Success(c, gin.H{"message": "激光测量启动成功"})
}

// StopLaserMeasurement 停止激光测量
func (h *MultiDeviceHandler) StopLaserMeasurement(c *gin.Context) {
	deviceID := c.Param("deviceId")
	client, err := h.deviceManager.GetLaserClient(deviceID)
	if err != nil {
		response.NotFound(c, err.Error())
		return
	}

	err = client.StopMeasurement(c.Request.Context())
	if err != nil {
		h.logger.Error("停止激光测量失败", "device_id", deviceID, "error", err)
		response.InternalError(c, "停止激光测量失败: "+err.Error())
		return
	}

	response.Success(c, gin.H{"message": "激光测量停止成功"})
}

// SetLaserPower 设置激光功率
func (h *MultiDeviceHandler) SetLaserPower(c *gin.Context) {
	deviceID := c.Param("deviceId")
	client, err := h.deviceManager.GetLaserClient(deviceID)
	if err != nil {
		response.NotFound(c, err.Error())
		return
	}

	var req struct {
		Level int `json:"level" binding:"required,min=0,max=100"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "参数绑定失败: "+err.Error())
		return
	}

	err = client.SetPowerLevel(c.Request.Context(), req.Level)
	if err != nil {
		h.logger.Error("设置激光功率失败", "device_id", deviceID, "error", err)
		response.InternalError(c, "设置激光功率失败: "+err.Error())
		return
	}

	response.Success(c, gin.H{"message": "激光功率设置成功"})
}

// CalibrateLaser 校准激光设备
func (h *MultiDeviceHandler) CalibrateLaser(c *gin.Context) {
	deviceID := c.Param("deviceId")
	client, err := h.deviceManager.GetLaserClient(deviceID)
	if err != nil {
		response.NotFound(c, err.Error())
		return
	}

	var req struct {
		ReferenceDistance float64 `json:"reference_distance" binding:"required"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "参数绑定失败: "+err.Error())
		return
	}

	err = client.Calibrate(c.Request.Context(), req.ReferenceDistance)
	if err != nil {
		h.logger.Error("校准激光设备失败", "device_id", deviceID, "error", err)
		response.InternalError(c, "校准激光设备失败: "+err.Error())
		return
	}

	response.Success(c, gin.H{"message": "激光设备校准成功"})
}

// ===== LED显示屏操作 =====

// GetLEDStatus 获取LED显示屏状态
func (h *MultiDeviceHandler) GetLEDStatus(c *gin.Context) {
	deviceID := c.Param("deviceId")
	client, err := h.deviceManager.GetLEDClient(deviceID)
	if err != nil {
		response.NotFound(c, err.Error())
		return
	}

	status, err := client.GetStatus(c.Request.Context())
	if err != nil {
		h.logger.Error("获取LED状态失败", "device_id", deviceID, "error", err)
		response.InternalError(c, "获取LED状态失败: "+err.Error())
		return
	}

	response.Success(c, status)
}

// DisplayLEDText 显示LED文本
func (h *MultiDeviceHandler) DisplayLEDText(c *gin.Context) {
	deviceID := c.Param("deviceId")
	client, err := h.deviceManager.GetLEDClient(deviceID)
	if err != nil {
		response.NotFound(c, err.Error())
		return
	}

	var display led.LEDDisplay
	if err := c.ShouldBindJSON(&display); err != nil {
		response.BadRequest(c, "参数绑定失败: "+err.Error())
		return
	}

	err = client.DisplayText(c.Request.Context(), display)
	if err != nil {
		h.logger.Error("LED显示文本失败", "device_id", deviceID, "error", err)
		response.InternalError(c, "LED显示文本失败: "+err.Error())
		return
	}

	response.Success(c, gin.H{"message": "LED文本显示成功"})
}

// DisplayLEDMessage 显示LED消息
func (h *MultiDeviceHandler) DisplayLEDMessage(c *gin.Context) {
	deviceID := c.Param("deviceId")
	client, err := h.deviceManager.GetLEDClient(deviceID)
	if err != nil {
		response.NotFound(c, err.Error())
		return
	}

	var req struct {
		Message  string `json:"message" binding:"required"`
		Duration int    `json:"duration"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "参数绑定失败: "+err.Error())
		return
	}

	err = client.DisplayMessage(c.Request.Context(), req.Message, req.Duration)
	if err != nil {
		h.logger.Error("LED显示消息失败", "device_id", deviceID, "error", err)
		response.InternalError(c, "LED显示消息失败: "+err.Error())
		return
	}

	response.Success(c, gin.H{"message": "LED消息显示成功"})
}

// DisplayScrollingText 显示滚动文本
func (h *MultiDeviceHandler) DisplayScrollingText(c *gin.Context) {
	deviceID := c.Param("deviceId")
	client, err := h.deviceManager.GetLEDClient(deviceID)
	if err != nil {
		response.NotFound(c, err.Error())
		return
	}

	var req struct {
		Text      string `json:"text" binding:"required"`
		Direction string `json:"direction"`
		Speed     int    `json:"speed"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "参数绑定失败: "+err.Error())
		return
	}

	if req.Direction == "" {
		req.Direction = "left"
	}
	if req.Speed == 0 {
		req.Speed = 5
	}

	err = client.DisplayScrollingText(c.Request.Context(), req.Text, req.Direction, req.Speed)
	if err != nil {
		h.logger.Error("LED显示滚动文本失败", "device_id", deviceID, "error", err)
		response.InternalError(c, "LED显示滚动文本失败: "+err.Error())
		return
	}

	response.Success(c, gin.H{"message": "LED滚动文本显示成功"})
}

// ClearLEDScreen 清空LED屏幕
func (h *MultiDeviceHandler) ClearLEDScreen(c *gin.Context) {
	deviceID := c.Param("deviceId")
	client, err := h.deviceManager.GetLEDClient(deviceID)
	if err != nil {
		response.NotFound(c, err.Error())
		return
	}

	err = client.ClearScreen(c.Request.Context())
	if err != nil {
		h.logger.Error("清空LED屏幕失败", "device_id", deviceID, "error", err)
		response.InternalError(c, "清空LED屏幕失败: "+err.Error())
		return
	}

	response.Success(c, gin.H{"message": "LED屏幕清空成功"})
}

// SetLEDBrightness 设置LED亮度
func (h *MultiDeviceHandler) SetLEDBrightness(c *gin.Context) {
	deviceID := c.Param("deviceId")
	client, err := h.deviceManager.GetLEDClient(deviceID)
	if err != nil {
		response.NotFound(c, err.Error())
		return
	}

	var req struct {
		Brightness int `json:"brightness" binding:"required,min=0,max=100"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "参数绑定失败: "+err.Error())
		return
	}

	err = client.SetBrightness(c.Request.Context(), req.Brightness)
	if err != nil {
		h.logger.Error("设置LED亮度失败", "device_id", deviceID, "error", err)
		response.InternalError(c, "设置LED亮度失败: "+err.Error())
		return
	}

	response.Success(c, gin.H{"message": "LED亮度设置成功"})
}

// PowerOnLED 开启LED显示屏
func (h *MultiDeviceHandler) PowerOnLED(c *gin.Context) {
	deviceID := c.Param("deviceId")
	client, err := h.deviceManager.GetLEDClient(deviceID)
	if err != nil {
		response.NotFound(c, err.Error())
		return
	}

	err = client.PowerOn(c.Request.Context())
	if err != nil {
		h.logger.Error("开启LED显示屏失败", "device_id", deviceID, "error", err)
		response.InternalError(c, "开启LED显示屏失败: "+err.Error())
		return
	}

	response.Success(c, gin.H{"message": "LED显示屏开启成功"})
}

// PowerOffLED 关闭LED显示屏
func (h *MultiDeviceHandler) PowerOffLED(c *gin.Context) {
	deviceID := c.Param("deviceId")
	client, err := h.deviceManager.GetLEDClient(deviceID)
	if err != nil {
		response.NotFound(c, err.Error())
		return
	}

	err = client.PowerOff(c.Request.Context())
	if err != nil {
		h.logger.Error("关闭LED显示屏失败", "device_id", deviceID, "error", err)
		response.InternalError(c, "关闭LED显示屏失败: "+err.Error())
		return
	}

	response.Success(c, gin.H{"message": "LED显示屏关闭成功"})
}

// ===== 光栅测量设备操作 =====

// GetGratingData 获取光栅测量数据
func (h *MultiDeviceHandler) GetGratingData(c *gin.Context) {
	deviceID := c.Param("deviceId")
	client, err := h.deviceManager.GetGratingClient(deviceID)
	if err != nil {
		response.NotFound(c, err.Error())
		return
	}

	data, err := client.ReadGratingData(c.Request.Context())
	if err != nil {
		h.logger.Error("获取光栅数据失败", "device_id", deviceID, "error", err)
		response.InternalError(c, "获取光栅数据失败: "+err.Error())
		return
	}

	response.Success(c, data)
}

// GetGratingRegister 获取光栅寄存器数据
func (h *MultiDeviceHandler) GetGratingRegister(c *gin.Context) {
	deviceID := c.Param("deviceId")
	addressStr := c.Param("address")

	address, err := strconv.ParseUint(addressStr, 10, 16)
	if err != nil {
		response.BadRequest(c, "无效的地址参数")
		return
	}

	client, err := h.deviceManager.GetGratingClient(deviceID)
	if err != nil {
		response.NotFound(c, err.Error())
		return
	}

	value, err := client.ReadSingleRegister(c.Request.Context(), uint16(address))
	if err != nil {
		h.logger.Error("读取光栅寄存器失败", "device_id", deviceID, "address", address, "error", err)
		response.InternalError(c, "读取光栅寄存器失败: "+err.Error())
		return
	}

	response.Success(c, gin.H{
		"address": address,
		"value":   value,
	})
}

// GetGratingRegisters 获取多个光栅寄存器数据
func (h *MultiDeviceHandler) GetGratingRegisters(c *gin.Context) {
	deviceID := c.Param("deviceId")
	startAddressStr := c.Param("startAddress")
	quantityStr := c.Param("quantity")

	startAddress, err := strconv.ParseUint(startAddressStr, 10, 16)
	if err != nil {
		response.BadRequest(c, "无效的起始地址参数")
		return
	}

	quantity, err := strconv.ParseUint(quantityStr, 10, 16)
	if err != nil {
		response.BadRequest(c, "无效的数量参数")
		return
	}

	client, err := h.deviceManager.GetGratingClient(deviceID)
	if err != nil {
		response.NotFound(c, err.Error())
		return
	}

	values, err := client.ReadMultipleRegisters(c.Request.Context(), uint16(startAddress), uint16(quantity))
	if err != nil {
		h.logger.Error("读取光栅寄存器失败", "device_id", deviceID, "start_address", startAddress, "quantity", quantity, "error", err)
		response.InternalError(c, "读取光栅寄存器失败: "+err.Error())
		return
	}

	response.Success(c, gin.H{
		"start_address": startAddress,
		"quantity":      quantity,
		"values":        values,
	})
}

// 注意：PLC设备通过现有的VLM专用PLC处理器进行管理
// VLM PLC客户端专门处理立体货柜、堆垛机、AGV等设备的控制
// 这里的设备管理器主要处理独立的激光、LED、光栅设备

// Health 健康检查
func (h *MultiDeviceHandler) Health() error {
	return nil
}