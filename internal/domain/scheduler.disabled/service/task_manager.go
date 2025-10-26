package service

import (
	"context"
	"fmt"
	"sync"
	"time"

	"go-backend/internal/domain/scheduler"
	"go-backend/internal/domain/scheduler/tasks"
	"go-backend/internal/shared/types"
)

// TaskManagerImpl 任务管理器实现
type TaskManagerImpl struct {
	*scheduler.Scheduler
	config        scheduler.SchedulerConfig
	logger        types.Logger
	dependencies  TaskDependencies
	initialized   bool
	mutex         sync.RWMutex
}

// TaskDependencies 任务依赖
type TaskDependencies struct {
	PLCService     tasks.PLCService
	WebSocketManager tasks.WebSocketManager
	CacheManager   tasks.CacheManager
	LogManager     tasks.LogManager
}

// NewTaskManager 创建任务管理器
func NewTaskManager(
	config scheduler.SchedulerConfig,
	logger types.Logger,
	dependencies TaskDependencies,
) scheduler.TaskManager {
	// 创建基础调度器
	baseScheduler := NewScheduler(config, logger)

	manager := &TaskManagerImpl{
		Scheduler:    baseScheduler.(*Scheduler),
		config:       config,
		logger:       logger,
		dependencies: dependencies,
	}

	return manager
}

// Initialize 初始化任务管理器
func (tm *TaskManagerImpl) Initialize(ctx context.Context) error {
	tm.mutex.Lock()
	defer tm.mutex.Unlock()

	if tm.initialized {
		return fmt.Errorf("task manager already initialized")
	}

	tm.logger.Info("Initializing task manager...")

	// 注册所有任务
	if err := tm.registerTasks(ctx); err != nil {
		return fmt.Errorf("failed to register tasks: %w", err)
	}

	tm.initialized = true
	tm.logger.Info("Task manager initialized successfully")

	return nil
}

// registerTasks 注册所有任务
func (tm *TaskManagerImpl) registerTasks(ctx context.Context) error {
	// 注册PLC心跳任务
	if tm.config.Tasks["plc_heartbeat"].Enabled {
		plcTask := tasks.NewPLCHeartbeatTask(
			tm.dependencies.PLCService,
			tm.dependencies.WebSocketManager,
			tm.logger,
			tasks.DefaultPLCHeartbeatConfig(),
		)
		if err := tm.RegisterTask(plcTask); err != nil {
			return fmt.Errorf("failed to register PLC heartbeat task: %w", err)
		}
	}

	// 注册激光心跳任务
	if tm.config.Tasks["laser_heartbeat"].Enabled {
		laserTask := tasks.NewLaserHeartbeatTask(
			tm.dependencies.WebSocketManager,
			tm.logger,
			tasks.DefaultLaserHeartbeatConfig(),
		)
		if err := tm.RegisterTask(laserTask); err != nil {
			return fmt.Errorf("failed to register laser heartbeat task: %w", err)
		}
	}

	// 注册托盘检测任务
	if tm.config.Tasks["tray_detection"].Enabled {
		trayTask := tasks.NewTrayDetectionTask(
			tm.dependencies.PLCService,
			tm.dependencies.WebSocketManager,
			tm.logger,
			tasks.DefaultTrayDetectionConfig(),
		)
		if err := tm.RegisterTask(trayTask); err != nil {
			return fmt.Errorf("failed to register tray detection task: %w", err)
		}
	}

	// 注册健康检查任务
	if tm.config.Tasks["health_check"].Enabled {
		healthTask := tasks.NewHealthCheckTask(
			tm.dependencies.WebSocketManager,
			tm.logger,
			tasks.DefaultHealthCheckConfig(),
		)
		if err := tm.RegisterTask(healthTask); err != nil {
			return fmt.Errorf("failed to register health check task: %w", err)
		}
	}

	// 注册设备状态监控任务
	if tm.config.Tasks["device_status"].Enabled {
		deviceTask := tasks.NewDeviceStatusTask(
			tm.dependencies.PLCService,
			tm.dependencies.WebSocketManager,
			tm.logger,
			tasks.DefaultDeviceStatusConfig(),
		)
		if err := tm.RegisterTask(deviceTask); err != nil {
			return fmt.Errorf("failed to register device status task: %w", err)
		}
	}

	// 注册系统维护任务
	if tm.config.Tasks["system_maintenance"].Enabled {
		maintenanceTask := tasks.NewMaintenanceTask(
			tm.dependencies.CacheManager,
			tm.dependencies.LogManager,
			tm.logger,
			tasks.DefaultMaintenanceConfig(),
		)
		if err := tm.RegisterTask(maintenanceTask); err != nil {
			return fmt.Errorf("failed to register maintenance task: %w", err)
		}
	}

	return nil
}

// GetTaskByName 根据名称获取任务
func (tm *TaskManagerImpl) GetTaskByName(name string) (scheduler.Task, error) {
	tm.mutex.RLock()
	defer tm.mutex.RUnlock()

	if !tm.initialized {
		return nil, fmt.Errorf("task manager not initialized")
	}

	// 这里需要在调度器中添加获取任务的方法
	// 暂时返回nil
	return nil, fmt.Errorf("task not found: %s", name)
}

// GetTaskStatuses 获取所有任务状态
func (tm *TaskManagerImpl) GetTaskStatuses() map[string]*scheduler.TaskStatus {
	statuses := tm.ListTasks()
	result := make(map[string]*scheduler.TaskStatus)

	for _, status := range statuses {
		result[status.Name] = status
	}

	return result
}

// GetDetailedStatus 获取详细状态
func (tm *TaskManagerImpl) GetDetailedStatus() *TaskManagerStatus {
	tm.mutex.RLock()
	defer tm.mutex.RUnlock()

	taskStatuses := tm.GetTaskStatuses()
	metrics := tm.GetMetrics()

	return &TaskManagerStatus{
		IsInitialized: tm.initialized,
		StartTime:     metrics.StartTime,
		LastUpdate:    metrics.LastUpdateTime,
		TaskStatuses:  taskStatuses,
		Metrics:       metrics,
		Config:        tm.config,
		SystemInfo:    tm.getSystemInfo(),
	}
}

// TaskManagerStatus 任务管理器状态
type TaskManagerStatus struct {
	IsInitialized bool                        `json:"is_initialized"`
	StartTime     time.Time                   `json:"start_time"`
	LastUpdate    time.Time                   `json:"last_update"`
	TaskStatuses  map[string]*scheduler.TaskStatus `json:"task_statuses"`
	Metrics       *scheduler.SchedulerMetrics     `json:"metrics"`
	Config        scheduler.SchedulerConfig       `json:"config"`
	SystemInfo    SystemInfo                     `json:"system_info"`
}

// SystemInfo 系统信息
type SystemInfo struct {
	Version       string    `json:"version"`
	GoVersion     string    `json:"go_version"`
	BuildTime     string    `json:"build_time"`
	GitCommit     string    `json:"git_commit"`
	Uptime        string    `json:"uptime"`
	MemoryUsage   int64     `json:"memory_usage"`
	GoroutineCount int      `json:"goroutine_count"`
}

// getSystemInfo 获取系统信息
func (tm *TaskManagerImpl) getSystemInfo() SystemInfo {
	metrics := tm.GetMetrics()

	return SystemInfo{
		Version:        "1.0.0", // 应该从构建信息中获取
		GoVersion:      "go1.21+", // 应该动态获取
		BuildTime:      "unknown",
		GitCommit:      "unknown",
		Uptime:         time.Since(metrics.StartTime).String(),
		MemoryUsage:    metrics.MemoryUsage,
		GoroutineCount: metrics.GoroutineCount,
	}
}

// RestartTask 重启任务
func (tm *TaskManagerImpl) RestartTask(name string) error {
	// 停止任务
	if err := tm.StopTask(name); err != nil {
		tm.logger.WithField("task", name).WithError(err).Warn("Failed to stop task for restart")
	}

	// 等待一小段时间
	time.Sleep(100 * time.Millisecond)

	// 启动任务
	if err := tm.StartTask(name); err != nil {
		return fmt.Errorf("failed to restart task %s: %w", name, err)
	}

	tm.logger.WithField("task", name).Info("Task restarted successfully")
	return nil
}

// UpdateTaskConfig 更新任务配置
func (tm *TaskManagerImpl) UpdateTaskConfig(taskName string, config interface{}) error {
	task, err := tm.GetTaskByName(taskName)
	if err != nil {
		return err
	}

	// 这里需要任务实现配置更新接口
	// 暂时返回成功
	tm.logger.WithField("task", taskName).Info("Task configuration updated")
	return nil
}

// GetTaskHistory 获取任务历史
func (tm *TaskManagerImpl) GetTaskHistory(taskName string, limit int) ([]TaskHistoryEntry, error) {
	// 这里应该从数据库或日志中获取任务历史
	// 暂时返回空列表
	return []TaskHistoryEntry{}, nil
}

// TaskHistoryEntry 任务历史条目
type TaskHistoryEntry struct {
	TaskName    string    `json:"task_name"`
	Action      string    `json:"action"` // start, stop, error, restart
	Timestamp   time.Time `json:"timestamp"`
	Duration    time.Duration `json:"duration,omitempty"`
	Message     string    `json:"message,omitempty"`
	Details     map[string]interface{} `json:"details,omitempty"`
}

// ExecuteTask 手动执行任务
func (tm *TaskManagerImpl) ExecuteTask(ctx context.Context, taskName string) error {
	task, err := tm.GetTaskByName(taskName)
	if err != nil {
		return err
	}

	tm.logger.WithField("task", taskName).Info("Manually executing task")
	return task.Execute(ctx)
}

// GetTaskMetrics 获取任务指标
func (tm *TaskManagerImpl) GetTaskMetrics(taskName string) (map[string]interface{}, error) {
	status, err := tm.GetTaskStatus(taskName)
	if err != nil {
		return nil, err
	}

	return map[string]interface{}{
		"name":           status.Name,
		"status":         status.Status,
		"last_run":       status.LastRun,
		"next_run":       status.NextRun,
		"run_count":      status.RunCount,
		"error_count":    status.ErrorCount,
		"last_error":     status.LastError,
		"duration":       status.Duration,
		"is_enabled":     status.IsEnabled,
		"interval":       status.Interval,
		"success_rate":   tm.calculateSuccessRate(status),
		"average_delay":  tm.calculateAverageDelay(status),
	}, nil
}

// calculateSuccessRate 计算成功率
func (tm *TaskManagerImpl) calculateSuccessRate(status *scheduler.TaskStatus) float64 {
	if status.RunCount == 0 {
		return 0.0
	}

	successCount := status.RunCount - status.ErrorCount
	return float64(successCount) / float64(status.RunCount) * 100.0
}

// calculateAverageDelay 计算平均延迟
func (tm *TaskManagerImpl) calculateAverageDelay(status *scheduler.TaskStatus) time.Duration {
	// 这里应该基于历史运行时间计算
	// 暂时返回配置的间隔
	return status.Interval
}

// ExportTaskConfig 导出任务配置
func (tm *TaskManagerImpl) ExportTaskConfig() (map[string]interface{}, error) {
	tm.mutex.RLock()
	defer tm.mutex.RUnlock()

	return map[string]interface{}{
		"scheduler": tm.config,
		"tasks":     tm.GetTaskStatuses(),
		"metrics":   tm.GetMetrics(),
		"timestamp": time.Now(),
	}, nil
}

// ImportTaskConfig 导入任务配置
func (tm *TaskManagerImpl) ImportTaskConfig(configData map[string]interface{}) error {
	// 这里应该验证并应用配置
	tm.logger.Info("Task configuration imported")
	return nil
}

// ValidateConfig 验证配置
func (tm *TaskManagerImpl) ValidateConfig() error {
	// 验证调度器配置
	if tm.config.MaxConcurrentTasks <= 0 {
		return fmt.Errorf("max_concurrent_tasks must be greater than 0")
	}

	if tm.config.GoroutinePoolSize <= 0 {
		return fmt.Errorf("goroutine_pool_size must be greater than 0")
	}

	// 验证任务配置
	for name, taskConfig := range tm.config.Tasks {
		if taskConfig.Interval <= 0 {
			return fmt.Errorf("interval for task %s must be greater than 0", name)
		}
		if taskConfig.Timeout <= 0 {
			return fmt.Errorf("timeout for task %s must be greater than 0", name)
		}
	}

	return nil
}

// CreateTaskSnapshot 创建任务快照
func (tm *TaskManagerImpl) CreateTaskSnapshot() *TaskSnapshot {
	return &TaskSnapshot{
		Timestamp:    time.Now(),
		TaskStatuses: tm.GetTaskStatuses(),
		Metrics:      tm.GetMetrics(),
		Config:       tm.config,
	}
}

// TaskSnapshot 任务快照
type TaskSnapshot struct {
	Timestamp    time.Time                       `json:"timestamp"`
	TaskStatuses map[string]*scheduler.TaskStatus `json:"task_statuses"`
	Metrics      *scheduler.SchedulerMetrics     `json:"metrics"`
	Config       scheduler.SchedulerConfig       `json:"config"`
}

// Health 健康检查
func (tm *TaskManagerImpl) Health(ctx context.Context) error {
	if !tm.initialized {
		return fmt.Errorf("task manager not initialized")
	}

	// 检查调度器健康状态
	if err := tm.Scheduler.Health(ctx); err != nil {
		return fmt.Errorf("scheduler health check failed: %w", err)
	}

	// 检查依赖项
	if err := tm.checkDependencies(ctx); err != nil {
		return fmt.Errorf("dependency health check failed: %w", err)
	}

	return nil
}

// checkDependencies 检查依赖项
func (tm *TaskManagerImpl) checkDependencies(ctx context.Context) error {
	// 检查PLC服务
	if tm.dependencies.PLCService != nil {
		if err := tm.dependencies.PLCService.Health(ctx); err != nil {
			return fmt.Errorf("PLC service unhealthy: %w", err)
		}
	}

	// 检查缓存管理器
	if tm.dependencies.CacheManager != nil {
		if err := tm.dependencies.CacheManager.Health(ctx); err != nil {
			tm.logger.WithError(err).Warn("Cache manager unhealthy")
		}
	}

	// 检查日志管理器
	if tm.dependencies.LogManager != nil {
		if err := tm.dependencies.LogManager.Health(ctx); err != nil {
			tm.logger.WithError(err).Warn("Log manager unhealthy")
		}
	}

	return nil
}

// GetStatistics 获取统计信息
func (tm *TaskManagerImpl) GetStatistics() *TaskStatistics {
	metrics := tm.GetMetrics()
	taskStatuses := tm.GetTaskStatuses()

	stats := &TaskStatistics{
		TotalTasks:        len(taskStatuses),
		RunningTasks:      0,
		StoppedTasks:      0,
		ErrorTasks:        0,
		TotalExecutions:   metrics.TotalExecutions,
		TotalErrors:       metrics.TotalErrors,
		OverallSuccessRate: 0.0,
		AverageTaskRuntime: metrics.AverageRunTime,
		SystemUptime:      time.Since(metrics.StartTime),
		LastUpdate:        metrics.LastUpdateTime,
	}

	for _, status := range taskStatuses {
		switch status.Status {
		case "running", "paused":
			stats.RunningTasks++
		case "stopped":
			stats.StoppedTasks++
		case "error":
			stats.ErrorTasks++
		}
	}

	if stats.TotalExecutions > 0 {
		stats.OverallSuccessRate = float64(stats.TotalExecutions-stats.TotalErrors) / float64(stats.TotalExecutions) * 100.0
	}

	return stats
}

// TaskStatistics 任务统计信息
type TaskStatistics struct {
	TotalTasks          int           `json:"total_tasks"`
	RunningTasks        int           `json:"running_tasks"`
	StoppedTasks        int           `json:"stopped_tasks"`
	ErrorTasks          int           `json:"error_tasks"`
	TotalExecutions     int64         `json:"total_executions"`
	TotalErrors         int64         `json:"total_errors"`
	OverallSuccessRate  float64       `json:"overall_success_rate"`
	AverageTaskRuntime  time.Duration `json:"average_task_runtime"`
	SystemUptime        time.Duration `json:"system_uptime"`
	LastUpdate          time.Time     `json:"last_update"`
}