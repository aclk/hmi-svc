package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"go-backend/internal/application/services"
	"go-backend/internal/domain/plc/entity"
	"go-backend/internal/domain/plc/service"
	"go-backend/internal/infrastructure/http/helpers"
	"go-backend/internal/shared/types"
	"go-backend/pkg/response"
)

// PLCHandler PLC处理器
type PLCHandler struct {
	plcService    *service.PLCService
	logger        types.Logger
	configService *services.ConfigService
}

// NewPLCHandler 创建PLC处理器
func NewPLCHandler(plcService *service.PLCService, logger types.Logger, configService *services.ConfigService) *PLCHandler {
	return &PLCHandler{
		plcService:    plcService,
		logger:        logger,
		configService: configService,
	}
}

func (h *PLCHandler) capabilityContext(c *gin.Context) (map[string]interface{}, bool, bool) {
	config, ok := helpers.RequireCapability(c, h.logger, h.configService, services.CapabilityDiagnostics)
	if !ok {
		return nil, false, false
	}
	return config, helpers.SimulationEnabled(config), true
}

func (h *PLCHandler) withSimulation(c *gin.Context, fn func(simulation bool)) {
	_, simulation, ok := h.capabilityContext(c)
	if !ok {
		return
	}
	fn(simulation)
}

// RegisterRoutes 注册路由
func (h *PLCHandler) RegisterRoutes(rg types.RouteGroup) {
	// PLC点位配置路由 - 遵循 /plc/* 标准 (路由组已包含 /api/v1 前缀)
	rg.GET("/plc/machine-points", h.GetMachinePoints)
	rg.GET("/plc/machine-points/enabled", h.GetEnabledMachinePoints)
	rg.GET("/plc/machine-points/page/:page", h.GetMachinePointsByPage)
	rg.GET("/plc/machine-points/plc/:plcIP", h.GetMachinePointsByPLC)
	rg.GET("/plc/machine-points/tag/:tagName", h.GetMachinePointByTagName)
	rg.GET("/plc/machine-points/stats", h.GetMachinePointsStats)

	// 激光配置路由 - 遵循 /plc/* 标准 (路由组已包含 /api/v1 前缀)
	rg.GET("/plc/laser-config", h.GetLaserConfig)
	rg.PUT("/plc/laser-config", h.UpdateLaserConfig)

	// 兼容性路由（保持与旧API兼容）
	rg.GET("/machinePoints", h.GetMachinePoints)
	rg.GET("/laserConfig", h.GetLaserConfig)
}

// GetMachinePoints 获取所有PLC点位配置
func (h *PLCHandler) GetMachinePoints(c *gin.Context) {
	h.withSimulation(c, func(simulation bool) {
		h.logger.Info("获取所有PLC点位配置")

		points, err := h.plcService.GetMachinePoints(c.Request.Context())
		if err != nil {
			h.logger.Error("获取PLC点位配置失败", "error", err)
			c.JSON(http.StatusInternalServerError, gin.H{"error": "获取PLC点位配置失败"})
			return
		}

		response.Success(c, gin.H{
			"total":      len(points),
			"data":       points,
			"simulation": simulation,
		})
	})
}

// GetEnabledMachinePoints 获取所有启用的PLC点位配置
func (h *PLCHandler) GetEnabledMachinePoints(c *gin.Context) {
	h.withSimulation(c, func(simulation bool) {
		h.logger.Info("获取启用的PLC点位配置")

		points, err := h.plcService.GetEnabledMachinePoints(c.Request.Context())
		if err != nil {
			h.logger.Error("获取启用的PLC点位配置失败", "error", err)
			c.JSON(http.StatusInternalServerError, gin.H{"error": "获取启用的PLC点位配置失败"})
			return
		}

		response.Success(c, gin.H{
			"total":      len(points),
			"data":       points,
			"simulation": simulation,
		})
	})
}

// GetMachinePointsByPage 根据页面获取PLC点位配置
func (h *PLCHandler) GetMachinePointsByPage(c *gin.Context) {
	h.withSimulation(c, func(simulation bool) {
		page := c.Param("page")
		if page == "" {
			response.BadRequest(c, "页面参数不能为空")
			return
		}

		h.logger.Info("根据页面获取PLC点位配置", "page", page)

		points, err := h.plcService.GetMachinePointsByPage(c.Request.Context(), page)
		if err != nil {
			h.logger.Error("根据页面获取PLC点位配置失败", "error", err, "page", page)
			c.JSON(http.StatusInternalServerError, gin.H{"error": "获取PLC点位配置失败"})
			return
		}

		response.Success(c, gin.H{
			"page":       page,
			"total":      len(points),
			"data":       points,
			"simulation": simulation,
		})
	})
}

// GetMachinePointsByPLC 根据PLC IP获取点位配置
func (h *PLCHandler) GetMachinePointsByPLC(c *gin.Context) {
	h.withSimulation(c, func(simulation bool) {
		plcIP := c.Param("plcIP")
		if plcIP == "" {
			response.BadRequest(c, "PLC IP参数不能为空")
			return
		}

		h.logger.Info("根据PLC IP获取点位配置", "plcIP", plcIP)

		points, err := h.plcService.GetMachinePointsByPLC(c.Request.Context(), plcIP)
		if err != nil {
			h.logger.Error("根据PLC IP获取点位配置失败", "error", err, "plcIP", plcIP)
			c.JSON(http.StatusInternalServerError, gin.H{"error": "获取PLC点位配置失败"})
			return
		}

		response.Success(c, gin.H{
			"plc_ip":     plcIP,
			"total":      len(points),
			"data":       points,
			"simulation": simulation,
		})
	})
}

// GetMachinePointByTagName 根据标签名获取PLC点位配置
func (h *PLCHandler) GetMachinePointByTagName(c *gin.Context) {
	h.withSimulation(c, func(simulation bool) {
		tagName := c.Param("tagName")
		if tagName == "" {
			response.BadRequest(c, "标签名参数不能为空")
			return
		}

		h.logger.Info("根据标签名获取PLC点位配置", "tagName", tagName)

		point, err := h.plcService.GetMachinePointByTagName(c.Request.Context(), tagName)
		if err != nil {
			h.logger.Error("根据标签名获取PLC点位配置失败", "error", err, "tagName", tagName)
			if err.Error() == "machine point not found: "+tagName {
				response.NotFound(c, "未找到指定的PLC点位配置")
				return
			}
			c.JSON(http.StatusInternalServerError, gin.H{"error": "获取PLC点位配置失败"})
			return
		}

		response.Success(c, gin.H{
			"point":      point,
			"simulation": simulation,
		})
	})
}

// GetLaserConfig 获取激光配置
func (h *PLCHandler) GetLaserConfig(c *gin.Context) {
	h.withSimulation(c, func(simulation bool) {
		h.logger.Info("获取激光配置")

		laser, err := h.plcService.GetLaserConfig(c.Request.Context())
		if err != nil {
			h.logger.Error("获取激光配置失败", "error", err)
			if err.Error() == "laser config not found" {
				response.NotFound(c, "未找到激光配置")
				return
			}
			c.JSON(http.StatusInternalServerError, gin.H{"error": "获取激光配置失败"})
			return
		}

		response.Success(c, gin.H{
			"config":     laser,
			"simulation": simulation,
		})
	})
}

// UpdateLaserConfig 更新激光配置
func (h *PLCHandler) UpdateLaserConfig(c *gin.Context) {
	h.withSimulation(c, func(simulation bool) {
		h.logger.Info("更新激光配置")

		var laser map[string]interface{}
		if err := c.ShouldBindJSON(&laser); err != nil {
			h.logger.Warn("激光配置参数绑定失败", "error", err)
			response.BadRequest(c, "激光配置参数格式错误")
			return
		}

		// 构建激光实体
		laserEntity := &entity.Laser{}

		if laserIP, ok := laser["laser_ip"].(string); ok {
			laserEntity.LaserIP = laserIP
		}
		if laserPort, ok := laser["laser_port"].(string); ok {
			laserEntity.LaserPort = laserPort
		}
		if bottomDistance, ok := laser["bottom_distance"].(float64); ok {
			laserEntity.BottomDistance = int(bottomDistance)
		}
		if topDistance, ok := laser["top_distance"].(float64); ok {
			laserEntity.TopDistance = int(topDistance)
		}
		if mibuZ, ok := laser["mibu_z"].(float64); ok {
			laserEntity.MibuZ = int(mibuZ)
		}
		if topMibuZ, ok := laser["top_mibu_z"].(float64); ok {
			laserEntity.TopMibuZ = int(topMibuZ)
		}
		if dibuX, ok := laser["dibu_x"].(float64); ok {
			laserEntity.DibuX = int(dibuX)
		}
		if dibuY, ok := laser["dibu_y"].(float64); ok {
			laserEntity.DibuY = int(dibuY)
		}
		if dibuMibuX, ok := laser["dibu_mibu_x"].(float64); ok {
			laserEntity.DibuMibuX = int(dibuMibuX)
		}
		if dibuMibuY, ok := laser["dibu_mibu_y"].(float64); ok {
			laserEntity.DibuMibuY = int(dibuMibuY)
		}
		if topBuMibuX, ok := laser["top_bu_mibu_x"].(float64); ok {
			laserEntity.TopBuMibuX = int(topBuMibuX)
		}
		if topBuMibuY, ok := laser["top_bu_mibu_y"].(float64); ok {
			laserEntity.TopBuMibuY = int(topBuMibuY)
		}
		if trayX, ok := laser["tray_x"].(float64); ok {
			laserEntity.TrayX = int(trayX)
		}
		if trayY, ok := laser["tray_y"].(float64); ok {
			laserEntity.TrayY = int(trayY)
		}
		if trayZ, ok := laser["tray_z"].(float64); ok {
			laserEntity.TrayZ = int(trayZ)
		}

		if err := h.plcService.UpdateLaserConfig(c.Request.Context(), laserEntity); err != nil {
			h.logger.Error("更新激光配置失败", "error", err)
			c.JSON(http.StatusInternalServerError, gin.H{"error": "更新激光配置失败"})
			return
		}

		response.Success(c, gin.H{"message": "激光配置更新成功"})
	})
}

// GetMachinePointsStats 获取PLC点位统计信息
func (h *PLCHandler) GetMachinePointsStats(c *gin.Context) {
	h.logger.Info("获取PLC点位统计信息")

	// 获取所有点位
	allPoints, err := h.plcService.GetMachinePoints(c.Request.Context())
	if err != nil {
		h.logger.Error("获取PLC点位统计失败", "error", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "获取PLC点位统计失败"})
		return
	}

	// 获取启用的点位
	enabledPoints, err := h.plcService.GetEnabledMachinePoints(c.Request.Context())
	if err != nil {
		h.logger.Error("获取启用PLC点位统计失败", "error", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "获取PLC点位统计失败"})
		return
	}

	// 统计不同PLC IP的点位数量
	plcStats := make(map[string]int)
	pageStats := make(map[string]int)

	for _, point := range allPoints {
		plcStats[point.PlcIP]++
		pageStats[point.Page]++
	}

	stats := gin.H{
		"total_points":      len(allPoints),
		"enabled_points":    len(enabledPoints),
		"disabled_points":   len(allPoints) - len(enabledPoints),
		"plc_distribution":  plcStats,
		"page_distribution": pageStats,
	}

	response.Success(c, stats)
}
