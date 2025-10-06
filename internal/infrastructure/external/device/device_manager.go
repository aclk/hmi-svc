package device

import (
	"context"
	"fmt"
	"sync"
	"time"

	"go-backend/internal/infrastructure/external/grating"
	"go-backend/internal/infrastructure/external/laser"
	"go-backend/internal/infrastructure/external/led"
	"go-backend/internal/infrastructure/external/plc"
	"go-backend/internal/shared/types"
)

// DeviceType 设备类型
type DeviceType string

const (
	DeviceTypePLC     DeviceType = "plc"
	DeviceTypeLaser   DeviceType = "laser"
	DeviceTypeLED     DeviceType = "led"
	DeviceTypeGrating DeviceType = "grating"
)

// DeviceStatus 设备状态
type DeviceStatus string

const (
	StatusDisconnected DeviceStatus = "disconnected"
	StatusConnecting   DeviceStatus = "connecting"
	StatusConnected    DeviceStatus = "connected"
	StatusError        DeviceStatus = "error"
)

// DeviceInfo 设备信息
type DeviceInfo struct {
	ID          string            `json:"id"`
	Name        string            `json:"name"`
	Type        DeviceType        `json:"type"`
	Status      DeviceStatus      `json:"status"`
	Config      map[string]interface{} `json:"config"`
	LastUpdate  time.Time         `json:"last_update"`
	ErrorMsg    string            `json:"error_msg,omitempty"`
	Metrics     DeviceMetrics     `json:"metrics"`
}

// DeviceMetrics 设备指标
type DeviceMetrics struct {
	ConnectTime     time.Time `json:"connect_time"`
	LastActivity    time.Time `json:"last_activity"`
	RequestCount    int64     `json:"request_count"`
	ErrorCount      int64     `json:"error_count"`
	ResponseTimeMs  float64   `json:"response_time_ms"`
}

// DeviceManager 多设备通信管理器
type DeviceManager struct {
	devices     map[string]*ManagedDevice
	mutex       sync.RWMutex
	logger      types.Logger
	eventBus    DeviceEventBus
	config      DeviceManagerConfig
}

// DeviceManagerConfig 设备管理器配置
type DeviceManagerConfig struct {
	HealthCheckInterval time.Duration `json:"health_check_interval"`
	ReconnectInterval   time.Duration `json:"reconnect_interval"`
	MaxRetries          int           `json:"max_retries"`
	AutoReconnect       bool          `json:"auto_reconnect"`
}

// ManagedDevice 受管理的设备
type ManagedDevice struct {
	Info        DeviceInfo
	Client      DeviceClient
	mutex       sync.RWMutex
	retryCount  int
	lastError   error
	stopChan    chan struct{}
	isRunning   bool
}

// DeviceClient 设备客户端接口
type DeviceClient interface {
	Connect(ctx context.Context) error
	Disconnect() error
	IsConnected() bool
	Ping(ctx context.Context) error
	GetConfig() interface{}
}

// DeviceEventBus 设备事件总线
type DeviceEventBus interface {
	PublishDeviceEvent(event DeviceEvent)
	SubscribeDeviceEvents() <-chan DeviceEvent
}

// DeviceEvent 设备事件
type DeviceEvent struct {
	DeviceID  string      `json:"device_id"`
	Type      string      `json:"type"`
	Timestamp time.Time   `json:"timestamp"`
	Data      interface{} `json:"data"`
}

// NewDeviceManager 创建设备管理器
func NewDeviceManager(config DeviceManagerConfig, logger types.Logger) *DeviceManager {
	if config.HealthCheckInterval == 0 {
		config.HealthCheckInterval = 30 * time.Second
	}
	if config.ReconnectInterval == 0 {
		config.ReconnectInterval = 5 * time.Second
	}
	if config.MaxRetries == 0 {
		config.MaxRetries = 3
	}

	return &DeviceManager{
		devices:  make(map[string]*ManagedDevice),
		logger:   logger,
		eventBus: NewInMemoryEventBus(logger),
		config:   config,
	}
}

// RegisterPLC 注册PLC设备
func (dm *DeviceManager) RegisterPLC(id, name string, config plc.VLMPLCConfig) error {
	client := plc.NewVLMPLCClient(config, nil)

	deviceInfo := DeviceInfo{
		ID:     id,
		Name:   name,
		Type:   DeviceTypePLC,
		Status: StatusDisconnected,
		Config: map[string]interface{}{
			"host": config.Host,
			"port": config.Port,
		},
		LastUpdate: time.Now(),
		Metrics:    DeviceMetrics{},
	}

	return dm.registerDevice(deviceInfo, &PLCClientAdapter{client: client, config: config})
}

// RegisterLaser 注册激光设备
func (dm *DeviceManager) RegisterLaser(id, name string, config laser.LaserConfig) error {
	client := laser.NewLaserClient(config)

	deviceInfo := DeviceInfo{
		ID:     id,
		Name:   name,
		Type:   DeviceTypeLaser,
		Status: StatusDisconnected,
		Config: map[string]interface{}{
			"host": config.Host,
			"port": config.Port,
		},
		LastUpdate: time.Now(),
		Metrics:    DeviceMetrics{},
	}

	return dm.registerDevice(deviceInfo, &LaserClientAdapter{client: client})
}

// RegisterLED 注册LED显示屏
func (dm *DeviceManager) RegisterLED(id, name string, config led.LEDConfig) error {
	client := led.NewLEDClient(config)

	deviceInfo := DeviceInfo{
		ID:     id,
		Name:   name,
		Type:   DeviceTypeLED,
		Status: StatusDisconnected,
		Config: map[string]interface{}{
			"host": config.Host,
			"port": config.Port,
		},
		LastUpdate: time.Now(),
		Metrics:    DeviceMetrics{},
	}

	return dm.registerDevice(deviceInfo, &LEDClientAdapter{client: client})
}

// RegisterGrating 注册光栅测量设备
func (dm *DeviceManager) RegisterGrating(id, name string, config grating.GratingConfig) error {
	client := grating.NewGratingClient(config)

	deviceInfo := DeviceInfo{
		ID:     id,
		Name:   name,
		Type:   DeviceTypeGrating,
		Status: StatusDisconnected,
		Config: map[string]interface{}{
			"port":      config.Port,
			"baud_rate": config.BaudRate,
			"slave_id":  config.SlaveID,
		},
		LastUpdate: time.Now(),
		Metrics:    DeviceMetrics{},
	}

	return dm.registerDevice(deviceInfo, &GratingClientAdapter{client: client})
}

// registerDevice 注册设备（内部方法）
func (dm *DeviceManager) registerDevice(info DeviceInfo, client DeviceClient) error {
	dm.mutex.Lock()
	defer dm.mutex.Unlock()

	if _, exists := dm.devices[info.ID]; exists {
		return fmt.Errorf("设备ID已存在: %s", info.ID)
	}

	managedDevice := &ManagedDevice{
		Info:      info,
		Client:    client,
		stopChan:  make(chan struct{}),
		isRunning: false,
	}

	dm.devices[info.ID] = managedDevice
	dm.logger.Info("设备注册成功", "device_id", info.ID, "device_type", info.Type)

	// 发布设备注册事件
	dm.eventBus.PublishDeviceEvent(DeviceEvent{
		DeviceID:  info.ID,
		Type:      "device_registered",
		Timestamp: time.Now(),
		Data:      info,
	})

	return nil
}

// ConnectDevice 连接设备
func (dm *DeviceManager) ConnectDevice(ctx context.Context, deviceID string) error {
	dm.mutex.RLock()
	device, exists := dm.devices[deviceID]
	dm.mutex.RUnlock()

	if !exists {
		return fmt.Errorf("设备不存在: %s", deviceID)
	}

	device.mutex.Lock()
	defer device.mutex.Unlock()

	if device.Client.IsConnected() {
		return nil
	}

	// 更新状态为连接中
	device.Info.Status = StatusConnecting
	device.Info.LastUpdate = time.Now()

	start := time.Now()
	err := device.Client.Connect(ctx)
	duration := time.Since(start)

	if err != nil {
		device.Info.Status = StatusError
		device.Info.ErrorMsg = err.Error()
		device.lastError = err
		device.retryCount++
		device.Info.Metrics.ErrorCount++

		dm.logger.Error("设备连接失败", "device_id", deviceID, "error", err)

		// 发布连接失败事件
		dm.eventBus.PublishDeviceEvent(DeviceEvent{
			DeviceID:  deviceID,
			Type:      "connection_failed",
			Timestamp: time.Now(),
			Data:      map[string]interface{}{"error": err.Error()},
		})

		return err
	}

	// 连接成功
	device.Info.Status = StatusConnected
	device.Info.ErrorMsg = ""
	device.Info.Metrics.ConnectTime = time.Now()
	device.Info.Metrics.LastActivity = time.Now()
	device.Info.Metrics.ResponseTimeMs = float64(duration.Nanoseconds()) / 1e6
	device.retryCount = 0
	device.lastError = nil

	dm.logger.Info("设备连接成功", "device_id", deviceID, "duration_ms", duration.Milliseconds())

	// 发布连接成功事件
	dm.eventBus.PublishDeviceEvent(DeviceEvent{
		DeviceID:  deviceID,
		Type:      "connected",
		Timestamp: time.Now(),
		Data:      device.Info,
	})

	// 启动健康检查
	if dm.config.AutoReconnect {
		go dm.startHealthCheck(device)
	}

	return nil
}

// DisconnectDevice 断开设备连接
func (dm *DeviceManager) DisconnectDevice(deviceID string) error {
	dm.mutex.RLock()
	device, exists := dm.devices[deviceID]
	dm.mutex.RUnlock()

	if !exists {
		return fmt.Errorf("设备不存在: %s", deviceID)
	}

	device.mutex.Lock()
	defer device.mutex.Unlock()

	// 停止健康检查
	if device.isRunning {
		close(device.stopChan)
		device.isRunning = false
	}

	err := device.Client.Disconnect()
	if err != nil {
		device.Info.Status = StatusError
		device.Info.ErrorMsg = err.Error()
		return err
	}

	device.Info.Status = StatusDisconnected
	device.Info.ErrorMsg = ""
	device.Info.LastUpdate = time.Now()

	dm.logger.Info("设备断开连接", "device_id", deviceID)

	// 发布断开连接事件
	dm.eventBus.PublishDeviceEvent(DeviceEvent{
		DeviceID:  deviceID,
		Type:      "disconnected",
		Timestamp: time.Now(),
		Data:      device.Info,
	})

	return nil
}

// GetDevice 获取设备信息
func (dm *DeviceManager) GetDevice(deviceID string) (*DeviceInfo, error) {
	dm.mutex.RLock()
	device, exists := dm.devices[deviceID]
	dm.mutex.RUnlock()

	if !exists {
		return nil, fmt.Errorf("设备不存在: %s", deviceID)
	}

	device.mutex.RLock()
	defer device.mutex.RUnlock()

	info := device.Info
	return &info, nil
}

// GetAllDevices 获取所有设备信息
func (dm *DeviceManager) GetAllDevices() []DeviceInfo {
	dm.mutex.RLock()
	defer dm.mutex.RUnlock()

	devices := make([]DeviceInfo, 0, len(dm.devices))
	for _, device := range dm.devices {
		device.mutex.RLock()
		devices = append(devices, device.Info)
		device.mutex.RUnlock()
	}

	return devices
}

// GetDevicesByType 根据类型获取设备
func (dm *DeviceManager) GetDevicesByType(deviceType DeviceType) []DeviceInfo {
	dm.mutex.RLock()
	defer dm.mutex.RUnlock()

	devices := make([]DeviceInfo, 0)
	for _, device := range dm.devices {
		device.mutex.RLock()
		if device.Info.Type == deviceType {
			devices = append(devices, device.Info)
		}
		device.mutex.RUnlock()
	}

	return devices
}

// GetDeviceClient 获取设备客户端（用于特定操作）
func (dm *DeviceManager) GetDeviceClient(deviceID string) (DeviceClient, error) {
	dm.mutex.RLock()
	device, exists := dm.devices[deviceID]
	dm.mutex.RUnlock()

	if !exists {
		return nil, fmt.Errorf("设备不存在: %s", deviceID)
	}

	return device.Client, nil
}

// GetPLCClient 获取PLC客户端
func (dm *DeviceManager) GetPLCClient(deviceID string) (*plc.VLMPLCClient, error) {
	client, err := dm.GetDeviceClient(deviceID)
	if err != nil {
		return nil, err
	}

	if adapter, ok := client.(*PLCClientAdapter); ok {
		return adapter.client, nil
	}

	return nil, fmt.Errorf("设备不是PLC类型: %s", deviceID)
}

// GetLaserClient 获取激光设备客户端
func (dm *DeviceManager) GetLaserClient(deviceID string) (*laser.LaserClient, error) {
	client, err := dm.GetDeviceClient(deviceID)
	if err != nil {
		return nil, err
	}

	if adapter, ok := client.(*LaserClientAdapter); ok {
		return adapter.client, nil
	}

	return nil, fmt.Errorf("设备不是激光类型: %s", deviceID)
}

// GetLEDClient 获取LED显示屏客户端
func (dm *DeviceManager) GetLEDClient(deviceID string) (*led.LEDClient, error) {
	client, err := dm.GetDeviceClient(deviceID)
	if err != nil {
		return nil, err
	}

	if adapter, ok := client.(*LEDClientAdapter); ok {
		return adapter.client, nil
	}

	return nil, fmt.Errorf("设备不是LED类型: %s", deviceID)
}

// GetGratingClient 获取光栅测量设备客户端
func (dm *DeviceManager) GetGratingClient(deviceID string) (*grating.GratingClient, error) {
	client, err := dm.GetDeviceClient(deviceID)
	if err != nil {
		return nil, err
	}

	if adapter, ok := client.(*GratingClientAdapter); ok {
		return adapter.client, nil
	}

	return nil, fmt.Errorf("设备不是光栅测量类型: %s", deviceID)
}

// startHealthCheck 启动健康检查
func (dm *DeviceManager) startHealthCheck(device *ManagedDevice) {
	device.mutex.Lock()
	if device.isRunning {
		device.mutex.Unlock()
		return
	}
	device.isRunning = true
	device.stopChan = make(chan struct{})
	device.mutex.Unlock()

	ticker := time.NewTicker(dm.config.HealthCheckInterval)
	defer ticker.Stop()

	for {
		select {
		case <-device.stopChan:
			return
		case <-ticker.C:
			dm.performHealthCheck(device)
		}
	}
}

// performHealthCheck 执行健康检查
func (dm *DeviceManager) performHealthCheck(device *ManagedDevice) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	device.mutex.Lock()
	deviceID := device.Info.ID
	device.mutex.Unlock()

	start := time.Now()
	err := device.Client.Ping(ctx)
	duration := time.Since(start)

	device.mutex.Lock()
	defer device.mutex.Unlock()

	device.Info.Metrics.RequestCount++
	device.Info.Metrics.LastActivity = time.Now()
	device.Info.Metrics.ResponseTimeMs = float64(duration.Nanoseconds()) / 1e6

	if err != nil {
		device.Info.Metrics.ErrorCount++
		device.lastError = err
		device.retryCount++

		if device.Info.Status == StatusConnected {
			device.Info.Status = StatusError
			device.Info.ErrorMsg = err.Error()

			dm.logger.Warn("设备健康检查失败", "device_id", deviceID, "error", err)

			// 发布健康检查失败事件
			dm.eventBus.PublishDeviceEvent(DeviceEvent{
				DeviceID:  deviceID,
				Type:      "health_check_failed",
				Timestamp: time.Now(),
				Data:      map[string]interface{}{"error": err.Error()},
			})

			// 尝试重新连接
			if dm.config.AutoReconnect && device.retryCount <= dm.config.MaxRetries {
				go dm.attemptReconnect(device)
			}
		}
	} else {
		// 健康检查成功
		if device.Info.Status != StatusConnected {
			device.Info.Status = StatusConnected
			device.Info.ErrorMsg = ""
			device.retryCount = 0

			// 发布恢复连接事件
			dm.eventBus.PublishDeviceEvent(DeviceEvent{
				DeviceID:  deviceID,
				Type:      "reconnected",
				Timestamp: time.Now(),
				Data:      device.Info,
			})
		}
	}

	device.Info.LastUpdate = time.Now()
}

// attemptReconnect 尝试重新连接
func (dm *DeviceManager) attemptReconnect(device *ManagedDevice) {
	time.Sleep(dm.config.ReconnectInterval)

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	device.mutex.RLock()
	deviceID := device.Info.ID
	device.mutex.RUnlock()

	dm.logger.Info("尝试重新连接设备", "device_id", deviceID, "retry_count", device.retryCount)

	err := dm.ConnectDevice(ctx, deviceID)
	if err != nil {
		dm.logger.Error("设备重新连接失败", "device_id", deviceID, "error", err)
	}
}

// Shutdown 关闭设备管理器
func (dm *DeviceManager) Shutdown() error {
	dm.mutex.Lock()
	defer dm.mutex.Unlock()

	dm.logger.Info("正在关闭设备管理器")

	for deviceID, device := range dm.devices {
		device.mutex.Lock()
		if device.isRunning {
			close(device.stopChan)
			device.isRunning = false
		}

		if device.Client.IsConnected() {
			err := device.Client.Disconnect()
			if err != nil {
				dm.logger.Error("关闭设备连接失败", "device_id", deviceID, "error", err)
			}
		}
		device.mutex.Unlock()
	}

	dm.logger.Info("设备管理器已关闭")
	return nil
}