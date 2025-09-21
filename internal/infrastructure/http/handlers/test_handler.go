package handlers

import (
	"github.com/gin-gonic/gin"
	"go-backend/internal/shared/types"
	"go-backend/pkg/response"
)

// TestHandler 测试相关接口处理器
type TestHandler struct {
	logger types.Logger
}

// NewTestHandler 创建测试处理器
func NewTestHandler(logger types.Logger) *TestHandler {
	return &TestHandler{
		logger: logger,
	}
}

// RegisterRoutes 注册路由
func (h *TestHandler) RegisterRoutes(group types.RouteGroup) {
	// LED测试相关
	led := group.Group("/test/led")
	{
		led.POST("/single", h.TextTest)         // 单个LED测试
		led.POST("/all", h.TextTestAll)         // 全部LED测试
		led.POST("/update-ip", h.UpdateTextIP)  // 更新LED IP
		led.GET("/get-ip", h.GetTextIP)         // 获取LED IP
	}

	// 激光测试相关
	laser := group.Group("/test/laser")
	{
		laser.POST("/start", h.LaserTestStart)
		laser.POST("/stop", h.LaserTestStop)
		laser.POST("/home", h.LaserTestHome)
		laser.POST("/center", h.LaserTestCenter)
		laser.POST("/left-top", h.LaserTestLeftTop)
		laser.POST("/right-top", h.LaserTestRightTop)
		laser.POST("/left-lower", h.LaserTestLeftLower)
		laser.POST("/right-lower", h.LaserTestRightLower)
		laser.POST("/cycle-p1", h.LaserTestCycleP1)
		laser.POST("/cycle-p2", h.LaserTestCycleP2)
		laser.POST("/stop-cycle", h.LaserTestStopCycle)
		laser.GET("/info", h.GetLaserInfo)
	}

	// 校准相关
	calibration := group.Group("/test/calibration")
	{
		calibration.GET("/bottom-distance", h.GetBottomDistance)
		calibration.POST("/bottom-distance", h.ChangeBottomDistance)
	}

	// 机器参数和充电相关
	machines := group.Group("/machines")
	{
		machines.POST("/process", h.ProcessMoreTimes)
		machines.GET("/parameters", h.GetParameter)
		machines.GET("/charging/start", h.GetCharging)
	}
}

// LED测试相关接口

type TextTestRequest struct {
	Content string `json:"content" binding:"required"`
	IP      string `json:"ip,omitempty"`
}

type TextIPRequest struct {
	IP string `json:"ip" binding:"required"`
}

type TextIPResponse struct {
	IP string `json:"ip"`
}

func (h *TestHandler) TextTest(c *gin.Context) {
	var req TextTestRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid request parameters")
		return
	}

	// 模拟LED单个测试
	h.logger.Info("LED single test", map[string]interface{}{
		"content": req.Content,
		"ip":      req.IP,
	})

	response.Success(c, gin.H{
		"status":  "success",
		"message": "LED single test completed",
		"content": req.Content,
	})
}

func (h *TestHandler) TextTestAll(c *gin.Context) {
	var req TextTestRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid request parameters")
		return
	}

	// 模拟LED全部测试
	h.logger.Info("LED all test", map[string]interface{}{
		"content": req.Content,
	})

	response.Success(c, gin.H{
		"status":  "success",
		"message": "LED all test completed",
		"content": req.Content,
	})
}

func (h *TestHandler) UpdateTextIP(c *gin.Context) {
	var req TextIPRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid request parameters")
		return
	}

	// 模拟更新LED IP
	h.logger.Info("Update LED IP", map[string]interface{}{
		"ip": req.IP,
	})

	response.Success(c, gin.H{
		"status":  "success",
		"message": "LED IP updated successfully",
		"ip":      req.IP,
	})
}

func (h *TestHandler) GetTextIP(c *gin.Context) {
	// 模拟获取LED IP
	h.logger.Info("Get LED IP")

	response.Success(c, TextIPResponse{
		IP: "192.168.1.100",
	})
}

// 激光测试相关接口

func (h *TestHandler) LaserTestStart(c *gin.Context) {
	h.logger.Info("Laser test start")
	response.Success(c, gin.H{
		"status":  "success",
		"message": "Laser test started",
	})
}

func (h *TestHandler) LaserTestStop(c *gin.Context) {
	h.logger.Info("Laser test stop")
	response.Success(c, gin.H{
		"status":  "success",
		"message": "Laser test stopped",
	})
}

func (h *TestHandler) LaserTestHome(c *gin.Context) {
	h.logger.Info("Laser test home")
	response.Success(c, gin.H{
		"status":  "success",
		"message": "Laser moved to home position",
	})
}

func (h *TestHandler) LaserTestCenter(c *gin.Context) {
	h.logger.Info("Laser test center")
	response.Success(c, gin.H{
		"status":  "success",
		"message": "Laser moved to center position",
	})
}

func (h *TestHandler) LaserTestLeftTop(c *gin.Context) {
	h.logger.Info("Laser test left top")
	response.Success(c, gin.H{
		"status":  "success",
		"message": "Laser moved to left top position",
	})
}

func (h *TestHandler) LaserTestRightTop(c *gin.Context) {
	h.logger.Info("Laser test right top")
	response.Success(c, gin.H{
		"status":  "success",
		"message": "Laser moved to right top position",
	})
}

func (h *TestHandler) LaserTestLeftLower(c *gin.Context) {
	h.logger.Info("Laser test left lower")
	response.Success(c, gin.H{
		"status":  "success",
		"message": "Laser moved to left lower position",
	})
}

func (h *TestHandler) LaserTestRightLower(c *gin.Context) {
	h.logger.Info("Laser test right lower")
	response.Success(c, gin.H{
		"status":  "success",
		"message": "Laser moved to right lower position",
	})
}

func (h *TestHandler) LaserTestCycleP1(c *gin.Context) {
	h.logger.Info("Laser test cycle P1")
	response.Success(c, gin.H{
		"status":  "success",
		"message": "Laser cycle P1 started",
	})
}

func (h *TestHandler) LaserTestCycleP2(c *gin.Context) {
	h.logger.Info("Laser test cycle P2")
	response.Success(c, gin.H{
		"status":  "success",
		"message": "Laser cycle P2 started",
	})
}

func (h *TestHandler) LaserTestStopCycle(c *gin.Context) {
	h.logger.Info("Laser test stop cycle")
	response.Success(c, gin.H{
		"status":  "success",
		"message": "Laser cycle stopped",
	})
}

func (h *TestHandler) GetLaserInfo(c *gin.Context) {
	h.logger.Info("Get laser info")
	response.Success(c, gin.H{
		"position": gin.H{
			"x": 100.5,
			"y": 200.0,
			"z": 50.0,
		},
		"status":      "active",
		"temperature": 25.5,
		"power":       85.0,
	})
}

// 校准相关接口

type BottomDistanceRequest struct {
	Distance float64 `json:"distance" binding:"required"`
}

type BottomDistanceResponse struct {
	Distance float64 `json:"distance"`
}

func (h *TestHandler) GetBottomDistance(c *gin.Context) {
	h.logger.Info("Get bottom distance")
	response.Success(c, BottomDistanceResponse{
		Distance: 10.5,
	})
}

func (h *TestHandler) ChangeBottomDistance(c *gin.Context) {
	var req BottomDistanceRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid request parameters")
		return
	}

	h.logger.Info("Change bottom distance", map[string]interface{}{
		"distance": req.Distance,
	})

	response.Success(c, gin.H{
		"status":   "success",
		"message":  "Bottom distance changed successfully",
		"distance": req.Distance,
	})
}

// 机器参数和充电相关接口

type ProcessMoreTimesRequest struct {
	Page         int    `json:"page"`
	Commd        string `json:"commd"`
	OperatorAddr string `json:"operatorAddr"`
	WriteData    []int  `json:"writeData"`
}

type ParameterResponse struct {
	Parameters []gin.H `json:"parameters"`
}

func (h *TestHandler) ProcessMoreTimes(c *gin.Context) {
	var req ProcessMoreTimesRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid request parameters")
		return
	}

	h.logger.Info("Process more times", map[string]interface{}{
		"page":         req.Page,
		"command":      req.Commd,
		"operatorAddr": req.OperatorAddr,
		"writeData":    req.WriteData,
	})

	response.Success(c, gin.H{
		"status":  "success",
		"message": "Process completed successfully",
		"page":    req.Page,
	})
}

func (h *TestHandler) GetParameter(c *gin.Context) {
	h.logger.Info("Get parameters")

	// 模拟参数数据
	parameters := []gin.H{
		{
			"p_name":  "Motor Speed",
			"p_value": "1500",
			"p_unit":  "RPM",
		},
		{
			"p_name":  "Temperature",
			"p_value": "25.5",
			"p_unit":  "°C",
		},
		{
			"p_name":  "Pressure",
			"p_value": "101.3",
			"p_unit":  "kPa",
		},
	}

	response.Success(c, ParameterResponse{
		Parameters: parameters,
	})
}

func (h *TestHandler) GetCharging(c *gin.Context) {
	h.logger.Info("Get charging start")
	response.Success(c, gin.H{
		"status":  "success",
		"message": "Charging started",
		"voltage": 12.5,
		"current": 2.3,
	})
}

// Health 健康检查
func (h *TestHandler) Health() error {
	return nil
}