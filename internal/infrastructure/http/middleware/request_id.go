package middleware

import (
	"crypto/rand"
	"encoding/hex"

	"github.com/gin-gonic/gin"
)

const (
	// RequestIDHeader 请求ID头名称
	RequestIDHeader = "X-Request-ID"
	// RequestIDKey 请求ID在上下文中的键
	RequestIDKey = "request_id"
)

// RequestID 请求ID中间件
func RequestID() gin.HandlerFunc {
	return func(c *gin.Context) {
		// 尝试从请求头获取请求ID
		requestID := c.GetHeader(RequestIDHeader)

		// 如果没有提供请求ID，则生成一个新的
		if requestID == "" {
			requestID = generateRequestID()
		}

		// 设置请求ID到上下文
		c.Set(RequestIDKey, requestID)

		// 设置响应头
		c.Header(RequestIDHeader, requestID)

		c.Next()
	}
}

// generateRequestID 生成请求ID
func generateRequestID() string {
	bytes := make([]byte, 16)
	_, err := rand.Read(bytes)
	if err != nil {
		// 如果生成随机数失败，使用时间戳作为备选方案
		return generateTimeBasedID()
	}
	return hex.EncodeToString(bytes)
}

// generateTimeBasedID 生成基于时间的ID
func generateTimeBasedID() string {
	// 这是一个简单的备选方案
	bytes := make([]byte, 8)
	for i := range bytes {
		bytes[i] = byte(i) // 简单的填充，实际使用中可能需要更复杂的逻辑
	}
	return hex.EncodeToString(bytes)
}

// GetRequestID 从上下文获取请求ID
func GetRequestID(c *gin.Context) string {
	if requestID, exists := c.Get(RequestIDKey); exists {
		if id, ok := requestID.(string); ok {
			return id
		}
	}
	return ""
}