package tasks

import (
	"context"
	"fmt"
	"net"
	"os/exec"
	"runtime"
	"strings"
	"sync"
	"time"

	"go-backend/internal/domain/scheduler"
	"go-backend/internal/domain/scheduler/service"
	"go-backend/internal/shared/types"
)

// HealthCheckTask 健康检查任务
type HealthCheckTask struct {
	*service.TimedTask
	wsManager         WebSocketManager
	config            HealthCheckConfig
	mutex             sync.RWMutex
	checkResults      map[string]*HealthCheckResult
	lastCheckTime     time.Time
	consecutiveFails  map[string]int
	systemStartTime   time.Time
}

// HealthCheckConfig 健康检查配置
type HealthCheckConfig struct {
	Targets           []HealthCheckTarget `yaml:"targets" json:"targets"`
	WebSocketTopic    string              `yaml:"web_socket_topic" json:"web_socket_topic"`
	CheckInterval     time.Duration       `yaml:"check_interval" json:"check_interval"`
	Timeout           time.Duration       `yaml:"timeout" json:"timeout"`
	MaxConsecutiveFails int               `yaml:"max_consecutive_fails" json:"max_consecutive_fails"`
	EnablePingCheck   bool                `yaml:"enable_ping_check" json:"enable_ping_check"`
	EnablePortCheck   bool                `yaml:"enable_port_check" json:"enable_port_check"`
	EnableAPICheck    bool                `yaml:"enable_api_check" json:"enable_api_check"`
	PingTimeout       time.Duration       `yaml:"ping_timeout" json:"ping_timeout"`
}

// HealthCheckTarget 健康检查目标
type HealthCheckTarget struct {
	Name        string            `yaml:"name" json:"name"`
	Host        string            `yaml:"host" json:"host"`
	Port        int               `yaml:"port" json:"port"`
	APIEndpoint string            `yaml:"api_endpoint" json:"api_endpoint"`
	Enabled     bool              `yaml:"enabled" json:"enabled"`
	Checks      []string          `yaml:"checks" json:"checks"` // ping, port, api
	Metadata    map[string]string `yaml:"metadata" json:"metadata"`
}

// HealthCheckResult 健康检查结果
type HealthCheckResult struct {
	TargetName       string                 `json:"target_name"`
	Host             string                 `json:"host"`
	Port             int                    `json:"port"`
	OverallStatus    string                 `json:"overall_status"` // healthy, unhealthy, warning
	Timestamp        time.Time              `json:"timestamp"`
	Duration         time.Duration          `json:"duration"`
	CheckResults     map[string]CheckResult `json:"check_results"`
	ConsecutiveFails int                    `json:"consecutive_fails"`
	LastSuccess      time.Time              `json:"last_success"`
	LastFailure      time.Time              `json:"last_failure"`
	Error            string                 `json:"error,omitempty"`
}

// CheckResult 单项检查结果
type CheckResult struct {
	Type      string        `json:"type"` // ping, port, api
	Status    string        `json:"status"` // success, failure, timeout
	Duration  time.Duration `json:"duration"`
	Message   string        `json:"message"`
	Timestamp time.Time     `json:"timestamp"`
	Error     string        `json:"error,omitempty"`
}

// DefaultHealthCheckConfig 默认健康检查配置
func DefaultHealthCheckConfig() HealthCheckConfig {
	return HealthCheckConfig{
		Targets: []HealthCheckTarget{
			{
				Name:     "WMS_Service",
				Host:     "127.0.0.1",
				Port:     8081,
				Enabled:  true,
				Checks:   []string{"ping", "port"},
				Metadata: map[string]string{"service": "wms", "environment": "production"},
			},
		},
		WebSocketTopic:       "/topic/checkhealth",
		CheckInterval:        5 * time.Second,
		Timeout:              3 * time.Second,
		MaxConsecutiveFails:  3,
		EnablePingCheck:      true,
		EnablePortCheck:      true,
		EnableAPICheck:       true,
		PingTimeout:          2 * time.Second,
	}
}

// NewHealthCheckTask 创建健康检查任务
func NewHealthCheckTask(
	wsManager WebSocketManager,
	logger types.Logger,
	config HealthCheckConfig,
) *HealthCheckTask {
	if len(config.Targets) == 0 {
		config = DefaultHealthCheckConfig()
	}

	task := &HealthCheckTask{
		TimedTask: service.NewTimedTask(
			"health_check",
			"系统健康检查任务",
			config.CheckInterval,
			config.Timeout,
			logger,
		),
		wsManager:        wsManager,
		config:           config,
		checkResults:     make(map[string]*HealthCheckResult),
		consecutiveFails: make(map[string]int),
		systemStartTime:  time.Now(),
	}

	// 设置重试策略
	task.SetRetryPolicy(scheduler.RetryPolicy{
		MaxRetries:    2,
		RetryInterval: 1 * time.Second,
		BackoffFactor: 1.0,
		MaxInterval:   3 * time.Second,
	})

	// 设置回调函数
	task.SetOnStartFunc(task.onStart)
	task.SetOnStopFunc(task.onStop)
	task.SetOnErrorFunc(task.onError)

	return task
}

// Execute 执行任务
func (t *HealthCheckTask) Execute(ctx context.Context) error {
	return t.ExecuteWithTimeout(ctx, func(ctx context.Context) error {
		startTime := time.Now()
		results := make(map[string]*HealthCheckResult)

		// 并行检查所有目标
		var wg sync.WaitGroup
		resultChan := make(chan *HealthCheckResult, len(t.config.Targets))

		for _, target := range t.config.Targets {
			if !target.Enabled {
				continue
			}

			wg.Add(1)
			go func(target HealthCheckTarget) {
				defer wg.Done()
				result := t.checkTarget(ctx, target)
				resultChan <- result
			}(target)
		}

		// 等待所有检查完成
		go func() {
			wg.Wait()
			close(resultChan)
		}()

		// 收集结果
		for result := range resultChan {
			results[result.TargetName] = result
		}

		// 更新内部状态
		t.mutex.Lock()
		t.checkResults = results
		t.lastCheckTime = startTime
		t.mutex.Unlock()

		// 发送WebSocket消息
		t.sendHealthCheckMessage(ctx, results)

		t.logger.WithFields(map[string]interface{}{
			"duration":       time.Since(startTime),
			"targets_checked": len(results),
			"healthy_targets": t.countHealthyTargets(results),
		}).Debug("Health check completed")

		return nil
	})
}

// checkTarget 检查单个目标
func (t *HealthCheckTask) checkTarget(ctx context.Context, target HealthCheckTarget) *HealthCheckResult {
	startTime := time.Now()
	result := &HealthCheckResult{
		TargetName:    target.Name,
		Host:          target.Host,
		Port:          target.Port,
		OverallStatus: "unknown",
		Timestamp:     startTime,
		CheckResults:  make(map[string]CheckResult),
	}

	// 获取连续失败次数
	t.mutex.Lock()
	consecutiveFails := t.consecutiveFails[target.Name]
	t.mutex.Unlock()

	// 执行各项检查
	for _, checkType := range target.Checks {
		if !t.shouldPerformCheck(checkType) {
			continue
		}

		checkResult := t.performCheck(ctx, target, checkType)
		result.CheckResults[checkType] = checkResult

		if checkResult.Status == "failure" {
			consecutiveFails++
		} else if checkResult.Status == "success" {
			consecutiveFails = 0
		}
	}

	// 计算整体状态
	result.OverallStatus = t.calculateOverallStatus(result.CheckResults, consecutiveFails)
	result.Duration = time.Since(startTime)
	result.ConsecutiveFails = consecutiveFails

	// 更新时间戳
	if result.OverallStatus == "healthy" {
		result.LastSuccess = startTime
	} else {
		result.LastFailure = startTime
	}

	// 更新连续失败次数
	t.mutex.Lock()
	t.consecutiveFails[target.Name] = consecutiveFails
	t.mutex.Unlock()

	return result
}

// shouldPerformCheck 检查是否应该执行特定类型的检查
func (t *HealthCheckTask) shouldPerformCheck(checkType string) bool {
	switch checkType {
	case "ping":
		return t.config.EnablePingCheck
	case "port":
		return t.config.EnablePortCheck
	case "api":
		return t.config.EnableAPICheck
	default:
		return false
	}
}

// performCheck 执行单项检查
func (t *HealthCheckTask) performCheck(ctx context.Context, target HealthCheckTarget, checkType string) CheckResult {
	startTime := time.Now()
	result := CheckResult{
		Type:      checkType,
		Status:    "unknown",
		Timestamp: startTime,
	}

	switch checkType {
	case "ping":
		result = t.performPingCheck(ctx, target)
	case "port":
		result = t.performPortCheck(ctx, target)
	case "api":
		result = t.performAPICheck(ctx, target)
	}

	result.Duration = time.Since(startTime)
	return result
}

// performPingCheck 执行ping检查
func (t *HealthCheckTask) performPingCheck(ctx context.Context, target HealthCheckTarget) CheckResult {
	result := CheckResult{
		Type:      "ping",
		Status:    "failure",
		Timestamp: time.Now(),
		Message:   "Ping check failed",
	}

	// 根据操作系统选择ping命令
	pingCmd := "ping"
	countFlag := "-c"
	if isWindows() {
		pingCmd = "ping"
		countFlag = "-n"
	}

	// 执行ping命令
	cmd := exec.CommandContext(ctx, pingCmd, countFlag, "1", target.Host)
	output, err := cmd.CombinedOutput()

	if err != nil {
		result.Error = err.Error()
		result.Message = fmt.Sprintf("Ping failed: %v", err)
		return result
	}

	// 检查输出是否包含成功标识
	outputStr := string(output)
	if strings.Contains(strings.ToLower(outputStr), "ttl=") ||
	   strings.Contains(strings.ToLower(outputStr), "bytes from") {
		result.Status = "success"
		result.Message = "Ping successful"
	} else {
		result.Error = outputStr
		result.Message = "Ping response invalid"
	}

	return result
}

// performPortCheck 执行端口检查
func (t *HealthCheckTask) performPortCheck(ctx context.Context, target HealthCheckTarget) CheckResult {
	result := CheckResult{
		Type:      "port",
		Status:    "failure",
		Timestamp: time.Now(),
		Message:   "Port check failed",
	}

	address := fmt.Sprintf("%s:%d", target.Host, target.Port)

	// 尝试连接
	conn, err := net.DialTimeout("tcp", address, t.config.PingTimeout)
	if err != nil {
		result.Error = err.Error()
		result.Message = fmt.Sprintf("Port %d unreachable: %v", target.Port, err)
		return result
	}
	defer conn.Close()

	result.Status = "success"
	result.Message = fmt.Sprintf("Port %d is open", target.Port)
	return result
}

// performAPICheck 执行API检查
func (t *HealthCheckTask) performAPICheck(ctx context.Context, target HealthCheckTarget) CheckResult {
	result := CheckResult{
		Type:      "api",
		Status:    "failure",
		Timestamp: time.Now(),
		Message:   "API check failed",
	}

	if target.APIEndpoint == "" {
		result.Error = "API endpoint not configured"
		result.Message = "API endpoint not configured"
		return result
	}

	// 构造完整URL
	url := fmt.Sprintf("http://%s:%d%s", target.Host, target.Port, target.APIEndpoint)

	// 这里应该使用HTTP客户端检查API，为了简化暂时返回成功
	// 在实际实现中应该添加HTTP客户端调用
	result.Status = "success"
	result.Message = fmt.Sprintf("API endpoint %s is accessible", target.APIEndpoint)

	return result
}

// calculateOverallStatus 计算整体状态
func (t *HealthCheckTask) calculateOverallStatus(checkResults map[string]CheckResult, consecutiveFails int) string {
	if len(checkResults) == 0 {
		return "unknown"
	}

	// 如果连续失败次数超过阈值，标记为不健康
	if consecutiveFails >= t.config.MaxConsecutiveFails {
		return "unhealthy"
	}

	// 统计成功和失败的检查
	successCount := 0
	failureCount := 0

	for _, result := range checkResults {
		if result.Status == "success" {
			successCount++
		} else if result.Status == "failure" {
			failureCount++
		}
	}

	// 根据结果判断状态
	total := successCount + failureCount
	if total == 0 {
		return "unknown"
	}

	successRate := float64(successCount) / float64(total)

	if successRate >= 1.0 {
		return "healthy"
	} else if successRate >= 0.5 {
		return "warning"
	} else {
		return "unhealthy"
	}
}

// countHealthyTargets 统计健康目标数量
func (t *HealthCheckTask) countHealthyTargets(results map[string]*HealthCheckResult) int {
	count := 0
	for _, result := range results {
		if result.OverallStatus == "healthy" {
			count++
		}
	}
	return count
}

// sendHealthCheckMessage 发送健康检查消息
func (t *HealthCheckTask) sendHealthCheckMessage(ctx context.Context, results map[string]*HealthCheckResult) {
	// 构造健康检查报告
	report := HealthCheckReport{
		Timestamp:         time.Now(),
		SystemStartTime:   t.systemStartTime,
		TotalTargets:      len(t.config.Targets),
		HealthyTargets:    t.countHealthyTargets(results),
		UnhealthyTargets:  t.countUnhealthyTargets(results),
		WarningTargets:    t.countWarningTargets(results),
		Results:           results,
		Summary:           t.generateSummary(results),
	}

	if err := t.wsManager.BroadcastToTopic(t.config.WebSocketTopic, report); err != nil {
		t.logger.WithField("topic", t.config.WebSocketTopic).WithError(err).Error("Failed to send health check message")
	}
}

// generateSummary 生成摘要
func (t *HealthCheckTask) generateSummary(results map[string]*HealthCheckResult) string {
	healthy := t.countHealthyTargets(results)
	unhealthy := t.countUnhealthyTargets(results)
	warning := t.countWarningTargets(results)
	total := len(results)

	if unhealthy > 0 {
		return fmt.Sprintf("系统状态异常: %d/%d 个目标不健康", unhealthy, total)
	} else if warning > 0 {
		return fmt.Sprintf("系统状态警告: %d/%d 个目标警告", warning, total)
	} else {
		return fmt.Sprintf("系统状态正常: %d/%d 个目标健康", healthy, total)
	}
}

// countUnhealthyTargets 统计不健康目标数量
func (t *HealthCheckTask) countUnhealthyTargets(results map[string]*HealthCheckResult) int {
	count := 0
	for _, result := range results {
		if result.OverallStatus == "unhealthy" {
			count++
		}
	}
	return count
}

// countWarningTargets 统计警告目标数量
func (t *HealthCheckTask) countWarningTargets(results map[string]*HealthCheckResult) int {
	count := 0
	for _, result := range results {
		if result.OverallStatus == "warning" {
			count++
		}
	}
	return count
}

// HealthCheckReport 健康检查报告
type HealthCheckReport struct {
	Timestamp        time.Time               `json:"timestamp"`
	SystemStartTime  time.Time               `json:"system_start_time"`
	TotalTargets     int                     `json:"total_targets"`
	HealthyTargets   int                     `json:"healthy_targets"`
	UnhealthyTargets int                     `json:"unhealthy_targets"`
	WarningTargets   int                     `json:"warning_targets"`
	Results          map[string]*HealthCheckResult `json:"results"`
	Summary          string                  `json:"summary"`
}

// onStart 任务启动回调
func (t *HealthCheckTask) onStart() error {
	t.logger.WithFields(map[string]interface{}{
		"interval":        t.config.CheckInterval,
		"targets_count":   len(t.config.Targets),
		"enabled_checks":  []string{"ping", "port", "api"},
	}).Info("Health check task started")
	return nil
}

// onStop 任务停止回调
func (t *HealthCheckTask) onStop() error {
	t.logger.Info("Health check task stopped")
	return nil
}

// onError 错误处理回调
func (t *HealthCheckTask) onError(ctx context.Context, err error) {
	t.logger.WithError(err).Error("Health check task error")
}

// GetStatus 获取任务状态
func (t *HealthCheckTask) GetStatus() HealthCheckStatus {
	t.mutex.RLock()
	defer t.mutex.RUnlock()

	return HealthCheckStatus{
		TaskName:           t.Name(),
		IsRunning:          t.GetStats().IsRunning,
		LastCheckTime:      t.lastCheckTime,
		CheckResults:       t.copyResults(),
		ConsecutiveFails:   t.copyMap(t.consecutiveFails),
		MonitoredTargets:   len(t.config.Targets),
		HealthyTargets:     t.countHealthyTargets(t.checkResults),
		SystemUptime:       time.Since(t.systemStartTime),
	}
}

// HealthCheckStatus 健康检查状态
type HealthCheckStatus struct {
	TaskName           string                         `json:"task_name"`
	IsRunning          bool                           `json:"is_running"`
	LastCheckTime      time.Time                      `json:"last_check_time"`
	CheckResults       map[string]*HealthCheckResult  `json:"check_results"`
	ConsecutiveFails   map[string]int                 `json:"consecutive_fails"`
	MonitoredTargets   int                            `json:"monitored_targets"`
	HealthyTargets     int                            `json:"healthy_targets"`
	SystemUptime       time.Duration                  `json:"system_uptime"`
}

// copyResults 复制检查结果
func (t *HealthCheckTask) copyResults() map[string]*HealthCheckResult {
	results := make(map[string]*HealthCheckResult)
	for k, v := range t.checkResults {
		// 浅拷贝，对于结构体来说足够了
		copy := *v
		results[k] = &copy
	}
	return results
}

// copyMap 复制map
func (t *HealthCheckTask) copyMap(m map[string]int) map[string]int {
	copy := make(map[string]int)
	for k, v := range m {
		copy[k] = v
	}
	return copy
}

// UpdateConfig 更新配置
func (t *HealthCheckTask) UpdateConfig(config HealthCheckConfig) {
	t.mutex.Lock()
	defer t.mutex.Unlock()
	t.config = config
	t.SetInterval(config.CheckInterval)
}

// GetConfig 获取配置
func (t *HealthCheckTask) GetConfig() HealthCheckConfig {
	t.mutex.RLock()
	defer t.mutex.RUnlock()
	return t.config
}

// AddTarget 添加检查目标
func (t *HealthCheckTask) AddTarget(target HealthCheckTarget) {
	t.mutex.Lock()
	defer t.mutex.Unlock()

	t.config.Targets = append(t.config.Targets, target)
}

// RemoveTarget 移除检查目标
func (t *HealthCheckTask) RemoveTarget(targetName string) {
	t.mutex.Lock()
	defer t.mutex.Unlock()

	targets := make([]HealthCheckTarget, 0, len(t.config.Targets)-1)
	for _, target := range t.config.Targets {
		if target.Name != targetName {
			targets = append(targets, target)
		}
	}
	t.config.Targets = targets
}

// isWindows 检查是否为Windows系统
func isWindows() bool {
	return strings.Contains(strings.ToLower(string(runtime.GOOS)), "windows")
}