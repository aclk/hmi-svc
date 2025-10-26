package cache

import (
	"context"
	"encoding/json"
	"fmt"
	"sync"
	"time"
)

// Cache 缓存接口
type Cache interface {
	Get(ctx context.Context, key string) ([]byte, error)
	Set(ctx context.Context, key string, value []byte, expiration time.Duration) error
	Delete(ctx context.Context, key string) error
	Exists(ctx context.Context, key string) (bool, error)
	Clear(ctx context.Context) error
	Keys(ctx context.Context, pattern string) ([]string, error)
	TTL(ctx context.Context, key string) (time.Duration, error)
	Ping(ctx context.Context) error
	Close() error
}

// CacheItem 缓存项
type CacheItem struct {
	Value      []byte    `json:"value"`
	Expiration time.Time `json:"expiration"`
	CreatedAt  time.Time `json:"created_at"`
}

// IsExpired 检查是否过期
func (item *CacheItem) IsExpired() bool {
	if item.Expiration.IsZero() {
		return false
	}
	return time.Now().After(item.Expiration)
}

// InMemoryCache 内存缓存实现
type InMemoryCache struct {
	items   map[string]*CacheItem
	mu      sync.RWMutex
	metrics *CacheMetrics
}

// CacheMetrics 缓存指标
type CacheMetrics struct {
	Hits        int64 `json:"hits"`
	Misses      int64 `json:"misses"`
	Sets        int64 `json:"sets"`
	Deletes     int64 `json:"deletes"`
	Evictions   int64 `json:"evictions"`
	KeyCount    int64 `json:"key_count"`
	HitRatio    float64 `json:"hit_ratio"`
	mu          sync.RWMutex
}

// NewInMemoryCache 创建内存缓存
func NewInMemoryCache() *InMemoryCache {
	cache := &InMemoryCache{
		items:   make(map[string]*CacheItem),
		metrics: &CacheMetrics{},
	}

	// 启动清理协程
	go cache.startCleanup()

	return cache
}

// Get 获取缓存值
func (c *InMemoryCache) Get(ctx context.Context, key string) ([]byte, error) {
	c.mu.RLock()
	item, exists := c.items[key]
	c.mu.RUnlock()

	if !exists {
		c.updateMetrics(func(m *CacheMetrics) {
			m.Misses++
			m.updateHitRatio()
		})
		return nil, fmt.Errorf("key not found: %s", key)
	}

	if item.IsExpired() {
		// 异步删除过期项 - 使用context.WithoutCancel分离生命周期
		// 即使父context被取消,异步清理操作仍应继续完成
		go c.Delete(context.WithoutCancel(ctx), key)
		c.updateMetrics(func(m *CacheMetrics) {
			m.Misses++
			m.updateHitRatio()
		})
		return nil, fmt.Errorf("key expired: %s", key)
	}

	c.updateMetrics(func(m *CacheMetrics) {
		m.Hits++
		m.updateHitRatio()
	})

	return item.Value, nil
}

// Set 设置缓存值
func (c *InMemoryCache) Set(ctx context.Context, key string, value []byte, expiration time.Duration) error {
	var expTime time.Time
	if expiration > 0 {
		expTime = time.Now().Add(expiration)
	}

	item := &CacheItem{
		Value:      value,
		Expiration: expTime,
		CreatedAt:  time.Now(),
	}

	c.mu.Lock()
	_, exists := c.items[key]
	c.items[key] = item
	c.mu.Unlock()

	c.updateMetrics(func(m *CacheMetrics) {
		m.Sets++
		if !exists {
			m.KeyCount++
		}
	})

	return nil
}

// Delete 删除缓存值
func (c *InMemoryCache) Delete(ctx context.Context, key string) error {
	c.mu.Lock()
	_, exists := c.items[key]
	if exists {
		delete(c.items, key)
	}
	c.mu.Unlock()

	if exists {
		c.updateMetrics(func(m *CacheMetrics) {
			m.Deletes++
			m.KeyCount--
		})
	}

	return nil
}

// Exists 检查键是否存在
func (c *InMemoryCache) Exists(ctx context.Context, key string) (bool, error) {
	c.mu.RLock()
	item, exists := c.items[key]
	c.mu.RUnlock()

	if !exists {
		return false, nil
	}

	if item.IsExpired() {
		// 使用context.WithoutCancel分离生命周期,确保异步清理完成
		go c.Delete(context.WithoutCancel(ctx), key)
		return false, nil
	}

	return true, nil
}

// Clear 清空缓存
func (c *InMemoryCache) Clear(ctx context.Context) error {
	c.mu.Lock()
	c.items = make(map[string]*CacheItem)
	c.mu.Unlock()

	c.updateMetrics(func(m *CacheMetrics) {
		m.KeyCount = 0
	})

	return nil
}

// Keys 获取匹配模式的键
func (c *InMemoryCache) Keys(ctx context.Context, pattern string) ([]string, error) {
	c.mu.RLock()
	defer c.mu.RUnlock()

	var keys []string
	for key, item := range c.items {
		if !item.IsExpired() {
			// 简单的模式匹配实现
			if pattern == "*" || key == pattern {
				keys = append(keys, key)
			}
		}
	}

	return keys, nil
}

// TTL 获取键的生存时间
func (c *InMemoryCache) TTL(ctx context.Context, key string) (time.Duration, error) {
	c.mu.RLock()
	item, exists := c.items[key]
	c.mu.RUnlock()

	if !exists {
		return 0, fmt.Errorf("key not found: %s", key)
	}

	if item.Expiration.IsZero() {
		return 0, nil // 永不过期
	}

	remaining := time.Until(item.Expiration)
	if remaining < 0 {
		return 0, nil // 已过期
	}

	return remaining, nil
}

// Ping 检查缓存连接
func (c *InMemoryCache) Ping(ctx context.Context) error {
	return nil // 内存缓存总是可用的
}

// Close 关闭缓存
func (c *InMemoryCache) Close() error {
	// 使用带超时的context执行清理,避免无限期阻塞
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	c.Clear(ctx)
	return nil
}

// GetMetrics 获取缓存指标
func (c *InMemoryCache) GetMetrics() CacheMetrics {
	c.metrics.mu.RLock()
	defer c.metrics.mu.RUnlock()

	// 更新当前键数量
	c.mu.RLock()
	currentKeyCount := int64(len(c.items))
	c.mu.RUnlock()

	metrics := *c.metrics
	metrics.KeyCount = currentKeyCount
	return metrics
}

// updateMetrics 更新指标
func (c *InMemoryCache) updateMetrics(fn func(*CacheMetrics)) {
	c.metrics.mu.Lock()
	defer c.metrics.mu.Unlock()
	fn(c.metrics)
}

// updateHitRatio 更新命中率
func (m *CacheMetrics) updateHitRatio() {
	total := m.Hits + m.Misses
	if total > 0 {
		m.HitRatio = float64(m.Hits) / float64(total)
	}
}

// startCleanup 启动清理协程
func (c *InMemoryCache) startCleanup() {
	ticker := time.NewTicker(time.Minute)
	defer ticker.Stop()

	for range ticker.C {
		c.cleanup()
	}
}

// cleanup 清理过期项
func (c *InMemoryCache) cleanup() {
	c.mu.Lock()
	defer c.mu.Unlock()

	evicted := 0
	for key, item := range c.items {
		if item.IsExpired() {
			delete(c.items, key)
			evicted++
		}
	}

	if evicted > 0 {
		c.updateMetrics(func(m *CacheMetrics) {
			m.Evictions += int64(evicted)
			m.KeyCount -= int64(evicted)
		})
	}
}

// CacheWrapper 缓存包装器，提供类型安全的操作
type CacheWrapper struct {
	cache Cache
}

// NewCacheWrapper 创建缓存包装器
func NewCacheWrapper(cache Cache) *CacheWrapper {
	return &CacheWrapper{
		cache: cache,
	}
}

// GetJSON 获取JSON值
func (cw *CacheWrapper) GetJSON(ctx context.Context, key string, target interface{}) error {
	data, err := cw.cache.Get(ctx, key)
	if err != nil {
		return err
	}

	return json.Unmarshal(data, target)
}

// SetJSON 设置JSON值
func (cw *CacheWrapper) SetJSON(ctx context.Context, key string, value interface{}, expiration time.Duration) error {
	data, err := json.Marshal(value)
	if err != nil {
		return fmt.Errorf("failed to marshal value: %w", err)
	}

	return cw.cache.Set(ctx, key, data, expiration)
}

// GetString 获取字符串值
func (cw *CacheWrapper) GetString(ctx context.Context, key string) (string, error) {
	data, err := cw.cache.Get(ctx, key)
	if err != nil {
		return "", err
	}

	return string(data), nil
}

// SetString 设置字符串值
func (cw *CacheWrapper) SetString(ctx context.Context, key, value string, expiration time.Duration) error {
	return cw.cache.Set(ctx, key, []byte(value), expiration)
}

// GetInt 获取整数值
func (cw *CacheWrapper) GetInt(ctx context.Context, key string) (int, error) {
	var value int
	err := cw.GetJSON(ctx, key, &value)
	return value, err
}

// SetInt 设置整数值
func (cw *CacheWrapper) SetInt(ctx context.Context, key string, value int, expiration time.Duration) error {
	return cw.SetJSON(ctx, key, value, expiration)
}

// GetFloat 获取浮点数值
func (cw *CacheWrapper) GetFloat(ctx context.Context, key string) (float64, error) {
	var value float64
	err := cw.GetJSON(ctx, key, &value)
	return value, err
}

// SetFloat 设置浮点数值
func (cw *CacheWrapper) SetFloat(ctx context.Context, key string, value float64, expiration time.Duration) error {
	return cw.SetJSON(ctx, key, value, expiration)
}

// GetBool 获取布尔值
func (cw *CacheWrapper) GetBool(ctx context.Context, key string) (bool, error) {
	var value bool
	err := cw.GetJSON(ctx, key, &value)
	return value, err
}

// SetBool 设置布尔值
func (cw *CacheWrapper) SetBool(ctx context.Context, key string, value bool, expiration time.Duration) error {
	return cw.SetJSON(ctx, key, value, expiration)
}

// Remember 记忆模式：如果缓存中有值则返回，否则执行函数并缓存结果
func (cw *CacheWrapper) Remember(ctx context.Context, key string, expiration time.Duration, fn func() (interface{}, error)) (interface{}, error) {
	// 尝试从缓存获取
	var result interface{}
	err := cw.GetJSON(ctx, key, &result)
	if err == nil {
		return result, nil
	}

	// 缓存中没有，执行函数
	result, err = fn()
	if err != nil {
		return nil, err
	}

	// 缓存结果
	if err := cw.SetJSON(ctx, key, result, expiration); err != nil {
		// 缓存失败不影响业务逻辑
		// 可以记录日志
	}

	return result, nil
}

// MultiCache 多级缓存
type MultiCache struct {
	caches []Cache
}

// NewMultiCache 创建多级缓存
func NewMultiCache(caches ...Cache) *MultiCache {
	return &MultiCache{
		caches: caches,
	}
}

// Get 从多级缓存获取值
func (mc *MultiCache) Get(ctx context.Context, key string) ([]byte, error) {
	for i, cache := range mc.caches {
		value, err := cache.Get(ctx, key)
		if err == nil {
			// 回填到前面的缓存层
			for j := 0; j < i; j++ {
				mc.caches[j].Set(ctx, key, value, time.Hour) // 默认1小时
			}
			return value, nil
		}
	}

	return nil, fmt.Errorf("key not found in any cache level: %s", key)
}

// Set 设置到所有缓存层
func (mc *MultiCache) Set(ctx context.Context, key string, value []byte, expiration time.Duration) error {
	var lastErr error
	for _, cache := range mc.caches {
		if err := cache.Set(ctx, key, value, expiration); err != nil {
			lastErr = err
		}
	}
	return lastErr
}

// Delete 从所有缓存层删除
func (mc *MultiCache) Delete(ctx context.Context, key string) error {
	var lastErr error
	for _, cache := range mc.caches {
		if err := cache.Delete(ctx, key); err != nil {
			lastErr = err
		}
	}
	return lastErr
}

// Exists 检查是否在任一缓存层存在
func (mc *MultiCache) Exists(ctx context.Context, key string) (bool, error) {
	for _, cache := range mc.caches {
		exists, err := cache.Exists(ctx, key)
		if err != nil {
			continue
		}
		if exists {
			return true, nil
		}
	}
	return false, nil
}

// Clear 清空所有缓存层
func (mc *MultiCache) Clear(ctx context.Context) error {
	var lastErr error
	for _, cache := range mc.caches {
		if err := cache.Clear(ctx); err != nil {
			lastErr = err
		}
	}
	return lastErr
}

// Keys 获取第一个缓存层的键
func (mc *MultiCache) Keys(ctx context.Context, pattern string) ([]string, error) {
	if len(mc.caches) == 0 {
		return nil, fmt.Errorf("no cache levels configured")
	}
	return mc.caches[0].Keys(ctx, pattern)
}

// TTL 获取第一个缓存层的TTL
func (mc *MultiCache) TTL(ctx context.Context, key string) (time.Duration, error) {
	if len(mc.caches) == 0 {
		return 0, fmt.Errorf("no cache levels configured")
	}
	return mc.caches[0].TTL(ctx, key)
}

// Ping 检查所有缓存层连接
func (mc *MultiCache) Ping(ctx context.Context) error {
	for i, cache := range mc.caches {
		if err := cache.Ping(ctx); err != nil {
			return fmt.Errorf("cache level %d ping failed: %w", i, err)
		}
	}
	return nil
}

// Close 关闭所有缓存层
func (mc *MultiCache) Close() error {
	var lastErr error
	for _, cache := range mc.caches {
		if err := cache.Close(); err != nil {
			lastErr = err
		}
	}
	return lastErr
}

// CacheStats 缓存统计信息
type CacheStats struct {
	Type        string       `json:"type"`
	Metrics     CacheMetrics `json:"metrics"`
	Health      string       `json:"health"`
	LastChecked time.Time    `json:"last_checked"`
}

// CacheManager 缓存管理器
type CacheManager struct {
	caches map[string]Cache
	mu     sync.RWMutex
}

// NewCacheManager 创建缓存管理器
func NewCacheManager() *CacheManager {
	return &CacheManager{
		caches: make(map[string]Cache),
	}
}

// RegisterCache 注册缓存
func (cm *CacheManager) RegisterCache(name string, cache Cache) {
	cm.mu.Lock()
	defer cm.mu.Unlock()
	cm.caches[name] = cache
}

// GetCache 获取缓存
func (cm *CacheManager) GetCache(name string) (Cache, bool) {
	cm.mu.RLock()
	defer cm.mu.RUnlock()
	cache, exists := cm.caches[name]
	return cache, exists
}

// GetStats 获取所有缓存统计信息
func (cm *CacheManager) GetStats(ctx context.Context) map[string]CacheStats {
	cm.mu.RLock()
	defer cm.mu.RUnlock()

	stats := make(map[string]CacheStats)
	for name, cache := range cm.caches {
		health := "healthy"
		if err := cache.Ping(ctx); err != nil {
			health = "unhealthy"
		}

		var metrics CacheMetrics
		if inMemCache, ok := cache.(*InMemoryCache); ok {
			metrics = inMemCache.GetMetrics()
		}

		stats[name] = CacheStats{
			Type:        fmt.Sprintf("%T", cache),
			Metrics:     metrics,
			Health:      health,
			LastChecked: time.Now(),
		}
	}

	return stats
}

// CloseAll 关闭所有缓存
func (cm *CacheManager) CloseAll() error {
	cm.mu.Lock()
	defer cm.mu.Unlock()

	var lastErr error
	for name, cache := range cm.caches {
		if err := cache.Close(); err != nil {
			lastErr = fmt.Errorf("failed to close cache %s: %w", name, err)
		}
	}

	cm.caches = make(map[string]Cache)
	return lastErr
}