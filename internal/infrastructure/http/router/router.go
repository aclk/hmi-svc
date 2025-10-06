package router

import (
	"github.com/gin-gonic/gin"
	"github.com/prometheus/client_golang/prometheus/promhttp"

	"go-backend/internal/infrastructure/http/handlers"
	"go-backend/internal/infrastructure/http/middleware"
	"go-backend/internal/infrastructure/metrics"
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
}

// setupGlobalMiddleware 设置全局中间件
func (r *Router) setupGlobalMiddleware() {
	// CORS中间件
	r.engine.Use(middleware.CORS())

	// 请求ID中间件
	r.engine.Use(middleware.RequestID())

	// Prometheus metrics中间件 (在日志之前以获得准确的timing)
	if r.config.GetBool("monitoring.enabled") {
		r.engine.Use(metrics.PrometheusMiddleware())
	}

	// 日志中间件
	r.engine.Use(middleware.RequestLogger())

	// 限流中间件 (临时禁用用于开发)
	// r.engine.Use(middleware.RateLimit(middleware.RateLimitConfig{
	//	RequestsPerSecond: r.config.GetInt("server.rate_limit"),
	//	BurstSize:         r.config.GetInt("server.burst_size"),
	// }))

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
	// Prometheus metrics端点
	if r.config.GetBool("monitoring.enabled") {
		r.engine.GET("/metrics", gin.WrapH(promhttp.Handler()))
		r.logger.Info("Prometheus metrics endpoint enabled at /metrics")
	}

	// API v1 组
	v1 := r.engine.Group("/api/v1")
	v1.Use(middleware.APIVersion("v1"))

	// API v2 组
	v2 := r.engine.Group("/api/v2")
	v2.Use(middleware.APIVersion("v2"))

	// 兼容性路由组（保持与原系统兼容）
	legacy := r.engine.Group("")
	apiLegacy := r.engine.Group("/api")

	// 注册处理器路由
	for _, handler := range r.handlers {
		// 为每个版本注册路由
		handler.RegisterRoutes(NewRouteGroup(v1))
		handler.RegisterRoutes(NewRouteGroup(v2))
		handler.RegisterRoutes(NewRouteGroup(legacy))

		// 仅为特定处理器注册到 /api 路径 (避免冲突)
		// 主要是为 TrayHandler 提供 /api/tray/... 路径支持
		switch handler.(type) {
		case *handlers.TrayHandler:
			handler.RegisterRoutes(NewRouteGroup(apiLegacy))
		}
	}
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
		switch h := handler.(type) {
		case gin.HandlerFunc:
			ginHandlers = append(ginHandlers, h)
		case func(*gin.Context):
			ginHandlers = append(ginHandlers, gin.HandlerFunc(h))
		}
	}
	return ginHandlers
}