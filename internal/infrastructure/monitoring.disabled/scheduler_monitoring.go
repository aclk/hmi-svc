package monitoring

import (
	"context"
	"fmt"
	"net/http"
	_ "net/http/pprof" // pprof性能分析
	"sync"
	"time"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	"go-backend/internal/domain/scheduler"
	"go-backend/internal/shared/types"
)

// SchedulerMonitoring 调度器监控
type SchedulerMonitoring struct {
	taskManager    scheduler.TaskManager
	logger         types.Logger
	config         MonitoringConfig
	metrics        *SchedulerMetrics
	healthChecker  *HealthChecker
	alertManager   *AlertManager
	server         *http.Server
	mutex          sync.RWMutex
}

// MonitoringConfig 监控配置
type MonitoringConfig struct {
	Enabled         bool          `yaml:"enabled" json:"enabled"`
	Port            int           `yaml:"port" json:"port"`
	Path            string        `yaml:"path" json:"path"`
	MetricsInterval time.Duration `yaml:"metrics_interval" json:"metrics_interval"`
	EnablePprof     bool          `yaml:"enable_pprof" json:"enable_pprof"`
	EnableHealth    bool          `yaml:"enable_health" json:"enable_health"`
	EnableAlerts    bool          `yaml:"enable_alerts" json:"enable_alerts"`
}

// SchedulerMetrics 调度器指标
type SchedulerMetrics struct {
	// 任务执行指标
	TaskExecutionTotal    *prometheus.CounterVec
	TaskExecutionDuration *prometheus.HistogramVec
	TaskExecutionErrors   *prometheus.CounterVec
	TaskLastExecution    *prometheus.GaugeVec
	TaskSuccessRate      *prometheus.GaugeVec

	// 系统指标
	SystemMemoryUsage    prometheus.Gauge
	SystemGoroutineCount prometheus.Gauge
	SystemUptime         prometheus.Gauge

	// 调度器指标
	SchedulerRunningTasks prometheus.Gauge
	SchedulerTotalTasks   prometheus.Gauge
	SchedulerUptime      prometheus.Gauge

	registry *prometheus.Registry
}

// HealthChecker 健康检查器
type HealthChecker struct {
	taskManager scheduler.TaskManager
	logger      types.Logger
	checks      map[string]HealthCheck
	mutex       sync.RWMutex
}

// HealthCheck 健康检查
type HealthCheck interface {
	Name() string
	Check(ctx context.Context) error
}

// AlertManager 告警管理器
type AlertManager struct {
	config     AlertConfig
	logger     types.Logger
	alerts     map[string]*Alert
	mutex      sync.RWMutex
	dispatchers []AlertDispatcher
}

// AlertConfig 告警配置
type AlertConfig struct {
	Enabled      bool          `yaml:"enabled" json:"enabled"`
	Thresholds   map[string]AlertThreshold `yaml:"thresholds" json:"thresholds"`
	Cooldown     time.Duration `yaml:"cooldown" json:"cooldown"`
	MaxAlerts    int           `yaml:"max_alerts" json:"max_alerts"`
}

// AlertThreshold 告警阈值
type AlertThreshold struct {
	Metric       string  `yaml:"metric" json:"metric"`
	Operator     string  `yaml:"operator" json:"operator"` // >, <, >=, <=, ==
	WarningLevel float64 `yaml:"warning_level" json:"warning_level"`
	CriticalLevel float64 `yaml:"critical_level" json:"critical_level"`
	Duration     time.Duration `yaml:"duration" json:"duration"`
	Enabled      bool    `yaml:"enabled" json:"enabled"`
}

// Alert 告警
type Alert struct {
	ID          string                 `json:"id"`
	Name        string                 `json:"name"`
	Level       string                 `json:"level"` // warning, critical
	Message     string                 `json:"message"`
	Value       float64                `json:"value"`
	Threshold   float64                `json:"threshold"`
	Timestamp   time.Time              `json:"timestamp"`
	Labels      map[string]string      `json:"labels"`
	Annotations map[string]interface{} `json:"annotations"`
	Resolved    bool                   `json:"resolved"`
	ResolvedAt  *time.Time             `json:"resolved_at,omitempty"`
}

// AlertDispatcher 告警分发器
type AlertDispatcher interface {
	Send(ctx context.Context, alert *Alert) error
}

// DefaultMonitoringConfig 默认监控配置
func DefaultMonitoringConfig() MonitoringConfig {
	return MonitoringConfig{
		Enabled:         true,
		Port:            9090,
		Path:            "/metrics",
		MetricsInterval: 30 * time.Second,
		EnablePprof:     true,
		EnableHealth:    true,
		EnableAlerts:    false,
	}
}

// NewSchedulerMonitoring 创建调度器监控
func NewSchedulerMonitoring(
	taskManager scheduler.TaskManager,
	logger types.Logger,
	config MonitoringConfig,
) *SchedulerMonitoring {
	monitoring := &SchedulerMonitoring{
		taskManager: taskManager,
		logger:      logger,
		config:      config,
		metrics:     NewSchedulerMetrics(),
	}

	if config.EnableHealth {
		monitoring.healthChecker = NewHealthChecker(taskManager, logger)
	}

	if config.EnableAlerts {
		monitoring.alertManager = NewAlertManager(AlertConfig{}, logger)
	}

	return monitoring
}

// NewSchedulerMetrics 创建调度器指标
func NewSchedulerMetrics() *SchedulerMetrics {
	metrics := &SchedulerMetrics{
		registry: prometheus.NewRegistry(),
	}

	// 任务执行指标
	metrics.TaskExecutionTotal = prometheus.NewCounterVec(
		prometheus.CounterOpts{
			Name: "scheduler_task_executions_total",
			Help: "Total number of task executions",
		},
		[]string{"task_name", "status"},
	)

	metrics.TaskExecutionDuration = prometheus.NewHistogramVec(
		prometheus.HistogramOpts{
			Name:    "scheduler_task_execution_duration_seconds",
			Help:    "Task execution duration in seconds",
			Buckets: prometheus.DefBuckets,
		},
		[]string{"task_name"},
	)

	metrics.TaskExecutionErrors = prometheus.NewCounterVec(
		prometheus.CounterOpts{
			Name: "scheduler_task_execution_errors_total",
			Help: "Total number of task execution errors",
		},
		[]string{"task_name", "error_type"},
	)

	metrics.TaskLastExecution = prometheus.NewGaugeVec(
		prometheus.GaugeOpts{
			Name: "scheduler_task_last_execution_timestamp",
			Help: "Timestamp of the last task execution",
		},
		[]string{"task_name"},
	)

	metrics.TaskSuccessRate = prometheus.NewGaugeVec(
		prometheus.GaugeOpts{
			Name: "scheduler_task_success_rate",
			Help: "Task success rate (percentage)",
		},
		[]string{"task_name"},
	)

	// 系统指标
	metrics.SystemMemoryUsage = prometheus.NewGauge(
		prometheus.GaugeOpts{
			Name: "scheduler_system_memory_usage_bytes",
			Help: "System memory usage in bytes",
		},
	)

	metrics.SystemGoroutineCount = prometheus.NewGauge(
		prometheus.GaugeOpts{
			Name: "scheduler_system_goroutines",
			Help: "Number of goroutines",
		},
	)

	metrics.SystemUptime = prometheus.NewGauge(
		prometheus.GaugeOpts{
			Name: "scheduler_system_uptime_seconds",
			Help: "System uptime in seconds",
		},
	)

	// 调度器指标
	metrics.SchedulerRunningTasks = prometheus.NewGauge(
		prometheus.GaugeOpts{
			Name: "scheduler_running_tasks",
			Help: "Number of running tasks",
		},
	)

	metrics.SchedulerTotalTasks = prometheus.NewGauge(
		prometheus.GaugeOpts{
			Name: "scheduler_total_tasks",
			Help: "Total number of tasks",
		},
	)

	metrics.SchedulerUptime = prometheus.NewGauge(
		prometheus.GaugeOpts{
			Name: "scheduler_uptime_seconds",
			Help: "Scheduler uptime in seconds",
		},
	)

	// 注册指标
	metrics.registry.MustRegister(
		metrics.TaskExecutionTotal,
		metrics.TaskExecutionDuration,
		metrics.TaskExecutionErrors,
		metrics.TaskLastExecution,
		metrics.TaskSuccessRate,
		metrics.SystemMemoryUsage,
		metrics.SystemGoroutineCount,
		metrics.SystemUptime,
		metrics.SchedulerRunningTasks,
		metrics.SchedulerTotalTasks,
		metrics.SchedulerUptime,
	)

	return metrics
}

// Start 启动监控
func (sm *SchedulerMonitoring) Start(ctx context.Context) error {
	if !sm.config.Enabled {
		sm.logger.Info("Monitoring is disabled")
		return nil
	}

	sm.logger.WithFields(map[string]interface{}{
		"port":  sm.config.Port,
		"path":  sm.config.Path,
		"pprof": sm.config.EnablePprof,
	}).Info("Starting scheduler monitoring")

	// 启动指标收集
	go sm.collectMetrics(ctx)

	// 启动HTTP服务器
	if err := sm.startHTTPServer(); err != nil {
		return fmt.Errorf("failed to start HTTP server: %w", err)
	}

	// 启动健康检查
	if sm.healthChecker != nil {
		go sm.healthChecker.Start(ctx)
	}

	// 启动告警管理
	if sm.alertManager != nil {
		go sm.alertManager.Start(ctx)
	}

	sm.logger.Info("Scheduler monitoring started successfully")
	return nil
}

// Stop 停止监控
func (sm *SchedulerMonitoring) Stop(ctx context.Context) error {
	if !sm.config.Enabled {
		return nil
	}

	sm.logger.Info("Stopping scheduler monitoring")

	// 停止HTTP服务器
	if sm.server != nil {
		shutdownCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
		defer cancel()

		if err := sm.server.Shutdown(shutdownCtx); err != nil {
			sm.logger.Error("Failed to shutdown HTTP server", "error", err)
		}
	}

	sm.logger.Info("Scheduler monitoring stopped")
	return nil
}

// collectMetrics 收集指标
func (sm *SchedulerMonitoring) collectMetrics(ctx context.Context) {
	ticker := time.NewTicker(sm.config.MetricsInterval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			sm.updateMetrics()
		}
	}
}

// updateMetrics 更新指标
func (sm *SchedulerMonitoring) updateMetrics() {
	// 获取任务状态
	taskStatuses := sm.taskManager.ListTasks()
	metrics := sm.taskManager.GetMetrics()

	// 更新任务指标
	for _, status := range taskStatuses {
		taskName := status.Name

		// 更新最后执行时间
		if !status.LastRun.IsZero() {
			sm.metrics.TaskLastExecution.WithLabelValues(taskName).Set(float64(status.LastRun.Unix()))
		}

		// 计算成功率
		if status.RunCount > 0 {
			successRate := float64(status.RunCount-status.ErrorCount) / float64(status.RunCount) * 100
			sm.metrics.TaskSuccessRate.WithLabelValues(taskName).Set(successRate)
		}

		// 记录执行次数和错误次数
		sm.metrics.TaskExecutionTotal.WithLabelValues(taskName, "success").Add(float64(status.RunCount - status.ErrorCount))
		sm.metrics.TaskExecutionTotal.WithLabelValues(taskName, "error").Add(float64(status.ErrorCount))
	}

	// 更新系统指标
	sm.metrics.SystemMemoryUsage.Set(float64(metrics.MemoryUsage))
	sm.metrics.SystemGoroutineCount.Set(float64(metrics.GoroutineCount))
	sm.metrics.SystemUptime.Set(time.Since(metrics.StartTime).Seconds())

	// 更新调度器指标
	sm.metrics.SchedulerRunningTasks.Set(float64(metrics.RunningTasks))
	sm.metrics.SchedulerTotalTasks.Set(float64(metrics.TotalTasks))
	sm.metrics.SchedulerUptime.Set(time.Since(metrics.StartTime).Seconds())
}

// startHTTPServer 启动HTTP服务器
func (sm *SchedulerMonitoring) startHTTPServer() error {
	mux := http.NewServeMux()

	// 注册指标端点
	mux.Handle(sm.config.Path, promhttp.HandlerFor(sm.metrics.registry, promhttp.HandlerOpts{}))

	// 注册健康检查端点
	if sm.config.EnableHealth && sm.healthChecker != nil {
		mux.HandleFunc("/health", sm.healthChecker.ServeHTTP)
		mux.HandleFunc("/health/", sm.healthChecker.ServeHTTP)
	}

	// 注册pprof端点
	if sm.config.EnablePprof {
		mux.HandleFunc("/debug/pprof/", http.DefaultServeMux.ServeHTTP)
	}

	// 注册状态端点
	mux.HandleFunc("/status", sm.serveStatus)

	sm.server = &http.Server{
		Addr:    fmt.Sprintf(":%d", sm.config.Port),
		Handler: mux,
	}

	go func() {
		if err := sm.server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			sm.logger.Error("HTTP server error", "error", err)
		}
	}()

	return nil
}

// serveStatus 提供状态信息
func (sm *SchedulerMonitoring) serveStatus(w http.ResponseWriter, r *http.Request) {
	status := sm.taskManager.GetDetailedStatus()

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)

	// 这里应该序列化状态并写入响应
	// 简化实现
	fmt.Fprintf(w, `{"status": "ok", "uptime": "%s"}`,
		time.Since(status.StartTime).String())
}

// RecordTaskExecution 记录任务执行
func (sm *SchedulerMonitoring) RecordTaskExecution(taskName string, duration time.Duration, err error) {
	if !sm.config.Enabled {
		return
	}

	// 记录执行持续时间
	sm.metrics.TaskExecutionDuration.WithLabelValues(taskName).Observe(duration.Seconds())

	// 记录执行次数
	if err != nil {
		sm.metrics.TaskExecutionTotal.WithLabelValues(taskName, "error").Inc()
		sm.metrics.TaskExecutionErrors.WithLabelValues(taskName, "execution_error").Inc()
	} else {
		sm.metrics.TaskExecutionTotal.WithLabelValues(taskName, "success").Inc()
	}

	// 更新最后执行时间
	sm.metrics.TaskLastExecution.WithLabelValues(taskName).Set(float64(time.Now().Unix()))

	// 检查告警
	if sm.alertManager != nil {
		sm.alertManager.CheckAlerts(taskName, duration.Seconds(), err)
	}
}

// NewHealthChecker 创建健康检查器
func NewHealthChecker(taskManager scheduler.TaskManager, logger types.Logger) *HealthChecker {
	return &HealthChecker{
		taskManager: taskManager,
		logger:      logger,
		checks:      make(map[string]HealthCheck),
	}
}

// Start 启动健康检查
func (hc *HealthChecker) Start(ctx context.Context) {
	ticker := time.NewTicker(30 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			hc.performHealthChecks(ctx)
		}
	}
}

// performHealthChecks 执行健康检查
func (hc *HealthChecker) performHealthChecks(ctx context.Context) {
	hc.mutex.RLock()
	checks := make(map[string]HealthCheck)
	for name, check := range hc.checks {
		checks[name] = check
	}
	hc.mutex.RUnlock()

	for name, check := range checks {
		if err := check.Check(ctx); err != nil {
			hc.logger.WithFields(map[string]interface{}{
				"check": name,
				"error": err,
			}).Warn("Health check failed")
		}
	}
}

// RegisterCheck 注册健康检查
func (hc *HealthChecker) RegisterCheck(check HealthCheck) {
	hc.mutex.Lock()
	defer hc.mutex.Unlock()
	hc.checks[check.Name()] = check
}

// ServeHTTP 处理HTTP请求
func (hc *HealthChecker) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	// 检查调度器健康状态
	if err := hc.taskManager.Health(ctx); err != nil {
		w.WriteHeader(http.StatusServiceUnavailable)
		fmt.Fprintf(w, `{"status": "unhealthy", "error": "%s"}`, err.Error())
		return
	}

	w.WriteHeader(http.StatusOK)
	w.Write([]byte(`{"status": "healthy"}`))
}

// NewAlertManager 创建告警管理器
func NewAlertManager(config AlertConfig, logger types.Logger) *AlertManager {
	return &AlertManager{
		config:   config,
		logger:   logger,
		alerts:   make(map[string]*Alert),
	}
}

// Start 启动告警管理器
func (am *AlertManager) Start(ctx context.Context) {
	ticker := time.NewTicker(time.Minute)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			am.cleanupResolvedAlerts()
		}
	}
}

// CheckAlerts 检查告警
func (am *AlertManager) CheckAlerts(taskName string, value float64, err error) {
	// 这里应该根据配置检查告警阈值
	// 简化实现
	if err != nil {
		alert := &Alert{
			ID:        fmt.Sprintf("%s_error_%d", taskName, time.Now().Unix()),
			Name:      fmt.Sprintf("%s execution error", taskName),
			Level:     "warning",
			Message:   err.Error(),
			Timestamp: time.Now(),
			Labels: map[string]string{
				"task_name": taskName,
				"error":     "execution_error",
			},
		}

		am.mutex.Lock()
		am.alerts[alert.ID] = alert
		am.mutex.Unlock()

		am.sendAlert(ctx, alert)
	}
}

// sendAlert 发送告警
func (am *AlertManager) sendAlert(ctx context.Context, alert *Alert) {
	am.logger.WithFields(map[string]interface{}{
		"alert_id": alert.ID,
		"level":    alert.Level,
		"message":  alert.Message,
	}).Warn("Alert triggered")

	// 这里应该调用分发器发送告警
	for _, dispatcher := range am.dispatchers {
		if err := dispatcher.Send(ctx, alert); err != nil {
			am.logger.Error("Failed to send alert", "error", err)
		}
	}
}

// cleanupResolvedAlerts 清理已解决的告警
func (am *AlertManager) cleanupResolvedAlerts() {
	am.mutex.Lock()
	defer am.mutex.Unlock()

	now := time.Now()
	for id, alert := range am.alerts {
		if alert.Resolved && alert.ResolvedAt != nil &&
		   now.Sub(*alert.ResolvedAt) > time.Hour {
			delete(am.alerts, id)
		}
	}
}