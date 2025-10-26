package tasks

import (
	"bufio"
	"context"
	"fmt"
	"net"
	"sync"
	"time"

	"go-backend/internal/domain/scheduler"
	"go-backend/internal/domain/scheduler/service"
	"go-backend/internal/shared/types"
)

// LaserHeartbeatTask 激光设备心跳检测任务
type LaserHeartbeatTask struct {
	*service.TimedTask
	wsManager       WebSocketManager
	config          LaserHeartbeatConfig
	mutex           sync.RWMutex
	lastSuccessTime time.Time
	lastError       error
	connectionCount int
}

// LaserHeartbeatConfig 激光心跳任务配置
type LaserHeartbeatConfig struct {
	ServerIP               string        `yaml:"server_ip" json:"server_ip"`
	ServerPort             int           `yaml:"server_port" json:"server_port"`
	HeartbeatMessage       string        `yaml:"heartbeat_message" json:"heartbeat_message"`
	ExpectedResponse       string        `yaml:"expected_response" json:"expected_response"`
	WebSocketTopic         string        `yaml:"web_socket_topic" json:"web_socket_topic"`
	SuccessMessage         string        `yaml:"success_message" json:"success_message"`
	FailureMessage         string        `yaml:"failure_message" json:"failure_message"`
	ConnectionTimeout      time.Duration `yaml:"connection_timeout" json:"connection_timeout"`
	ReadTimeout            time.Duration `yaml:"read_timeout" json:"read_timeout"`
	WriteTimeout           time.Duration `yaml:"write_timeout" json:"write_timeout"`
	MaxConnections         int           `yaml:"max_connections" json:"max_connections"`
	EnableConnectionPooling bool         `yaml:"enable_connection_pooling" json:"enable_connection_pooling"`
}

// DefaultLaserHeartbeatConfig 默认激光心跳配置
func DefaultLaserHeartbeatConfig() LaserHeartbeatConfig {
	return LaserHeartbeatConfig{
		ServerIP:               "10.11.1.161",
		ServerPort:             2020,
		HeartbeatMessage:       "LASER_HEART",
		ExpectedResponse:       "LASER_HEART_OK NO_ERR",
		WebSocketTopic:         "/topic/laserHeartBeat",
		SuccessMessage:         "激光心跳检测成功",
		FailureMessage:         "激光心跳检测失败",
		ConnectionTimeout:      10 * time.Second,
		ReadTimeout:            5 * time.Second,
		WriteTimeout:           5 * time.Second,
		MaxConnections:         1,
		EnableConnectionPooling: false, // 每次新建连接更可靠
	}
}

// LaserHeartbeatResult 激光心跳检测结果
type LaserHeartbeatResult struct {
	Success     bool          `json:"success"`
	Message     string        `json:"message"`
	Response    string        `json:"response,omitempty"`
	Duration    time.Duration `json:"duration"`
	Timestamp   time.Time     `json:"timestamp"`
	ServerInfo  string        `json:"server_info"`
	Error       string        `json:"error,omitempty"`
}

// NewLaserHeartbeatTask 创建激光心跳任务
func NewLaserHeartbeatTask(
	wsManager WebSocketManager,
	logger types.Logger,
	config LaserHeartbeatConfig,
) *LaserHeartbeatTask {
	if config.ServerIP == "" {
		config = DefaultLaserHeartbeatConfig()
	}

	task := &LaserHeartbeatTask{
		TimedTask: service.NewTimedTask(
			"laser_heartbeat",
			"激光设备心跳检测任务",
			60*time.Second,
			15*time.Second,
			logger,
		),
		wsManager: wsManager,
		config:    config,
	}

	// 设置重试策略
	task.SetRetryPolicy(scheduler.RetryPolicy{
		MaxRetries:    2,
		RetryInterval: 5 * time.Second,
		BackoffFactor: 1.0,
		MaxInterval:   10 * time.Second,
	})

	// 设置回调函数
	task.SetOnStartFunc(task.onStart)
	task.SetOnStopFunc(task.onStop)
	task.SetOnErrorFunc(task.onError)

	return task
}

// Execute 执行任务
func (t *LaserHeartbeatTask) Execute(ctx context.Context) error {
	return t.ExecuteWithTimeout(ctx, func(ctx context.Context) error {
		startTime := time.Now()
		serverAddr := fmt.Sprintf("%s:%d", t.config.ServerIP, t.config.ServerPort)

		// 执行心跳检测
		result, err := t.performHeartbeat(ctx, serverAddr)
		duration := time.Since(startTime)

		if err != nil {
			t.updateLastError(err)
			t.sendFailureMessage(ctx, err, duration)
			return fmt.Errorf("laser heartbeat failed: %w", err)
		}

		// 更新成功时间
		t.updateLastSuccessTime()
		t.clearLastError()

		// 发送成功消息
		t.sendSuccessMessage(ctx, result, duration)

		t.logger.WithFields(map[string]interface{}{
			"server":    serverAddr,
			"duration":  duration,
			"response":  result.Response,
		}).Info("Laser heartbeat completed successfully")

		return nil
	})
}

// performHeartbeat 执行心跳检测
func (t *LaserHeartbeatTask) performHeartbeat(ctx context.Context, serverAddr string) (*LaserHeartbeatResult, error) {
	dialer := &net.Dialer{
		Timeout: t.config.ConnectionTimeout,
	}

	// 建立连接
	conn, err := dialer.DialContext(ctx, "tcp", serverAddr)
	if err != nil {
		return nil, fmt.Errorf("failed to connect to laser device: %w", err)
	}
	defer conn.Close()

	// 设置读写超时
	if err := conn.SetDeadline(time.Now().Add(t.config.ReadTimeout)); err != nil {
		return nil, fmt.Errorf("failed to set connection deadline: %w", err)
	}

	// 发送心跳消息
	if _, err := fmt.Fprintln(conn, t.config.HeartbeatMessage); err != nil {
		return nil, fmt.Errorf("failed to send heartbeat message: %w", err)
	}

	// 读取响应
	response, err := bufio.NewReader(conn).ReadString('\n')
	if err != nil {
		return nil, fmt.Errorf("failed to read response: %w", err)
	}

	// 验证响应
	response = trimResponse(response)
	success := response == t.config.ExpectedResponse

	result := &LaserHeartbeatResult{
		Success:    success,
		Message:    t.getSuccessMessage(response),
		Response:   response,
		Duration:   0, // 将在上层设置
		Timestamp:  time.Now(),
		ServerInfo: serverAddr,
	}

	if !success {
		return result, fmt.Errorf("unexpected response: expected '%s', got '%s'",
			t.config.ExpectedResponse, response)
	}

	return result, nil
}

// trimResponse 修剪响应字符串
func trimResponse(response string) string {
	// 移除换行符和多余空格
	if len(response) > 0 {
		if response[len(response)-1] == '\n' {
			response = response[:len(response)-1]
		}
		if len(response) > 0 && response[len(response)-1] == '\r' {
			response = response[:len(response)-1]
		}
	}
	return response
}

// getSuccessMessage 获取成功消息
func (t *LaserHeartbeatTask) getSuccessMessage(response string) string {
	if response == t.config.ExpectedResponse {
		return t.config.SuccessMessage
	}
	return fmt.Sprintf("%s (响应: %s)", t.config.SuccessMessage, response)
}

// updateLastSuccessTime 更新最后成功时间
func (t *LaserHeartbeatTask) updateLastSuccessTime() {
	t.mutex.Lock()
	defer t.mutex.Unlock()
	t.lastSuccessTime = time.Now()
}

// updateLastError 更新最后错误
func (t *LaserHeartbeatTask) updateLastError(err error) {
	t.mutex.Lock()
	defer t.mutex.Unlock()
	t.lastError = err
}

// clearLastError 清除最后错误
func (t *LaserHeartbeatTask) clearLastError() {
	t.mutex.Lock()
	defer t.mutex.Unlock()
	t.lastError = nil
}

// sendSuccessMessage 发送成功消息
func (t *LaserHeartbeatTask) sendSuccessMessage(ctx context.Context, result *LaserHeartbeatResult, duration time.Duration) {
	result.Duration = duration

	if err := t.wsManager.BroadcastToTopic(t.config.WebSocketTopic, map[string]interface{}{
		"success":    true,
		"message":    result.Message,
		"response":   result.Response,
		"duration":   duration.Milliseconds(),
		"timestamp":  result.Timestamp,
		"server":     result.ServerInfo,
	}); err != nil {
		t.logger.WithField("topic", t.config.WebSocketTopic).WithError(err).Error("Failed to send laser heartbeat success message")
	}
}

// sendFailureMessage 发送失败消息
func (t *LaserHeartbeatTask) sendFailureMessage(ctx context.Context, err error, duration time.Duration) {
	failureMessage := t.config.FailureMessage
	if ctx.Err() != nil {
		failureMessage = "激光心跳检测超时"
	}

	if err := t.wsManager.BroadcastToTopic(t.config.WebSocketTopic, map[string]interface{}{
		"success":   false,
		"message":   failureMessage,
		"error":     err.Error(),
		"duration":  duration.Milliseconds(),
		"timestamp": time.Now(),
		"server":    fmt.Sprintf("%s:%d", t.config.ServerIP, t.config.ServerPort),
	}); err != nil {
		t.logger.WithField("topic", t.config.WebSocketTopic).WithError(err).Error("Failed to send laser heartbeat failure message")
	}
}

// onStart 任务启动回调
func (t *LaserHeartbeatTask) onStart() error {
	t.logger.WithFields(map[string]interface{}{
		"server": fmt.Sprintf("%s:%d", t.config.ServerIP, t.config.ServerPort),
		"interval": t.Interval(),
	}).Info("Laser heartbeat task started")
	return nil
}

// onStop 任务停止回调
func (t *LaserHeartbeatTask) onStop() error {
	t.logger.Info("Laser heartbeat task stopped")

	// 发送停止状态消息
	if err := t.wsManager.BroadcastToTopic(t.config.WebSocketTopic, map[string]interface{}{
		"success":   false,
		"message":   "激光心跳检测任务已停止",
		"timestamp": time.Now(),
	}); err != nil {
		t.logger.WithError(err).Error("Failed to send laser heartbeat stop message")
	}

	return nil
}

// onError 错误处理回调
func (t *LaserHeartbeatTask) onError(ctx context.Context, err error) {
	t.logger.WithError(err).Error("Laser heartbeat task error")
}

// GetStatus 获取任务状态
func (t *LaserHeartbeatTask) GetStatus() LaserHeartbeatStatus {
	t.mutex.RLock()
	defer t.mutex.RUnlock()

	return LaserHeartbeatStatus{
		TaskName:        t.Name(),
		IsRunning:       t.GetStats().IsRunning,
		LastSuccessTime: t.lastSuccessTime,
		LastError:       t.lastError,
		ServerAddress:   fmt.Sprintf("%s:%d", t.config.ServerIP, t.config.ServerPort),
		ConnectedStatus: t.lastError == nil,
		ConnectionCount: t.connectionCount,
	}
}

// LaserHeartbeatStatus 激光心跳状态
type LaserHeartbeatStatus struct {
	TaskName        string    `json:"task_name"`
	IsRunning       bool      `json:"is_running"`
	LastSuccessTime time.Time `json:"last_success_time"`
	LastError       error     `json:"last_error,omitempty"`
	ServerAddress   string    `json:"server_address"`
	ConnectedStatus bool      `json:"connected_status"`
	ConnectionCount int       `json:"connection_count"`
}

// UpdateConfig 更新配置
func (t *LaserHeartbeatTask) UpdateConfig(config LaserHeartbeatConfig) {
	t.mutex.Lock()
	defer t.mutex.Unlock()
	t.config = config
}

// GetConfig 获取配置
func (t *LaserHeartbeatTask) GetConfig() LaserHeartbeatConfig {
	t.mutex.RLock()
	defer t.mutex.RUnlock()
	return t.config
}

// TestConnection 测试连接
func (t *LaserHeartbeatTask) TestConnection(ctx context.Context) error {
	serverAddr := fmt.Sprintf("%s:%d", t.config.ServerIP, t.config.ServerPort)
	_, err := t.performHeartbeat(ctx, serverAddr)
	return err
}