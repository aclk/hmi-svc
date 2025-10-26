package tasks

import (
	"context"
	"fmt"
	"reflect"
	"sync"
	"time"

	"go-backend/internal/domain/scheduler"
	"go-backend/internal/domain/scheduler/service"
	"go-backend/internal/shared/types"
)

// DeviceStatusTask 设备状态监控任务
type DeviceStatusTask struct {
	*service.TimedTask
	plcService      PLCService
	wsManager       WebSocketManager
	config          DeviceStatusConfig
	mutex           sync.RWMutex
	lastCheckTime   time.Time
	statusHistory   map[string]*DeviceStatusHistory
	alertThresholds map[string]AlertThreshold
}

// DeviceStatusConfig 设备状态监控配置
type DeviceStatusConfig struct {
	MonitorGroups    []MonitorGroup      `yaml:"monitor_groups" json:"monitor_groups"`
	WebSocketTopics  map[string]string   `yaml:"web_socket_topics" json:"web_socket_topics"`
	CheckInterval    time.Duration       `yaml:"check_interval" json:"check_interval"`
	Timeout          time.Duration       `yaml:"timeout" json:"timeout"`
	EnableAlerts     bool                `yaml:"enable_alerts" json:"enable_alerts"`
	HistorySize      int                 `yaml:"history_size" json:"history_size"`
	AlertThresholds  map[string]AlertThreshold `yaml:"alert_thresholds" json:"alert_thresholds"`
	EnablePrediction bool                `yaml:"enable_prediction" json:"enable_prediction"`
}

// MonitorGroup 监控组
type MonitorGroup struct {
	Name         string            `yaml:"name" json:"name"`
	Description  string            `yaml:"description" json:"description"`
	PLCTags      []string          `yaml:"plc_tags" json:"plc_tags"`
	Enabled      bool              `yaml:"enabled" json:"enabled"`
	CheckType    string            `yaml:"check_type" json:"check_type"` // status, value, trend
	Metadata     map[string]string `yaml:"metadata" json:"metadata"`
}

// AlertThreshold 告警阈值
type AlertThreshold struct {
	WarningLevel  float64 `yaml:"warning_level" json:"warning_level"`
	CriticalLevel float64 `yaml:"critical_level" json:"critical_level"`
	Operator      string  `yaml:"operator" json:"operator"` // >, <, >=, <=, ==, !=
	Enabled       bool    `yaml:"enabled" json:"enabled"`
}

// DeviceStatusHistory 设备状态历史
type DeviceStatusHistory struct {
	TagName     string        `json:"tag_name"`
	Values      []StatusValue `json:"values"`
	LastUpdate  time.Time     `json:"last_update"`
	AlertCount  int           `json:"alert_count"`
	Status      string        `json:"status"`
}

// StatusValue 状态值
type StatusValue struct {
	Value     interface{} `json:"value"`
	Timestamp time.Time   `json:"timestamp"`
	Quality   string      `json:"quality"`
}

// DeviceStatusMessage 设备状态消息
type DeviceStatusMessage struct {
	GroupName     string                    `json:"group_name"`
	Timestamp     time.Time                 `json:"timestamp"`
	Status        string                    `json:"status"`
	DeviceValues  map[string]StatusValue   `json:"device_values"`
	Alerts        []DeviceAlert            `json:"alerts,omitempty"`
	Summary       string                    `json:"summary"`
	Metadata      map[string]interface{}    `json:"metadata,omitempty"`
}

// DeviceAlert 设备告警
type DeviceAlert struct {
	TagName     string    `json:"tag_name"`
	Level       string    `json:"level"` // warning, critical
	Message     string    `json:"message"`
	Value       interface{} `json:"value"`
	Threshold   float64   `json:"threshold"`
	Timestamp   time.Time `json:"timestamp"`
	Confirmed   bool      `json:"confirmed"`
}

// DefaultDeviceStatusConfig 默认设备状态监控配置
func DefaultDeviceStatusConfig() DeviceStatusConfig {
	return DeviceStatusConfig{
		MonitorGroups: []MonitorGroup{
			{
				Name:        "lift_status",
				Description: "升降台状态监控",
				PLCTags:     []string{"lift_start_test", "operatorCtrl_tag1", "HMI_rActVelo15", "loop_count"},
				Enabled:     true,
				CheckType:   "status",
				Metadata:    map[string]string{"location": "main_hall"},
			},
			{
				Name:        "running_status",
				Description: "运行状态监控",
				PLCTags:     []string{"HMI_AUTO_RUN", "HMI_bAuto"},
				Enabled:     true,
				CheckType:   "status",
				Metadata:    map[string]string{"critical": "true"},
			},
			{
				Name:        "charging_status",
				Description: "充电状态监控",
				PLCTags:     []string{"HMI_bPowerOn0", "HMI_bPowerOn1", "HMI_bPowerOn2", "HMI_bPowerOn3"},
				Enabled:     true,
				CheckType:   "value",
				Metadata:    map[string]string{"system": "power"},
			},
			{
				Name:        "error_status",
				Description: "错误状态监控",
				PLCTags:     []string{"error_10900", "error_10901", "error_10902", "error_10903", "error_10904", "error_10905", "tray_height_error"},
				Enabled:     true,
				CheckType:   "alert",
				Metadata:    map[string]string{"priority": "high"},
			},
		},
		WebSocketTopics: map[string]string{
			"lift_status":    "/topic/getLiftStatus",
			"running_status": "/topic/getRunningStatus",
			"charging_status": "/topic/getChargingState",
			"error_status":   "/topic/error",
		},
		CheckInterval:    1 * time.Second,
		Timeout:          500 * time.Millisecond,
		EnableAlerts:     true,
		HistorySize:      100,
		EnablePrediction: false,
	}
}

// NewDeviceStatusTask 创建设备状态监控任务
func NewDeviceStatusTask(
	plcService PLCService,
	wsManager WebSocketManager,
	logger types.Logger,
	config DeviceStatusConfig,
) *DeviceStatusTask {
	if len(config.MonitorGroups) == 0 {
		config = DefaultDeviceStatusConfig()
	}

	task := &DeviceStatusTask{
		TimedTask: service.NewTimedTask(
			"device_status",
			"设备状态监控任务",
			config.CheckInterval,
			config.Timeout,
			logger,
		),
		plcService:      plcService,
		wsManager:       wsManager,
		config:          config,
		statusHistory:   make(map[string]*DeviceStatusHistory),
		alertThresholds: config.AlertThresholds,
	}

	// 设置重试策略
	task.SetRetryPolicy(scheduler.RetryPolicy{
		MaxRetries:    1,
		RetryInterval: 200 * time.Millisecond,
		BackoffFactor: 1.0,
		MaxInterval:   1 * time.Second,
	})

	// 设置回调函数
	task.SetOnStartFunc(task.onStart)
	task.SetOnStopFunc(task.onStop)
	task.SetOnErrorFunc(task.onError)

	return task
}

// Execute 执行任务
func (t *DeviceStatusTask) Execute(ctx context.Context) error {
	return t.ExecuteWithTimeout(ctx, func(ctx context.Context) error {
		startTime := time.Now()

		// 并行监控所有组
		var wg sync.WaitGroup
		messageChan := make(chan *DeviceStatusMessage, len(t.config.MonitorGroups))

		for _, group := range t.config.MonitorGroups {
			if !group.Enabled {
				continue
			}

			wg.Add(1)
			go func(group MonitorGroup) {
				defer wg.Done()
				message := t.monitorGroup(ctx, group)
				if message != nil {
					messageChan <- message
				}
			}(group)
		}

		// 等待所有监控完成
		go func() {
			wg.Wait()
			close(messageChan)
		}()

		// 发送消息
		for message := range messageChan {
			t.sendDeviceStatusMessage(ctx, message)
		}

		// 更新检查时间
		t.mutex.Lock()
		t.lastCheckTime = startTime
		t.mutex.Unlock()

		t.logger.WithFields(map[string]interface{}{
			"duration":       time.Since(startTime),
			"groups_checked": len(t.config.MonitorGroups),
		}).Debug("Device status monitoring completed")

		return nil
	})
}

// monitorGroup 监控单个组
func (t *DeviceStatusTask) monitorGroup(ctx context.Context, group MonitorGroup) *DeviceStatusMessage {
	startTime := time.Now()

	// 获取PLC数据
	plcData, err := t.plcService.GetMultiplePLCValues(ctx, group.PLCTags)
	if err != nil {
		t.logger.WithFields(map[string]interface{}{
			"group": group.Name,
			"error": err,
		}).Error("Failed to get PLC values for group")
		return nil
	}

	if len(plcData) == 0 {
		t.logger.WithField("group", group.Name).Warn("No PLC data received for group")
		return nil
	}

	// 转换数据格式
	deviceValues := make(map[string]StatusValue)
	for _, data := range plcData {
		deviceValues[data.TagName] = StatusValue{
			Value:     data.PlcValue,
			Timestamp: time.Now(),
			Quality:   "good", // 假设质量良好，实际应从PLC读取
		}

		// 更新历史记录
		t.updateStatusHistory(data.TagName, data.PlcValue)
	}

	// 检查告警
	var alerts []DeviceAlert
	if t.config.EnableAlerts {
		alerts = t.checkAlerts(deviceValues, group.Name)
	}

	// 计算整体状态
	status := t.calculateGroupStatus(deviceValues, alerts)

	// 构造消息
	message := &DeviceStatusMessage{
		GroupName:    group.Name,
		Timestamp:    startTime,
		Status:       status,
		DeviceValues: deviceValues,
		Alerts:       alerts,
		Summary:      t.generateGroupSummary(group.Name, status, len(alerts)),
		Metadata:     map[string]interface{}{
			"description": group.Description,
			"check_type":  group.CheckType,
		},
	}

	// 添加组元数据
	for k, v := range group.Metadata {
		message.Metadata[k] = v
	}

	return message
}

// updateStatusHistory 更新状态历史
func (t *DeviceStatusTask) updateStatusHistory(tagName, value string) {
	t.mutex.Lock()
	defer t.mutex.Unlock()

	history, exists := t.statusHistory[tagName]
	if !exists {
		history = &DeviceStatusHistory{
			TagName: tagName,
			Values:  make([]StatusValue, 0, t.config.HistorySize),
		}
		t.statusHistory[tagName] = history
	}

	// 添加新值
	newValue := StatusValue{
		Value:     value,
		Timestamp: time.Now(),
		Quality:   "good",
	}

	history.Values = append(history.Values, newValue)
	history.LastUpdate = time.Now()

	// 限制历史记录大小
	if len(history.Values) > t.config.HistorySize {
		history.Values = history.Values[1:]
	}
}

// checkAlerts 检查告警
func (t *DeviceStatusTask) checkAlerts(values map[string]StatusValue, groupName string) []DeviceAlert {
	var alerts []DeviceAlert

	for tagName, statusValue := range values {
		threshold, exists := t.alertThresholds[tagName]
		if !exists || !threshold.Enabled {
			continue
		}

		// 尝试将值转换为float64进行比较
		var numericValue float64
		var isNumeric bool

		switch v := statusValue.Value.(type) {
		case string:
			if parsed, err := fmt.Sscanf(v, "%f", &numericValue); err == nil && parsed == 1 {
				isNumeric = true
			}
		case float64:
			numericValue = v
			isNumeric = true
		case int, int32, int64:
			numericValue = float64(reflect.ValueOf(v).Float())
			isNumeric = true
		}

		if !isNumeric {
			continue // 只对数值进行阈值检查
		}

		// 检查阈值
		alert := t.checkThreshold(tagName, numericValue, threshold)
		if alert != nil {
			alerts = append(alerts, *alert)
		}
	}

	return alerts
}

// checkThreshold 检查单个阈值
func (t *DeviceStatusTask) checkThreshold(tagName string, value float64, threshold AlertThreshold) *DeviceAlert {
	var triggered bool
	var level string

	switch threshold.Operator {
	case ">":
		if value > threshold.CriticalLevel {
			triggered = true
			level = "critical"
		} else if value > threshold.WarningLevel {
			triggered = true
			level = "warning"
		}
	case "<":
		if value < threshold.CriticalLevel {
			triggered = true
			level = "critical"
		} else if value < threshold.WarningLevel {
			triggered = true
			level = "warning"
		}
	case ">=":
		if value >= threshold.CriticalLevel {
			triggered = true
			level = "critical"
		} else if value >= threshold.WarningLevel {
			triggered = true
			level = "warning"
		}
	case "<=":
		if value <= threshold.CriticalLevel {
			triggered = true
			level = "critical"
		} else if value <= threshold.WarningLevel {
			triggered = true
			level = "warning"
		}
	case "==":
		if value == threshold.CriticalLevel {
			triggered = true
			level = "critical"
		} else if value == threshold.WarningLevel {
			triggered = true
			level = "warning"
		}
	}

	if triggered {
		return &DeviceAlert{
			TagName:   tagName,
			Level:     level,
			Message:   fmt.Sprintf("%s threshold exceeded: %s %v", tagName, threshold.Operator, value),
			Value:     value,
			Threshold: threshold.CriticalLevel,
			Timestamp: time.Now(),
			Confirmed: false,
		}
	}

	return nil
}

// calculateGroupStatus 计算组状态
func (t *DeviceStatusTask) calculateGroupStatus(values map[string]StatusValue, alerts []DeviceAlert) string {
	if len(alerts) > 0 {
		for _, alert := range alerts {
			if alert.Level == "critical" {
				return "critical"
			}
		}
		return "warning"
	}

	// 检查是否有错误值
	for _, value := range values {
		if strValue, ok := value.Value.(string); ok {
			if strValue == "1" && len(value.Quality) > 0 && value.Quality != "good" {
				return "error"
			}
		}
	}

	return "normal"
}

// generateGroupSummary 生成组摘要
func (t *DeviceStatusTask) generateGroupSummary(groupName, status string, alertCount int) string {
	if alertCount > 0 {
		return fmt.Sprintf("组 %s 状态: %s, 告警数: %d", groupName, status, alertCount)
	}
	return fmt.Sprintf("组 %s 状态: %s", groupName, status)
}

// sendDeviceStatusMessage 发送设备状态消息
func (t *DeviceStatusTask) sendDeviceStatusMessage(ctx context.Context, message *DeviceStatusMessage) {
	// 获取对应的WebSocket主题
	topic, exists := t.config.WebSocketTopics[message.GroupName]
	if !exists {
		// 使用默认主题
		topic = "/topic/deviceStatus"
	}

	if err := t.wsManager.BroadcastToTopic(topic, message); err != nil {
		t.logger.WithFields(map[string]interface{}{
			"topic": topic,
			"group": message.GroupName,
			"error": err,
		}).Error("Failed to send device status message")
	}
}

// onStart 任务启动回调
func (t *DeviceStatusTask) onStart() error {
	t.logger.WithFields(map[string]interface{}{
		"interval":        t.config.CheckInterval,
		"groups_count":    len(t.config.MonitorGroups),
		"enabled_alerts":  t.config.EnableAlerts,
		"history_size":    t.config.HistorySize,
	}).Info("Device status monitoring task started")
	return nil
}

// onStop 任务停止回调
func (t *DeviceStatusTask) onStop() error {
	t.logger.Info("Device status monitoring task stopped")

	// 清理历史记录
	t.mutex.Lock()
	t.statusHistory = make(map[string]*DeviceStatusHistory)
	t.mutex.Unlock()

	return nil
}

// onError 错误处理回调
func (t *DeviceStatusTask) onError(ctx context.Context, err error) {
	t.logger.WithError(err).Error("Device status monitoring task error")
}

// GetStatus 获取任务状态
func (t *DeviceStatusTask) GetStatus() DeviceStatusStatus {
	t.mutex.RLock()
	defer t.mutex.RUnlock()

	return DeviceStatusStatus{
		TaskName:         t.Name(),
		IsRunning:        t.GetStats().IsRunning,
		LastCheckTime:    t.lastCheckTime,
		MonitoredGroups:  len(t.config.MonitorGroups),
		EnabledGroups:    t.countEnabledGroups(),
		StatusHistories:  t.copyStatusHistories(),
		AlertThresholds:  t.copyAlertThresholds(),
	}
}

// DeviceStatusStatus 设备状态监控状态
type DeviceStatusStatus struct {
	TaskName         string                         `json:"task_name"`
	IsRunning        bool                           `json:"is_running"`
	LastCheckTime    time.Time                      `json:"last_check_time"`
	MonitoredGroups  int                            `json:"monitored_groups"`
	EnabledGroups    int                            `json:"enabled_groups"`
	StatusHistories  map[string]*DeviceStatusHistory `json:"status_histories"`
	AlertThresholds  map[string]AlertThreshold      `json:"alert_thresholds"`
}

// countEnabledGroups 统计启用的组数
func (t *DeviceStatusTask) countEnabledGroups() int {
	count := 0
	for _, group := range t.config.MonitorGroups {
		if group.Enabled {
			count++
		}
	}
	return count
}

// copyStatusHistories 复制状态历史
func (t *DeviceStatusTask) copyStatusHistories() map[string]*DeviceStatusHistory {
	histories := make(map[string]*DeviceStatusHistory)
	for k, v := range t.statusHistory {
		copy := *v
		// 深拷贝values切片
		copy.Values = make([]StatusValue, len(v.Values))
		for i, value := range v.Values {
			copy.Values[i] = value
		}
		histories[k] = &copy
	}
	return histories
}

// copyAlertThresholds 复制告警阈值
func (t *DeviceStatusTask) copyAlertThresholds() map[string]AlertThreshold {
	thresholds := make(map[string]AlertThreshold)
	for k, v := range t.alertThresholds {
		thresholds[k] = v
	}
	return thresholds
}

// UpdateConfig 更新配置
func (t *DeviceStatusTask) UpdateConfig(config DeviceStatusConfig) {
	t.mutex.Lock()
	defer t.mutex.Unlock()
	t.config = config
	t.alertThresholds = config.AlertThresholds
	t.SetInterval(config.CheckInterval)
}

// GetConfig 获取配置
func (t *DeviceStatusTask) GetConfig() DeviceStatusConfig {
	t.mutex.RLock()
	defer t.mutex.RUnlock()
	return t.config
}

// AddMonitorGroup 添加监控组
func (t *DeviceStatusTask) AddMonitorGroup(group MonitorGroup) {
	t.mutex.Lock()
	defer t.mutex.Unlock()
	t.config.MonitorGroups = append(t.config.MonitorGroups, group)
}

// GetGroupStatus 获取特定组的状态
func (t *DeviceStatusTask) GetGroupStatus(groupName string) *DeviceStatusHistory {
	t.mutex.RLock()
	defer t.mutex.RUnlock()

	history, exists := t.statusHistory[groupName]
	if !exists {
		return nil
	}

	// 返回副本
	copy := *history
	copy.Values = make([]StatusValue, len(history.Values))
	for i, value := range history.Values {
		copy.Values[i] = value
	}

	return &copy
}