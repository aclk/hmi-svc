package middleware

import (
	"crypto/md5"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/gin-gonic/gin"

	"go-backend/pkg/response"
)

// CacheConfig 缓存配置
type CacheConfig struct {
	DefaultExpiration time.Duration
	CleanupInterval   time.Duration
	MaxSize           int64
	KeyPrefix         string
	IgnoreHeaders     []string
	CacheControl      string
	VaryHeaders       []string
	SkipPaths         []string
	OnlyMethods       []string
	OnlyStatus        []int
}

// DefaultCacheConfig 默认缓存配置
func DefaultCacheConfig() CacheConfig {
	return CacheConfig{
		DefaultExpiration: 5 * time.Minute,
		CleanupInterval:   10 * time.Minute,
		MaxSize:           100 * 1024 * 1024, // 100MB
		KeyPrefix:         "http_cache:",
		IgnoreHeaders:     []string{"Authorization", "Cookie", "X-Request-ID"},
		CacheControl:      "public, max-age=300",
		VaryHeaders:       []string{"Accept", "Accept-Encoding"},
		SkipPaths:         []string{"/health", "/metrics"},
		OnlyMethods:       []string{"GET", "HEAD"},
		OnlyStatus:        []int{200, 301, 302, 304},
	}
}

// CacheItem 缓存项
type CacheItem struct {
	Key        string            `json:"key"`
	Data       []byte            `json:"data"`
	Headers    map[string]string `json:"headers"`
	StatusCode int               `json:"status_code"`
	CreatedAt  time.Time         `json:"created_at"`
	ExpiresAt  time.Time         `json:"expires_at"`
	AccessCount int64             `json:"access_count"`
	LastAccess time.Time         `json:"last_access"`
}

// IsExpired 检查是否过期
func (c *CacheItem) IsExpired() bool {
	return time.Now().After(c.ExpiresAt)
}

// Size 获取大小
func (c *CacheItem) Size() int64 {
	return int64(len(c.Data) + len(c.Key) + 200) // 估算头部和元数据大小
}

// InMemoryCache 内存缓存实现
type InMemoryCache struct {
	mu        sync.RWMutex
	items     map[string]*CacheItem
	size      int64
	config    CacheConfig
	cleanupTicker *time.Ticker
	stopCleanup   chan bool
}

// NewInMemoryCache 创建内存缓存
func NewInMemoryCache(config CacheConfig) *InMemoryCache {
	cache := &InMemoryCache{
		items:     make(map[string]*CacheItem),
		config:    config,
		stopCleanup: make(chan bool),
	}

	// 启动清理协程
	cache.cleanupTicker = time.NewTicker(config.CleanupInterval)
	go cache.cleanup()

	return cache
}

// Get 获取缓存
func (c *InMemoryCache) Get(key string) (*CacheItem, bool) {
	c.mu.RLock()
	defer c.mu.RUnlock()

	item, exists := c.items[key]
	if !exists || item.IsExpired() {
		return nil, false
	}

	// 更新访问统计
	item.AccessCount++
	item.LastAccess = time.Now()

	return item, true
}

// Set 设置缓存
func (c *InMemoryCache) Set(key string, item *CacheItem) {
	c.mu.Lock()
	defer c.mu.Unlock()

	// 检查是否需要清理空间
	itemSize := item.Size()
	if c.size+itemSize > c.config.MaxSize {
		c.evictLRU(itemSize)
	}

	// 如果key已存在，先减去旧item的大小
	if oldItem, exists := c.items[key]; exists {
		c.size -= oldItem.Size()
	}

	c.items[key] = item
	c.size += itemSize
}

// Delete 删除缓存
func (c *InMemoryCache) Delete(key string) {
	c.mu.Lock()
	defer c.mu.Unlock()

	if item, exists := c.items[key]; exists {
		c.size -= item.Size()
		delete(c.items, key)
	}
}

// Clear 清空缓存
func (c *InMemoryCache) Clear() {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.items = make(map[string]*CacheItem)
	c.size = 0
}

// Stats 获取缓存统计
func (c *InMemoryCache) Stats() map[string]interface{} {
	c.mu.RLock()
	defer c.mu.RUnlock()

	return map[string]interface{}{
		"items":         len(c.items),
		"size_bytes":    c.size,
		"max_size":      c.config.MaxSize,
		"usage_percent": float64(c.size) / float64(c.config.MaxSize) * 100,
	}
}

// evictLRU 清理最近最少使用的项目
func (c *InMemoryCache) evictLRU(needSpace int64) {
	// 创建按访问时间排序的slice
	type itemWithKey struct {
		key  string
		item *CacheItem
	}

	var items []itemWithKey
	for key, item := range c.items {
		items = append(items, itemWithKey{key, item})
	}

	// 按最后访问时间排序（最旧的在前）
	sort.Slice(items, func(i, j int) bool {
		return items[i].item.LastAccess.Before(items[j].item.LastAccess)
	})

	// 删除最旧的项目直到有足够空间
	freedSpace := int64(0)
	for _, item := range items {
		if freedSpace >= needSpace {
			break
		}

		freedSpace += item.item.Size()
		c.size -= item.item.Size()
		delete(c.items, item.key)
	}
}

// cleanup 清理过期项目
func (c *InMemoryCache) cleanup() {
	for {
		select {
		case <-c.cleanupTicker.C:
			c.mu.Lock()
			now := time.Now()
			for key, item := range c.items {
				if item.IsExpired() {
					c.size -= item.Size()
					delete(c.items, key)
				}
			}
			c.mu.Unlock()
		case <-c.stopCleanup:
			c.cleanupTicker.Stop()
			return
		}
	}
}

// Stop 停止缓存
func (c *InMemoryCache) Stop() {
	c.stopCleanup <- true
}

var globalCache *InMemoryCache

// Cache 缓存中间件
func Cache(config ...CacheConfig) gin.HandlerFunc {
	cfg := DefaultCacheConfig()
	if len(config) > 0 {
		cfg = config[0]
	}

	// 初始化全局缓存
	if globalCache == nil {
		globalCache = NewInMemoryCache(cfg)
	}

	return func(c *gin.Context) {
		// 检查是否应该缓存
		if !shouldCache(c, cfg) {
			c.Next()
			return
		}

		// 生成缓存key
		cacheKey := generateCacheKey(c, cfg)

		// 尝试从缓存获取
		if item, exists := globalCache.Get(cacheKey); exists {
			// 设置缓存头
			c.Header("X-Cache", "HIT")
			c.Header("X-Cache-Key", cacheKey)

			// 设置响应头
			for key, value := range item.Headers {
				c.Header(key, value)
			}

			// 返回缓存的响应
			c.Data(item.StatusCode, item.Headers["Content-Type"], item.Data)
			c.Abort()
			return
		}

		// 缓存未命中，继续处理请求
		c.Header("X-Cache", "MISS")
		c.Header("X-Cache-Key", cacheKey)

		// 创建响应写入器来捕获响应
		writer := &cacheResponseWriter{
			ResponseWriter: c.Writer,
			body:          make([]byte, 0),
		}
		c.Writer = writer

		c.Next()

		// 检查是否应该缓存响应
		if shouldCacheResponse(c, cfg) {
			cacheResponse(cacheKey, c, writer, cfg)
		}
	}
}

// ConditionalCache 条件缓存中间件
func ConditionalCache(condition func(*gin.Context) bool, config ...CacheConfig) gin.HandlerFunc {
	cacheMiddleware := Cache(config...)

	return func(c *gin.Context) {
		if condition(c) {
			cacheMiddleware(c)
		} else {
			c.Next()
		}
	}
}

// CacheByUserRole 根据用户角色缓存
func CacheByUserRole(roleExpiration map[string]time.Duration, config ...CacheConfig) gin.HandlerFunc {
	cfg := DefaultCacheConfig()
	if len(config) > 0 {
		cfg = config[0]
	}

	return func(c *gin.Context) {
		userRole, exists := c.Get("user_role")
		if !exists {
			c.Next()
			return
		}

		role := userRole.(string)
		if expiration, ok := roleExpiration[role]; ok {
			cfg.DefaultExpiration = expiration
			Cache(cfg)(c)
		} else {
			c.Next()
		}
	}
}

// NoCache 禁用缓存中间件
func NoCache() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Header("Cache-Control", "no-cache, no-store, must-revalidate")
		c.Header("Pragma", "no-cache")
		c.Header("Expires", "0")
		c.Next()
	}
}

// ETag ETag缓存中间件
func ETag() gin.HandlerFunc {
	return func(c *gin.Context) {
		// 检查If-None-Match头
		clientETag := c.GetHeader("If-None-Match")

		// 创建响应写入器来捕获响应
		writer := &etagResponseWriter{
			ResponseWriter: c.Writer,
			body:          make([]byte, 0),
		}
		c.Writer = writer

		c.Next()

		// 生成ETag
		if len(writer.body) > 0 {
			etag := generateETag(writer.body)
			c.Header("ETag", etag)

			// 检查ETag是否匹配
			if clientETag == etag {
				c.Status(http.StatusNotModified)
				return
			}
		}
	}
}

// LastModified 最后修改时间缓存中间件
func LastModified(getModifiedTime func(*gin.Context) time.Time) gin.HandlerFunc {
	return func(c *gin.Context) {
		modifiedTime := getModifiedTime(c)
		if modifiedTime.IsZero() {
			c.Next()
			return
		}

		// 设置Last-Modified头
		c.Header("Last-Modified", modifiedTime.UTC().Format(http.TimeFormat))

		// 检查If-Modified-Since头
		if clientTime := c.GetHeader("If-Modified-Since"); clientTime != "" {
			if t, err := time.Parse(http.TimeFormat, clientTime); err == nil {
				if !modifiedTime.After(t) {
					c.Status(http.StatusNotModified)
					c.Abort()
					return
				}
			}
		}

		c.Next()
	}
}

// GetCacheStats 获取缓存统计
func GetCacheStats() map[string]interface{} {
	if globalCache == nil {
		return map[string]interface{}{
			"error": "Cache not initialized",
		}
	}

	return globalCache.Stats()
}

// ClearCache 清空缓存
func ClearCache() {
	if globalCache != nil {
		globalCache.Clear()
	}
}

// 辅助函数和类型

// cacheResponseWriter 缓存响应写入器
type cacheResponseWriter struct {
	gin.ResponseWriter
	body []byte
}

func (w *cacheResponseWriter) Write(data []byte) (int, error) {
	w.body = append(w.body, data...)
	return w.ResponseWriter.Write(data)
}

func (w *cacheResponseWriter) WriteString(s string) (int, error) {
	return w.Write([]byte(s))
}

// etagResponseWriter ETag响应写入器
type etagResponseWriter struct {
	gin.ResponseWriter
	body []byte
}

func (w *etagResponseWriter) Write(data []byte) (int, error) {
	w.body = append(w.body, data...)
	return w.ResponseWriter.Write(data)
}

// shouldCache 检查是否应该缓存
func shouldCache(c *gin.Context, config CacheConfig) bool {
	// 检查跳过路径
	for _, path := range config.SkipPaths {
		if strings.HasPrefix(c.Request.URL.Path, path) {
			return false
		}
	}

	// 检查方法
	method := c.Request.Method
	methodAllowed := false
	for _, allowedMethod := range config.OnlyMethods {
		if method == allowedMethod {
			methodAllowed = true
			break
		}
	}

	return methodAllowed
}

// shouldCacheResponse 检查是否应该缓存响应
func shouldCacheResponse(c *gin.Context, config CacheConfig) bool {
	status := c.Writer.Status()

	// 检查状态码
	statusAllowed := false
	for _, allowedStatus := range config.OnlyStatus {
		if status == allowedStatus {
			statusAllowed = true
			break
		}
	}

	return statusAllowed
}

// generateCacheKey 生成缓存key
func generateCacheKey(c *gin.Context, config CacheConfig) string {
	// 基础key组件
	components := []string{
		c.Request.Method,
		c.Request.URL.Path,
		c.Request.URL.RawQuery,
	}

	// 添加相关头部
	headers := make(map[string]string)
	for _, header := range config.VaryHeaders {
		value := c.GetHeader(header)
		if value != "" {
			headers[header] = value
		}
	}

	// 对头部排序以确保一致性
	var headerKeys []string
	for key := range headers {
		headerKeys = append(headerKeys, key)
	}
	sort.Strings(headerKeys)

	for _, key := range headerKeys {
		components = append(components, key+":"+headers[key])
	}

	// 添加用户相关信息（如果需要）
	if userID, exists := c.Get("user_id"); exists {
		components = append(components, "user:"+fmt.Sprintf("%v", userID))
	}

	// 生成MD5哈希
	hash := md5.Sum([]byte(strings.Join(components, "|")))
	return config.KeyPrefix + hex.EncodeToString(hash[:])
}

// cacheResponse 缓存响应
func cacheResponse(key string, c *gin.Context, writer *cacheResponseWriter, config CacheConfig) {
	// 收集响应头
	headers := make(map[string]string)
	for key, values := range c.Writer.Header() {
		if len(values) > 0 {
			headers[key] = values[0]
		}
	}

	// 设置缓存控制头
	if config.CacheControl != "" {
		headers["Cache-Control"] = config.CacheControl
	}

	// 创建缓存项
	item := &CacheItem{
		Key:         key,
		Data:        writer.body,
		Headers:     headers,
		StatusCode:  c.Writer.Status(),
		CreatedAt:   time.Now(),
		ExpiresAt:   time.Now().Add(config.DefaultExpiration),
		AccessCount: 0,
		LastAccess:  time.Now(),
	}

	// 存储到缓存
	globalCache.Set(key, item)
}

// generateETag 生成ETag
func generateETag(data []byte) string {
	hash := md5.Sum(data)
	return `"` + hex.EncodeToString(hash[:]) + `"`
}