package tasks

import (
	"context"
	"fmt"
	"io/ioutil"
	"os"
	"path/filepath"
	"runtime"
	"sync"
	"time"

	"go-backend/internal/domain/scheduler"
	"go-backend/internal/domain/scheduler/service"
	"go-backend/internal/shared/types"
)

// MaintenanceTask 系统维护任务
type MaintenanceTask struct {
	*service.TimedTask
	config        MaintenanceConfig
	logger        types.Logger
	cacheManager  CacheManager
	logManager    LogManager
	mutex         sync.RWMutex
	lastRunTime   time.Time
	runHistory    []MaintenanceRun
	systemMetrics SystemMetrics
}

// MaintenanceConfig 维护任务配置
type MaintenanceConfig struct {
	CacheCleanup     CleanupConfig `yaml:"cache_cleanup" json:"cache_cleanup"`
	LogCleanup       CleanupConfig `yaml:"log_cleanup" json:"log_cleanup"`
	MemoryCleanup    CleanupConfig `yaml:"memory_cleanup" json:"memory_cleanup"`
	TempFileCleanup  CleanupConfig `yaml:"temp_file_cleanup" json:"temp_file_cleanup"`
	WebSocketTopic   string        `yaml:"web_socket_topic" json:"web_socket_topic"`
	EnableMetrics    bool          `yaml:"enable_metrics" json:"enable_metrics"`
	MetricsInterval  time.Duration `yaml:"metrics_interval" json:"metrics_interval"`
	RunSchedule      string        `yaml:"run_schedule" json:"run_schedule"` // daily, hourly, weekly
	Notification     bool          `yaml:"notification" json:"notification"`
}

// CleanupConfig 清理配置
type CleanupConfig struct {
	Enabled         bool          `yaml:"enabled" json:"enabled"`
	Interval        time.Duration `yaml:"interval" json:"interval"`
	RetentionPeriod time.Duration `yaml:"retention_period" json:"retention_period"`
	MaxSize         int64         `yaml:"max_size" json:"max_size"` // bytes
	Paths           []string      `yaml:"paths" json:"paths"`
	Patterns        []string      `yaml:"patterns" json:"patterns"`
	DryRun          bool          `yaml:"dry_run" json:"dry_run"`
}

// MaintenanceRun 维护运行记录
type MaintenanceRun struct {
	Timestamp    time.Time                    `json:"timestamp"`
	Type         string                       `json:"type"` // cache, log, memory, temp
	Status       string                       `json:"status"` // success, failure, partial
	Duration     time.Duration                `json:"duration"`
	ItemsCleaned int                          `json:"items_cleaned"`
	SizeFreed    int64                        `json:"size_freed"`
	Errors       []string                     `json:"errors,omitempty"`
	Details      map[string]interface{}       `json:"details,omitempty"`
}

// SystemMetrics 系统指标
type SystemMetrics struct {
	MemoryUsage    MemoryMetrics `json:"memory_usage"`
	DiskUsage      DiskMetrics   `json:"disk_usage"`
	GoroutineCount int           `json:"goroutine_count"`
	LastUpdate     time.Time     `json:"last_update"`
}

// MemoryMetrics 内存指标
type MemoryMetrics struct {
	Alloc      uint64 `json:"alloc"`       // 已分配的堆内存
	TotalAlloc uint64 `json:"total_alloc"` // 累计分配的内存
	Sys        uint64 `json:"sys"`         // 从系统获取的内存
	NumGC      uint32 `json:"num_gc"`      // GC运行次数
	GCCPUFraction float64 `json:"gc_cpu_fraction"` // GC CPU使用率
}

// DiskMetrics 磁盘指标
type DiskMetrics struct {
	Total     uint64 `json:"total"`
	Used      uint64 `json:"used"`
	Free      uint64 `json:"free"`
	UsagePercent float64 `json:"usage_percent"`
}

// CacheManager 缓存管理器接口
type CacheManager interface {
	ClearExpired(ctx context.Context) (int, int64, error)
	Stats() (map[string]interface{}, error)
}

// LogManager 日志管理器接口
type LogManager interface {
	CleanupOldLogs(ctx context.Context, retention time.Duration) (int, int64, error)
	RotateLogs(ctx context.Context) error
	GetLogStats() (map[string]interface{}, error)
}

// DefaultMaintenanceConfig 默认维护配置
func DefaultMaintenanceConfig() MaintenanceConfig {
	return MaintenanceConfig{
		CacheCleanup: CleanupConfig{
			Enabled:         true,
			Interval:        1 * time.Hour,
			RetentionPeriod: 24 * time.Hour,
			MaxSize:         100 * 1024 * 1024, // 100MB
			Paths:           []string{"/tmp/cache", "./cache"},
			Patterns:        []string{"*.tmp", "*.cache"},
			DryRun:          false,
		},
		LogCleanup: CleanupConfig{
			Enabled:         true,
			Interval:        24 * time.Hour,
			RetentionPeriod: 7 * 24 * time.Hour, // 7 days
			MaxSize:         500 * 1024 * 1024, // 500MB
			Paths:           []string{"./logs", "/var/log/app"},
			Patterns:        []string{"*.log", "*.log.*"},
			DryRun:          false,
		},
		MemoryCleanup: CleanupConfig{
			Enabled:         true,
			Interval:        30 * time.Minute,
			RetentionPeriod: 0,
			MaxSize:         0,
			DryRun:          false,
		},
		TempFileCleanup: CleanupConfig{
			Enabled:         true,
			Interval:        2 * time.Hour,
			RetentionPeriod: 1 * time.Hour,
			MaxSize:         50 * 1024 * 1024, // 50MB
			Paths:           []string{"/tmp", os.TempDir()},
			Patterns:        []string{"*.tmp", "*.temp", "temp*"},
			DryRun:          false,
		},
		WebSocketTopic:  "/topic/maintenance",
		EnableMetrics:   true,
		MetricsInterval: 5 * time.Minute,
		RunSchedule:     "hourly",
		Notification:    true,
	}
}

// NewMaintenanceTask 创建维护任务
func NewMaintenanceTask(
	cacheManager CacheManager,
	logManager LogManager,
	logger types.Logger,
	config MaintenanceConfig,
) *MaintenanceTask {
	if config.CacheCleanup.Interval == 0 {
		config = DefaultMaintenanceConfig()
	}

	task := &MaintenanceTask{
		TimedTask: service.NewTimedTask(
			"system_maintenance",
			"系统维护任务",
			time.Hour, // 默认每小时运行一次
			10*time.Minute,
			logger,
		),
		config:       config,
		cacheManager: cacheManager,
		logManager:   logManager,
		runHistory:   make([]MaintenanceRun, 0),
	}

	// 设置重试策略
	task.SetRetryPolicy(scheduler.RetryPolicy{
		MaxRetries:    1,
		RetryInterval: 5 * time.Minute,
		BackoffFactor: 1.0,
		MaxInterval:   10 * time.Minute,
	})

	// 设置回调函数
	task.SetOnStartFunc(task.onStart)
	task.SetOnStopFunc(task.onStop)
	task.SetOnErrorFunc(task.onError)

	return task
}

// Execute 执行任务
func (t *MaintenanceTask) Execute(ctx context.Context) error {
	startTime := time.Now()

	// 根据调度决定执行哪些清理操作
	operations := t.getOperationsToRun()

	var results []MaintenanceRun
	var totalItemsCleaned int
	var totalSizeFreed int64
	var hasErrors bool

	// 执行清理操作
	for _, operation := range operations {
		result := t.performMaintenance(ctx, operation)
		results = append(results, result)

		totalItemsCleaned += result.ItemsCleaned
		totalSizeFreed += result.SizeFreed

		if result.Status == "failure" {
			hasErrors = true
		}
	}

	// 更新运行历史
	t.mutex.Lock()
	t.runHistory = append(t.runHistory, results...)
	if len(t.runHistory) > 100 { // 保留最近100次记录
		t.runHistory = t.runHistory[1:]
	}
	t.lastRunTime = startTime
	t.mutex.Unlock()

	// 更新系统指标
	if t.config.EnableMetrics {
		t.updateSystemMetrics()
	}

	// 发送维护报告
	t.sendMaintenanceReport(ctx, MaintenanceReport{
		Timestamp:       startTime,
		Duration:        time.Since(startTime),
		Operations:      results,
		TotalItemsCleaned: totalItemsCleaned,
		TotalSizeFreed:    totalSizeFreed,
		Status:          t.getOverallStatus(results),
		SystemMetrics:   t.systemMetrics,
		Summary:         t.generateSummary(totalItemsCleaned, totalSizeFreed, hasErrors),
	})

	if hasErrors {
		return fmt.Errorf("maintenance completed with errors")
	}

	return nil
}

// getOperationsToRun 获取要运行的操作
func (t *MaintenanceTask) getOperationsToRun() []string {
	now := time.Now()
	var operations []string

	// 检查每个清理配置是否应该运行
	if t.shouldRunCleanup(t.config.CacheCleanup, now) {
		operations = append(operations, "cache")
	}
	if t.shouldRunCleanup(t.config.LogCleanup, now) {
		operations = append(operations, "log")
	}
	if t.shouldRunCleanup(t.config.MemoryCleanup, now) {
		operations = append(operations, "memory")
	}
	if t.shouldRunCleanup(t.config.TempFileCleanup, now) {
		operations = append(operations, "temp")
	}

	return operations
}

// shouldRunCleanup 检查是否应该运行清理
func (t *MaintenanceTask) shouldRunCleanup(config CleanupConfig, now time.Time) bool {
	if !config.Enabled {
		return false
	}

	t.mutex.RLock()
	lastRun := t.lastRunTime
	t.mutex.RUnlock()

	// 如果从未运行过，或者距离上次运行超过了间隔时间
	if lastRun.IsZero() || now.Sub(lastRun) >= config.Interval {
		return true
	}

	return false
}

// performMaintenance 执行维护操作
func (t *MaintenanceTask) performMaintenance(ctx context.Context, operation string) MaintenanceRun {
	startTime := time.Now()
	result := MaintenanceRun{
		Timestamp: startTime,
		Type:      operation,
		Status:    "success",
		Details:   make(map[string]interface{}),
	}

	var err error

	switch operation {
	case "cache":
		result.ItemsCleaned, result.SizeFreed, err = t.performCacheCleanup(ctx)
	case "log":
		result.ItemsCleaned, result.SizeFreed, err = t.performLogCleanup(ctx)
	case "memory":
		result.ItemsCleaned, result.SizeFreed, err = t.performMemoryCleanup(ctx)
	case "temp":
		result.ItemsCleaned, result.SizeFreed, err = t.performTempFileCleanup(ctx)
	default:
		err = fmt.Errorf("unknown maintenance operation: %s", operation)
	}

	result.Duration = time.Since(startTime)

	if err != nil {
		result.Status = "failure"
		result.Errors = []string{err.Error()}
		t.logger.WithFields(map[string]interface{}{
			"operation": operation,
			"duration":  result.Duration,
			"error":     err,
		}).Error("Maintenance operation failed")
	} else {
		t.logger.WithFields(map[string]interface{}{
			"operation":      operation,
			"duration":       result.Duration,
			"items_cleaned":  result.ItemsCleaned,
			"size_freed":     result.SizeFreed,
		}).Info("Maintenance operation completed successfully")
	}

	return result
}

// performCacheCleanup 执行缓存清理
func (t *MaintenanceTask) performCacheCleanup(ctx context.Context) (int, int64, error) {
	if t.cacheManager == nil {
		return 0, 0, fmt.Errorf("cache manager not available")
	}

	items, size, err := t.cacheManager.ClearExpired(ctx)
	if err != nil {
		return 0, 0, fmt.Errorf("cache cleanup failed: %w", err)
	}

	// 文件系统缓存清理
	fileItems, fileSize, err := t.performFileCleanup(ctx, t.config.CacheCleanup)
	if err != nil {
		t.logger.WithError(err).Warn("File cache cleanup failed")
	}

	return items + fileItems, size + fileSize, nil
}

// performLogCleanup 执行日志清理
func (t *MaintenanceTask) performLogCleanup(ctx context.Context) (int, int64, error) {
	if t.logManager == nil {
		// 回退到文件系统清理
		return t.performFileCleanup(ctx, t.config.LogCleanup)
	}

	items, size, err := t.logManager.CleanupOldLogs(ctx, t.config.LogCleanup.RetentionPeriod)
	if err != nil {
		return 0, 0, fmt.Errorf("log cleanup failed: %w", err)
	}

	return items, size, nil
}

// performMemoryCleanup 执行内存清理
func (t *MaintenanceTask) performMemoryCleanup(ctx context.Context) (int, int64, error) {
	// 强制垃圾回收
	runtime.GC()

	// 再次垃圾回收，清理终结器队列
	runtime.GC()

	// 返回清理信息（这里只是示意）
	return 1, 0, nil
}

// performTempFileCleanup 执行临时文件清理
func (t *MaintenanceTask) performTempFileCleanup(ctx context.Context) (int, int64, error) {
	return t.performFileCleanup(ctx, t.config.TempFileCleanup)
}

// performFileCleanup 执行文件清理
func (t *MaintenanceTask) performFileCleanup(ctx context.Context, config CleanupConfig) (int, int64, error) {
	if len(config.Paths) == 0 {
		return 0, 0, nil
	}

	var totalItems int
	var totalSize int64

	for _, path := range config.Paths {
		items, size, err := t.cleanupPath(ctx, path, config)
		if err != nil {
			t.logger.WithFields(map[string]interface{}{
				"path":  path,
				"error": err,
			}).Error("Failed to cleanup path")
			continue
		}

		totalItems += items
		totalSize += size
	}

	return totalItems, totalSize, nil
}

// cleanupPath 清理指定路径
func (t *MaintenanceTask) cleanupPath(ctx context.Context, path string, config CleanupConfig) (int, int64, error) {
	var items int
	var size int64

	err := filepath.Walk(path, func(filePath string, info os.FileInfo, err error) error {
		if err != nil {
			return nil // 忽略访问错误
		}

		// 检查上下文是否取消
		select {
		case <-ctx.Done():
			return ctx.Err()
		default:
		}

		// 跳过目录
		if info.IsDir() {
			return nil
		}

		// 检查文件是否匹配模式
		if !t.matchesPatterns(info.Name(), config.Patterns) {
			return nil
		}

		// 检查文件年龄
		if config.RetentionPeriod > 0 {
			if time.Since(info.ModTime()) < config.RetentionPeriod {
				return nil
			}
		}

		// 检查文件大小
		if config.MaxSize > 0 && info.Size() > config.MaxSize {
			return nil
		}

		// 删除文件
		if !config.DryRun {
			if err := os.Remove(filePath); err != nil {
				t.logger.WithFields(map[string]interface{}{
					"file":  filePath,
					"error": err,
				}).Warn("Failed to remove file")
				return nil
			}
		}

		items++
		size += info.Size()

		t.logger.WithFields(map[string]interface{}{
			"file":     filePath,
			"size":     info.Size(),
			"mod_time": info.ModTime(),
			"dry_run":  config.DryRun,
		}).Debug("Cleaned up file")

		return nil
	})

	return items, size, err
}

// matchesPatterns 检查文件名是否匹配模式
func (t *MaintenanceTask) matchesPatterns(filename string, patterns []string) bool {
	if len(patterns) == 0 {
		return true
	}

	for _, pattern := range patterns {
		matched, err := filepath.Match(pattern, filename)
		if err == nil && matched {
			return true
		}
	}

	return false
}

// updateSystemMetrics 更新系统指标
func (t *MaintenanceTask) updateSystemMetrics() {
	var m runtime.MemStats
	runtime.ReadMemStats(&m)

	t.systemMetrics = SystemMetrics{
		MemoryUsage: MemoryMetrics{
			Alloc:         m.Alloc,
			TotalAlloc:    m.TotalAlloc,
			Sys:           m.Sys,
			NumGC:         m.NumGC,
			GCCPUFraction: m.GCCPUFraction,
		},
		GoroutineCount: runtime.NumGoroutine(),
		LastUpdate:     time.Now(),
	}

	// 获取磁盘使用情况
	if diskUsage, err := t.getDiskUsage("."); err == nil {
		t.systemMetrics.DiskUsage = diskUsage
	}
}

// getDiskUsage 获取磁盘使用情况
func (t *MaintenanceTask) getDiskUsage(path string) (DiskMetrics, error) {
	// 简化实现，实际应该使用系统调用获取磁盘信息
	return DiskMetrics{
		Total:       100 * 1024 * 1024 * 1024, // 100GB
		Used:        50 * 1024 * 1024 * 1024,  // 50GB
		Free:        50 * 1024 * 1024 * 1024,  // 50GB
		UsagePercent: 50.0,
	}, nil
}

// getOverallStatus 获取整体状态
func (t *MaintenanceTask) getOverallStatus(results []MaintenanceRun) string {
	if len(results) == 0 {
		return "no_operations"
	}

	for _, result := range results {
		if result.Status == "failure" {
			return "partial_failure"
		}
	}

	return "success"
}

// generateSummary 生成摘要
func (t *MaintenanceTask) generateSummary(itemsCleaned int, sizeFreed int64, hasErrors bool) string {
	if hasErrors {
		return fmt.Sprintf("维护完成但有错误: 清理 %d 项文件, 释放 %s",
			itemsCleaned, formatBytes(sizeFreed))
	}
	return fmt.Sprintf("维护成功完成: 清理 %d 项文件, 释放 %s",
		itemsCleaned, formatBytes(sizeFreed))
}

// formatBytes 格式化字节数
func formatBytes(bytes int64) string {
	const unit = 1024
	if bytes < unit {
		return fmt.Sprintf("%d B", bytes)
	}
	div, exp := int64(unit), 0
	for n := bytes / unit; n >= unit; n /= unit {
		div *= unit
		exp++
	}
	return fmt.Sprintf("%.1f %cB", float64(bytes)/float64(div), "KMGTPE"[exp])
}

// MaintenanceReport 维护报告
type MaintenanceReport struct {
	Timestamp         time.Time          `json:"timestamp"`
	Duration          time.Duration      `json:"duration"`
	Operations        []MaintenanceRun   `json:"operations"`
	TotalItemsCleaned int                `json:"total_items_cleaned"`
	TotalSizeFreed    int64              `json:"total_size_freed"`
	Status            string             `json:"status"`
	SystemMetrics     SystemMetrics      `json:"system_metrics"`
	Summary           string             `json:"summary"`
}

// sendMaintenanceReport 发送维护报告
func (t *MaintenanceTask) sendMaintenanceReport(ctx context.Context, report MaintenanceReport) {
	if t.config.Notification {
		if err := t.sendWebSocketMessage(ctx, report); err != nil {
			t.logger.WithError(err).Error("Failed to send maintenance report")
		}
	}
}

// sendWebSocketMessage 发送WebSocket消息
func (t *MaintenanceTask) sendWebSocketMessage(ctx context.Context, report MaintenanceReport) error {
	// 这里需要WebSocket管理器，暂时使用日志记录
	t.logger.WithFields(map[string]interface{}{
		"status":            report.Status,
		"duration":          report.Duration,
		"total_items":       report.TotalItemsCleaned,
		"total_size_freed":  report.TotalSizeFreed,
		"operations_count":  len(report.Operations),
		"memory_usage":      report.SystemMetrics.MemoryUsage.Alloc,
		"goroutines":        report.SystemMetrics.GoroutineCount,
	}).Info("Maintenance report")

	return nil
}

// onStart 任务启动回调
func (t *MaintenanceTask) onStart() error {
	t.logger.WithFields(map[string]interface{}{
		"cache_cleanup":   t.config.CacheCleanup.Enabled,
		"log_cleanup":     t.config.LogCleanup.Enabled,
		"memory_cleanup":  t.config.MemoryCleanup.Enabled,
		"temp_cleanup":    t.config.TempFileCleanup.Enabled,
		"enable_metrics":  t.config.EnableMetrics,
	}).Info("System maintenance task started")
	return nil
}

// onStop 任务停止回调
func (t *MaintenanceTask) onStop() error {
	t.logger.Info("System maintenance task stopped")
	return nil
}

// onError 错误处理回调
func (t *MaintenanceTask) onError(ctx context.Context, err error) {
	t.logger.WithError(err).Error("System maintenance task error")
}

// GetStatus 获取任务状态
func (t *MaintenanceTask) GetStatus() MaintenanceStatus {
	t.mutex.RLock()
	defer t.mutex.RUnlock()

	return MaintenanceStatus{
		TaskName:      t.Name(),
		IsRunning:     t.GetStats().IsRunning,
		LastRunTime:   t.lastRunTime,
		RunHistory:    t.copyRunHistory(),
		SystemMetrics: t.systemMetrics,
		Config:        t.config,
	}
}

// MaintenanceStatus 维护状态
type MaintenanceStatus struct {
	TaskName      string              `json:"task_name"`
	IsRunning     bool                `json:"is_running"`
	LastRunTime   time.Time           `json:"last_run_time"`
	RunHistory    []MaintenanceRun    `json:"run_history"`
	SystemMetrics SystemMetrics       `json:"system_metrics"`
	Config        MaintenanceConfig   `json:"config"`
}

// copyRunHistory 复制运行历史
func (t *MaintenanceTask) copyRunHistory() []MaintenanceRun {
	history := make([]MaintenanceRun, len(t.runHistory))
	copy(history, t.runHistory)
	return history
}

// UpdateConfig 更新配置
func (t *MaintenanceTask) UpdateConfig(config MaintenanceConfig) {
	t.mutex.Lock()
	defer t.mutex.Unlock()
	t.config = config
}

// GetConfig 获取配置
func (t *MaintenanceTask) GetConfig() MaintenanceConfig {
	t.mutex.RLock()
	defer t.mutex.RUnlock()
	return t.config
}

// RunNow 立即运行维护
func (t *MaintenanceTask) RunNow(ctx context.Context) error {
	return t.Execute(ctx)
}