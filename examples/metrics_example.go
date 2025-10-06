package examples

import (
	"context"
	"time"

	"go-backend/internal/infrastructure/metrics"
)

// 这个文件展示如何在应用中使用Prometheus metrics

// ExampleDeviceService 展示如何在设备服务中使用metrics
type ExampleDeviceService struct {
	collector *metrics.BusinessMetricsCollector
}

func NewExampleDeviceService() *ExampleDeviceService {
	return &ExampleDeviceService{
		collector: metrics.GetBusinessCollector(),
	}
}

// UpdateDeviceStatus 更新设备状态并记录metrics
func (s *ExampleDeviceService) UpdateDeviceStatus(ctx context.Context) error {
	// 假设我们从数据库查询设备状态
	totalDevices := 10.0
	onlineDevices := 8.0

	// 记录设备metrics
	s.collector.UpdateDeviceMetrics(totalDevices, onlineDevices)

	return nil
}

// UpdateTrayCount 更新托盘数量
func (s *ExampleDeviceService) UpdateTrayCount(deviceID string, count int) {
	s.collector.SetTraysTotal(deviceID, float64(count))
}

// ExampleInstructionService 展示如何在指令服务中使用metrics
type ExampleInstructionService struct {
	collector *metrics.BusinessMetricsCollector
}

func NewExampleInstructionService() *ExampleInstructionService {
	return &ExampleInstructionService{
		collector: metrics.GetBusinessCollector(),
	}
}

// ExecuteInstruction 执行指令并记录执行时间
func (s *ExampleInstructionService) ExecuteInstruction(ctx context.Context, instructionID string) error {
	// 创建计时器
	timer := s.collector.NewInstructionTimer()

	// 执行指令逻辑
	// ... 业务逻辑 ...
	time.Sleep(100 * time.Millisecond) // 模拟执行

	// 记录完成状态和执行时间
	timer.Done("completed")

	return nil
}

// ExecuteInstructionWithStatus 展示处理不同状态的指令
func (s *ExampleInstructionService) ExecuteInstructionWithStatus(ctx context.Context, instructionID string) error {
	start := time.Now()

	// 执行指令
	err := s.executeInstructionLogic(ctx, instructionID)

	duration := time.Since(start)

	if err != nil {
		// 记录失败状态
		s.collector.RecordInstructionExecution("failed", duration)
		return err
	}

	// 记录成功状态
	s.collector.RecordInstructionExecution("completed", duration)
	return nil
}

func (s *ExampleInstructionService) executeInstructionLogic(ctx context.Context, instructionID string) error {
	// 实际的业务逻辑
	time.Sleep(100 * time.Millisecond)
	return nil
}

// ExamplePLCService 展示如何在PLC服务中使用metrics
type ExamplePLCService struct{}

func NewExamplePLCService() *ExamplePLCService {
	return &ExamplePLCService{}
}

// ReadRegister 读取PLC寄存器
func (s *ExamplePLCService) ReadRegister(address uint16) ([]byte, error) {
	// 记录PLC操作
	metrics.RecordPLCOperation("read_register")

	// 执行实际的读取操作
	// ... PLC通信逻辑 ...

	// 如果发生错误
	// metrics.RecordPLCError()
	// return nil, err

	return []byte{0x01, 0x02}, nil
}

// WriteRegister 写入PLC寄存器
func (s *ExamplePLCService) WriteRegister(address uint16, value []byte) error {
	// 记录PLC操作
	metrics.RecordPLCOperation("write_register")

	// 执行实际的写入操作
	// ... PLC通信逻辑 ...

	// 如果发生错误
	// metrics.RecordPLCError()
	// return err

	return nil
}

// ExampleCacheService 展示如何在缓存服务中使用metrics
type ExampleCacheService struct {
	cache map[string]interface{}
}

func NewExampleCacheService() *ExampleCacheService {
	return &ExampleCacheService{
		cache: make(map[string]interface{}),
	}
}

// Get 从缓存获取数据
func (s *ExampleCacheService) Get(key string) (interface{}, bool) {
	value, exists := s.cache[key]

	// 记录缓存访问
	metrics.RecordCacheLookup("device_cache", exists)

	// 更新缓存大小
	metrics.SetCacheSize("device_cache", float64(len(s.cache)))

	return value, exists
}

// Set 设置缓存数据
func (s *ExampleCacheService) Set(key string, value interface{}) {
	s.cache[key] = value

	// 更新缓存大小
	metrics.SetCacheSize("device_cache", float64(len(s.cache)))
}

// GetWithMetrics 展示更详细的缓存访问记录
func (s *ExampleCacheService) GetWithMetrics(cacheName, key string) (interface{}, bool) {
	value, exists := s.cache[key]

	if exists {
		metrics.RecordCacheHit(cacheName)
	} else {
		metrics.RecordCacheMiss(cacheName)
	}

	metrics.SetCacheSize(cacheName, float64(len(s.cache)))

	return value, exists
}

// ExampleHTTPHandler 展示HTTP handler中metrics的使用
// 注意: HTTP metrics通过中间件自动收集,这里仅展示手动记录的情况
func ExampleHTTPHandler() {
	// HTTP metrics通常由middleware自动处理
	// 但如果需要手动记录:

	start := time.Now()

	// 处理请求
	// ... 业务逻辑 ...

	duration := time.Since(start).Seconds()

	// 手动记录metrics (通常不需要)
	metrics.RecordHTTPMetrics("GET", "/api/devices", 200, duration)
}

// ExampleBackgroundJob 展示如何在后台任务中使用metrics
func ExampleBackgroundJob(ctx context.Context) {
	collector := metrics.GetBusinessCollector()

	ticker := time.NewTicker(30 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			// 定期更新设备状态
			// 从数据库或其他数据源获取最新状态
			totalDevices := 10.0
			onlineDevices := 8.0
			collector.UpdateDeviceMetrics(totalDevices, onlineDevices)

		case <-ctx.Done():
			return
		}
	}
}

// ExampleSystemCollector 展示如何使用系统metrics收集器
func ExampleSystemCollector(ctx context.Context) {
	// 创建系统collector,每30秒收集一次
	collector := metrics.NewSystemCollector(30 * time.Second)

	// 在goroutine中启动collector
	go collector.Start(ctx)

	// 当需要停止时
	// collector.Stop()
}

// ExampleMetricsUsagePatterns 展示常见的metrics使用模式
func ExampleMetricsUsagePatterns() {
	collector := metrics.GetBusinessCollector()

	// 模式1: 简单计数
	metrics.RecordInstruction("pending")
	metrics.RecordInstruction("completed")

	// 模式2: 计时操作
	timer := collector.NewInstructionTimer()
	// ... 执行操作 ...
	timer.Done("completed")

	// 模式3: 手动计时
	start := time.Now()
	// ... 执行操作 ...
	duration := time.Since(start)
	collector.RecordInstructionDuration(duration)

	// 模式4: 设置当前值
	collector.SetDevicesOnline(8)
	collector.SetTraysTotal("device-1", 100)

	// 模式5: 条件记录
	hit := true // 从实际逻辑获取
	metrics.RecordCacheLookup("device_cache", hit)

	// 模式6: 错误记录
	// if err != nil {
	//     metrics.RecordPLCError()
	// }
}
