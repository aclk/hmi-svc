package middleware

import (
	"encoding/json"
	"fmt"
	"io"
	"strings"
	"sync"
	"time"

	"github.com/gin-gonic/gin"

	"go-backend/internal/shared/types"
)

// MonitoringConfig 监控配置
type MonitoringConfig struct {
	EnableMetrics     bool
	EnableLogging     bool
	EnableTracing     bool
	LogHeaders        bool
	LogBody           bool
	LogResponse       bool
	MaxBodySize       int64
	SkipPaths        []string
	SensitiveHeaders []string
	RedactedFields   []string
}

// DefaultMonitoringConfig 默认监控配置
func DefaultMonitoringConfig() MonitoringConfig {
	return MonitoringConfig{
		EnableMetrics:   true,
		EnableLogging:   true,
		EnableTracing:   true,
		LogHeaders:      true,
		LogBody:         false, // 默认不记录请求体，避免敏感信息泄露
		LogResponse:     false,
		MaxBodySize:     1024, // 1KB
		SkipPaths:       []string{"/health", "/metrics", "/ping"},
		SensitiveHeaders: []string{"Authorization", "Cookie", "X-API-Key"},
		RedactedFields:   []string{"password", "token", "secret", "key"},
	}
}

// RequestMetrics 请求指标
type RequestMetrics struct {
	mu              sync.RWMutex
	TotalRequests   int64                    `json:"total_requests"`
	RequestsByPath  map[string]int64         `json:"requests_by_path"`
	RequestsByMethod map[string]int64        `json:"requests_by_method"`
	RequestsByStatus map[int]int64           `json:"requests_by_status"`
	ResponseTimes   []float64                `json:"response_times"`
	ErrorCount      int64                    `json:"error_count"`
	ActiveRequests  int64                    `json:"active_requests"`
	LastReset       time.Time                `json:"last_reset"`
}

var globalMetrics = &RequestMetrics{
	RequestsByPath:   make(map[string]int64),
	RequestsByMethod: make(map[string]int64),
	RequestsByStatus: make(map[int]int64),
	ResponseTimes:    make([]float64, 0),
	LastReset:        time.Now(),
}

// Monitoring 监控中间件
func Monitoring(logger types.Logger, config ...MonitoringConfig) gin.HandlerFunc {
	cfg := DefaultMonitoringConfig()
	if len(config) > 0 {
		cfg = config[0]
	}

	return func(c *gin.Context) {
		start := time.Now()
		path := c.Request.URL.Path

		// 检查是否跳过监控
		if shouldSkipMonitoring(path, cfg.SkipPaths) {
			c.Next()
			return
		}

		// 增加活跃请求计数
		if cfg.EnableMetrics {
			globalMetrics.mu.Lock()
			globalMetrics.ActiveRequests++
			globalMetrics.mu.Unlock()
		}

		// 记录请求开始
		if cfg.EnableLogging && logger != nil {
			logRequest(c, logger, cfg)
		}

		// 执行请求
		c.Next()

		// 计算响应时间
		latency := time.Since(start)
		status := c.Writer.Status()

		// 更新指标
		if cfg.EnableMetrics {
			updateMetrics(c.Request.Method, path, status, latency)
		}

		// 记录响应
		if cfg.EnableLogging && logger != nil {
			logResponse(c, logger, latency, cfg)
		}

		// 减少活跃请求计数
		if cfg.EnableMetrics {
			globalMetrics.mu.Lock()
			globalMetrics.ActiveRequests--
			globalMetrics.mu.Unlock()
		}
	}
}

// MetricsCollector 指标收集中间件
func MetricsCollector() gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()

		c.Next()

		latency := time.Since(start)
		status := c.Writer.Status()
		method := c.Request.Method
		path := c.FullPath()

		updateMetrics(method, path, status, latency)
	}
}

// DetailedLogging 详细日志中间件
func DetailedLogging(logger types.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()

		// 创建请求日志
		requestLog := map[string]interface{}{
			"timestamp":    start.UTC().Format(time.RFC3339),
			"request_id":   GetRequestID(c),
			"method":       c.Request.Method,
			"path":         c.Request.URL.Path,
			"query":        c.Request.URL.RawQuery,
			"user_agent":   c.Request.UserAgent(),
			"remote_addr":  c.Request.RemoteAddr,
			"client_ip":    c.ClientIP(),
			"content_type": c.GetHeader("Content-Type"),
			"headers":      sanitizeHeaders(c.Request.Header),
		}

		// 记录用户信息（如果已认证）
		if userID, exists := c.Get("user_id"); exists {
			requestLog["user_id"] = userID
		}
		if username, exists := c.Get("username"); exists {
			requestLog["username"] = username
		}

		c.Next()

		// 记录响应信息
		latency := time.Since(start)
		status := c.Writer.Status()

		responseLog := map[string]interface{}{
			"status":       status,
			"latency":      latency.String(),
			"latency_ms":   float64(latency.Nanoseconds()) / 1e6,
			"response_size": c.Writer.Size(),
		}

		// 合并请求和响应日志
		for k, v := range responseLog {
			requestLog[k] = v
		}

		// 根据状态码选择日志级别
		if status >= 500 {
			logger.Error("HTTP Request", requestLog)
		} else if status >= 400 {
			logger.Warn("HTTP Request", requestLog)
		} else {
			logger.Info("HTTP Request", requestLog)
		}
	}
}

// PerformanceMonitoring 性能监控中间件
func PerformanceMonitoring(logger types.Logger, threshold time.Duration) gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()

		c.Next()

		latency := time.Since(start)

		// 如果响应时间超过阈值，记录警告
		if latency > threshold {
			logger.Warn("Slow Request Detected", map[string]interface{}{
				"request_id": GetRequestID(c),
				"method":     c.Request.Method,
				"path":       c.Request.URL.Path,
				"latency":    latency.String(),
				"threshold":  threshold.String(),
				"user_id":    c.GetString("user_id"),
			})
		}
	}
}

// ErrorLogging 错误日志中间件
func ErrorLogging(logger types.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Next()

		// 记录所有错误
		for _, ginErr := range c.Errors {
			errorLog := map[string]interface{}{
				"timestamp":  time.Now().UTC().Format(time.RFC3339),
				"request_id": GetRequestID(c),
				"method":     c.Request.Method,
				"path":       c.Request.URL.Path,
				"error":      ginErr.Error(),
				"error_type": ginErr.Type,
				"user_id":    c.GetString("user_id"),
			}

			if ginErr.Meta != nil {
				errorLog["error_meta"] = ginErr.Meta
			}

			logger.Error("Request Error", errorLog)
		}
	}
}

// RequestTracing 请求追踪中间件
func RequestTracing() gin.HandlerFunc {
	return func(c *gin.Context) {
		// 生成或提取trace ID
		traceID := c.GetHeader("X-Trace-ID")
		if traceID == "" {
			traceID = generateTraceID()
		}

		// 生成span ID
		spanID := generateSpanID()

		// 设置追踪信息到上下文
		c.Set("trace_id", traceID)
		c.Set("span_id", spanID)

		// 设置响应头
		c.Header("X-Trace-ID", traceID)
		c.Header("X-Span-ID", spanID)

		c.Next()
	}
}

// AccessLogging 访问日志中间件
func AccessLogging(logger types.Logger) gin.HandlerFunc {
	return gin.LoggerWithFormatter(func(param gin.LogFormatterParams) string {
		accessLog := map[string]interface{}{
			"timestamp":    param.TimeStamp.Format(time.RFC3339),
			"client_ip":    param.ClientIP,
			"method":       param.Method,
			"path":         param.Path,
			"protocol":     param.Request.Proto,
			"status_code":  param.StatusCode,
			"latency":      param.Latency.String(),
			"latency_ms":   float64(param.Latency.Nanoseconds()) / 1e6,
			"user_agent":   param.Request.UserAgent(),
			"error_message": param.ErrorMessage,
		}

		jsonLog, _ := json.Marshal(accessLog)
		return string(jsonLog) + "\n"
	})
}

// GetMetrics 获取当前指标
func GetMetrics() *RequestMetrics {
	globalMetrics.mu.RLock()
	defer globalMetrics.mu.RUnlock()

	// 创建副本
	metrics := &RequestMetrics{
		TotalRequests:    globalMetrics.TotalRequests,
		RequestsByPath:   make(map[string]int64),
		RequestsByMethod: make(map[string]int64),
		RequestsByStatus: make(map[int]int64),
		ResponseTimes:    make([]float64, len(globalMetrics.ResponseTimes)),
		ErrorCount:       globalMetrics.ErrorCount,
		ActiveRequests:   globalMetrics.ActiveRequests,
		LastReset:        globalMetrics.LastReset,
	}

	for k, v := range globalMetrics.RequestsByPath {
		metrics.RequestsByPath[k] = v
	}
	for k, v := range globalMetrics.RequestsByMethod {
		metrics.RequestsByMethod[k] = v
	}
	for k, v := range globalMetrics.RequestsByStatus {
		metrics.RequestsByStatus[k] = v
	}
	copy(metrics.ResponseTimes, globalMetrics.ResponseTimes)

	return metrics
}

// ResetMetrics 重置指标
func ResetMetrics() {
	globalMetrics.mu.Lock()
	defer globalMetrics.mu.Unlock()

	globalMetrics.TotalRequests = 0
	globalMetrics.RequestsByPath = make(map[string]int64)
	globalMetrics.RequestsByMethod = make(map[string]int64)
	globalMetrics.RequestsByStatus = make(map[int]int64)
	globalMetrics.ResponseTimes = make([]float64, 0)
	globalMetrics.ErrorCount = 0
	globalMetrics.LastReset = time.Now()
}

// 辅助函数

// shouldSkipMonitoring 检查是否跳过监控
func shouldSkipMonitoring(path string, skipPaths []string) bool {
	for _, skipPath := range skipPaths {
		if strings.HasPrefix(path, skipPath) {
			return true
		}
	}
	return false
}

// updateMetrics 更新指标
func updateMetrics(method, path string, status int, latency time.Duration) {
	globalMetrics.mu.Lock()
	defer globalMetrics.mu.Unlock()

	globalMetrics.TotalRequests++
	globalMetrics.RequestsByPath[path]++
	globalMetrics.RequestsByMethod[method]++
	globalMetrics.RequestsByStatus[status]++

	// 记录响应时间（保留最近1000个）
	latencyMs := float64(latency.Nanoseconds()) / 1e6
	globalMetrics.ResponseTimes = append(globalMetrics.ResponseTimes, latencyMs)
	if len(globalMetrics.ResponseTimes) > 1000 {
		globalMetrics.ResponseTimes = globalMetrics.ResponseTimes[1:]
	}

	// 统计错误
	if status >= 400 {
		globalMetrics.ErrorCount++
	}
}

// logRequest 记录请求
func logRequest(c *gin.Context, logger types.Logger, config MonitoringConfig) {
	requestLog := map[string]interface{}{
		"type":       "request",
		"request_id": GetRequestID(c),
		"method":     c.Request.Method,
		"path":       c.Request.URL.Path,
		"query":      c.Request.URL.RawQuery,
		"client_ip":  c.ClientIP(),
		"user_agent": c.Request.UserAgent(),
	}

	// 记录头部信息
	if config.LogHeaders {
		requestLog["headers"] = sanitizeHeaders(c.Request.Header)
	}

	// 记录请求体（如果配置允许且不是敏感数据）
	if config.LogBody && c.Request.ContentLength > 0 && c.Request.ContentLength <= config.MaxBodySize {
		if body := readRequestBody(c); body != "" {
			requestLog["body"] = redactSensitiveData(body, config.RedactedFields)
		}
	}

	logger.Info("HTTP Request", requestLog)
}

// logResponse 记录响应
func logResponse(c *gin.Context, logger types.Logger, latency time.Duration, config MonitoringConfig) {
	responseLog := map[string]interface{}{
		"type":          "response",
		"request_id":    GetRequestID(c),
		"status":        c.Writer.Status(),
		"latency":       latency.String(),
		"latency_ms":    float64(latency.Nanoseconds()) / 1e6,
		"response_size": c.Writer.Size(),
	}

	logger.Info("HTTP Response", responseLog)
}

// sanitizeHeaders 清理敏感头部信息
func sanitizeHeaders(headers map[string][]string) map[string]interface{} {
	sensitiveHeaders := map[string]bool{
		"authorization": true,
		"cookie":        true,
		"x-api-key":     true,
		"x-auth-token":  true,
	}

	sanitized := make(map[string]interface{})
	for name, values := range headers {
		lowerName := strings.ToLower(name)
		if sensitiveHeaders[lowerName] {
			sanitized[name] = "[REDACTED]"
		} else {
			if len(values) == 1 {
				sanitized[name] = values[0]
			} else {
				sanitized[name] = values
			}
		}
	}

	return sanitized
}

// readRequestBody 读取请求体
func readRequestBody(c *gin.Context) string {
	if c.Request.Body == nil {
		return ""
	}

	body, err := io.ReadAll(c.Request.Body)
	if err != nil {
		return ""
	}

	// 重新设置请求体供后续使用
	c.Request.Body = io.NopCloser(strings.NewReader(string(body)))

	return string(body)
}

// redactSensitiveData 编辑敏感数据
func redactSensitiveData(data string, redactedFields []string) string {
	// 这里应该实现更复杂的敏感数据编辑逻辑
	// 为了示例，简单处理JSON中的敏感字段
	for _, field := range redactedFields {
		// 简单的字符串替换（生产环境应该使用更复杂的解析）
		pattern := fmt.Sprintf(`"%s"\s*:\s*"[^"]*"`, field)
		replacement := fmt.Sprintf(`"%s":"[REDACTED]"`, field)
		data = strings.ReplaceAll(data, pattern, replacement)
	}

	return data
}

// generateTraceID 生成追踪ID
func generateTraceID() string {
	return fmt.Sprintf("%d", time.Now().UnixNano())
}

// generateSpanID 生成span ID
func generateSpanID() string {
	return fmt.Sprintf("%d", time.Now().UnixNano())
}