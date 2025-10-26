package middleware

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"net/http"
	"sort"
	"strings"
	"time"

	"github.com/gin-gonic/gin"

	"go-backend/pkg/response"
)

// WMSSignatureConfig WMS签名认证配置
type WMSSignatureConfig struct {
	SecretKey          string        // 签名密钥
	TimestampTolerance time.Duration // 时间戳容忍度（防止重放攻击）
	RequiredHeaders    []string      // 必需的请求头
	SkipPaths          []string      // 跳过签名验证的路径
}

// DefaultWMSSignatureConfig 默认WMS签名配置
func DefaultWMSSignatureConfig() WMSSignatureConfig {
	return WMSSignatureConfig{
		SecretKey:          "default-wms-secret-key", // 应该从配置文件读取
		TimestampTolerance: 5 * time.Minute,
		RequiredHeaders:    []string{"X-WMS-Timestamp", "X-WMS-Nonce", "X-WMS-Signature"},
		SkipPaths:          []string{},
	}
}

// WMSSignature WMS签名认证中间件
func WMSSignature(config ...WMSSignatureConfig) gin.HandlerFunc {
	cfg := DefaultWMSSignatureConfig()
	if len(config) > 0 {
		cfg = config[0]
	}

	return func(c *gin.Context) {
		// 检查是否需要跳过签名验证
		if shouldSkip(c.Request.URL.Path, cfg.SkipPaths) {
			c.Next()
			return
		}

		// 验证必需的请求头
		for _, header := range cfg.RequiredHeaders {
			if c.GetHeader(header) == "" {
				response.NewBuilder(c).
					WithCode(http.StatusUnauthorized).
					WithMessage(fmt.Sprintf("Missing required header: %s", header)).
					Build()
				c.Abort()
				return
			}
		}

		// 获取签名相关信息
		timestamp := c.GetHeader("X-WMS-Timestamp")
		nonce := c.GetHeader("X-WMS-Nonce")
		clientSignature := c.GetHeader("X-WMS-Signature")
		appID := c.GetHeader("X-WMS-AppID") // 可选，用于多租户

		// 验证时间戳
		if err := validateTimestamp(timestamp, cfg.TimestampTolerance); err != nil {
			response.NewBuilder(c).
				WithCode(http.StatusUnauthorized).
				WithMessage("Invalid timestamp: " + err.Error()).
				Build()
			c.Abort()
			return
		}

		// 生成服务端签名
		serverSignature, err := generateSignature(c, cfg.SecretKey, timestamp, nonce, appID)
		if err != nil {
			response.NewBuilder(c).
				WithCode(http.StatusInternalServerError).
				WithMessage("Failed to generate signature").
				Build()
			c.Abort()
			return
		}

		// 验证签名
		if !compareSignatures(serverSignature, clientSignature) {
			response.NewBuilder(c).
				WithCode(http.StatusUnauthorized).
				WithMessage("Invalid signature").
				Build()
			c.Abort()
			return
		}

		// 签名验证通过，将appID存入context
		if appID != "" {
			c.Set("wms_app_id", appID)
		}

		c.Next()
	}
}

// validateTimestamp 验证时间戳
func validateTimestamp(timestampStr string, tolerance time.Duration) error {
	if timestampStr == "" {
		return fmt.Errorf("timestamp is empty")
	}

	// 解析时间戳（Unix时间戳，秒）
	var timestamp int64
	_, err := fmt.Sscanf(timestampStr, "%d", &timestamp)
	if err != nil {
		return fmt.Errorf("invalid timestamp format: %w", err)
	}

	requestTime := time.Unix(timestamp, 0)
	now := time.Now()

	// 检查时间戳是否在容忍范围内
	diff := now.Sub(requestTime)
	if diff < 0 {
		diff = -diff
	}

	if diff > tolerance {
		return fmt.Errorf("timestamp expired, diff: %v, tolerance: %v", diff, tolerance)
	}

	return nil
}

// generateSignature 生成签名
func generateSignature(c *gin.Context, secretKey, timestamp, nonce, appID string) (string, error) {
	// 构建签名字符串
	// 格式：HTTP_METHOD + "\n" + URI + "\n" + QUERY_STRING + "\n" + TIMESTAMP + "\n" + NONCE + "\n" + APP_ID

	method := c.Request.Method
	uri := c.Request.URL.Path

	// 对查询参数排序
	queryString := buildSortedQueryString(c)

	// 构建待签名字符串
	signString := fmt.Sprintf("%s\n%s\n%s\n%s\n%s\n%s",
		method, uri, queryString, timestamp, nonce, appID)

	// 使用HMAC-SHA256生成签名
	h := hmac.New(sha256.New, []byte(secretKey))
	h.Write([]byte(signString))
	signature := hex.EncodeToString(h.Sum(nil))

	return signature, nil
}

// buildSortedQueryString 构建排序后的查询字符串
func buildSortedQueryString(c *gin.Context) string {
	query := c.Request.URL.Query()
	if len(query) == 0 {
		return ""
	}

	// 对参数名排序
	keys := make([]string, 0, len(query))
	for k := range query {
		keys = append(keys, k)
	}
	sort.Strings(keys)

	// 构建查询字符串
	var parts []string
	for _, k := range keys {
		for _, v := range query[k] {
			parts = append(parts, fmt.Sprintf("%s=%s", k, v))
		}
	}

	return strings.Join(parts, "&")
}

// compareSignatures 比较签名（防止时序攻击）
func compareSignatures(sig1, sig2 string) bool {
	return hmac.Equal([]byte(sig1), []byte(sig2))
}

// shouldSkip 检查路径是否应该跳过验证
func shouldSkip(path string, skipPaths []string) bool {
	for _, skipPath := range skipPaths {
		if strings.HasPrefix(path, skipPath) {
			return true
		}
	}
	return false
}

// GenerateClientSignature 生成客户端签名（用于测试和文档）
func GenerateClientSignature(method, uri, queryString, timestamp, nonce, appID, secretKey string) string {
	signString := fmt.Sprintf("%s\n%s\n%s\n%s\n%s\n%s",
		method, uri, queryString, timestamp, nonce, appID)

	h := hmac.New(sha256.New, []byte(secretKey))
	h.Write([]byte(signString))
	return hex.EncodeToString(h.Sum(nil))
}
