package middleware

import (
	"github.com/gin-gonic/gin"
)

const (
	// APIVersionHeader API版本头名称
	APIVersionHeader = "X-API-Version"
	// APIVersionKey API版本在上下文中的键
	APIVersionKey = "api_version"
)

// APIVersion API版本中间件
func APIVersion(version string) gin.HandlerFunc {
	return func(c *gin.Context) {
		// 设置API版本到上下文
		c.Set(APIVersionKey, version)

		// 设置响应头
		c.Header(APIVersionHeader, version)

		c.Next()
	}
}

// GetAPIVersion 从上下文获取API版本
func GetAPIVersion(c *gin.Context) string {
	if version, exists := c.Get(APIVersionKey); exists {
		if v, ok := version.(string); ok {
			return v
		}
	}
	return ""
}

// RequireAPIVersion 要求指定API版本
func RequireAPIVersion(requiredVersion string) gin.HandlerFunc {
	return func(c *gin.Context) {
		// 从请求头或查询参数获取API版本
		version := c.GetHeader(APIVersionHeader)
		if version == "" {
			version = c.Query("version")
		}
		if version == "" {
			version = c.Query("v")
		}

		// 如果没有指定版本，使用默认版本
		if version == "" {
			version = "v1"
		}

		// 检查版本是否匹配
		if version != requiredVersion {
			c.JSON(400, gin.H{
				"error": "API version mismatch",
				"required": requiredVersion,
				"provided": version,
			})
			c.Abort()
			return
		}

		// 设置版本到上下文
		c.Set(APIVersionKey, version)
		c.Header(APIVersionHeader, version)

		c.Next()
	}
}

// VersionRedirect 版本重定向中间件
func VersionRedirect(versionMap map[string]string) gin.HandlerFunc {
	return func(c *gin.Context) {
		version := c.GetHeader(APIVersionHeader)
		if version == "" {
			version = c.Query("version")
		}

		if redirectVersion, exists := versionMap[version]; exists {
			c.Set(APIVersionKey, redirectVersion)
			c.Header(APIVersionHeader, redirectVersion)
		}

		c.Next()
	}
}