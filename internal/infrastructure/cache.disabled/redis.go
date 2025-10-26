package cache

import (
	"context"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/redis/go-redis/v9"
)

// RedisCache Redis缓存实现
type RedisCache struct {
	client       *redis.Client
	cmdable      redis.Cmdable
	metrics      *CacheMetrics
	mu           sync.RWMutex
	keyPrefix    string
	defaultTTL   time.Duration
	clusterMode  bool
}

// RedisConfig Redis配置
type RedisConfig struct {
	Host         string        `yaml:"host"`
	Port         int           `yaml:"port"`
	Password     string        `yaml:"password"`
	DB           int           `yaml:"db"`
	PoolSize     int           `yaml:"pool_size"`
	MinIdleConns int           `yaml:"min_idle_conns"`
	MaxRetries   int           `yaml:"max_retries"`
	DialTimeout  time.Duration `yaml:"dial_timeout"`
	ReadTimeout  time.Duration `yaml:"read_timeout"`
	WriteTimeout time.Duration `yaml:"write_timeout"`
	PoolTimeout  time.Duration `yaml:"pool_timeout"`
	IdleTimeout  time.Duration `yaml:"idle_timeout"`
	KeyPrefix    string        `yaml:"key_prefix"`
	DefaultTTL   time.Duration `yaml:"default_ttl"`
	Cluster      bool          `yaml:"cluster"`
	Nodes        []string      `yaml:"nodes"`
}

// RedisClusterConfig Redis集群配置
type RedisClusterConfig struct {
	Nodes        []string      `yaml:"nodes"`
	Password     string        `yaml:"password"`
	PoolSize     int           `yaml:"pool_size"`
	MinIdleConns int           `yaml:"min_idle_conns"`
	MaxRetries   int           `yaml:"max_retries"`
	DialTimeout  time.Duration `yaml:"dial_timeout"`
	ReadTimeout  time.Duration `yaml:"read_timeout"`
	WriteTimeout time.Duration `yaml:"write_timeout"`
	PoolTimeout  time.Duration `yaml:"pool_timeout"`
	IdleTimeout  time.Duration `yaml:"idle_timeout"`
	KeyPrefix    string        `yaml:"key_prefix"`
	DefaultTTL   time.Duration `yaml:"default_ttl"`
}

// NewRedisCache 创建Redis缓存实例
func NewRedisCache(cfg RedisConfig) (*RedisCache, error) {
	var client redis.Cmdable
	var rdb *redis.Client

	if cfg.Cluster {
		// 集群模式
		if len(cfg.Nodes) == 0 {
			return nil, fmt.Errorf("redis cluster mode requires at least one node")
		}

		rdb = redis.NewClient(&redis.Options{
			Addr:         fmt.Sprintf("%s:%d", cfg.Host, cfg.Port),
			Password:     cfg.Password,
			DB:           cfg.DB,
			PoolSize:     cfg.PoolSize,
			MinIdleConns: cfg.MinIdleConns,
			MaxRetries:   cfg.MaxRetries,
			DialTimeout:  cfg.DialTimeout,
			ReadTimeout:  cfg.ReadTimeout,
			WriteTimeout: cfg.WriteTimeout,
			PoolTimeout:  cfg.PoolTimeout,
			IdleTimeout:  cfg.IdleTimeout,
		})
		client = rdb
	} else {
		// 单机模式
		rdb = redis.NewClient(&redis.Options{
			Addr:         fmt.Sprintf("%s:%d", cfg.Host, cfg.Port),
			Password:     cfg.Password,
			DB:           cfg.DB,
			PoolSize:     cfg.PoolSize,
			MinIdleConns: cfg.MinIdleConns,
			MaxRetries:   cfg.MaxRetries,
			DialTimeout:  cfg.DialTimeout,
			ReadTimeout:  cfg.ReadTimeout,
			WriteTimeout: cfg.WriteTimeout,
			PoolTimeout:  cfg.PoolTimeout,
			IdleTimeout:  cfg.IdleTimeout,
		})
		client = rdb
	}

	// 设置默认值
	if cfg.PoolSize == 0 {
		cfg.PoolSize = 10
	}
	if cfg.MinIdleConns == 0 {
		cfg.MinIdleConns = 5
	}
	if cfg.MaxRetries == 0 {
		cfg.MaxRetries = 3
	}
	if cfg.DialTimeout == 0 {
		cfg.DialTimeout = 5 * time.Second
	}
	if cfg.ReadTimeout == 0 {
		cfg.ReadTimeout = 3 * time.Second
	}
	if cfg.WriteTimeout == 0 {
		cfg.WriteTimeout = 3 * time.Second
	}
	if cfg.PoolTimeout == 0 {
		cfg.PoolTimeout = 4 * time.Second
	}
	if cfg.IdleTimeout == 0 {
		cfg.IdleTimeout = 5 * time.Minute
	}
	if cfg.DefaultTTL == 0 {
		cfg.DefaultTTL = time.Hour
	}
	if cfg.KeyPrefix == "" {
		cfg.KeyPrefix = "vlm:"
	}

	cache := &RedisCache{
		client:      rdb,
		cmdable:     client,
		metrics:     &CacheMetrics{},
		keyPrefix:   cfg.KeyPrefix,
		defaultTTL:  cfg.DefaultTTL,
		clusterMode: cfg.Cluster,
	}

	// 测试连接
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := cache.Ping(ctx); err != nil {
		return nil, fmt.Errorf("failed to connect to Redis: %w", err)
	}

	return cache, nil
}

// NewRedisCluster 创建Redis集群缓存实例
func NewRedisCluster(cfg RedisClusterConfig) (*RedisCache, error) {
	if len(cfg.Nodes) == 0 {
		return nil, fmt.Errorf("redis cluster requires at least one node")
	}

	// 创建集群客户端
	rdb := redis.NewClusterClient(&redis.ClusterOptions{
		Addrs:        cfg.Nodes,
		Password:     cfg.Password,
		PoolSize:     cfg.PoolSize,
		MinIdleConns: cfg.MinIdleConns,
		MaxRetries:   cfg.MaxRetries,
		DialTimeout:  cfg.DialTimeout,
		ReadTimeout:  cfg.ReadTimeout,
		WriteTimeout: cfg.WriteTimeout,
		PoolTimeout:  cfg.PoolTimeout,
		IdleTimeout:  cfg.IdleTimeout,
	})

	// 设置默认值
	if cfg.PoolSize == 0 {
		cfg.PoolSize = 10
	}
	if cfg.MinIdleConns == 0 {
		cfg.MinIdleConns = 5
	}
	if cfg.MaxRetries == 0 {
		cfg.MaxRetries = 3
	}
	if cfg.DialTimeout == 0 {
		cfg.DialTimeout = 5 * time.Second
	}
	if cfg.ReadTimeout == 0 {
		cfg.ReadTimeout = 3 * time.Second
	}
	if cfg.WriteTimeout == 0 {
		cfg.WriteTimeout = 3 * time.Second
	}
	if cfg.PoolTimeout == 0 {
		cfg.PoolTimeout = 4 * time.Second
	}
	if cfg.IdleTimeout == 0 {
		cfg.IdleTimeout = 5 * time.Minute
	}
	if cfg.DefaultTTL == 0 {
		cfg.DefaultTTL = time.Hour
	}
	if cfg.KeyPrefix == "" {
		cfg.KeyPrefix = "vlm:"
	}

	cache := &RedisCache{
		client:      rdb,
		cmdable:     rdb,
		metrics:     &CacheMetrics{},
		keyPrefix:   cfg.KeyPrefix,
		defaultTTL:  cfg.DefaultTTL,
		clusterMode: true,
	}

	// 测试连接
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := cache.Ping(ctx); err != nil {
		return nil, fmt.Errorf("failed to connect to Redis cluster: %w", err)
	}

	return cache, nil
}

// buildKey 构建带前缀的键
func (rc *RedisCache) buildKey(key string) string {
	if rc.keyPrefix != "" && !strings.HasPrefix(key, rc.keyPrefix) {
		return rc.keyPrefix + key
	}
	return key
}

// Get 获取缓存值
func (rc *RedisCache) Get(ctx context.Context, key string) ([]byte, error) {
	startTime := time.Now()
	defer func() {
		rc.metrics.updateResponseTime(time.Since(startTime))
	}()

	fullKey := rc.buildKey(key)
	value, err := rc.cmdable.Get(ctx, fullKey).Bytes()
	if err != nil {
		if err == redis.Nil {
			rc.updateMetrics(func(m *CacheMetrics) {
				m.Misses++
				m.updateHitRatio()
			})
			return nil, fmt.Errorf("key not found: %s", key)
		}
		return nil, err
	}

	rc.updateMetrics(func(m *CacheMetrics) {
		m.Hits++
		m.updateHitRatio()
	})

	return value, nil
}

// Set 设置缓存值
func (rc *RedisCache) Set(ctx context.Context, key string, value []byte, expiration time.Duration) error {
	startTime := time.Now()
	defer func() {
		rc.metrics.updateResponseTime(time.Since(startTime))
	}()

	fullKey := rc.buildKey(key)

	if expiration <= 0 {
		expiration = rc.defaultTTL
	}

	err := rc.cmdable.Set(ctx, fullKey, value, expiration).Err()
	if err != nil {
		return err
	}

	rc.updateMetrics(func(m *CacheMetrics) {
		m.Sets++
		m.KeyCount++
	})

	return nil
}

// Delete 删除缓存值
func (rc *RedisCache) Delete(ctx context.Context, key string) error {
	startTime := time.Now()
	defer func() {
		rc.metrics.updateResponseTime(time.Since(startTime))
	}()

	fullKey := rc.buildKey(key)

	result, err := rc.cmdable.Del(ctx, fullKey).Result()
	if err != nil {
		return err
	}

	if result > 0 {
		rc.updateMetrics(func(m *CacheMetrics) {
			m.Deletes++
			m.KeyCount--
		})
	}

	return nil
}

// Exists 检查键是否存在
func (rc *RedisCache) Exists(ctx context.Context, key string) (bool, error) {
	startTime := time.Now()
	defer func() {
		rc.metrics.updateResponseTime(time.Since(startTime))
	}()

	fullKey := rc.buildKey(key)

	result, err := rc.cmdable.Exists(ctx, fullKey).Result()
	if err != nil {
		return false, err
	}

	return result > 0, nil
}

// Clear 清空缓存
func (rc *RedisCache) Clear(ctx context.Context) error {
	startTime := time.Now()
	defer func() {
		rc.metrics.updateResponseTime(time.Since(startTime))
	}()

	// 获取所有匹配前缀的键
	pattern := rc.buildKey("*")
	keys, err := rc.cmdable.Keys(ctx, pattern).Result()
	if err != nil {
		return err
	}

	if len(keys) > 0 {
		err = rc.cmdable.Del(ctx, keys...).Err()
		if err != nil {
			return err
		}
	}

	rc.updateMetrics(func(m *CacheMetrics) {
		m.KeyCount = 0
	})

	return nil
}

// Keys 获取匹配模式的键
func (rc *RedisCache) Keys(ctx context.Context, pattern string) ([]string, error) {
	startTime := time.Now()
	defer func() {
		rc.metrics.updateResponseTime(time.Since(startTime))
	}()

	fullPattern := rc.buildKey(pattern)
	keys, err := rc.cmdable.Keys(ctx, fullPattern).Result()
	if err != nil {
		return nil, err
	}

	// 移除前缀
	if rc.keyPrefix != "" {
		for i, key := range keys {
			keys[i] = strings.TrimPrefix(key, rc.keyPrefix)
		}
	}

	return keys, nil
}

// TTL 获取键的生存时间
func (rc *RedisCache) TTL(ctx context.Context, key string) (time.Duration, error) {
	startTime := time.Now()
	defer func() {
		rc.metrics.updateResponseTime(time.Since(startTime))
	}()

	fullKey := rc.buildKey(key)

	ttl, err := rc.cmdable.TTL(ctx, fullKey).Result()
	if err != nil {
		return 0, err
	}

	return ttl, nil
}

// Ping 检查缓存连接
func (rc *RedisCache) Ping(ctx context.Context) error {
	return rc.cmdable.Ping(ctx).Err()
}

// Close 关闭缓存
func (rc *RedisCache) Close() error {
	if rc.client != nil {
		return rc.client.Close()
	}
	return nil
}

// GetMetrics 获取缓存指标
func (rc *RedisCache) GetMetrics() CacheMetrics {
	rc.metrics.mu.RLock()
	defer rc.metrics.mu.RUnlock()

	// 获取Redis信息
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	info, err := rc.cmdable.Info(ctx, "keyspace").Result()
	if err == nil && info != "" {
		// 解析keyspace信息获取键数量
		lines := strings.Split(info, "\r\n")
		for _, line := range lines {
			if strings.HasPrefix(line, "db") {
				parts := strings.Split(line, ":")
				if len(parts) == 2 {
					keysStr := strings.Split(parts[1], ",")[0]
					if strings.HasPrefix(keysStr, "keys=") {
						keysCountStr := strings.TrimPrefix(keysStr, "keys=")
						if count, err := strconv.ParseInt(keysCountStr, 10, 64); err == nil {
							rc.metrics.KeyCount = count
							break
						}
					}
				}
			}
		}
	}

	return *rc.metrics
}

// updateMetrics 更新指标
func (rc *RedisCache) updateMetrics(fn func(*CacheMetrics)) {
	rc.metrics.mu.Lock()
	defer rc.metrics.mu.Unlock()
	fn(rc.metrics)
}

// updateHitRatio 更新命中率
func (m *CacheMetrics) updateHitRatio() {
	total := m.Hits + m.Misses
	if total > 0 {
		m.HitRatio = float64(m.Hits) / float64(total)
	}
}

// updateResponseTime 更新响应时间
func (m *CacheMetrics) updateResponseTime(duration time.Duration) {
	// 简化实现：记录平均响应时间
	if m.responseTimeCount == 0 {
		m.avgResponseTime = duration
	} else {
		m.avgResponseTime = time.Duration(
			(int64(m.avgResponseTime)*m.responseTimeCount + int64(duration)) / (m.responseTimeCount + 1),
		)
	}
	m.responseTimeCount++
}

// RedisPipeline Redis管道操作
type RedisPipeline struct {
	cache  *RedisCache
	pipe   redis.Pipeliner
	ctx    context.Context
}

// NewPipeline 创建管道
func (rc *RedisCache) NewPipeline(ctx context.Context) *RedisPipeline {
	var pipe redis.Pipeliner
	if rc.clusterMode {
		pipe = rc.client.(*redis.ClusterClient).Pipeline()
	} else {
		pipe = rc.client.(*redis.Client).Pipeline()
	}

	return &RedisPipeline{
		cache: rc,
		pipe:  pipe,
		ctx:   ctx,
	}
}

// Set 批量设置
func (rp *RedisPipeline) Set(key string, value []byte, expiration time.Duration) {
	fullKey := rp.cache.buildKey(key)
	rp.pipe.Set(rp.ctx, fullKey, value, expiration)
}

// Get 批量获取
func (rp *RedisPipeline) Get(key string) *redis.StringCmd {
	fullKey := rp.cache.buildKey(key)
	return rp.pipe.Get(rp.ctx, fullKey)
}

// Delete 批量删除
func (rp *RedisPipeline) Delete(key string) {
	fullKey := rp.cache.buildKey(key)
	rp.pipe.Del(rp.ctx, fullKey)
}

// Exec 执行管道
func (rp *RedisPipeline) Exec() ([]redis.Cmder, error) {
	return rp.pipe.Exec(rp.ctx)
}

// Discard 丢弃管道
func (rp *RedisPipeline) Discard() error {
	return rp.pipe.Discard()
}

// Close 关闭管道
func (rp *RedisPipeline) Close() error {
	return rp.pipe.Close()
}

// RedisLua Lua脚本支持
type RedisLua struct {
	cache *RedisCache
}

// NewLuaScript 创建Lua脚本
func (rc *RedisCache) NewLuaScript() *RedisLua {
	return &RedisLua{
		cache: rc,
	}
}

// Eval 执行Lua脚本
func (rl *RedisLua) Eval(script string, keys []string, args ...interface{}) (interface{}, error) {
	ctx := context.Background()
	return rl.cache.cmdable.Eval(ctx, script, keys, args...).Result()
}

// EvalSha 执行SHA缓存的脚本
func (rl *RedisLua) EvalSha(sha string, keys []string, args ...interface{}) (interface{}, error) {
	ctx := context.Background()
	return rl.cache.cmdable.EvalSha(ctx, sha, keys, args...).Result()
}

// ScriptLoad 加载脚本
func (rl *RedisLua) ScriptLoad(script string) (string, error) {
	ctx := context.Background()
	return rl.cache.cmdable.ScriptLoad(ctx, script).Result()
}

// RedisPubSub Redis发布订阅
type RedisPubSub struct {
	cache *RedisCache
}

// NewPubSub 创建发布订阅
func (rc *RedisCache) NewPubSub() *RedisPubSub {
	return &RedisPubSub{
		cache: rc,
	}
}

// Publish 发布消息
func (rps *RedisPubSub) Publish(ctx context.Context, channel string, message interface{}) error {
	fullChannel := rps.cache.buildKey(channel)
	return rps.cache.cmdable.Publish(ctx, fullChannel, message).Err()
}

// Subscribe 订阅频道
func (rps *RedisPubSub) Subscribe(ctx context.Context, channels ...string) (*redis.PubSub, error) {
	fullChannels := make([]string, len(channels))
	for i, ch := range channels {
		fullChannels[i] = rps.cache.buildKey(ch)
	}

	if rps.cache.clusterMode {
		return rps.cache.client.(*redis.ClusterClient).Subscribe(ctx, fullChannels...), nil
	}
	return rps.cache.client.(*redis.Client).Subscribe(ctx, fullChannels...), nil
}

// PSubscribe 订阅模式
func (rps *RedisPubSub) PSubscribe(ctx context.Context, patterns ...string) (*redis.PubSub, error) {
	fullPatterns := make([]string, len(patterns))
	for i, pattern := range patterns {
		fullPatterns[i] = rps.cache.buildKey(pattern)
	}

	if rps.cache.clusterMode {
		return rps.cache.client.(*redis.ClusterClient).PSubscribe(ctx, fullPatterns...), nil
	}
	return rps.cache.client.(*redis.Client).PSubscribe(ctx, fullPatterns...), nil
}

// CacheMetrics 缓存指标（Redis扩展）
type CacheMetrics struct {
	Hits             int64         `json:"hits"`
	Misses           int64         `json:"misses"`
	Sets             int64         `json:"sets"`
	Deletes          int64         `json:"deletes"`
	Evictions        int64         `json:"evictions"`
	KeyCount         int64         `json:"key_count"`
	HitRatio         float64       `json:"hit_ratio"`
	avgResponseTime  time.Duration `json:"-"`
	responseTimeCount int64        `json:"-"`
	mu               sync.RWMutex
}

// ToJSON 转换为JSON
func (cm *CacheMetrics) ToJSON() string {
	cm.mu.RLock()
	defer cm.mu.RUnlock()

	data := map[string]interface{}{
		"hits":          cm.Hits,
		"misses":        cm.Misses,
		"sets":          cm.Sets,
		"deletes":       cm.Deletes,
		"evictions":     cm.Evictions,
		"key_count":     cm.KeyCount,
		"hit_ratio":     cm.HitRatio,
		"avg_latency_ms": cm.avgResponseTime.Milliseconds(),
	}

	jsonBytes, _ := json.Marshal(data)
	return string(jsonBytes)
}