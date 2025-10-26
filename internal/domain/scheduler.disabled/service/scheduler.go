package service

import (
	"context"
	"fmt"
	"runtime"
	"sync"
	"sync/atomic"
	"time"

	"go-backend/internal/domain/scheduler"
	"go-backend/internal/shared/types"
)

// taskWrapper 任务包装器
type taskWrapper struct {
	task        scheduler.Task
	ticker      *time.Ticker
	ctx         context.Context
	cancel      context.CancelFunc
	status      *scheduler.TaskStatus
	lastRunTime time.Time
	mutex       sync.RWMutex
	running     int32
}

// Scheduler 任务调度器实现
type Scheduler struct {
	tasks       map[string]*taskWrapper
	mutex       sync.RWMutex
	running     int32
	startTime   time.Time
	config      scheduler.SchedulerConfig
	logger      types.Logger
	metrics     *scheduler.SchedulerMetrics
	metricsChan chan *scheduler.TaskStatus
	ctx         context.Context
	cancel      context.CancelFunc
	wg          sync.WaitGroup
}

// NewScheduler 创建新的调度器
func NewScheduler(config scheduler.SchedulerConfig, logger types.Logger) scheduler.TaskManager {
	ctx, cancel := context.WithCancel(context.Background())

	s := &Scheduler{
		tasks:       make(map[string]*taskWrapper),
		config:      config,
		logger:      logger,
		metrics:     &scheduler.SchedulerMetrics{StartTime: time.Now()},
		metricsChan: make(chan *scheduler.TaskStatus, 100),
		ctx:         ctx,
		cancel:      cancel,
	}

	// 启动指标收集器
	if config.EnableMetrics {
		go s.metricsCollector()
	}

	return s
}

// RegisterTask 注册任务
func (s *Scheduler) RegisterTask(task scheduler.Task) error {
	if task == nil {
		return fmt.Errorf("task cannot be nil")
	}

	name := task.Name()
	s.mutex.Lock()
	defer s.mutex.Unlock()

	if _, exists := s.tasks[name]; exists {
		return fmt.Errorf("task %s already registered", name)
	}

	wrapper := &taskWrapper{
		task: task,
		status: &scheduler.TaskStatus{
			Name:        name,
			Description: task.Description(),
			Status:      "stopped",
			Interval:    task.Interval(),
			IsEnabled:   task.IsEnabled(),
		},
	}

	s.tasks[name] = wrapper
	s.logger.WithField("task", name).Info("Task registered")

	return nil
}

// UnregisterTask 注销任务
func (s *Scheduler) UnregisterTask(name string) error {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	wrapper, exists := s.tasks[name]
	if !exists {
		return fmt.Errorf("task %s not found", name)
	}

	// 停止任务
	if atomic.LoadInt32(&wrapper.running) == 1 {
		s.stopTaskWrapper(wrapper)
	}

	delete(s.tasks, name)
	s.logger.WithField("task", name).Info("Task unregistered")

	return nil
}

// StartTask 启动任务
func (s *Scheduler) StartTask(name string) error {
	s.mutex.RLock()
	wrapper, exists := s.tasks[name]
	s.mutex.RUnlock()

	if !exists {
		return fmt.Errorf("task %s not found", name)
	}

	if !wrapper.task.IsEnabled() {
		return fmt.Errorf("task %s is disabled", name)
	}

	if atomic.LoadInt32(&wrapper.running) == 1 {
		return fmt.Errorf("task %s is already running", name)
	}

	wrapper.mutex.Lock()
	defer wrapper.mutex.Unlock()

	// 创建任务上下文
	taskCtx, taskCancel := context.WithCancel(s.ctx)
	wrapper.ctx = taskCtx
	wrapper.cancel = taskCancel

	// 创建定时器
	interval := wrapper.task.Interval()
	if interval <= 0 {
		return fmt.Errorf("invalid interval for task %s: %v", name, interval)
	}

	wrapper.ticker = time.NewTicker(interval)
	atomic.StoreInt32(&wrapper.running, 1)
	wrapper.status.Status = "running"
	wrapper.status.NextRun = time.Now().Add(interval)

	// 执行任务启动回调
	if err := wrapper.task.OnStart(); err != nil {
		s.logger.WithField("task", name).WithError(err).Error("Task start callback failed")
		atomic.StoreInt32(&wrapper.running, 0)
		wrapper.status.Status = "error"
		wrapper.status.LastError = err.Error()
		return fmt.Errorf("task start callback failed: %w", err)
	}

	// 启动任务执行goroutine
	s.wg.Add(1)
	go s.runTask(wrapper)

	s.logger.WithField("task", name).Info("Task started")
	return nil
}

// StopTask 停止任务
func (s *Scheduler) StopTask(name string) error {
	s.mutex.RLock()
	wrapper, exists := s.tasks[name]
	s.mutex.RUnlock()

	if !exists {
		return fmt.Errorf("task %s not found", name)
	}

	if atomic.LoadInt32(&wrapper.running) == 0 {
		return nil // 任务已经停止
	}

	s.stopTaskWrapper(wrapper)
	s.logger.WithField("task", name).Info("Task stopped")
	return nil
}

// PauseTask 暂停任务
func (s *Scheduler) PauseTask(name string) error {
	s.mutex.RLock()
	wrapper, exists := s.tasks[name]
	s.mutex.RUnlock()

	if !exists {
		return fmt.Errorf("task %s not found", name)
	}

	wrapper.mutex.Lock()
	defer wrapper.mutex.Unlock()

	if atomic.LoadInt32(&wrapper.running) == 0 {
		return fmt.Errorf("task %s is not running", name)
	}

	wrapper.status.Status = "paused"
	s.logger.WithField("task", name).Info("Task paused")
	return nil
}

// ResumeTask 恢复任务
func (s *Scheduler) ResumeTask(name string) error {
	s.mutex.RLock()
	wrapper, exists := s.tasks[name]
	s.mutex.RUnlock()

	if !exists {
		return fmt.Errorf("task %s not found", name)
	}

	wrapper.mutex.Lock()
	defer wrapper.mutex.Unlock()

	if atomic.LoadInt32(&wrapper.running) == 0 {
		return fmt.Errorf("task %s is not running", name)
	}

	if wrapper.status.Status != "paused" {
		return fmt.Errorf("task %s is not paused", name)
	}

	wrapper.status.Status = "running"
	s.logger.WithField("task", name).Info("Task resumed")
	return nil
}

// GetTaskStatus 获取任务状态
func (s *Scheduler) GetTaskStatus(name string) (*scheduler.TaskStatus, error) {
	s.mutex.RLock()
	defer s.mutex.RUnlock()

	wrapper, exists := s.tasks[name]
	if !exists {
		return nil, fmt.Errorf("task %s not found", name)
	}

	wrapper.mutex.RLock()
	defer wrapper.mutex.RUnlock()

	// 返回状态的副本
	status := *wrapper.status
	return &status, nil
}

// ListTasks 获取所有任务状态
func (s *Scheduler) ListTasks() []*scheduler.TaskStatus {
	s.mutex.RLock()
	defer s.mutex.RUnlock()

	statuses := make([]*scheduler.TaskStatus, 0, len(s.tasks))
	for _, wrapper := range s.tasks {
		wrapper.mutex.RLock()
		status := *wrapper.status
		statuses = append(statuses, &status)
		wrapper.mutex.RUnlock()
	}

	return statuses
}

// Start 启动调度器
func (s *Scheduler) Start(ctx context.Context) error {
	if !atomic.CompareAndSwapInt32(&s.running, 0, 1) {
		return fmt.Errorf("scheduler is already running")
	}

	s.startTime = time.Now()
	s.logger.Info("Scheduler started")

	// 自动启动已启用的任务
	for name := range s.tasks {
		if s.tasks[name].task.IsEnabled() {
			if err := s.StartTask(name); err != nil {
				s.logger.WithField("task", name).WithError(err).Error("Failed to start task")
			}
		}
	}

	return nil
}

// Stop 停止调度器
func (s *Scheduler) Stop(ctx context.Context) error {
	if !atomic.CompareAndSwapInt32(&s.running, 1, 0) {
		return nil // 已经停止
	}

	// 停止所有任务
	for name := range s.tasks {
		if err := s.StopTask(name); err != nil {
			s.logger.WithField("task", name).WithError(err).Error("Failed to stop task")
		}
	}

	// 等待所有任务完成
	done := make(chan struct{})
	go func() {
		s.wg.Wait()
		close(done)
	}()

	select {
	case <-done:
		s.logger.Info("Scheduler stopped gracefully")
		return nil
	case <-time.After(s.config.ShutdownTimeout):
		s.cancel()
		s.logger.Warn("Scheduler stopped with timeout")
		return fmt.Errorf("scheduler shutdown timeout")
	}
}

// Shutdown 优雅关闭
func (s *Scheduler) Shutdown(ctx context.Context) error {
	return s.Stop(ctx)
}

// Health 健康检查
func (s *Scheduler) Health(ctx context.Context) error {
	if atomic.LoadInt32(&s.running) == 0 {
		return fmt.Errorf("scheduler is not running")
	}

	// 检查是否有太多错误任务
	s.mutex.RLock()
	errorCount := 0
	totalTasks := len(s.tasks)
	for _, wrapper := range s.tasks {
		if wrapper.status.Status == "error" {
			errorCount++
		}
	}
	s.mutex.RUnlock()

	if totalTasks > 0 && float64(errorCount)/float64(totalTasks) > 0.5 {
		return fmt.Errorf("too many error tasks: %d/%d", errorCount, totalTasks)
	}

	return nil
}

// GetMetrics 获取调度器指标
func (s *Scheduler) GetMetrics() *scheduler.SchedulerMetrics {
	s.mutex.RLock()
	defer s.mutex.RUnlock()

	var running, stopped, errorTasks int
	var totalExecutions, totalErrors int64
	var totalRunTime time.Duration

	for _, wrapper := range s.tasks {
		wrapper.mutex.RLock()
		switch wrapper.status.Status {
		case "running", "paused":
			running++
		case "stopped":
			stopped++
		case "error":
			errorTasks++
		}

		totalExecutions += wrapper.status.RunCount
		totalErrors += wrapper.status.ErrorCount
		totalRunTime += wrapper.status.Duration
		wrapper.mutex.RUnlock()
	}

	var avgRunTime time.Duration
	if totalExecutions > 0 {
		avgRunTime = totalRunTime / time.Duration(totalExecutions)
	}

	var m runtime.MemStats
	runtime.ReadMemStats(&m)

	return &scheduler.SchedulerMetrics{
		TotalTasks:      len(s.tasks),
		RunningTasks:    running,
		StoppedTasks:    stopped,
		ErrorTasks:      errorTasks,
		TotalExecutions: totalExecutions,
		TotalErrors:     totalErrors,
		AverageRunTime:  avgRunTime,
		StartTime:       s.startTime,
		LastUpdateTime:  time.Now(),
		MemoryUsage:     int64(m.Alloc),
		GoroutineCount:  runtime.NumGoroutine(),
	}
}

// ReloadConfig 重新加载配置
func (s *Scheduler) ReloadConfig() error {
	// 实现配置重新加载逻辑
	s.logger.Info("Configuration reloaded")
	return nil
}

// 内部方法

func (s *Scheduler) runTask(wrapper *taskWrapper) {
	defer s.wg.Done()
	defer func() {
		if r := recover(); r != nil {
			s.logger.WithField("task", wrapper.task.Name()).WithField("panic", r).Error("Task panic")
			wrapper.status.Status = "error"
			wrapper.status.LastError = fmt.Sprintf("panic: %v", r)
			atomic.StoreInt32(&wrapper.running, 0)
		}
	}()

	for {
		select {
		case <-wrapper.ctx.Done():
			// 上下文取消，退出任务
			return
		case <-wrapper.ticker.C:
			if wrapper.status.Status != "running" {
				continue // 暂停状态，跳过执行
			}

			s.executeTask(wrapper)
		}
	}
}

func (s *Scheduler) executeTask(wrapper *taskWrapper) {
	name := wrapper.task.Name()
	startTime := time.Now()

	// 更新执行计数
	wrapper.mutex.Lock()
	wrapper.lastRunTime = startTime
	wrapper.status.LastRun = startTime
	wrapper.status.NextRun = startTime.Add(wrapper.task.Interval())
	wrapper.mutex.Unlock()

	// 执行任务
	err := s.executeWithRetry(wrapper.task, wrapper.ctx)

	duration := time.Since(startTime)

	// 更新状态
	wrapper.mutex.Lock()
	wrapper.status.Duration = duration
	wrapper.status.RunCount++

	if err != nil {
		wrapper.status.ErrorCount++
		wrapper.status.LastError = err.Error()
		wrapper.status.Status = "error"

		// 调用错误回调
		wrapper.task.OnError(wrapper.ctx, err)

		s.logger.WithField("task", name).WithError(err).Error("Task execution failed")
	} else {
		wrapper.status.Status = "running"
		wrapper.status.LastError = ""
	}
	wrapper.mutex.Unlock()

	// 发送状态到指标通道
	select {
	case s.metricsChan <- wrapper.status:
	default:
		// 通道满了，丢弃
	}
}

func (s *Scheduler) executeWithRetry(task scheduler.Task, ctx context.Context) error {
	policy := task.RetryPolicy()
	var lastErr error

	for attempt := 0; attempt <= policy.MaxRetries; attempt++ {
		if attempt > 0 {
			// 计算退避时间
			retryDelay := time.Duration(float64(policy.RetryInterval) *
				pow(policy.BackoffFactor, float64(attempt-1)))
			if retryDelay > policy.MaxInterval {
				retryDelay = policy.MaxInterval
			}

			select {
			case <-time.After(retryDelay):
			case <-ctx.Done():
				return ctx.Err()
			}
		}

		err := task.Execute(ctx)
		if err == nil {
			return nil
		}

		lastErr = err
		s.logger.WithField("task", task.Name()).
			WithField("attempt", attempt+1).
			WithField("max_retries", policy.MaxRetries).
			WithError(err).Warn("Task execution attempt failed")
	}

	return lastErr
}

func (s *Scheduler) stopTaskWrapper(wrapper *taskWrapper) {
	if wrapper.cancel != nil {
		wrapper.cancel()
	}
	if wrapper.ticker != nil {
		wrapper.ticker.Stop()
	}

	atomic.StoreInt32(&wrapper.running, 0)
	wrapper.mutex.Lock()
	wrapper.status.Status = "stopped"
	wrapper.mutex.Unlock()

	// 执行停止回调
	if err := wrapper.task.OnStop(); err != nil {
		s.logger.WithField("task", wrapper.task.Name()).WithError(err).Error("Task stop callback failed")
	}
}

func (s *Scheduler) metricsCollector() {
	ticker := time.NewTicker(s.config.MetricsInterval)
	defer ticker.Stop()

	for {
		select {
		case <-s.ctx.Done():
			return
		case status := <-s.metricsChan:
			// 处理任务状态更新
			s.logger.WithField("task", status.Name).
				WithField("status", status.Status).
				WithField("run_count", status.RunCount).
				WithField("error_count", status.ErrorCount).
				Debug("Task metrics updated")
		case <-ticker.C:
			// 定期更新整体指标
			metrics := s.GetMetrics()
			s.logger.WithField("total_tasks", metrics.TotalTasks).
				WithField("running_tasks", metrics.RunningTasks).
				WithField("total_executions", metrics.TotalExecutions).
				WithField("total_errors", metrics.TotalErrors).
				Debug("Scheduler metrics updated")
		}
	}
}

// pow 计算 x 的 n 次方
func pow(x, n float64) float64 {
	result := 1.0
	for i := 0; i < int(n); i++ {
		result *= x
	}
	return result
}