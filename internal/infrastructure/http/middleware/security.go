package middleware

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"fmt"
	"html"
	"mime/multipart"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"github.com/gin-gonic/gin"

	"go-backend/pkg/response"
)

// SecurityConfig 安全配置
type SecurityConfig struct {
	// CSRF Protection
	CSRFEnabled     bool
	CSRFSecret      string
	CSRFTokenLookup string
	CSRFSkipPaths   []string

	// XSS Protection
	XSSProtection bool
	ContentTypeNosniff bool
	FrameOptions string // DENY, SAMEORIGIN, ALLOW-FROM uri

	// HSTS
	HSTSEnabled          bool
	HSTSMaxAge           int
	HSTSIncludeSubdomains bool
	HSTSPreload          bool

	// Content Security Policy
	CSPEnabled bool
	CSPPolicy  string

	// Rate Limiting by IP
	IPRateLimitEnabled bool
	IPRateLimitRPS     int
	IPWhitelist        []string
	IPBlacklist        []string

	// Request Size Limits
	MaxRequestSize int64
	MaxHeaderSize  int

	// Security Headers
	ReferrerPolicy string
	PermissionsPolicy string
}

// DefaultSecurityConfig 默认安全配置
func DefaultSecurityConfig() SecurityConfig {
	return SecurityConfig{
		CSRFEnabled:     true,
		CSRFSecret:      "csrf-secret-key",
		CSRFTokenLookup: "header:X-CSRF-Token",
		CSRFSkipPaths:   []string{"/health", "/api/v1/auth/login"},

		XSSProtection:      true,
		ContentTypeNosniff: true,
		FrameOptions:       "DENY",

		HSTSEnabled:           true,
		HSTSMaxAge:            31536000, // 1 year
		HSTSIncludeSubdomains: true,
		HSTSPreload:           true,

		CSPEnabled: true,
		CSPPolicy:  "default-src 'self'; script-src 'self'; style-src 'self' 'unsafe-inline'; img-src 'self' data:; font-src 'self'",

		IPRateLimitEnabled: true,
		IPRateLimitRPS:     100,

		MaxRequestSize: 10 << 20, // 10MB
		MaxHeaderSize:  8192,     // 8KB

		ReferrerPolicy:    "strict-origin-when-cross-origin",
		PermissionsPolicy: "geolocation=(), microphone=(), camera=()",
	}
}

// Security 安全中间件
func Security(config ...SecurityConfig) gin.HandlerFunc {
	cfg := DefaultSecurityConfig()
	if len(config) > 0 {
		cfg = config[0]
	}

	return func(c *gin.Context) {
		// 设置安全头
		setSecurityHeaders(c, cfg)

		// IP检查
		if !checkIPAccess(c, cfg) {
			response.Forbidden(c, "Access denied from this IP")
			c.Abort()
			return
		}

		// 请求大小检查
		if !checkRequestSize(c, cfg) {
			response.BadRequest(c, "Request too large", "Request exceeds maximum allowed size")
			c.Abort()
			return
		}

		c.Next()
	}
}

// CSRFProtection CSRF保护中间件
func CSRFProtection(config ...SecurityConfig) gin.HandlerFunc {
	cfg := DefaultSecurityConfig()
	if len(config) > 0 {
		cfg = config[0]
	}

	if !cfg.CSRFEnabled {
		return func(c *gin.Context) {
			c.Next()
		}
	}

	return func(c *gin.Context) {
		// 检查是否跳过CSRF验证
		if shouldSkipCSRF(c.Request.URL.Path, cfg.CSRFSkipPaths) {
			c.Next()
			return
		}

		method := c.Request.Method

		// GET、HEAD、OPTIONS请求生成CSRF token
		if method == "GET" || method == "HEAD" || method == "OPTIONS" {
			token := generateCSRFToken(cfg.CSRFSecret)
			c.Header("X-CSRF-Token", token)
			c.Set("csrf_token", token)
			c.Next()
			return
		}

		// POST、PUT、PATCH、DELETE请求验证CSRF token
		token := extractCSRFToken(c, cfg.CSRFTokenLookup)
		if token == "" {
			response.Forbidden(c, "CSRF token required")
			c.Abort()
			return
		}

		if !validateCSRFToken(token, cfg.CSRFSecret) {
			response.Forbidden(c, "Invalid CSRF token")
			c.Abort()
			return
		}

		c.Next()
	}
}

// XSSProtection XSS保护中间件
func XSSProtection() gin.HandlerFunc {
	return func(c *gin.Context) {
		// 对请求参数进行XSS过滤
		filterXSSInRequest(c)

		c.Next()

		// 对响应进行XSS过滤（如果是HTML内容）
		filterXSSInResponse(c)
	}
}

// SQLInjectionProtection SQL注入保护中间件
func SQLInjectionProtection() gin.HandlerFunc {
	// 常见的SQL注入模式
	sqlInjectionPatterns := []*regexp.Regexp{
		regexp.MustCompile(`(?i)(union\s+select|drop\s+table|delete\s+from|insert\s+into|update\s+set)`),
		regexp.MustCompile(`(?i)(script|javascript|vbscript|onload|onerror)`),
		regexp.MustCompile(`(?i)(\*|;|--|/\*|\*/|@@|@|exec|execute|sp_)`),
		regexp.MustCompile(`(?i)(select.*from|insert.*into|update.*set|delete.*from)`),
	}

	return func(c *gin.Context) {
		// 检查查询参数
		for key, values := range c.Request.URL.Query() {
			for _, value := range values {
				if containsSQLInjection(value, sqlInjectionPatterns) {
					response.BadRequest(c, "Potential SQL injection detected",
						"Parameter: "+key)
					c.Abort()
					return
				}
			}
		}

		// 检查表单数据
		if c.Request.Method == "POST" || c.Request.Method == "PUT" || c.Request.Method == "PATCH" {
			c.Request.ParseForm()
			for key, values := range c.Request.PostForm {
				for _, value := range values {
					if containsSQLInjection(value, sqlInjectionPatterns) {
						response.BadRequest(c, "Potential SQL injection detected",
							"Parameter: "+key)
						c.Abort()
						return
					}
				}
			}
		}

		c.Next()
	}
}

// FileUploadSecurity 文件上传安全中间件
func FileUploadSecurity(config FileSecurityConfig) gin.HandlerFunc {
	return func(c *gin.Context) {
		// 检查文件上传
		if c.Request.Method == "POST" || c.Request.Method == "PUT" {
			err := c.Request.ParseMultipartForm(config.MaxMemory)
			if err != nil {
				response.BadRequest(c, "Failed to parse multipart form", err.Error())
				c.Abort()
				return
			}

			if c.Request.MultipartForm != nil && c.Request.MultipartForm.File != nil {
				for fieldName, files := range c.Request.MultipartForm.File {
					for _, file := range files {
						if !isFileSecure(file, config) {
							response.BadRequest(c, "Unsafe file upload detected",
								"Field: "+fieldName+", File: "+file.Filename)
							c.Abort()
							return
						}
					}
				}
			}
		}

		c.Next()
	}
}

// RequestLogging 请求日志中间件
func RequestLogging() gin.HandlerFunc {
	return gin.LoggerWithConfig(gin.LoggerConfig{
		Formatter: func(param gin.LogFormatterParams) string {
			return fmt.Sprintf("[%s] %s %s %d %s %s %s\n",
				param.TimeStamp.Format(time.RFC3339),
				param.Method,
				param.Path,
				param.StatusCode,
				param.Latency,
				param.ClientIP,
				param.Request.UserAgent(),
			)
		},
		SkipPaths: []string{"/health", "/metrics"},
	})
}

// Timeout 请求超时中间件
func Timeout(timeout time.Duration) gin.HandlerFunc {
	return func(c *gin.Context) {
		// 简单的超时处理实现
		ctx, cancel := context.WithTimeout(c.Request.Context(), timeout)
		defer cancel()
		c.Request = c.Request.WithContext(ctx)
		c.Next()
	}
}

// CompressResponse 响应压缩中间件
func CompressResponse() gin.HandlerFunc {
	return func(c *gin.Context) {
		// 检查客户端是否支持压缩
		acceptEncoding := c.GetHeader("Accept-Encoding")
		if !strings.Contains(acceptEncoding, "gzip") {
			c.Next()
			return
		}

		// 设置压缩头
		c.Header("Content-Encoding", "gzip")
		c.Header("Vary", "Accept-Encoding")

		// 这里应该实现具体的压缩逻辑
		// 为了示例，暂时只设置头部

		c.Next()
	}
}

// ContentTypeValidation 内容类型验证中间件
func ContentTypeValidation(allowedTypes ...string) gin.HandlerFunc {
	return func(c *gin.Context) {
		if c.Request.Method == "POST" || c.Request.Method == "PUT" || c.Request.Method == "PATCH" {
			contentType := c.GetHeader("Content-Type")

			// 移除charset等参数
			if idx := strings.Index(contentType, ";"); idx != -1 {
				contentType = contentType[:idx]
			}
			contentType = strings.TrimSpace(contentType)

			if contentType == "" {
				response.BadRequest(c, "Content-Type header required", "")
				c.Abort()
				return
			}

			allowed := false
			for _, allowedType := range allowedTypes {
				if contentType == allowedType {
					allowed = true
					break
				}
			}

			if !allowed {
				response.BadRequest(c, "Invalid Content-Type",
					"Allowed types: "+strings.Join(allowedTypes, ", "))
				c.Abort()
				return
			}
		}

		c.Next()
	}
}

// 辅助函数和类型

// FileSecurityConfig 文件安全配置
type FileSecurityConfig struct {
	MaxFileSize       int64
	MaxMemory         int64
	AllowedExtensions []string
	AllowedMimeTypes  []string
	DeniedExtensions  []string
	DeniedMimeTypes   []string
	ScanForMalware    bool
}

// setSecurityHeaders 设置安全头
func setSecurityHeaders(c *gin.Context, config SecurityConfig) {
	if config.XSSProtection {
		c.Header("X-XSS-Protection", "1; mode=block")
	}

	if config.ContentTypeNosniff {
		c.Header("X-Content-Type-Options", "nosniff")
	}

	if config.FrameOptions != "" {
		c.Header("X-Frame-Options", config.FrameOptions)
	}

	if config.HSTSEnabled {
		hstsValue := fmt.Sprintf("max-age=%d", config.HSTSMaxAge)
		if config.HSTSIncludeSubdomains {
			hstsValue += "; includeSubDomains"
		}
		if config.HSTSPreload {
			hstsValue += "; preload"
		}
		c.Header("Strict-Transport-Security", hstsValue)
	}

	if config.CSPEnabled && config.CSPPolicy != "" {
		c.Header("Content-Security-Policy", config.CSPPolicy)
	}

	if config.ReferrerPolicy != "" {
		c.Header("Referrer-Policy", config.ReferrerPolicy)
	}

	if config.PermissionsPolicy != "" {
		c.Header("Permissions-Policy", config.PermissionsPolicy)
	}

	// 移除可能泄露服务器信息的头
	c.Header("Server", "")
	c.Header("X-Powered-By", "")
}

// checkIPAccess 检查IP访问权限
func checkIPAccess(c *gin.Context, config SecurityConfig) bool {
	clientIP := c.ClientIP()

	// 检查黑名单
	for _, blockedIP := range config.IPBlacklist {
		if clientIP == blockedIP {
			return false
		}
	}

	// 检查白名单（如果有白名单，则只允许白名单中的IP）
	if len(config.IPWhitelist) > 0 {
		for _, allowedIP := range config.IPWhitelist {
			if clientIP == allowedIP {
				return true
			}
		}
		return false
	}

	return true
}

// checkRequestSize 检查请求大小
func checkRequestSize(c *gin.Context, config SecurityConfig) bool {
	if config.MaxRequestSize > 0 && c.Request.ContentLength > config.MaxRequestSize {
		return false
	}

	// 检查头部大小
	headerSize := 0
	for name, values := range c.Request.Header {
		headerSize += len(name)
		for _, value := range values {
			headerSize += len(value)
		}
	}

	if config.MaxHeaderSize > 0 && headerSize > config.MaxHeaderSize {
		return false
	}

	return true
}

// shouldSkipCSRF 检查是否跳过CSRF验证
func shouldSkipCSRF(path string, skipPaths []string) bool {
	for _, skipPath := range skipPaths {
		if strings.HasPrefix(path, skipPath) {
			return true
		}
	}
	return false
}

// generateCSRFToken 生成CSRF token
func generateCSRFToken(secret string) string {
	bytes := make([]byte, 32)
	rand.Read(bytes)
	return base64.URLEncoding.EncodeToString(bytes)
}

// extractCSRFToken 提取CSRF token
func extractCSRFToken(c *gin.Context, tokenLookup string) string {
	parts := strings.Split(tokenLookup, ":")
	if len(parts) != 2 {
		return ""
	}

	switch parts[0] {
	case "header":
		return c.GetHeader(parts[1])
	case "form":
		return c.PostForm(parts[1])
	case "query":
		return c.Query(parts[1])
	}

	return ""
}

// validateCSRFToken 验证CSRF token
func validateCSRFToken(token, secret string) bool {
	// 这里应该实现更复杂的token验证逻辑
	// 为了示例，暂时只检查token是否非空
	return token != ""
}

// filterXSSInRequest 过滤请求中的XSS
func filterXSSInRequest(c *gin.Context) {
	// 过滤查询参数
	query := c.Request.URL.Query()
	for key, values := range query {
		for i, value := range values {
			query[key][i] = html.EscapeString(value)
		}
	}
	c.Request.URL.RawQuery = query.Encode()

	// 过滤表单数据
	if c.Request.Method == "POST" || c.Request.Method == "PUT" || c.Request.Method == "PATCH" {
		c.Request.ParseForm()
		for key, values := range c.Request.PostForm {
			for i, value := range values {
				c.Request.PostForm[key][i] = html.EscapeString(value)
			}
		}
	}
}

// filterXSSInResponse 过滤响应中的XSS
func filterXSSInResponse(c *gin.Context) {
	// 如果响应是HTML内容，进行XSS过滤
	contentType := c.GetHeader("Content-Type")
	if strings.Contains(contentType, "text/html") {
		// 这里应该实现响应内容的XSS过滤
		// 为了示例，暂时不做处理
	}
}

// containsSQLInjection 检查是否包含SQL注入
func containsSQLInjection(input string, patterns []*regexp.Regexp) bool {
	for _, pattern := range patterns {
		if pattern.MatchString(input) {
			return true
		}
	}
	return false
}

// isFileSecure 检查文件是否安全
func isFileSecure(file *multipart.FileHeader, config FileSecurityConfig) bool {
	// 检查文件大小
	if config.MaxFileSize > 0 && file.Size > config.MaxFileSize {
		return false
	}

	// 检查文件扩展名
	ext := strings.ToLower(filepath.Ext(file.Filename))

	// 检查禁止的扩展名
	for _, deniedExt := range config.DeniedExtensions {
		if ext == strings.ToLower(deniedExt) {
			return false
		}
	}

	// 检查允许的扩展名
	if len(config.AllowedExtensions) > 0 {
		allowed := false
		for _, allowedExt := range config.AllowedExtensions {
			if ext == strings.ToLower(allowedExt) {
				allowed = true
				break
			}
		}
		if !allowed {
			return false
		}
	}

	// 这里可以添加更多的文件内容检查
	// 例如：检查文件魔数、扫描恶意软件等

	return true
}