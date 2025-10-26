package tasks

import (
	"context"
	"fmt"
	"sync"
	"time"

	"go-backend/internal/domain/scheduler/service"
	"go-backend/internal/shared/types"
)

// PLCHeartbeatTask PLC心跳检测任务
type PLCHeartbeatTask struct {
	*service.TimedTask
	plcService      PLCService
	wsManager       WebSocketManager
	heartBeatValue  int
	heartbeatInfo   *HeartBeatInfo
	mutex           sync.RWMutex
	lastSuccessTime time.Time
	lastError       error
	config          PLCHeartbeatConfig
}

// PLCService PLC服务接口
type PLCService interface {
	WriteSinglePLC(ctx context.Context, info *HeartBeatInfo) error
	GetHeartBeatInfo(ctx context.Context) (*HeartBeatInfo, error)
}

// WebSocketManager WebSocket管理器接口
type WebSocketManager interface {
	BroadcastToTopic(topic string, message interface{}) error
}

// HeartBeatInfo 心跳信息
type HeartBeatInfo struct {
	TagName  string `json:"tag_name"`
	PlcValue string `json:"plc_value"`
}

// PLCHeartbeatConfig PLC心跳任务配置
type PLCHeartbeatConfig struct {
	HeartBeatTag      string        `yaml:"heart_beat_tag" json:"heart_beat_tag"`
	ConnectedMessage  string        `yaml:"connected_message" json:"connected_message"`
	DisconnectedMessage string      `yaml:"disconnected_message" json:"disconnected_message"`
	WebSocketTopic    string        `yaml:"web_socket_topic" json:"web_socket_topic"`
	SuccessThreshold  int           `yaml:"success_threshold" json:"success_threshold"`
	FailureThreshold  int           `yaml:"failure_threshold" json:"failure_threshold"`
	StatusUpdateInterval time.Duration `yaml:"status_update_interval" json:"status_update_interval"`
}

// DefaultPLCHeartbeatConfig 默认PLC心跳配置
func DefaultPLCHeartbeatConfig() PLCHeartbeatConfig {
	return PLCHeartbeatConfig{
		HeartBeatTag:        "HMI_HEART_BEAT",
		ConnectedMessage:    "PLC CONNECTED",
		DisconnectedMessage: "PLC CONNECT FAILED",
		WebSocketTopic:      "/topic/plcstatus",
		SuccessThreshold:    3,
		FailureThreshold:    2,
		StatusUpdateInterval: 1 * time.Second,
	}
}

// NewPLCHeartbeatTask 创建PLC心跳任务
func NewPLCHeartbeatTask(
	plcService PLCService,
	wsManager WebSocketManager,
	logger types.Logger,
	config PLCHeartbeatConfig,
) *PLCHeartbeatTask {
	if config.HeartBeatTag == "" {
		config = DefaultPLCHeartbeatConfig()
	}

	task := &PLCHeartbeatTask{
		TimedTask: service.NewTimedTask(
			"plc_heartbeat",
			"PLC心跳检测任务",
			3*time.Second,
			2*time.Second,
			logger,
		),
		plcService:      plcService,
		wsManager:       wsManager,
		heartBeatValue:  0,
		config:          config,
		lastSuccessTime: time.Now(),
	}

	// 设置重试策略
	task.SetRetryPolicy(scheduler.RetryPolicy{
		MaxRetries:    3,
		RetryInterval: 1 * time.Second,
		BackoffFactor: 1.5,
		MaxInterval:   5 * time.Second,
	})

	// 设置回调函数
	task.SetOnStartFunc(task.onStart)
	task.SetOnStopFunc(task.onStop)
	task.SetOnErrorFunc(task.onError)

	return task
}

// Execute 执行任务
func (t *PLCHeartbeatTask) Execute(ctx context.Context) error {
	return t.ExecuteWithTimeout(ctx, func(ctx context.Context) error {
		// 获取心跳信息（如果还没有）
		if err := t.ensureHeartBeatInfo(ctx); err != nil {
			return fmt.Errorf("failed to get heartbeat info: %w", err)
		}

		// 生成心跳值（交替1和0）
		t.mutex.Lock()
		value := t.getNextHeartBeatValue()
		t.heartbeatInfo.PlcValue = value
		currentInfo := *t.heartbeatInfo
		t.mutex.Unlock()

		// 写入PLC
		if err := t.plcService.WriteSinglePLC(ctx, &currentInfo); err != nil {
			t.updateLastError(err)
			t.sendWebSocketStatus(ctx, "0", t.config.DisconnectedMessage)
			return fmt.Errorf("failed to write heartbeat to PLC: %w", err)
		}

		// 更新成功时间
		t.updateLastSuccessTime()
		t.clearLastError()

		// 发送连接状态
		t.sendWebSocketStatus(ctx, "1", t.config.ConnectedMessage)

		t.logger.WithFields(map[string]interface{}{
			"tag":   currentInfo.TagName,
			"value": value,
		}).Debug("PLC heartbeat written successfully")

		return nil
	})
}

// ensureHeartBeatInfo 确保心跳信息存在
func (t *PLCHeartbeatTask) ensureHeartBeatInfo(ctx context.Context) error {
	t.mutex.Lock()
	defer t.mutex.Unlock()

	if t.heartbeatInfo == nil {
		info, err := t.plcService.GetHeartBeatInfo(ctx)
		if err != nil {
			return err
		}
		t.heartbeatInfo = info
	}

	return nil
}

// getNextHeartBeatValue 获取下一个心跳值
func (t *PLCHeartbeatTask) getNextHeartBeatValue() string {
	t.heartBeatValue = 1 - t.heartBeatValue
	return fmt.Sprintf("%d", t.heartBeatValue)
}

// updateLastSuccessTime 更新最后成功时间
func (t *PLCHeartbeatTask) updateLastSuccessTime() {
	t.mutex.Lock()
	defer t.mutex.Unlock()
	t.lastSuccessTime = time.Now()
}

// updateLastError 更新最后错误
func (t *PLCHeartbeatTask) updateLastError(err error) {
	t.mutex.Lock()
	defer t.mutex.Unlock()
	t.lastError = err
}

// clearLastError 清除最后错误
func (t *PLCHeartbeatTask) clearLastError() {
	t.mutex.Lock()
	defer t.mutex.Unlock()
	t.lastError = nil
}

// sendWebSocketStatus 发送WebSocket状态
func (t *PLCHeartbeatTask) sendWebSocketStatus(ctx context.Context, status, message string) {
	statusMessage := map[string]string{
		"status":  status,
		"message": message,
		"timestamp": time.Now().Format(time.RFC3339),
	}

	if err := t.wsManager.BroadcastToTopic(t.config.WebSocketTopic, statusMessage); err != nil {
		t.logger.WithField("topic", t.config.WebSocketTopic).WithError(err).Error("Failed to send WebSocket status")
	}
}

// onStart 任务启动回调
func (t *PLCHeartbeatTask) onStart() error {
	t.logger.Info("PLC heartbeat task started")

	// 初始化心跳信息
	if err := t.ensureHeartBeatInfo(context.Background()); err != nil {
		t.logger.WithError(err).Error("Failed to initialize heartbeat info")
		return err
	}

	// 发送初始状态
	t.sendWebSocketStatus(context.Background(), "1", t.config.ConnectedMessage)
	return nil
}

// onStop 任务停止回调
func (t *PLCHeartbeatTask) onStop() error {
	t.logger.Info("PLC heartbeat task stopped")

	// 发送停止状态
	t.sendWebSocketStatus(context.Background(), "0", "PLC heartbeat task stopped")
	return nil
}

// onError 错误处理回调
func (t *PLCHeartbeatTask) onError(ctx context.Context, err error) {
	t.logger.WithError(err).Error("PLC heartbeat task error")

	// 发送错误状态
	t.sendWebSocketStatus(ctx, "0", t.config.DisconnectedMessage)
}

// GetStatus 获取任务状态
func (t *PLCHeartbeatTask) GetStatus() PLCHeartbeatStatus {
	t.mutex.RLock()
	defer t.mutex.RUnlock()

	status := PLCHeartbeatStatus{
		TaskName:         t.Name(),
		IsRunning:        t.GetStats().IsRunning,
		LastSuccessTime:  t.lastSuccessTime,
		LastError:        t.lastError,
		CurrentHeartBeat: t.heartBeatValue,
		ConnectedStatus:  t.lastError == nil,
		HeartBeatTag:     t.config.HeartBeatTag,
	}

	if t.heartbeatInfo != nil {
		status.CurrentTag = t.heartbeatInfo.TagName
		status.CurrentValue = t.heartbeatInfo.PlcValue
	}

	return status
}

// PLCHeartbeatStatus PLC心跳状态
type PLCHeartbeatStatus struct {
	TaskName         string     `json:"task_name"`
	IsRunning        bool       `json:"is_running"`
	LastSuccessTime  time.Time  `json:"last_success_time"`
	LastError        error      `json:"last_error,omitempty"`
	CurrentHeartBeat int        `json:"current_heartbeat"`
	ConnectedStatus  bool       `json:"connected_status"`
	HeartBeatTag     string     `json:"heartbeat_tag"`
	CurrentTag       string     `json:"current_tag,omitempty"`
	CurrentValue     string     `json:"current_value,omitempty"`
}

// UpdateConfig 更新配置
func (t *PLCHeartbeatTask) UpdateConfig(config PLCHeartbeatConfig) {
	t.mutex.Lock()
	defer t.mutex.Unlock()
	t.config = config

	// 更新心跳标签
	if config.HeartBeatTag != "" && t.heartbeatInfo != nil {
		t.heartbeatInfo.TagName = config.HeartBeatTag
	}
}

// GetConfig 获取配置
func (t *PLCHeartbeatTask) GetConfig() PLCHeartbeatConfig {
	t.mutex.RLock()
	defer t.mutex.RUnlock()
	return t.config
}