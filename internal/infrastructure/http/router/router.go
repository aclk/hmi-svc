package router

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"

	"go-backend/internal/infrastructure/http/middleware"
	"go-backend/internal/shared/types"
)

// Router HTTP路由器
type Router struct {
	engine   *gin.Engine
	handlers []types.Handler
	config   types.Config
	logger   types.Logger
}

// NewRouter 创建新的路由器
func NewRouter(handlers []types.Handler, config types.Config, logger types.Logger) *Router {
	gin.SetMode(gin.ReleaseMode)
	if config.GetString("server.mode") == "debug" {
		gin.SetMode(gin.DebugMode)
	}

	engine := gin.New()

	return &Router{
		engine:   engine,
		handlers: handlers,
		config:   config,
		logger:   logger,
	}
}

// Setup 设置路由器
func (r *Router) Setup() {
	// 全局中间件
	r.setupGlobalMiddleware()

	// API路由组
	r.setupAPIRoutes()

	// 健康检查路由
	r.setupHealthRoutes()
}

// setupGlobalMiddleware 设置全局中间件
func (r *Router) setupGlobalMiddleware() {
	// CORS中间件
	r.engine.Use(middleware.CORS())

	// 请求ID中间件
	r.engine.Use(middleware.RequestID())

	// 日志中间件
	r.engine.Use(middleware.RequestLogger())

	// 限流中间件
	r.engine.Use(middleware.RateLimit(middleware.RateLimitConfig{
		RequestsPerSecond: r.config.GetInt("server.rate_limit"),
		BurstSize:         r.config.GetInt("server.burst_size"),
	}))

	// 错误处理中间件
	r.engine.Use(middleware.ErrorHandler(middleware.ErrorHandlerConfig{
		EnableStackTrace: r.config.GetBool("server.debug"),
		EnableDebugMode:  r.config.GetBool("server.debug"),
		LogErrors:        true,
	}))

	// 恢复中间件
	r.engine.Use(middleware.RecoverMiddleware())
}

// setupAPIRoutes 设置API路由
func (r *Router) setupAPIRoutes() {
	// API v1 组
	v1 := r.engine.Group("/api/v1")
	v1.Use(middleware.APIVersion("v1"))

	// API v2 组
	v2 := r.engine.Group("/api/v2")
	v2.Use(middleware.APIVersion("v2"))

	// 兼容性路由组（保持与原系统兼容）
	legacy := r.engine.Group("")

	// 注册处理器路由
	for _, handler := range r.handlers {
		// 为每个版本注册路由
		handler.RegisterRoutes(NewRouteGroup(v1))
		handler.RegisterRoutes(NewRouteGroup(v2))
		handler.RegisterRoutes(NewRouteGroup(legacy))
	}
}

// setupHealthRoutes 设置健康检查路由
func (r *Router) setupHealthRoutes() {
	r.engine.GET("/health", r.healthCheck)
	r.engine.GET("/health/ready", r.readinessCheck)
	r.engine.GET("/health/live", r.livenessCheck)
}

// healthCheck 健康检查处理器
func (r *Router) healthCheck(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"status":    "healthy",
		"timestamp": time.Now().UTC(),
		"version":   r.config.GetString("app.version"),
	})
}

// readinessCheck 就绪检查处理器
func (r *Router) readinessCheck(c *gin.Context) {
	// 这里可以添加依赖服务检查
	c.JSON(http.StatusOK, gin.H{
		"status": "ready",
		"checks": gin.H{
			"database": "healthy",
			"cache":    "healthy",
		},
	})
}

// livenessCheck 存活检查处理器
func (r *Router) livenessCheck(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"status": "alive",
	})
}

// Engine 获取Gin引擎
func (r *Router) Engine() *gin.Engine {
	return r.engine
}

// Start 启动服务器
func (r *Router) Start(addr string) error {
	r.Setup()
	r.logger.Info("Starting HTTP server on " + addr)
	return r.engine.Run(addr)
}

// RouteGroup 路由组包装器
type RouteGroup struct {
	group *gin.RouterGroup
}

// NewRouteGroup 创建新的路由组
func NewRouteGroup(group *gin.RouterGroup) *RouteGroup {
	return &RouteGroup{group: group}
}

// GET 添加GET路由
func (rg *RouteGroup) GET(relativePath string, handlers ...interface{}) {
	rg.group.GET(relativePath, convertHandlers(handlers...)...)
}

// POST 添加POST路由
func (rg *RouteGroup) POST(relativePath string, handlers ...interface{}) {
	rg.group.POST(relativePath, convertHandlers(handlers...)...)
}

// PUT 添加PUT路由
func (rg *RouteGroup) PUT(relativePath string, handlers ...interface{}) {
	rg.group.PUT(relativePath, convertHandlers(handlers...)...)
}

// DELETE 添加DELETE路由
func (rg *RouteGroup) DELETE(relativePath string, handlers ...interface{}) {
	rg.group.DELETE(relativePath, convertHandlers(handlers...)...)
}

// PATCH 添加PATCH路由
func (rg *RouteGroup) PATCH(relativePath string, handlers ...interface{}) {
	rg.group.PATCH(relativePath, convertHandlers(handlers...)...)
}

// Group 创建子路由组
func (rg *RouteGroup) Group(relativePath string, handlers ...interface{}) types.RouteGroup {
	subGroup := rg.group.Group(relativePath, convertHandlers(handlers...)...)
	return NewRouteGroup(subGroup)
}

// convertHandlers 转换处理器
func convertHandlers(handlers ...interface{}) []gin.HandlerFunc {
	var ginHandlers []gin.HandlerFunc
	for _, handler := range handlers {
		if ginHandler, ok := handler.(gin.HandlerFunc); ok {
			ginHandlers = append(ginHandlers, ginHandler)
		}
	}
	return ginHandlers
}