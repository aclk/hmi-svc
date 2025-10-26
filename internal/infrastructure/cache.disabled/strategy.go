package cache

import (
	"context"
	"crypto/md5"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"hash/fnv"
	"sort"
	"strings"
	"sync"
	"time"
)

// CacheStrategy 缓存策略接口
type CacheStrategy interface {
	GetKey(ctx context.Context, originalKey string) (string, error)
	GetTTL(ctx context.Context, key string, value interface{}) (time.Duration, error)
	ShouldCache(ctx context.Context, key string, value interface{}) bool
	OnEviction(ctx context.Context, key string, reason EvictionReason)
}

// EvictionReason 驱逐原因
type EvictionReason string

const (
	EvictionReasonExpired  EvictionReason = "expired"
	EvictionReasonCapacity EvictionReason = "capacity"
	EvictionReasonManual   EvictionReason = "manual"
	EvictionReasonLRU      EvictionReason = "lru"
	EvictionReasonLFU      EvictionReason = "lfu"
)

// LRUStrategy 最近最少使用策略
type LRUStrategy struct {
	capacity int
	mu       sync.RWMutex
	access   map[string]time.Time
	queue    []string
}

// NewLRUStrategy 创建LRU策略
func NewLRUStrategy(capacity int) *LRUStrategy {
	return &LRUStrategy{
		capacity: capacity,
		access:   make(map[string]time.Time),
		queue:    make([]string, 0, capacity),
	}
}

// GetKey 获取缓存键
func (lru *LRUStrategy) GetKey(ctx context.Context, originalKey string) (string, error) {
	lru.mu.Lock()
	defer lru.mu.Unlock()

	// 更新访问时间
	lru.access[originalKey] = time.Now()

	// 如果键在队列中，移动到末尾
	for i, key := range lru.queue {
		if key == originalKey {
			lru.queue = append(lru.queue[:i], lru.queue[i+1:]...)
			lru.queue = append(lru.queue, originalKey)
			return originalKey, nil
		}
	}

	// 如果不在队列中，添加到末尾
	lru.queue = append(lru.queue, originalKey)

	// 检查容量
	if len(lru.queue) > lru.capacity {
		// 驱逐最旧的键
		evicted := lru.queue[0]
		lru.queue = lru.queue[1:]
		delete(lru.access, evicted)
		lru.OnEviction(ctx, evicted, EvictionReasonLRU)
	}

	return originalKey, nil
}

// GetTTL 获取TTL
func (lru *LRUStrategy) GetTTL(ctx context.Context, key string, value interface{}) (time.Duration, error) {
	return time.Hour, nil // 默认1小时
}

// ShouldCache 是否应该缓存
func (lru *LRUStrategy) ShouldCache(ctx context.Context, key string, value interface{}) bool {
	return true
}

// OnEviction 驱逐回调
func (lru *LRUStrategy) OnEviction(ctx context.Context, key string, reason EvictionReason) {
	// 可以在这里记录日志或触发其他操作
}

// TTLStrategy 基于TTL的策略
type TTLStrategy struct {
	defaultTTL  time.Duration
	ttlByPrefix map[string]time.Duration
	ttlByType   map[string]time.Duration
}

// NewTTLStrategy 创建TTL策略
func NewTTLStrategy(defaultTTL time.Duration) *TTLStrategy {
	return &TTLStrategy{
		defaultTTL:  defaultTTL,
		ttlByPrefix: make(map[string]time.Duration),
		ttlByType:   make(map[string]time.Duration),
	}
}

// SetTTLByPrefix 设置前缀TTL
func (tts *TTLStrategy) SetTTLByPrefix(prefix string, ttl time.Duration) {
	tts.ttlByPrefix[prefix] = ttl
}

// SetTTLByType 设置类型TTL
func (tts *TTLStrategy) SetTTLByType(cacheType string, ttl time.Duration) {
	tts.ttlByType[cacheType] = ttl
}

// GetKey 获取缓存键
func (tts *TTLStrategy) GetKey(ctx context.Context, originalKey string) (string, error) {
	return originalKey, nil
}

// GetTTL 获取TTL
func (tts *TTLStrategy) GetTTL(ctx context.Context, key string, value interface{}) (time.Duration, error) {
	// 检查前缀匹配
	for prefix, ttl := range tts.ttlByPrefix {
		if strings.HasPrefix(key, prefix) {
			return ttl, nil
		}
	}

	// 检查类型匹配
	if value != nil {
		valueType := fmt.Sprintf("%T", value)
		if ttl, exists := tts.ttlByType[valueType]; exists {
			return ttl, nil
		}
	}

	return tts.defaultTTL, nil
}

// ShouldCache 是否应该缓存
func (tts *TTLStrategy) ShouldCache(ctx context.Context, key string, value interface{}) bool {
	return true
}

// OnEviction 驱逐回调
func (tts *TTLStrategy) OnEviction(ctx context.Context, key string, reason EvictionReason) {
	// 可以在这里记录日志或触发其他操作
}

// ConsistentHashStrategy 一致性哈希策略
type ConsistentHashStrategy struct {
	hash     func(data []byte) uint32
	replicas int               // 虚拟节点数
	keys     []int             // 哈希环
	hashMap  map[int]string    // 虚拟节点映射
	nodes    []string          // 物理节点
	mu       sync.RWMutex
}

// NewConsistentHashStrategy 创建一致性哈希策略
func NewConsistentHashStrategy(replicas int, fn func(data []byte) uint32) *ConsistentHashStrategy {
	if fn == nil {
		fn = crc32Hash
	}
	return &ConsistentHashStrategy{
		hash:     fn,
		replicas: replicas,
		hashMap:  make(map[int]string),
	}
}

// crc32Hash CRC32哈希函数
func crc32Hash(data []byte) uint32 {
	h := fnv.New32a()
	h.Write(data)
	return h.Sum32()
}

// Add 添加节点
func (chs *ConsistentHashStrategy) Add(nodes ...string) {
	chs.mu.Lock()
	defer chs.mu.Unlock()

	for _, node := range nodes {
		// 添加虚拟节点
		for i := 0; i < chs.replicas; i++ {
			hash := int(chs.hash([]byte(fmt.Sprintf("%s:%d", node, i))))
			chs.keys = append(chs.keys, hash)
			chs.hashMap[hash] = node
		}
	}

	// 添加到物理节点列表
	chs.nodes = append(chs.nodes, nodes...)

	// 排序哈希环
	sort.Ints(chs.keys)
}

// GetKey 获取缓存键
func (chs *ConsistentHashStrategy) GetKey(ctx context.Context, originalKey string) (string, error) {
	chs.mu.RLock()
	defer chs.mu.RUnlock()

	if len(chs.keys) == 0 {
		return originalKey, nil
	}

	// 计算键的哈希值
	hash := int(chs.hash([]byte(originalKey)))

	// 顺时针查找第一个节点
	idx := sort.Search(len(chs.keys), func(i int) bool {
		return chs.keys[i] >= hash
	})

	// 如果找到的节点超出范围，使用第一个节点
	if idx == len(chs.keys) {
		idx = 0
	}

	// 获取节点
	node := chs.hashMap[chs.keys[idx]]

	// 返回带节点前缀的键
	return fmt.Sprintf("%s:%s", node, originalKey), nil
}

// GetTTL 获取TTL
func (chs *ConsistentHashStrategy) GetTTL(ctx context.Context, key string, value interface{}) (time.Duration, error) {
	return time.Hour, nil // 默认1小时
}

// ShouldCache 是否应该缓存
func (chs *ConsistentHashStrategy) ShouldCache(ctx context.Context, key string, value interface{}) bool {
	return true
}

// OnEviction 驱逐回调
func (chs *ConsistentHashStrategy) OnEviction(ctx context.Context, key string, reason EvictionReason) {
	// 可以在这里记录日志或触发其他操作
}

// Remove 移除节点
func (chs *ConsistentHashStrategy) Remove(node string) {
	chs.mu.Lock()
	defer chs.mu.Unlock()

	for i := 0; i < chs.replicas; i++ {
		hash := int(chs.hash([]byte(fmt.Sprintf("%s:%d", node, i))))
		// 从哈希环中删除
		for j, key := range chs.keys {
			if key == hash {
				chs.keys = append(chs.keys[:j], chs.keys[j+1:]...)
				break
			}
		}
		delete(chs.hashMap, hash)
	}

	// 从物理节点列表中删除
	for i, n := range chs.nodes {
		if n == node {
			chs.nodes = append(chs.nodes[:i], chs.nodes[i+1:]...)
			break
		}
	}
}

// CacheWarmer 缓存预热器
type CacheWarmer struct {
	cache    Cache
	strategy CacheStrategy
	warmup   map[string]WarmupTask
	mu       sync.RWMutex
}

// WarmupTask 预热任务
type WarmupTask struct {
	Key        string        `json:"key"`
	LoadFunc   func() (interface{}, error) `json:"-"`
	TTL        time.Duration `json:"ttl"`
	Priority   int           `json:"priority"`
	AutoReload bool          `json:"auto_reload"`
	Interval   time.Duration `json:"interval"`
}

// NewCacheWarmer 创建缓存预热器
func NewCacheWarmer(cache Cache, strategy CacheStrategy) *CacheWarmer {
	return &CacheWarmer{
		cache:    cache,
		strategy: strategy,
		warmup:   make(map[string]WarmupTask),
	}
}

// AddWarmupTask 添加预热任务
func (cw *CacheWarmer) AddWarmupTask(key string, loadFunc func() (interface{}, error), ttl time.Duration, priority int) {
	cw.mu.Lock()
	defer cw.mu.Unlock()

	cw.warmup[key] = WarmupTask{
		Key:      key,
		LoadFunc: loadFunc,
		TTL:      ttl,
		Priority: priority,
	}
}

// AddAutoReloadTask 添加自动重载任务
func (cw *CacheWarmer) AddAutoReloadTask(key string, loadFunc func() (interface{}, error), ttl, interval time.Duration, priority int) {
	cw.mu.Lock()
	defer cw.mu.Unlock()

	cw.warmup[key] = WarmupTask{
		Key:        key,
		LoadFunc:   loadFunc,
		TTL:        ttl,
		Priority:   priority,
		AutoReload: true,
		Interval:   interval,
	}

	// 启动自动重载协程
	go cw.autoReload(key)
}

// Warmup 执行预热
func (cw *CacheWarmer) Warmup(ctx context.Context) error {
	cw.mu.RLock()
	tasks := make([]WarmupTask, 0, len(cw.warmup))
	for _, task := range cw.warmup {
		tasks = append(tasks, task)
	}
	cw.mu.RUnlock()

	// 按优先级排序
	sort.Slice(tasks, func(i, j int) bool {
		return tasks[i].Priority > tasks[j].Priority
	})

	// 并行执行预热任务
	var wg sync.WaitGroup
	errChan := make(chan error, len(tasks))

	for _, task := range tasks {
		wg.Add(1)
		go func(t WarmupTask) {
			defer wg.Done()
			if err := cw.warmupTask(ctx, t); err != nil {
				errChan <- err
			}
		}(task)
	}

	wg.Wait()
	close(errChan)

	// 收集错误
	var errors []string
	for err := range errChan {
		errors = append(errors, err.Error())
	}

	if len(errors) > 0 {
		return fmt.Errorf("warmup errors: %s", strings.Join(errors, "; "))
	}

	return nil
}

// warmupTask 执行单个预热任务
func (cw *CacheWarmer) warmupTask(ctx context.Context, task WarmupTask) error {
	// 检查是否已存在
	if exists, _ := cw.cache.Exists(ctx, task.Key); exists {
		return nil
	}

	// 加载数据
	value, err := task.LoadFunc()
	if err != nil {
		return fmt.Errorf("failed to load data for key %s: %w", task.Key, err)
	}

	// 序列化数据
	data, err := json.Marshal(value)
	if err != nil {
		return fmt.Errorf("failed to marshal data for key %s: %w", task.Key, err)
	}

	// 设置缓存
	return cw.cache.Set(ctx, task.Key, data, task.TTL)
}

// autoReload 自动重载
func (cw *CacheWarmer) autoReload(key string) {
	cw.mu.RLock()
	task, exists := cw.warmup[key]
	cw.mu.RUnlock()

	if !exists || !task.AutoReload {
		return
	}

	ticker := time.NewTicker(task.Interval)
	defer ticker.Stop()

	for range ticker.C {
		ctx := context.Background()
		if err := cw.warmupTask(ctx, task); err != nil {
			// 记录错误但继续重试
			continue
		}
	}
}

// CacheInvalidator 缓存失效器
type CacheInvalidator struct {
	cache        Cache
	patterns     map[string][]string  // pattern -> keys
	subscribers  map[string][]func(string) error  // key -> callbacks
	mu           sync.RWMutex
}

// NewCacheInvalidator 创建缓存失效器
func NewCacheInvalidator(cache Cache) *CacheInvalidator {
	return &CacheInvalidator{
		cache:       cache,
		patterns:    make(map[string][]string),
		subscribers: make(map[string][]func(string) error),
	}
}

// RegisterPattern 注册模式
func (ci *CacheInvalidator) RegisterPattern(pattern string, keys ...string) {
	ci.mu.Lock()
	defer ci.mu.Unlock()

	if _, exists := ci.patterns[pattern]; !exists {
		ci.patterns[pattern] = make([]string, 0)
	}
	ci.patterns[pattern] = append(ci.patterns[pattern], keys...)
}

// Subscribe 订阅失效事件
func (ci *CacheInvalidator) Subscribe(key string, callback func(string) error) {
	ci.mu.Lock()
	defer ci.mu.Unlock()

	if _, exists := ci.subscribers[key]; !exists {
		ci.subscribers[key] = make([]func(string) error, 0)
	}
	ci.subscribers[key] = append(ci.subscribers[key], callback)
}

// InvalidatePattern 失效匹配模式的键
func (ci *CacheInvalidator) InvalidatePattern(ctx context.Context, pattern string) error {
	ci.mu.RLock()
	keys, exists := ci.patterns[pattern]
	callbacks := make(map[string][]func(string) error)
	for _, key := range keys {
		if cbs, exists := ci.subscribers[key]; exists {
			callbacks[key] = cbs
		}
	}
	ci.mu.RUnlock()

	if !exists {
		return nil
	}

	// 删除缓存
	for _, key := range keys {
		if err := ci.cache.Delete(ctx, key); err != nil {
			// 记录错误但继续处理其他键
		}
	}

	// 执行回调
	for key, cbs := range callbacks {
		for _, cb := range cbs {
			if err := cb(key); err != nil {
				// 记录错误但继续执行其他回调
			}
		}
	}

	return nil
}

// Invalidate 失效单个键
func (ci *CacheInvalidator) Invalidate(ctx context.Context, key string) error {
	ci.mu.RLock()
	callbacks, exists := ci.subscribers[key]
	ci.mu.RUnlock()

	// 删除缓存
	if err := ci.cache.Delete(ctx, key); err != nil {
		return err
	}

	// 执行回调
	if exists {
		for _, cb := range callbacks {
			if err := cb(key); err != nil {
				// 记录错误但继续执行其他回调
			}
		}
	}

	return nil
}

// InvalidateAll 失效所有键
func (ci *CacheInvalidator) InvalidateAll(ctx context.Context) error {
	ci.mu.RLock()
	allKeys := make([]string, 0)
	for _, keys := range ci.patterns {
		allKeys = append(allKeys, keys...)
	}
	allCallbacks := make(map[string][]func(string) error)
	for key, cbs := range ci.subscribers {
		allCallbacks[key] = cbs
	}
	ci.mu.RUnlock()

	// 清空缓存
	if err := ci.cache.Clear(ctx); err != nil {
		return err
	}

	// 执行所有回调
	for key, cbs := range allCallbacks {
		for _, cb := range cbs {
			if err := cb(key); err != nil {
				// 记录错误但继续执行其他回调
			}
		}
	}

	return nil
}

// SmartCache 智能缓存
type SmartCache struct {
	cache     Cache
	strategy  CacheStrategy
	warmer    *CacheWarmer
	invalidator *CacheInvalidator
}

// NewSmartCache 创建智能缓存
func NewSmartCache(cache Cache, strategy CacheStrategy) *SmartCache {
	warmer := NewCacheWarmer(cache, strategy)
	invalidator := NewCacheInvalidator(cache)

	return &SmartCache{
		cache:      cache,
		strategy:   strategy,
		warmer:     warmer,
		invalidator: invalidator,
	}
}

// Get 获取缓存值
func (sc *SmartCache) Get(ctx context.Context, key string) ([]byte, error) {
	processedKey, err := sc.strategy.GetKey(ctx, key)
	if err != nil {
		return nil, err
	}
	return sc.cache.Get(ctx, processedKey)
}

// Set 设置缓存值
func (sc *SmartCache) Set(ctx context.Context, key string, value []byte, expiration time.Duration) error {
	if !sc.strategy.ShouldCache(ctx, key, value) {
		return nil
	}

	processedKey, err := sc.strategy.GetKey(ctx, key)
	if err != nil {
		return err
	}

	// 获取策略TTL
	ttl, err := sc.strategy.GetTTL(ctx, key, value)
	if err != nil {
		ttl = expiration
	}

	return sc.cache.Set(ctx, processedKey, value, ttl)
}

// Delete 删除缓存值
func (sc *SmartCache) Delete(ctx context.Context, key string) error {
	processedKey, err := sc.strategy.GetKey(ctx, key)
	if err != nil {
		return err
	}
	return sc.cache.Delete(ctx, processedKey)
}

// Exists 检查键是否存在
func (sc *SmartCache) Exists(ctx context.Context, key string) (bool, error) {
	processedKey, err := sc.strategy.GetKey(ctx, key)
	if err != nil {
		return false, err
	}
	return sc.cache.Exists(ctx, processedKey)
}

// Clear 清空缓存
func (sc *SmartCache) Clear(ctx context.Context) error {
	return sc.cache.Clear(ctx)
}

// Keys 获取匹配模式的键
func (sc *SmartCache) Keys(ctx context.Context, pattern string) ([]string, error) {
	return sc.cache.Keys(ctx, pattern)
}

// TTL 获取键的生存时间
func (sc *SmartCache) TTL(ctx context.Context, key string) (time.Duration, error) {
	processedKey, err := sc.strategy.GetKey(ctx, key)
	if err != nil {
		return 0, err
	}
	return sc.cache.TTL(ctx, processedKey)
}

// Ping 检查缓存连接
func (sc *SmartCache) Ping(ctx context.Context) error {
	return sc.cache.Ping(ctx)
}

// Close 关闭缓存
func (sc *SmartCache) Close() error {
	return sc.cache.Close()
}

// GetWarmer 获取预热器
func (sc *SmartCache) GetWarmer() *CacheWarmer {
	return sc.warmer
}

// GetInvalidator 获取失效器
func (sc *SmartCache) GetInvalidator() *CacheInvalidator {
	return sc.invalidator
}

// MD5Hash 生成MD5哈希
func MD5Hash(text string) string {
	hash := md5.Sum([]byte(text))
	return hex.EncodeToString(hash[:])
}