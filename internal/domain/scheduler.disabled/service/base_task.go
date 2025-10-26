package service

import (
	"context"
	"fmt"
	"sync"
	"sync/atomic"
	"time"

	"go-backend/internal/domain/scheduler"
	"go-backend/internal/shared/types"
)

// BaseTask 基础任务实现
type BaseTask struct {
	name         string
	description  string
	interval     time.Duration
	retryPolicy  scheduler.RetryPolicy
	enabled      bool
	logger       types.Logger
	startTime    time.Time
	stopTime     time.Time
	runCount     int64
	errorCount   int64
	mutex        sync.RWMutex
	onStartFunc  func() error
	onStopFunc   func() error
	onErrorFunc  func(ctx context.Context, err error)
}

// NewBaseTask 创建基础任务
func NewBaseTask(name, description string, interval time.Duration, logger types.Logger) *BaseTask {
	return &BaseTask{
		name:        name,
		description: description,
		interval:    interval,
		retryPolicy: scheduler.DefaultRetryPolicy(),
		enabled:     true,
		logger:      logger,
	}
}

// Name 任务名称
func (t *BaseTask) Name() string {
	return t.name
}

// Description 任务描述
func (t *BaseTask) Description() string {
	return t.description
}

// Interval 执行间隔
func (t *BaseTask) Interval() time.Duration {
	return t.interval
}

// RetryPolicy 重试策略
func (t *BaseTask) RetryPolicy() scheduler.RetryPolicy {
	t.mutex.RLock()
	defer t.mutex.RUnlock()
	return t.retryPolicy
}

// IsEnabled 是否启用
func (t *BaseTask) IsEnabled() bool {
	t.mutex.RLock()
	defer t.mutex.RUnlock()
	return t.enabled
}

// SetEnabled 设置启用状态
func (t *BaseTask) SetEnabled(enabled bool) {
	t.mutex.Lock()
	defer t.mutex.Unlock()
	t.enabled = enabled
}

// SetRetryPolicy 设置重试策略
func (t *BaseTask) SetRetryPolicy(policy scheduler.RetryPolicy) {
	t.mutex.Lock()
	defer t.mutex.Unlock()
	t.retryPolicy = policy
}

// SetInterval 设置执行间隔
func (t *BaseTask) SetInterval(interval time.Duration) {
	t.mutex.Lock()
	defer t.mutex.Unlock()
	t.interval = interval
}

// OnStart 任务启动回调
func (t *BaseTask) OnStart() error {
	t.mutex.Lock()
	defer t.mutex.Unlock()

	t.startTime = time.Now()
	atomic.StoreInt64(&t.runCount, 0)
	atomic.StoreInt64(&t.errorCount, 0)

	if t.onStartFunc != nil {
		return t.onStartFunc()
	}

	t.logger.WithField("task", t.name).Info("Task started")
	return nil
}

// OnStop 任务停止回调
func (t *BaseTask) OnStop() error {
	t.mutex.Lock()
	defer t.mutex.Unlock()

	t.stopTime = time.Now()

	if t.onStopFunc != nil {
		return t.onStopFunc()
	}

	t.logger.WithField("task", t.name).Info("Task stopped")
	return nil
}

// OnError 错误处理回调
func (t *BaseTask) OnError(ctx context.Context, err error) {
	t.mutex.Lock()
	defer t.mutex.Unlock()

	atomic.AddInt64(&t.errorCount, 1)

	if t.onErrorFunc != nil {
		t.onErrorFunc(ctx, err)
	} else {
		t.logger.WithField("task", t.name).WithError(err).Error("Task execution failed")
	}
}

// GetStats 获取任务统计信息
func (t *BaseTask) GetStats() TaskStats {
	t.mutex.RLock()
	defer t.mutex.RUnlock()

	return TaskStats{
		Name:       t.name,
		RunCount:   atomic.LoadInt64(&t.runCount),
		ErrorCount: atomic.LoadInt64(&t.errorCount),
		StartTime:  t.startTime,
		StopTime:   t.stopTime,
		IsRunning:  t.startTime.After(t.stopTime),
	}
}

// SetOnStartFunc 设置启动回调函数
func (t *BaseTask) SetOnStartFunc(fn func() error) {
	t.mutex.Lock()
	defer t.mutex.Unlock()
	t.onStartFunc = fn
}

// SetOnStopFunc 设置停止回调函数
func (t *BaseTask) SetOnStopFunc(fn func() error) {
	t.mutex.Lock()
	defer t.mutex.Unlock()
	t.onStopFunc = fn
}

// SetOnErrorFunc 设置错误回调函数
func (t *BaseTask) SetOnErrorFunc(fn func(ctx context.Context, err error)) {
	t.mutex.Lock()
	defer t.mutex.Unlock()
	t.onErrorFunc = fn
}

// IncrementRunCount 增加运行计数
func (t *BaseTask) IncrementRunCount() {
	atomic.AddInt64(&t.runCount, 1)
}

// IncrementErrorCount 增加错误计数
func (t *BaseTask) IncrementErrorCount() {
	atomic.AddInt64(&t.errorCount, 1)
}

// TaskStats 任务统计信息
type TaskStats struct {
	Name       string    `json:"name"`
	RunCount   int64     `json:"run_count"`
	ErrorCount int64     `json:"error_count"`
	StartTime  time.Time `json:"start_time"`
	StopTime   time.Time `json:"stop_time"`
	IsRunning  bool      `json:"is_running"`
}

// TimedTask 定时任务基类
type TimedTask struct {
	*BaseTask
	timeout time.Duration
}

// NewTimedTask 创建带超时的定时任务
func NewTimedTask(name, description string, interval, timeout time.Duration, logger types.Logger) *TimedTask {
	return &TimedTask{
		BaseTask: NewBaseTask(name, description, interval, logger),
		timeout:  timeout,
	}
}

// ExecuteWithTimeout 带超时执行
func (t *TimedTask) ExecuteWithTimeout(ctx context.Context, executeFunc func(context.Context) error) error {
	if t.timeout > 0 {
		timeoutCtx, cancel := context.WithTimeout(ctx, t.timeout)
		defer cancel()
		ctx = timeoutCtx
	}

	return executeFunc(ctx)
}

// PeriodicTask 周期性任务基类
type PeriodicTask struct {
	*TimedTask
	lastExecution time.Time
}

// NewPeriodicTask 创建周期性任务
func NewPeriodicTask(name, description string, interval, timeout time.Duration, logger types.Logger) *PeriodicTask {
	return &PeriodicTask{
		TimedTask: NewTimedTask(name, description, interval, timeout, logger),
	}
}

// ShouldExecute 检查是否应该执行
func (t *PeriodicTask) ShouldExecute() bool {
	if t.interval <= 0 {
		return true
	}
	return time.Since(t.lastExecution) >= t.interval
}

// UpdateLastExecution 更新最后执行时间
func (t *PeriodicTask) UpdateLastExecution() {
	t.lastExecution = time.Now()
}

// ConditionalTask 条件任务基类
type ConditionalTask struct {
	*BaseTask
	conditionFunc func() bool
}

// NewConditionalTask 创建条件任务
func NewConditionalTask(name, description string, interval time.Duration, conditionFunc func() bool, logger types.Logger) *ConditionalTask {
	return &ConditionalTask{
		BaseTask:      NewBaseTask(name, description, interval, logger),
		conditionFunc: conditionFunc,
	}
}

// Execute 执行任务
func (t *ConditionalTask) Execute(ctx context.Context) error {
	if t.conditionFunc != nil && !t.conditionFunc() {
		t.logger.WithField("task", t.name).Debug("Task execution skipped due to condition")
		return nil
	}

	t.IncrementRunCount()
	t.UpdateLastExecution()
	return nil
}

// UpdateLastExecution 更新最后执行时间
func (t *ConditionalTask) UpdateLastExecution() {
	// 基类实现为空，子类可以重写
}

// RetryableTask 可重试任务基类
type RetryableTask struct {
	*BaseTask
	maxRetries int
	retryDelay time.Duration
}

// NewRetryableTask 创建可重试任务
func NewRetryableTask(name, description string, interval time.Duration, maxRetries int, retryDelay time.Duration, logger types.Logger) *RetryableTask {
	return &RetryableTask{
		BaseTask:   NewBaseTask(name, description, interval, logger),
		maxRetries: maxRetries,
		retryDelay: retryDelay,
	}
}

// ExecuteWithRetry 带重试执行
func (t *RetryableTask) ExecuteWithRetry(ctx context.Context, executeFunc func(context.Context) error) error {
	var lastErr error

	for attempt := 0; attempt <= t.maxRetries; attempt++ {
		if attempt > 0 {
			select {
			case <-time.After(t.retryDelay):
			case <-ctx.Done():
				return ctx.Err()
			}
		}

		err := executeFunc(ctx)
		if err == nil {
			return nil
		}

		lastErr = err
		t.logger.WithField("task", t.Name()).
			WithField("attempt", attempt+1).
			WithField("max_retries", t.maxRetries).
			WithError(err).Warn("Task execution attempt failed")
	}

	return fmt.Errorf("task failed after %d attempts: %w", t.maxRetries+1, lastErr)
}

// AsyncTask 异步任务基类
type AsyncTask struct {
	*BaseTask
	workerPool chan struct{}
}

// NewAsyncTask 创建异步任务
func NewAsyncTask(name, description string, interval time.Duration, maxConcurrency int, logger types.Logger) *AsyncTask {
	return &AsyncTask{
		BaseTask:   NewBaseTask(name, description, interval, logger),
		workerPool: make(chan struct{}, maxConcurrency),
	}
}

// ExecuteAsync 异步执行
func (t *AsyncTask) ExecuteAsync(ctx context.Context, executeFunc func(context.Context) error) error {
	select {
	case t.workerPool <- struct{}{}:
		// 获取到工作协程
		defer func() { <-t.workerPool }()
		return executeFunc(ctx)
	case <-ctx.Done():
		return ctx.Err()
	default:
		// 工作协程满了
		return fmt.Errorf("worker pool is full for task %s", t.name)
	}
}

// HealthCheckTask 健康检查任务基类
type HealthCheckTask struct {
	*BaseTask
	checkFunc  func(ctx context.Context) error
	onSuccess  func()
	onFailure  func(err error)
	lastStatus bool
}

// NewHealthCheckTask 创建健康检查任务
func NewHealthCheckTask(name, description string, interval time.Duration, checkFunc func(ctx context.Context) error, logger types.Logger) *HealthCheckTask {
	return &HealthCheckTask{
		BaseTask:  NewBaseTask(name, description, interval, logger),
		checkFunc: checkFunc,
		lastStatus: true,
	}
}

// SetOnSuccessFunc 设置成功回调
func (t *HealthCheckTask) SetOnSuccessFunc(fn func()) {
	t.onSuccess = fn
}

// SetOnFailureFunc 设置失败回调
func (t *HealthCheckTask) SetOnFailureFunc(fn func(err error)) {
	t.onFailure = fn
}

// Execute 执行健康检查
func (t *HealthCheckTask) Execute(ctx context.Context) error {
	err := t.checkFunc(ctx)
	status := err == nil

	// 状态变化时触发回调
	if status != t.lastStatus {
		t.lastStatus = status
		if status && t.onSuccess != nil {
			t.onSuccess()
		} else if !status && t.onFailure != nil {
			t.onFailure(err)
		}
	}

	t.IncrementRunCount()
	return err
}