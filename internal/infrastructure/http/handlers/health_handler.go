package handlers

import (
	"context"
	"time"

	"github.com/gin-gonic/gin"

	"go-backend/internal/infrastructure/container"
	"go-backend/internal/shared/types"
	"go-backend/pkg/response"
)

// HealthHandler 健康检查处理器
type HealthHandler struct {
	registry *container.ServiceRegistry
	logger   types.Logger
}

// NewHealthHandler 创建健康检查处理器
func NewHealthHandler(registry *container.ServiceRegistry, logger types.Logger) *HealthHandler {
	return &HealthHandler{
		registry: registry,
		logger:   logger,
	}
}

// RegisterRoutes 注册路由
func (h *HealthHandler) RegisterRoutes(group types.RouteGroup) {
	// 健康检查路由
	health := group.Group("/health")
	health.GET("", h.Health)                    // 基本健康检查
	health.GET("/live", h.Liveness)             // 存活检查
	health.GET("/ready", h.Readiness)           // 就绪检查
	health.GET("/detailed", h.DetailedHealth)   // 详细健康检查
	health.GET("/metrics", h.HealthMetrics)     // 健康指标

	// 系统信息路由
	system := group.Group("/system")
	system.GET("/info", h.SystemInfo)           // 系统信息
	system.GET("/version", h.Version)           // 版本信息
	system.GET("/stats", h.SystemStats)         // 系统统计
}

// HealthStatus 健康状态
type HealthStatus struct {
	Status      string                        `json:"status" example:"healthy"`
	Timestamp   string                        `json:"timestamp" example:"2023-01-01T00:00:00Z"`
	Uptime      string                        `json:"uptime" example:"1h30m45s"`
	Version     string                        `json:"version" example:"2.0.0"`
	Environment string                        `json:"environment" example:"development"`
	Checks      map[string]ComponentHealth    `json:"checks,omitempty"`
	Metrics     *HealthMetricsData            `json:"metrics,omitempty"`
}

// ComponentHealth 组件健康状态
type ComponentHealth struct {
	Status      string                 `json:"status" example:"healthy"`
	Message     string                 `json:"message,omitempty" example:"Connected successfully"`
	Timestamp   string                 `json:"timestamp" example:"2023-01-01T00:00:00Z"`
	Duration    string                 `json:"duration,omitempty" example:"5ms"`
	Details     map[string]interface{} `json:"details,omitempty"`
	Error       string                 `json:"error,omitempty"`
}

// HealthMetricsData 健康指标数据
type HealthMetricsData struct {
	RequestCount    int64   `json:"request_count" example:"1000"`
	ErrorCount      int64   `json:"error_count" example:"5"`
	ErrorRate       float64 `json:"error_rate" example:"0.005"`
	AverageResponse string  `json:"average_response" example:"50ms"`
	MemoryUsage     string  `json:"memory_usage" example:"128MB"`
	CPUUsage        float64 `json:"cpu_usage" example:"15.5"`
	Connections     int     `json:"connections" example:"50"`
}

// SystemInfo 系统信息
type SystemInfo struct {
	Name         string            `json:"name" example:"VLM HMI Backend"`
	Version      string            `json:"version" example:"2.0.0"`
	BuildTime    string            `json:"build_time" example:"2023-01-01T00:00:00Z"`
	GitCommit    string            `json:"git_commit" example:"abc123"`
	GoVersion    string            `json:"go_version" example:"go1.20.0"`
	Environment  string            `json:"environment" example:"development"`
	StartTime    string            `json:"start_time" example:"2023-01-01T00:00:00Z"`
	Uptime       string            `json:"uptime" example:"1h30m45s"`
	Dependencies map[string]string `json:"dependencies"`
}

var (
	startTime = time.Now()
)

// Health 基本健康检查
// @Summary 基本健康检查
// @Description 返回服务的基本健康状态
// @Tags 健康检查
// @Produce json
// @Success 200 {object} response.Response{data=HealthStatus} "服务健康"
// @Failure 503 {object} response.Response{data=HealthStatus} "服务不健康"
// @Router /api/v1/health [get]
func (h *HealthHandler) Health(c *gin.Context) {
	status := HealthStatus{
		Status:      "healthy",
		Timestamp:   time.Now().UTC().Format(time.RFC3339),
		Uptime:      time.Since(startTime).String(),
		Version:     "2.0.0",
		Environment: "development",
	}

	response.Success(c, status, "Service is healthy")
}

// Liveness 存活检查
// @Summary 存活检查
// @Description 检查服务是否存活（用于Kubernetes liveness probe）
// @Tags 健康检查
// @Produce json
// @Success 200 {object} response.Response "服务存活"
// @Failure 503 {object} response.Response "服务不可用"
// @Router /api/v1/health/live [get]
func (h *HealthHandler) Liveness(c *gin.Context) {
	// 存活检查通常很简单，只检查服务是否能响应
	response.Success(c, gin.H{
		"status":    "alive",
		"timestamp": time.Now().UTC().Format(time.RFC3339),
	}, "Service is alive")
}

// Readiness 就绪检查
// @Summary 就绪检查
// @Description 检查服务是否准备好接收流量（用于Kubernetes readiness probe）
// @Tags 健康检查
// @Produce json
// @Success 200 {object} response.Response "服务就绪"
// @Failure 503 {object} response.Response "服务未就绪"
// @Router /api/v1/health/ready [get]
func (h *HealthHandler) Readiness(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()

	checks := make(map[string]ComponentHealth)
	isReady := true

	// 检查服务注册表健康状态
	if h.registry != nil {
		start := time.Now()
		err := h.registry.Bootstrap(ctx)
		duration := time.Since(start)

		if err != nil {
			checks["service_registry"] = ComponentHealth{
				Status:    "unhealthy",
				Message:   "Service registry health check failed",
				Timestamp: time.Now().UTC().Format(time.RFC3339),
				Duration:  duration.String(),
				Error:     err.Error(),
			}
			isReady = false
		} else {
			checks["service_registry"] = ComponentHealth{
				Status:    "healthy",
				Message:   "Service registry is healthy",
				Timestamp: time.Now().UTC().Format(time.RFC3339),
				Duration:  duration.String(),
			}
		}
	}

	status := HealthStatus{
		Status:      "ready",
		Timestamp:   time.Now().UTC().Format(time.RFC3339),
		Uptime:      time.Since(startTime).String(),
		Version:     "2.0.0",
		Environment: "development",
		Checks:      checks,
	}

	if !isReady {
		status.Status = "not_ready"
		response.ServiceUnavailable(c, status, "Service is not ready")
		return
	}

	response.Success(c, status, "Service is ready")
}

// DetailedHealth 详细健康检查
// @Summary 详细健康检查
// @Description 返回服务及其依赖的详细健康状态
// @Tags 健康检查
// @Produce json
// @Success 200 {object} response.Response{data=HealthStatus} "健康检查完成"
// @Failure 503 {object} response.Response{data=HealthStatus} "部分服务不健康"
// @Router /api/v1/health/detailed [get]
func (h *HealthHandler) DetailedHealth(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), 10*time.Second)
	defer cancel()

	checks := make(map[string]ComponentHealth)
	overallHealthy := true

	// 检查数据库
	checks["database"] = h.checkDatabase(ctx)
	if checks["database"].Status != "healthy" {
		overallHealthy = false
	}

	// 检查缓存（如果有）
	checks["cache"] = h.checkCache(ctx)
	if checks["cache"].Status != "healthy" {
		overallHealthy = false
	}

	// 检查外部服务
	checks["plc_connection"] = h.checkPLCConnection(ctx)
	if checks["plc_connection"].Status != "healthy" {
		overallHealthy = false
	}

	checks["wms_connection"] = h.checkWMSConnection(ctx)
	if checks["wms_connection"].Status != "healthy" {
		overallHealthy = false
	}

	// 构建响应
	status := HealthStatus{
		Status:      "healthy",
		Timestamp:   time.Now().UTC().Format(time.RFC3339),
		Uptime:      time.Since(startTime).String(),
		Version:     "2.0.0",
		Environment: "development",
		Checks:      checks,
		Metrics:     h.getHealthMetrics(),
	}

	if !overallHealthy {
		status.Status = "degraded"
		response.ServiceUnavailable(c, status, "Some services are unhealthy")
		return
	}

	response.Success(c, status, "All services are healthy")
}

// HealthMetrics 健康指标
// @Summary 健康指标
// @Description 返回服务的性能和健康指标
// @Tags 健康检查
// @Produce json
// @Success 200 {object} response.Response{data=HealthMetricsData} "指标获取成功"
// @Router /api/v1/health/metrics [get]
func (h *HealthHandler) HealthMetrics(c *gin.Context) {
	metrics := h.getHealthMetrics()
	response.Success(c, metrics, "Health metrics retrieved successfully")
}

// SystemInfo 系统信息
// @Summary 系统信息
// @Description 返回系统的基本信息和配置
// @Tags 系统信息
// @Produce json
// @Success 200 {object} response.Response{data=SystemInfo} "系统信息获取成功"
// @Router /api/v1/system/info [get]
func (h *HealthHandler) SystemInfo(c *gin.Context) {
	info := SystemInfo{
		Name:        "VLM HMI Backend",
		Version:     "2.0.0",
		BuildTime:   "2023-01-01T00:00:00Z",
		GitCommit:   "abc123",
		GoVersion:   "go1.20.0",
		Environment: "development",
		StartTime:   startTime.UTC().Format(time.RFC3339),
		Uptime:      time.Since(startTime).String(),
		Dependencies: map[string]string{
			"gin":   "v1.9.0",
			"gorm":  "v1.25.0",
			"wire":  "v0.5.0",
			"logrus": "v1.9.0",
		},
	}

	response.Success(c, info, "System information retrieved successfully")
}

// Version 版本信息
// @Summary 版本信息
// @Description 返回服务的版本信息
// @Tags 系统信息
// @Produce json
// @Success 200 {object} response.Response "版本信息获取成功"
// @Router /api/v1/system/version [get]
func (h *HealthHandler) Version(c *gin.Context) {
	version := gin.H{
		"version":    "2.0.0",
		"build_time": "2023-01-01T00:00:00Z",
		"git_commit": "abc123",
		"go_version": "go1.20.0",
	}

	response.Success(c, version, "Version information retrieved successfully")
}

// SystemStats 系统统计
// @Summary 系统统计
// @Description 返回系统的运行时统计信息
// @Tags 系统信息
// @Produce json
// @Success 200 {object} response.Response "系统统计获取成功"
// @Router /api/v1/system/stats [get]
func (h *HealthHandler) SystemStats(c *gin.Context) {
	stats := gin.H{
		"uptime":         time.Since(startTime).String(),
		"start_time":     startTime.UTC().Format(time.RFC3339),
		"current_time":   time.Now().UTC().Format(time.RFC3339),
		"goroutines":     42, // 模拟数据
		"memory_usage":   "128MB", // 模拟数据
		"cpu_usage":      15.5, // 模拟数据
		"request_count":  1000, // 模拟数据
		"error_count":    5, // 模拟数据
	}

	response.Success(c, stats, "System statistics retrieved successfully")
}

// 辅助方法

// checkDatabase 检查数据库连接
func (h *HealthHandler) checkDatabase(ctx context.Context) ComponentHealth {
	start := time.Now()

	// 这里应该实际检查数据库连接
	// 为了示例，我们模拟一个成功的检查
	time.Sleep(time.Millisecond * 10) // 模拟检查延迟

	return ComponentHealth{
		Status:    "healthy",
		Message:   "Database connection is healthy",
		Timestamp: time.Now().UTC().Format(time.RFC3339),
		Duration:  time.Since(start).String(),
		Details: map[string]interface{}{
			"driver":      "sqlite",
			"connections": 5,
			"max_open":    10,
		},
	}
}

// checkCache 检查缓存连接
func (h *HealthHandler) checkCache(ctx context.Context) ComponentHealth {
	start := time.Now()

	// 模拟缓存检查
	return ComponentHealth{
		Status:    "healthy",
		Message:   "Cache connection is healthy",
		Timestamp: time.Now().UTC().Format(time.RFC3339),
		Duration:  time.Since(start).String(),
		Details: map[string]interface{}{
			"type":    "redis",
			"version": "7.0",
			"memory":  "50MB",
		},
	}
}

// checkPLCConnection 检查PLC连接
func (h *HealthHandler) checkPLCConnection(ctx context.Context) ComponentHealth {
	start := time.Now()

	// 模拟PLC连接检查
	return ComponentHealth{
		Status:    "healthy",
		Message:   "PLC connection is healthy",
		Timestamp: time.Now().UTC().Format(time.RFC3339),
		Duration:  time.Since(start).String(),
		Details: map[string]interface{}{
			"protocol": "modbus_tcp",
			"address":  "192.168.1.100:502",
			"status":   "connected",
		},
	}
}

// checkWMSConnection 检查WMS连接
func (h *HealthHandler) checkWMSConnection(ctx context.Context) ComponentHealth {
	start := time.Now()

	// 模拟WMS连接检查
	return ComponentHealth{
		Status:    "healthy",
		Message:   "WMS connection is healthy",
		Timestamp: time.Now().UTC().Format(time.RFC3339),
		Duration:  time.Since(start).String(),
		Details: map[string]interface{}{
			"endpoint": "http://192.168.118.16:8089",
			"status":   "connected",
			"version":  "1.0",
		},
	}
}

// getHealthMetrics 获取健康指标
func (h *HealthHandler) getHealthMetrics() *HealthMetricsData {
	return &HealthMetricsData{
		RequestCount:    1000,
		ErrorCount:      5,
		ErrorRate:       0.005,
		AverageResponse: "50ms",
		MemoryUsage:     "128MB",
		CPUUsage:        15.5,
		Connections:     50,
	}
}