package cache

import (
	"context"
	"fmt"
	"sync"
	"time"

	"go-backend/internal/infrastructure/config"
)

// CacheProvider 缓存提供者
type CacheProvider struct {
	redisCache    *RedisCache
	memoryCache   *InMemoryCache
	multiCache    *MultiCache
	smartCache    *SmartCache
	manager       *CacheManager
	config        *config.CacheConfig
	mu            sync.RWMutex
}

// NewCacheProvider 创建缓存提供者
func NewCacheProvider(cfg *config.CacheConfig) (*CacheProvider, error) {
	provider := &CacheProvider{
		config:  cfg,
		manager: NewCacheManager(),
	}

	// 初始化内存缓存（L1缓存）
	memoryCache := NewInMemoryCache()
	provider.manager.RegisterCache("memory", memoryCache)
	provider.memoryCache = memoryCache

	// 初始化Redis缓存（L2缓存）
	if cfg.Redis.Enabled {
		redisConfig := RedisConfig{
			Host:         cfg.Redis.Host,
			Port:         cfg.Redis.Port,
			Password:     cfg.Redis.Password,
			DB:           cfg.Redis.DB,
			PoolSize:     cfg.Redis.PoolSize,
			MinIdleConns: cfg.Redis.MinIdleConns,
			MaxRetries:   cfg.Redis.MaxRetries,
			DialTimeout:  time.Duration(cfg.Redis.DialTimeout) * time.Second,
			ReadTimeout:  time.Duration(cfg.Redis.ReadTimeout) * time.Second,
			WriteTimeout: time.Duration(cfg.Redis.WriteTimeout) * time.Second,
			PoolTimeout:  time.Duration(cfg.Redis.PoolTimeout) * time.Second,
			IdleTimeout:  time.Duration(cfg.Redis.IdleTimeout) * time.Second,
			KeyPrefix:    cfg.Redis.KeyPrefix,
			DefaultTTL:   time.Duration(cfg.Redis.DefaultTTL) * time.Second,
			Cluster:      cfg.Redis.Cluster,
			Nodes:        cfg.Redis.Nodes,
		}

		redisCache, err := NewRedisCache(redisConfig)
		if err != nil {
			return nil, fmt.Errorf("failed to create Redis cache: %w", err)
		}
		provider.manager.RegisterCache("redis", redisCache)
		provider.redisCache = redisCache

		// 创建多级缓存
		multiCache := NewMultiCache(memoryCache, redisCache)
		provider.manager.RegisterCache("multi", multiCache)
		provider.multiCache = multiCache
	}

	// 创建智能缓存
	var baseCache Cache = memoryCache
	if provider.multiCache != nil {
		baseCache = provider.multiCache
	}

	// 选择缓存策略
	var strategy CacheStrategy
	switch cfg.Strategy {
	case "lru":
		strategy = NewLRUStrategy(cfg.LRUCapacity)
	case "ttl":
		strategy = NewTTLStrategy(time.Duration(cfg.DefaultTTL) * time.Second)
	case "hash":
		strategy = NewConsistentHashStrategy(cfg.Replicas, nil)
		if len(cfg.Nodes) > 0 {
			strategy.(*ConsistentHashStrategy).Add(cfg.Nodes...)
		}
	default:
		strategy = NewTTLStrategy(time.Hour)
	}

	smartCache := NewSmartCache(baseCache, strategy)
	provider.manager.RegisterCache("smart", smartCache)
	provider.smartCache = smartCache

	return provider, nil
}

// GetMemoryCache 获取内存缓存
func (cp *CacheProvider) GetMemoryCache() *InMemoryCache {
	cp.mu.RLock()
	defer cp.mu.RUnlock()
	return cp.memoryCache
}

// GetRedisCache 获取Redis缓存
func (cp *CacheProvider) GetRedisCache() *RedisCache {
	cp.mu.RLock()
	defer cp.mu.RUnlock()
	return cp.redisCache
}

// GetMultiCache 获取多级缓存
func (cp *CacheProvider) GetMultiCache() *MultiCache {
	cp.mu.RLock()
	defer cp.mu.RUnlock()
	return cp.multiCache
}

// GetSmartCache 获取智能缓存
func (cp *CacheProvider) GetSmartCache() *SmartCache {
	cp.mu.RLock()
	defer cp.mu.RUnlock()
	return cp.smartCache
}

// GetManager 获取缓存管理器
func (cp *CacheProvider) GetManager() *CacheManager {
	cp.mu.RLock()
	defer cp.mu.RUnlock()
	return cp.manager
}

// WarmupCache 预热缓存
func (cp *CacheProvider) WarmupCache(ctx context.Context) error {
	if cp.smartCache == nil {
		return nil
	}

	warmer := cp.smartCache.GetWarmer()

	// 添加常见的预热任务
	warmer.AddWarmupTask("system:config", func() (interface{}, error) {
		// 这里应该从配置服务加载配置
		return map[string]interface{}{
			"version":     "2.0.0",
			"environment": "production",
			"features":    []string{"cache", "metrics", "logging"},
		}, nil
	}, time.Hour, 100)

	warmer.AddWarmupTask("devices:list", func() (interface{}, error) {
		// 这里应该从设备服务加载设备列表
		return []map[string]interface{}{
			{"id": "vlm_001", "name": "VLM设备1号", "status": "online"},
			{"id": "vlm_002", "name": "VLM设备2号", "status": "offline"},
		}, nil
	}, 30*time.Minute, 90)

	warmer.AddWarmupTask("permissions:admin", func() (interface{}, error) {
		// 这里应该从权限服务加载权限
		return []string{"read", "write", "delete", "admin"}, nil
	}, 2*time.Hour, 80)

	// 执行预热
	return warmer.Warmup(ctx)
}

// HealthCheck 健康检查
func (cp *CacheProvider) HealthCheck(ctx context.Context) map[string]error {
	cp.mu.RLock()
	defer cp.mu.RUnlock()

	results := make(map[string]error)

	// 检查内存缓存
	if cp.memoryCache != nil {
		if err := cp.memoryCache.Ping(ctx); err != nil {
			results["memory"] = err
		} else {
			results["memory"] = nil
		}
	}

	// 检查Redis缓存
	if cp.redisCache != nil {
		if err := cp.redisCache.Ping(ctx); err != nil {
			results["redis"] = err
		} else {
			results["redis"] = nil
		}
	}

	// 检查多级缓存
	if cp.multiCache != nil {
		if err := cp.multiCache.Ping(ctx); err != nil {
			results["multi"] = err
		} else {
			results["multi"] = nil
		}
	}

	// 检查智能缓存
	if cp.smartCache != nil {
		if err := cp.smartCache.Ping(ctx); err != nil {
			results["smart"] = err
		} else {
			results["smart"] = nil
		}
	}

	return results
}

// GetStats 获取统计信息
func (cp *CacheProvider) GetStats(ctx context.Context) map[string]interface{} {
	cp.mu.RLock()
	defer cp.mu.RUnlock()

	stats := make(map[string]interface{})

	// 获取管理器统计
	if cp.manager != nil {
		stats["manager"] = cp.manager.GetStats(ctx)
	}

	// 获取各缓存层统计
	if cp.memoryCache != nil {
		stats["memory"] = cp.memoryCache.GetMetrics()
	}

	if cp.redisCache != nil {
		stats["redis"] = cp.redisCache.GetMetrics()
	}

	// 获取健康状态
	stats["health"] = cp.HealthCheck(ctx)

	return stats
}

// Close 关闭所有缓存
func (cp *CacheProvider) Close() error {
	cp.mu.Lock()
	defer cp.mu.Unlock()

	var lastErr error

	if cp.manager != nil {
		if err := cp.manager.CloseAll(); err != nil {
			lastErr = err
		}
	}

	return lastErr
}

// CacheService 缓存服务
type CacheService struct {
	provider *CacheProvider
	wrapper  *CacheWrapper
}

// NewCacheService 创建缓存服务
func NewCacheService(provider *CacheProvider) *CacheService {
	var cache Cache = provider.GetSmartCache()
	if cache == nil {
		cache = provider.GetMemoryCache()
	}

	return &CacheService{
		provider: provider,
		wrapper:  NewCacheWrapper(cache),
	}
}

// GetJSON 获取JSON值
func (cs *CacheService) GetJSON(ctx context.Context, key string, target interface{}) error {
	return cs.wrapper.GetJSON(ctx, key, target)
}

// SetJSON 设置JSON值
func (cs *CacheService) SetJSON(ctx context.Context, key string, value interface{}, expiration time.Duration) error {
	return cs.wrapper.SetJSON(ctx, key, value, expiration)
}

// GetString 获取字符串值
func (cs *CacheService) GetString(ctx context.Context, key string) (string, error) {
	return cs.wrapper.GetString(ctx, key)
}

// SetString 设置字符串值
func (cs *CacheService) SetString(ctx context.Context, key, value string, expiration time.Duration) error {
	return cs.wrapper.SetString(ctx, key, value, expiration)
}

// Remember 记忆模式
func (cs *CacheService) Remember(ctx context.Context, key string, expiration time.Duration, fn func() (interface{}, error)) (interface{}, error) {
	return cs.wrapper.Remember(ctx, key, expiration, fn)
}

// Delete 删除缓存
func (cs *CacheService) Delete(ctx context.Context, key string) error {
	return cs.wrapper.cache.Delete(ctx, key)
}

// Clear 清空缓存
func (cs *CacheService) Clear(ctx context.Context) error {
	return cs.wrapper.cache.Clear(ctx)
}

// InvalidatePattern 失效模式匹配的键
func (cs *CacheService) InvalidatePattern(ctx context.Context, pattern string) error {
	if cs.provider.GetSmartCache() != nil {
		invalidator := cs.provider.GetSmartCache().GetInvalidator()
		return invalidator.InvalidatePattern(ctx, pattern)
	}

	// 回退到直接删除
	keys, err := cs.wrapper.cache.Keys(ctx, pattern)
	if err != nil {
		return err
	}

	for _, key := range keys {
		cs.wrapper.cache.Delete(ctx, key)
	}

	return nil
}

// GetProvider 获取提供者
func (cs *CacheService) GetProvider() *CacheProvider {
	return cs.provider
}

// CacheKeyBuilder 缓存键构建器
type CacheKeyBuilder struct {
	prefix string
	parts  []string
}

// NewCacheKeyBuilder 创建键构建器
func NewCacheKeyBuilder(prefix string) *CacheKeyBuilder {
	return &CacheKeyBuilder{
		prefix: prefix,
		parts:  make([]string, 0),
	}
}

// Part 添加部分
func (ckb *CacheKeyBuilder) Part(part string) *CacheKeyBuilder {
	ckb.parts = append(ckb.parts, part)
	return ckb
}

// Parts 添加多个部分
func (ckb *CacheKeyBuilder) Parts(parts ...string) *CacheKeyBuilder {
	ckb.parts = append(ckb.parts, parts...)
	return ckb
}

// Build 构建键
func (ckb *CacheKeyBuilder) Build() string {
	if ckb.prefix == "" {
		return fmt.Sprintf("%s", fmt.Sprint(ckb.parts...))
	}
	return fmt.Sprintf("%s:%s", ckb.prefix, fmt.Sprint(ckb.parts...))
}

// Reset 重置构建器
func (ckb *CacheKeyBuilder) Reset() *CacheKeyBuilder {
	ckb.parts = ckb.parts[:0]
	return ckb
}

// WithPrefix 设置前缀
func (ckb *CacheKeyBuilder) WithPrefix(prefix string) *CacheKeyBuilder {
	ckb.prefix = prefix
	return ckb
}

// Predefined key builders
var (
	// DeviceCacheKey 设备缓存键
	DeviceCacheKey = func(deviceID string) *CacheKeyBuilder {
		return NewCacheKeyBuilder("device").Part(deviceID)
	}

	// UserCacheKey 用户缓存键
	UserCacheKey = func(userID string) *CacheKeyBuilder {
		return NewCacheKeyBuilder("user").Part(userID)
	}

	// ConfigCacheKey 配置缓存键
	ConfigCacheKey = func(module string) *CacheKeyBuilder {
		return NewCacheKeyBuilder("config").Part(module)
	}

	// PermissionCacheKey 权限缓存键
	PermissionCacheKey = func(userID, resource string) *CacheKeyBuilder {
		return NewCacheKeyBuilder("permission").Part(userID).Part(resource)
	}

	// SessionCacheKey 会话缓存键
	SessionCacheKey = func(sessionID string) *CacheKeyBuilder {
		return NewCacheKeyBuilder("session").Part(sessionID)
	}

	// SystemCacheKey 系统缓存键
	SystemCacheKey = func(key string) *CacheKeyBuilder {
		return NewCacheKeyBuilder("system").Part(key)
	}

	// StatsCacheKey 统计缓存键
	StatsCacheKey = func(module string) *CacheKeyBuilder {
		return NewCacheKeyBuilder("stats").Part(module)
	}
)