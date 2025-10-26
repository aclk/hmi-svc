package scheduler

import (
	"context"
	"time"

	"go-backend/internal/shared/types"
)

// Task 定时任务接口
type Task interface {
	// Name 任务名称
	Name() string

	// Description 任务描述
	Description() string

	// Interval 执行间隔
	Interval() time.Duration

	// Execute 执行任务
	Execute(ctx context.Context) error

	// RetryPolicy 重试策略
	RetryPolicy() RetryPolicy

	// IsEnabled 是否启用
	IsEnabled() bool

	// OnStart 任务启动回调
	OnStart() error

	// OnStop 任务停止回调
	OnStop() error

	// OnError 错误处理回调
	OnError(ctx context.Context, err error)
}

// TaskStatus 任务状态
type TaskStatus struct {
	Name         string        `json:"name"`
	Description  string        `json:"description"`
	Status       string        `json:"status"` // running, stopped, error, paused
	LastRun      time.Time     `json:"last_run"`
	NextRun      time.Time     `json:"next_run"`
	RunCount     int64         `json:"run_count"`
	ErrorCount   int64         `json:"error_count"`
LastError     string        `json:"last_error,omitempty"`
	Duration     time.Duration `json:"duration"`
	IsEnabled    bool          `json:"is_enabled"`
	Interval     time.Duration `json:"interval"`
}

// RetryPolicy 重试策略
type RetryPolicy struct {
	MaxRetries    int           `json:"max_retries"`
	RetryInterval time.Duration `json:"retry_interval"`
	BackoffFactor float64       `json:"backoff_factor"`
	MaxInterval   time.Duration `json:"max_interval"`
}

// DefaultRetryPolicy 默认重试策略
func DefaultRetryPolicy() RetryPolicy {
	return RetryPolicy{
		MaxRetries:    3,
		RetryInterval: 1 * time.Second,
		BackoffFactor: 2.0,
		MaxInterval:   30 * time.Second,
	}
}

// NoRetryPolicy 不重试策略
func NoRetryPolicy() RetryPolicy {
	return RetryPolicy{
		MaxRetries:    0,
		RetryInterval: 0,
		BackoffFactor: 1.0,
		MaxInterval:   0,
	}
}

// TaskScheduler 任务调度器接口
type TaskScheduler interface {
	types.Service

	// StartTask 启动任务
	StartTask(name string) error

	// StopTask 停止任务
	StopTask(name string) error

	// PauseTask 暂停任务
	PauseTask(name string) error

	// ResumeTask 恢复任务
	ResumeTask(name string) error

	// RegisterTask 注册任务
	RegisterTask(task Task) error

	// UnregisterTask 注销任务
	UnregisterTask(name string) error

	// GetTaskStatus 获取任务状态
	GetTaskStatus(name string) (*TaskStatus, error)

	// ListTasks 获取所有任务状态
	ListTasks() []*TaskStatus

	// Start 启动调度器
	Start(ctx context.Context) error

	// Stop 停止调度器
	Stop(ctx context.Context) error

	// Shutdown 优雅关闭
	Shutdown(ctx context.Context) error
}

// TaskManager 任务管理器接口
type TaskManager interface {
	TaskScheduler

	// GetMetrics 获取调度器指标
	GetMetrics() *SchedulerMetrics

	// ReloadConfig 重新加载配置
	ReloadConfig() error

	// Health 健康检查
	Health(ctx context.Context) error
}

// SchedulerMetrics 调度器指标
type SchedulerMetrics struct {
	TotalTasks       int           `json:"total_tasks"`
	RunningTasks     int           `json:"running_tasks"`
	StoppedTasks     int           `json:"stopped_tasks"`
	ErrorTasks       int           `json:"error_tasks"`
	TotalExecutions  int64         `json:"total_executions"`
	TotalErrors      int64         `json:"total_errors"`
	AverageRunTime   time.Duration `json:"average_run_time"`
	StartTime        time.Time     `json:"start_time"`
	LastUpdateTime   time.Time     `json:"last_update_time"`
	MemoryUsage      int64         `json:"memory_usage"`
	GoroutineCount   int           `json:"goroutine_count"`
}

// TaskConfig 任务配置
type TaskConfig struct {
	Enabled     bool          `yaml:"enabled" json:"enabled"`
	Interval    time.Duration `yaml:"interval" json:"interval"`
	MaxRetries  int           `yaml:"max_retries" json:"max_retries"`
	RetryDelay  time.Duration `yaml:"retry_delay" json:"retry_delay"`
	Timeout     time.Duration `yaml:"timeout" json:"timeout"`
	Description string        `yaml:"description" json:"description"`
}

// SchedulerConfig 调度器配置
type SchedulerConfig struct {
	MaxConcurrentTasks int                    `yaml:"max_concurrent_tasks" json:"max_concurrent_tasks"`
	GoroutinePoolSize  int                    `yaml:"goroutine_pool_size" json:"goroutine_pool_size"`
	MetricsInterval    time.Duration          `yaml:"metrics_interval" json:"metrics_interval"`
	ShutdownTimeout    time.Duration          `yaml:"shutdown_timeout" json:"shutdown_timeout"`
	EnableMetrics      bool                   `yaml:"enable_metrics" json:"enable_metrics"`
	EnableHealthCheck  bool                   `yaml:"enable_health_check" json:"enable_health_check"`
	Tasks              map[string]TaskConfig `yaml:"tasks" json:"tasks"`
}

// DefaultSchedulerConfig 默认调度器配置
func DefaultSchedulerConfig() SchedulerConfig {
	return SchedulerConfig{
		MaxConcurrentTasks: 50,
		GoroutinePoolSize:  20,
		MetricsInterval:    30 * time.Second,
		ShutdownTimeout:    30 * time.Second,
		EnableMetrics:      true,
		EnableHealthCheck:  true,
		Tasks: map[string]TaskConfig{
			"plc_heartbeat": {
				Enabled:     true,
				Interval:    3 * time.Second,
				MaxRetries:  3,
				RetryDelay:  1 * time.Second,
				Timeout:     2 * time.Second,
				Description: "PLC心跳检测任务",
			},
			"laser_heartbeat": {
				Enabled:     true,
				Interval:    60 * time.Second,
				MaxRetries:  3,
				RetryDelay:  5 * time.Second,
				Timeout:     10 * time.Second,
				Description: "激光设备心跳检测任务",
			},
			"tray_detection": {
				Enabled:     true,
				Interval:    500 * time.Millisecond,
				MaxRetries:  1,
				RetryDelay:  100 * time.Millisecond,
				Timeout:     200 * time.Millisecond,
				Description: "托盘到达检测任务",
			},
			"health_check": {
				Enabled:     true,
				Interval:    5 * time.Second,
				MaxRetries:  3,
				RetryDelay:  1 * time.Second,
				Timeout:     3 * time.Second,
				Description: "健康检查任务",
			},
		},
	}
}