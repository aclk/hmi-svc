package middleware

import (
	"net/http"
	"sync"
	"time"

	"github.com/gin-gonic/gin"

	"go-backend/pkg/response"
)

// RateLimitConfig 限流配置
type RateLimitConfig struct {
	RequestsPerSecond int
	BurstSize         int
	WindowSize        time.Duration
}

// DefaultRateLimitConfig 默认限流配置
func DefaultRateLimitConfig() RateLimitConfig {
	return RateLimitConfig{
		RequestsPerSecond: 100,
		BurstSize:         200,
		WindowSize:        time.Minute,
	}
}

// tokenBucket 令牌桶
type tokenBucket struct {
	tokens    int
	maxTokens int
	refillAt  time.Time
	mu        sync.Mutex
}

// newTokenBucket 创建新的令牌桶
func newTokenBucket(maxTokens int) *tokenBucket {
	return &tokenBucket{
		tokens:    maxTokens,
		maxTokens: maxTokens,
		refillAt:  time.Now(),
	}
}

// consume 消费令牌
func (tb *tokenBucket) consume() bool {
	tb.mu.Lock()
	defer tb.mu.Unlock()

	now := time.Now()

	// 计算需要补充的令牌数
	if now.After(tb.refillAt) {
		elapsed := now.Sub(tb.refillAt)
		tokensToAdd := int(elapsed.Seconds())
		tb.tokens += tokensToAdd
		if tb.tokens > tb.maxTokens {
			tb.tokens = tb.maxTokens
		}
		tb.refillAt = now
	}

	// 检查是否有可用令牌
	if tb.tokens > 0 {
		tb.tokens--
		return true
	}

	return false
}

// rateLimiter 限流器
type rateLimiter struct {
	buckets map[string]*tokenBucket
	config  RateLimitConfig
	mu      sync.RWMutex
}

// newRateLimiter 创建新的限流器
func newRateLimiter(config RateLimitConfig) *rateLimiter {
	return &rateLimiter{
		buckets: make(map[string]*tokenBucket),
		config:  config,
	}
}

// allow 检查是否允许请求
func (rl *rateLimiter) allow(key string) bool {
	rl.mu.RLock()
	bucket, exists := rl.buckets[key]
	rl.mu.RUnlock()

	if !exists {
		rl.mu.Lock()
		// 双重检查
		bucket, exists = rl.buckets[key]
		if !exists {
			bucket = newTokenBucket(rl.config.BurstSize)
			rl.buckets[key] = bucket
		}
		rl.mu.Unlock()
	}

	return bucket.consume()
}

// 全局限流器实例
var globalRateLimiter *rateLimiter

// RateLimit 创建限流中间件
func RateLimit(config ...RateLimitConfig) gin.HandlerFunc {
	cfg := DefaultRateLimitConfig()
	if len(config) > 0 {
		cfg = config[0]
	}

	// 初始化全局限流器
	if globalRateLimiter == nil {
		globalRateLimiter = newRateLimiter(cfg)

		// 启动清理goroutine
		go globalRateLimiter.cleanup()
	}

	return func(c *gin.Context) {
		// 使用客户端IP作为限流键
		key := c.ClientIP()

		if !globalRateLimiter.allow(key) {
			// 超出限流，返回429错误
			response.TooManyRequests(c, "Rate limit exceeded")
			c.Abort()
			return
		}

		c.Next()
	}
}

// cleanup 清理过期的令牌桶
func (rl *rateLimiter) cleanup() {
	ticker := time.NewTicker(time.Minute * 10) // 每10分钟清理一次
	defer ticker.Stop()

	for range ticker.C {
		rl.mu.Lock()
		now := time.Now()

		// 清理超过1小时没有活动的令牌桶
		for key, bucket := range rl.buckets {
			bucket.mu.Lock()
			if now.Sub(bucket.refillAt) > time.Hour {
				delete(rl.buckets, key)
			}
			bucket.mu.Unlock()
		}

		rl.mu.Unlock()
	}
}

// CustomRateLimit 自定义限流中间件
func CustomRateLimit(keyFunc func(*gin.Context) string, config RateLimitConfig) gin.HandlerFunc {
	limiter := newRateLimiter(config)

	return func(c *gin.Context) {
		key := keyFunc(c)

		if !limiter.allow(key) {
			response.TooManyRequests(c, "Rate limit exceeded")
			c.Abort()
			return
		}

		c.Next()
	}
}

// UserBasedRateLimit 基于用户的限流
func UserBasedRateLimit(config RateLimitConfig) gin.HandlerFunc {
	return CustomRateLimit(func(c *gin.Context) string {
		// 尝试从JWT token获取用户ID
		if userID, exists := c.Get("user_id"); exists {
			if id, ok := userID.(string); ok {
				return "user:" + id
			}
		}
		// 回退到IP地址
		return "ip:" + c.ClientIP()
	}, config)
}

// EndpointBasedRateLimit 基于端点的限流
func EndpointBasedRateLimit(config RateLimitConfig) gin.HandlerFunc {
	return CustomRateLimit(func(c *gin.Context) string {
		return c.FullPath()
	}, config)
}