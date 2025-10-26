package tasks

import (
	"context"
	"fmt"
	"sync"
	"time"

	"go-backend/internal/domain/scheduler"
	"go-backend/internal/domain/scheduler/service"
	"go-backend/internal/shared/types"
)

// TrayDetectionTask 托盘到达检测任务
type TrayDetectionTask struct {
	*service.TimedTask
	plcService      PLCService
	wsManager       WebSocketManager
	config          TrayDetectionConfig
	mutex           sync.RWMutex
	lastCheckTime   time.Time
	detectionCounts map[string]int // 检测计数，避免重复发送
	lastStates      map[string]string // 记录上一次的状态
}

// TrayDetectionConfig 托盘检测任务配置
type TrayDetectionConfig struct {
	PLCTags          []string      `yaml:"plc_tags" json:"plc_tags"`
	WebSocketTopic   string        `yaml:"web_socket_topic" json:"web_socket_topic"`
	CheckInterval    time.Duration `yaml:"check_interval" json:"check_interval"`
	Timeout          time.Duration `yaml:"timeout" json:"timeout"`
	StatusCodes      []string      `yaml:"status_codes" json:"status_codes"`
	DetectionThreshold int         `yaml:"detection_threshold" json:"detection_threshold"`
	ResetThreshold   int           `yaml:"reset_threshold" json:"reset_threshold"`
	EnableDebounce   bool          `yaml:"enable_debounce" json:"enable_debounce"`
	MaxRetries       int           `yaml:"max_retries" json:"max_retries"`
}

// DefaultTrayDetectionConfig 默认托盘检测配置
func DefaultTrayDetectionConfig() TrayDetectionConfig {
	return TrayDetectionConfig{
		PLCTags: []string{
			"getTray_trayCode1", "getTray_storageCode1", "getTray_statusCode1", "getTray_taskId1", "getTray_queueId1",
			"getTray_trayCode2", "getTray_storageCode2", "getTray_statusCode2", "getTray_taskId2", "getTray_queueId2",
		},
		WebSocketTopic:     "/topic/trayArrived",
		CheckInterval:      500 * time.Millisecond,
		Timeout:            200 * time.Millisecond,
		StatusCodes:        []string{"5", "6"},
		DetectionThreshold: 1, // 连续检测到N次才认为有效
		ResetThreshold:     3, // 连续N次未检测到才重置
		EnableDebounce:     true,
		MaxRetries:         1,
	}
}

// TrayInfo 托盘信息
type TrayInfo struct {
	TrayCode    string `json:"tray_code"`
	StorageCode string `json:"storage_code"`
	StatusCode  string `json:"status_code"`
	TaskID      string `json:"task_id"`
	QueueID     string `json:"queue_id"`
	TrayNo      string `json:"tray_no"`
	Timestamp   time.Time `json:"timestamp"`
}

// TrayArrivalMessage 托盘到达消息
type TrayArrivalMessage struct {
	TrayNo    string    `json:"tray_no"`
	QueueID   string    `json:"queue_id"`
	TrayInfo  TrayInfo  `json:"tray_info"`
	Timestamp time.Time `json:"timestamp"`
	Message   string    `json:"message"`
}

// NewTrayDetectionTask 创建托盘检测任务
func NewTrayDetectionTask(
	plcService PLCService,
	wsManager WebSocketManager,
	logger types.Logger,
	config TrayDetectionConfig,
) *TrayDetectionTask {
	if len(config.PLCTags) == 0 {
		config = DefaultTrayDetectionConfig()
	}

	task := &TrayDetectionTask{
		TimedTask: service.NewTimedTask(
			"tray_detection",
			"托盘到达检测任务",
			config.CheckInterval,
			config.Timeout,
			logger,
		),
		plcService:      plcService,
		wsManager:       wsManager,
		config:          config,
		detectionCounts: make(map[string]int),
		lastStates:      make(map[string]string),
	}

	// 设置重试策略
	task.SetRetryPolicy(scheduler.RetryPolicy{
		MaxRetries:    config.MaxRetries,
		RetryInterval: 100 * time.Millisecond,
		BackoffFactor: 1.0,
		MaxInterval:   500 * time.Millisecond,
	})

	// 设置回调函数
	task.SetOnStartFunc(task.onStart)
	task.SetOnStopFunc(task.onStop)
	task.SetOnErrorFunc(task.onError)

	return task
}

// Execute 执行任务
func (t *TrayDetectionTask) Execute(ctx context.Context) error {
	return t.ExecuteWithTimeout(ctx, func(ctx context.Context) error {
		startTime := time.Now()

		// 获取PLC数据
		plcData, err := t.plcService.GetMultiplePLCValues(ctx, t.config.PLCTags)
		if err != nil {
			return fmt.Errorf("failed to get PLC values: %w", err)
		}

		if len(plcData) == 0 {
			t.logger.Warn("PLC data is empty")
			return nil
		}

		// 转换为map方便处理
		plcMap := t.convertPLCDataToMap(plcData)

		// 检测托盘1和托盘2
		t.detectTray(ctx, plcMap, "1")
		t.detectTray(ctx, plcMap, "2")

		// 更新最后检查时间
		t.mutex.Lock()
		t.lastCheckTime = startTime
		t.mutex.Unlock()

		return nil
	})
}

// convertPLCDataToMap 转换PLC数据为map
func (t *TrayDetectionTask) convertPLCDataToMap(plcData []PLCValue) map[string]string {
	plcMap := make(map[string]string)
	for _, data := range plcData {
		plcMap[data.TagName] = data.PlcValue
	}
	return plcMap
}

// detectTray 检测单个托盘
func (t *TrayDetectionTask) detectTray(ctx context.Context, plcMap map[string]string, trayNo string) {
	statusKey := fmt.Sprintf("getTray_statusCode%s", trayNo)
	queueKey := fmt.Sprintf("getTray_queueId%s", trayNo)
	trayCodeKey := fmt.Sprintf("getTray_trayCode%s", trayNo)
	storageCodeKey := fmt.Sprintf("getTray_storageCode%s", trayNo)
	taskIdKey := fmt.Sprintf("getTray_taskId%s", trayNo)

	status := plcMap[statusKey]
	queueID := plcMap[queueKey]
	trayCode := plcMap[trayCodeKey]
	storageCode := plcMap[storageCodeKey]
	taskID := plcMap[taskIdKey]

	// 创建状态键
	stateKey := fmt.Sprintf("tray_%s", trayNo)
	currentState := fmt.Sprintf("%s_%s", status, queueID)

	// 检查是否触发检测条件
	isTriggered := t.isTriggerCondition(status, queueID)

	t.mutex.Lock()
	defer t.mutex.Unlock()

	// 防抖处理
	if t.config.EnableDebounce {
		lastState := t.lastStates[stateKey]
		if currentState == lastState {
			return // 状态没有变化，跳过
		}
		t.lastStates[stateKey] = currentState
	}

	if isTriggered {
		// 增加检测计数
		t.detectionCounts[stateKey]++

		// 检查是否达到阈值
		if t.detectionCounts[stateKey] >= t.config.DetectionThreshold {
			// 发送托盘到达消息
			t.sendTrayArrivalMessage(ctx, TrayInfo{
				TrayCode:    trayCode,
				StorageCode: storageCode,
				StatusCode:  status,
				TaskID:      taskID,
				QueueID:     queueID,
				TrayNo:      trayNo,
				Timestamp:   time.Now(),
			})

			// 重置计数，避免重复发送
			t.detectionCounts[stateKey] = 0
		}
	} else {
		// 重置检测计数
		t.detectionCounts[stateKey]--
		if t.detectionCounts[stateKey] < 0 {
			t.detectionCounts[stateKey] = 0
		}

		// 如果连续多次未检测到，清除状态
		if t.detectionCounts[stateKey] == 0 {
			delete(t.lastStates, stateKey)
		}
	}
}

// isTriggerCondition 检查是否触发检测条件
func (t *TrayDetectionTask) isTriggerCondition(status, queueID string) bool {
	// 检查状态码
	statusMatch := false
	for _, code := range t.config.StatusCodes {
		if status == code {
			statusMatch = true
			break
		}
	}

	// 检查队列ID是否非空
	queueValid := queueID != "" && queueID != "0"

	return statusMatch && queueValid
}

// sendTrayArrivalMessage 发送托盘到达消息
func (t *TrayDetectionTask) sendTrayArrivalMessage(ctx context.Context, trayInfo TrayInfo) {
	message := TrayArrivalMessage{
		TrayNo:    trayInfo.TrayNo,
		QueueID:   trayInfo.QueueID,
		TrayInfo:  trayInfo,
		Timestamp: time.Now(),
		Message:   fmt.Sprintf("托盘%s到达拣取口", trayInfo.TrayNo),
	}

	if err := t.wsManager.BroadcastToTopic(t.config.WebSocketTopic, message); err != nil {
		t.logger.WithField("topic", t.config.WebSocketTopic).
			WithError(err).
			WithField("tray_no", trayInfo.TrayNo).
			Error("Failed to send tray arrival message")
	} else {
		t.logger.WithFields(map[string]interface{}{
			"tray_no":    trayInfo.TrayNo,
			"queue_id":   trayInfo.QueueID,
			"tray_code":  trayInfo.TrayCode,
			"status":     trayInfo.StatusCode,
		}).Info("Tray arrival detected and message sent")
	}
}

// onStart 任务启动回调
func (t *TrayDetectionTask) onStart() error {
	t.logger.WithFields(map[string]interface{}{
		"interval":     t.config.CheckInterval,
		"plc_tags":     t.config.PLCTags,
		"status_codes": t.config.StatusCodes,
	}).Info("Tray detection task started")
	return nil
}

// onStop 任务停止回调
func (t *TrayDetectionTask) onStop() error {
	t.logger.Info("Tray detection task stopped")

	// 清理状态
	t.mutex.Lock()
	t.detectionCounts = make(map[string]int)
	t.lastStates = make(map[string]string)
	t.mutex.Unlock()

	return nil
}

// onError 错误处理回调
func (t *TrayDetectionTask) onError(ctx context.Context, err error) {
	t.logger.WithError(err).Error("Tray detection task error")
}

// GetStatus 获取任务状态
func (t *TrayDetectionTask) GetStatus() TrayDetectionStatus {
	t.mutex.RLock()
	defer t.mutex.RUnlock()

	return TrayDetectionStatus{
		TaskName:         t.Name(),
		IsRunning:        t.GetStats().IsRunning,
		LastCheckTime:    t.lastCheckTime,
		DetectionCounts:  t.copyMap(t.detectionCounts),
		LastStates:       t.copyMap(t.lastStates),
		MonitoredTrays:   2, // 硬编码为2个托盘
		PLCTags:          t.config.PLCTags,
	}
}

// TrayDetectionStatus 托盘检测状态
type TrayDetectionStatus struct {
	TaskName        string            `json:"task_name"`
	IsRunning       bool              `json:"is_running"`
	LastCheckTime   time.Time         `json:"last_check_time"`
	DetectionCounts map[string]int    `json:"detection_counts"`
	LastStates      map[string]string `json:"last_states"`
	MonitoredTrays  int               `json:"monitored_trays"`
	PLCTags         []string          `json:"plc_tags"`
}

// copyMap 复制map
func (t *TrayDetectionTask) copyMap(m interface{}) interface{} {
	switch v := m.(type) {
	case map[string]int:
		copy := make(map[string]int)
		for k, val := range v {
			copy[k] = val
		}
		return copy
	case map[string]string:
		copy := make(map[string]string)
		for k, val := range v {
			copy[k] = val
		}
		return copy
	default:
		return nil
	}
}

// UpdateConfig 更新配置
func (t *TrayDetectionTask) UpdateConfig(config TrayDetectionConfig) {
	t.mutex.Lock()
	defer t.mutex.Unlock()
	t.config = config

	// 重新设置定时器间隔
	t.SetInterval(config.CheckInterval)
}

// GetConfig 获取配置
func (t *TrayDetectionTask) GetConfig() TrayDetectionConfig {
	t.mutex.RLock()
	defer t.mutex.RUnlock()
	return t.config
}

// ResetDetectionCounts 重置检测计数
func (t *TrayDetectionTask) ResetDetectionCounts() {
	t.mutex.Lock()
	defer t.mutex.Unlock()
	t.detectionCounts = make(map[string]int)
	t.lastStates = make(map[string]string)
}

// GetTrayStatus 获取特定托盘状态
func (t *TrayDetectionTask) GetTrayStatus(trayNo string) TrayStatus {
	t.mutex.RLock()
	defer t.mutex.RUnlock()

	stateKey := fmt.Sprintf("tray_%s", trayNo)

	return TrayStatus{
		TrayNo:          trayNo,
		DetectionCount:  t.detectionCounts[stateKey],
		LastState:       t.lastStates[stateKey],
		IsMonitoring:    true,
	}
}

// TrayStatus 托盘状态
type TrayStatus struct {
	TrayNo         string `json:"tray_no"`
	DetectionCount int    `json:"detection_count"`
	LastState      string `json:"last_state"`
	IsMonitoring   bool   `json:"is_monitoring"`
}

// 定义缺失的接口和类型

// PLCValue PLC值
type PLCValue struct {
	TagName  string `json:"tag_name"`
	PlcValue string `json:"plc_value"`
}