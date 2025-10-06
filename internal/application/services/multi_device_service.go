package services

import (
	"context"
	"fmt"
	"sync"
	"time"

	"go-backend/internal/domain/device/entity"
	"go-backend/internal/infrastructure/external/plc"
)

// MultiDeviceService 多设备管理服务
type MultiDeviceService struct {
	deviceManager    *entity.MultiDeviceManager
	plcClientFactory PLCClientFactory
	hardwareManagers map[string]*HardwareManager
	syncScheduler    *SyncScheduler
	heartbeatManager *HeartbeatManager
	mutex            sync.RWMutex
}

// PLCClientFactory PLC客户端工厂
type PLCClientFactory interface {
	CreatePLCClient(deviceID string, config map[string]interface{}) (*plc.VLMPLCClient, error)
	GetPLCClient(deviceID string) (*plc.VLMPLCClient, error)
	ClosePLCClient(deviceID string) error
}

// HardwareManager 硬件管理器 - 管理单个VLM设备的所有硬件驱动
type HardwareManager struct {
	DeviceID          string
	PLCClient         *plc.VLMPLCClient
	LaserController   LaserController
	LEDController     LEDController
	GratingController GratingController
	IsInitialized     bool
	LastUpdate        time.Time
	mutex             sync.RWMutex
}

// LaserController 激光控制器接口
type LaserController interface {
	Connect(config map[string]interface{}) error
	Disconnect() error
	Calibrate() error
	GetPosition(pointID string) (x, y float64, err error)
	SetPosition(pointID string, x, y float64) error
	IsConnected() bool
	GetStatus() entity.DriverStatus
}

// LEDController LED控制器接口
type LEDController interface {
	Connect(config map[string]interface{}) error
	Disconnect() error
	DisplayText(displayID string, text string, mode entity.LEDDisplayMode) error
	ClearDisplay(displayID string) error
	SetBrightness(displayID string, brightness int) error
	IsConnected() bool
	GetStatus() entity.DriverStatus
}

// GratingController 光栅控制器接口
type GratingController interface {
	Connect(config map[string]interface{}) error
	Disconnect() error
	MeasureHeight(sensorID string) (height float64, err error)
	Calibrate(sensorID string) error
	GetMeasurementRange() (min, max float64)
	IsConnected() bool
	GetStatus() entity.DriverStatus
}

// SyncScheduler 同步调度器
type SyncScheduler struct {
	enabled   bool
	interval  time.Duration
	ticker    *time.Ticker
	stopCh    chan struct{}
	isRunning bool
	service   *MultiDeviceService
	mutex     sync.RWMutex
}

// HeartbeatManager 心跳管理器
type HeartbeatManager struct {
	enabled   bool
	interval  time.Duration
	ticker    *time.Ticker
	stopCh    chan struct{}
	isRunning bool
	service   *MultiDeviceService
	mutex     sync.RWMutex
}

// NewMultiDeviceService 创建多设备管理服务
func NewMultiDeviceService(
	deviceManager *entity.MultiDeviceManager,
	plcClientFactory PLCClientFactory,
) *MultiDeviceService {
	service := &MultiDeviceService{
		deviceManager:    deviceManager,
		plcClientFactory: plcClientFactory,
		hardwareManagers: make(map[string]*HardwareManager),
	}

	// 初始化同步调度器
	service.syncScheduler = &SyncScheduler{
		enabled:  true,
		interval: 30 * time.Minute, // 默认30分钟同步一次
		service:  service,
		stopCh:   make(chan struct{}),
	}

	// 初始化心跳管理器
	service.heartbeatManager = &HeartbeatManager{
		enabled:  true,
		interval: 30 * time.Second, // 默认30秒心跳一次
		service:  service,
		stopCh:   make(chan struct{}),
	}

	return service
}

// 设备管理接口

// RegisterVLMDevice 注册VLM设备
func (mds *MultiDeviceService) RegisterVLMDevice(ctx context.Context, request RegisterVLMDeviceRequest) (*RegisterVLMDeviceResponse, error) {
	mds.mutex.Lock()
	defer mds.mutex.Unlock()

	// 创建VLM设备实体
	device := entity.VLMDevice{
		ID:           request.DeviceID,
		Name:         request.DeviceName,
		SerialNumber: request.SerialNumber,
		Location:     request.Location,
		Status:       entity.VLMDeviceStatusActive,
		NetworkInfo: entity.VLMNetworkInfo{
			IPAddress:   request.NetworkInfo.IPAddress,
			Port:        request.NetworkInfo.Port,
			MACAddress:  request.NetworkInfo.MACAddress,
			IsReachable: true,
		},
		HardwareDrivers: entity.HardwareDrivers{
			PLCDriver: entity.PLCDriverInfo{
				Enabled:   request.HardwareConfig.PLCEnabled,
				IPAddress: request.HardwareConfig.PLCIPAddress,
				Port:      request.HardwareConfig.PLCPort,
				Protocol:  "modbus_tcp",
				Status:    entity.DriverStatusDisconnected,
				Config:    request.HardwareConfig.PLCConfig,
			},
			LaserDriver: entity.LaserDriverInfo{
				Enabled:       request.HardwareConfig.LaserEnabled,
				DeviceAddress: request.HardwareConfig.LaserAddress,
				Precision:     request.HardwareConfig.LaserPrecision,
				Status:        entity.DriverStatusDisconnected,
				Config:        request.HardwareConfig.LaserConfig,
			},
			LEDDriver: entity.LEDDriverInfo{
				Enabled:      request.HardwareConfig.LEDEnabled,
				DisplayCount: request.HardwareConfig.LEDDisplayCount,
				MaxChars:     request.HardwareConfig.LEDMaxChars,
				SupportModes: []entity.LEDDisplayMode{entity.LEDDisplayModeFixed, entity.LEDDisplayModeScroll},
				Status:       entity.DriverStatusDisconnected,
				Config:       request.HardwareConfig.LEDConfig,
			},
			GratingDriver: entity.GratingDriverInfo{
				Enabled:     request.HardwareConfig.GratingEnabled,
				SensorCount: request.HardwareConfig.GratingSensorCount,
				MeasurementRange: entity.MeasurementRange{
					MinHeight: request.HardwareConfig.GratingMinHeight,
					MaxHeight: request.HardwareConfig.GratingMaxHeight,
				},
				Accuracy:     request.HardwareConfig.GratingAccuracy,
				SamplingRate: request.HardwareConfig.GratingSamplingRate,
				Status:       entity.DriverStatusDisconnected,
				Config:       request.HardwareConfig.GratingConfig,
			},
		},
		OfflineBuffer: entity.VLMOfflineBuffer{
			MaxSize:    1000, // 默认最大缓存1000条
			SyncStatus: entity.OfflineSyncStatusIdle,
		},
		LoadInfo: entity.VLMLoadInfo{
			MaxConnections: request.MaxConnections,
			LoadScore:      1.0, // 初始满分
		},
		IsOnline:  true,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	// 添加到设备管理器
	err := mds.deviceManager.AddVLMDevice(device)
	if err != nil {
		return nil, fmt.Errorf("failed to register device: %w", err)
	}

	// 初始化硬件管理器
	err = mds.initializeHardwareManager(device.ID)
	if err != nil {
		return nil, fmt.Errorf("failed to initialize hardware manager: %w", err)
	}

	response := &RegisterVLMDeviceResponse{
		DeviceID:     device.ID,
		Status:       "registered",
		Message:      "Device registered successfully",
		RegisteredAt: time.Now(),
	}

	return response, nil
}

// initializeHardwareManager 初始化硬件管理器
func (mds *MultiDeviceService) initializeHardwareManager(deviceID string) error {
	device, exists := mds.deviceManager.VLMDevices[deviceID]
	if !exists {
		return fmt.Errorf("device %s not found", deviceID)
	}

	hardwareManager := &HardwareManager{
		DeviceID:   deviceID,
		LastUpdate: time.Now(),
	}

	// 初始化PLC客户端
	if device.HardwareDrivers.PLCDriver.Enabled {
		plcClient, err := mds.plcClientFactory.CreatePLCClient(deviceID, device.HardwareDrivers.PLCDriver.Config)
		if err != nil {
			return fmt.Errorf("failed to create PLC client: %w", err)
		}
		hardwareManager.PLCClient = plcClient
		device.HardwareDrivers.PLCDriver.Status = entity.DriverStatusConnected
	}

	// 初始化激光控制器
	if device.HardwareDrivers.LaserDriver.Enabled {
		laserController := NewLaserController() // 实现具体的激光控制器
		err := laserController.Connect(device.HardwareDrivers.LaserDriver.Config)
		if err != nil {
			return fmt.Errorf("failed to connect laser controller: %w", err)
		}
		hardwareManager.LaserController = laserController
		device.HardwareDrivers.LaserDriver.Status = entity.DriverStatusConnected
	}

	// 初始化LED控制器
	if device.HardwareDrivers.LEDDriver.Enabled {
		ledController := NewLEDController() // 实现具体的LED控制器
		err := ledController.Connect(device.HardwareDrivers.LEDDriver.Config)
		if err != nil {
			return fmt.Errorf("failed to connect LED controller: %w", err)
		}
		hardwareManager.LEDController = ledController
		device.HardwareDrivers.LEDDriver.Status = entity.DriverStatusConnected
	}

	// 初始化光栅控制器
	if device.HardwareDrivers.GratingDriver.Enabled {
		gratingController := NewGratingController() // 实现具体的光栅控制器
		err := gratingController.Connect(device.HardwareDrivers.GratingDriver.Config)
		if err != nil {
			return fmt.Errorf("failed to connect grating controller: %w", err)
		}
		hardwareManager.GratingController = gratingController
		device.HardwareDrivers.GratingDriver.Status = entity.DriverStatusConnected
	}

	hardwareManager.IsInitialized = true
	mds.hardwareManagers[deviceID] = hardwareManager

	return nil
}

// 硬件控制接口

// ControlLaser 控制激光
func (mds *MultiDeviceService) ControlLaser(ctx context.Context, request LaserControlRequest) (*LaserControlResponse, error) {
	// 选择设备（负载均衡）
	selectedDevice, err := mds.deviceManager.SelectActiveDevice()
	if err != nil {
		return nil, fmt.Errorf("failed to select device: %w", err)
	}

	// 如果指定了设备ID，则使用指定设备
	if request.DeviceID != "" {
		if device, exists := mds.deviceManager.VLMDevices[request.DeviceID]; exists && device.IsOnline {
			selectedDevice = device
		} else {
			return nil, fmt.Errorf("specified device %s is not available", request.DeviceID)
		}
	}

	// 获取硬件管理器
	hardwareManager, exists := mds.hardwareManagers[selectedDevice.ID]
	if !exists || hardwareManager.LaserController == nil {
		return nil, fmt.Errorf("laser controller not available for device %s", selectedDevice.ID)
	}

	// 执行激光操作
	var result LaserControlResponse
	result.DeviceID = selectedDevice.ID
	result.Timestamp = time.Now()

	switch request.Operation {
	case "get_position":
		x, y, err := hardwareManager.LaserController.GetPosition(request.PointID)
		if err != nil {
			return nil, fmt.Errorf("failed to get laser position: %w", err)
		}
		result.Success = true
		result.Data = map[string]interface{}{
			"x": x,
			"y": y,
		}
	case "set_position":
		err := hardwareManager.LaserController.SetPosition(request.PointID, request.X, request.Y)
		if err != nil {
			return nil, fmt.Errorf("failed to set laser position: %w", err)
		}
		result.Success = true
		result.Message = "Position set successfully"
	case "calibrate":
		err := hardwareManager.LaserController.Calibrate()
		if err != nil {
			return nil, fmt.Errorf("failed to calibrate laser: %w", err)
		}
		result.Success = true
		result.Message = "Calibration completed"
	default:
		return nil, fmt.Errorf("unsupported laser operation: %s", request.Operation)
	}

	// 记录操作到离线缓存（如果需要）
	if mds.deviceManager.Configuration.OfflineModeEnabled {
		operationData := map[string]interface{}{
			"operation": request.Operation,
			"point_id":  request.PointID,
			"x":         request.X,
			"y":         request.Y,
			"result":    result,
		}
		mds.deviceManager.AddOfflineData(selectedDevice.ID, entity.OfflineDataTypeOperation, operationData)
	}

	return &result, nil
}

// ControlLED 控制LED显示
func (mds *MultiDeviceService) ControlLED(ctx context.Context, request LEDControlRequest) (*LEDControlResponse, error) {
	// 选择设备（负载均衡）
	selectedDevice, err := mds.deviceManager.SelectActiveDevice()
	if err != nil {
		return nil, fmt.Errorf("failed to select device: %w", err)
	}

	// 如果指定了设备ID，则使用指定设备
	if request.DeviceID != "" {
		if device, exists := mds.deviceManager.VLMDevices[request.DeviceID]; exists && device.IsOnline {
			selectedDevice = device
		} else {
			return nil, fmt.Errorf("specified device %s is not available", request.DeviceID)
		}
	}

	// 获取硬件管理器
	hardwareManager, exists := mds.hardwareManagers[selectedDevice.ID]
	if !exists || hardwareManager.LEDController == nil {
		return nil, fmt.Errorf("LED controller not available for device %s", selectedDevice.ID)
	}

	// 执行LED操作
	var result LEDControlResponse
	result.DeviceID = selectedDevice.ID
	result.Timestamp = time.Now()

	switch request.Operation {
	case "display_text":
		err := hardwareManager.LEDController.DisplayText(request.DisplayID, request.Text, entity.LEDDisplayMode(request.Mode))
		if err != nil {
			return nil, fmt.Errorf("failed to display text: %w", err)
		}
		result.Success = true
		result.Message = "Text displayed successfully"
	case "clear_display":
		err := hardwareManager.LEDController.ClearDisplay(request.DisplayID)
		if err != nil {
			return nil, fmt.Errorf("failed to clear display: %w", err)
		}
		result.Success = true
		result.Message = "Display cleared successfully"
	case "set_brightness":
		err := hardwareManager.LEDController.SetBrightness(request.DisplayID, request.Brightness)
		if err != nil {
			return nil, fmt.Errorf("failed to set brightness: %w", err)
		}
		result.Success = true
		result.Message = "Brightness set successfully"
	default:
		return nil, fmt.Errorf("unsupported LED operation: %s", request.Operation)
	}

	// 记录操作到离线缓存
	if mds.deviceManager.Configuration.OfflineModeEnabled {
		operationData := map[string]interface{}{
			"operation":  request.Operation,
			"display_id": request.DisplayID,
			"text":       request.Text,
			"mode":       request.Mode,
			"brightness": request.Brightness,
			"result":     result,
		}
		mds.deviceManager.AddOfflineData(selectedDevice.ID, entity.OfflineDataTypeOperation, operationData)
	}

	return &result, nil
}

// ControlGrating 控制光栅测量
func (mds *MultiDeviceService) ControlGrating(ctx context.Context, request GratingControlRequest) (*GratingControlResponse, error) {
	// 选择设备（负载均衡）
	selectedDevice, err := mds.deviceManager.SelectActiveDevice()
	if err != nil {
		return nil, fmt.Errorf("failed to select device: %w", err)
	}

	// 如果指定了设备ID，则使用指定设备
	if request.DeviceID != "" {
		if device, exists := mds.deviceManager.VLMDevices[request.DeviceID]; exists && device.IsOnline {
			selectedDevice = device
		} else {
			return nil, fmt.Errorf("specified device %s is not available", request.DeviceID)
		}
	}

	// 获取硬件管理器
	hardwareManager, exists := mds.hardwareManagers[selectedDevice.ID]
	if !exists || hardwareManager.GratingController == nil {
		return nil, fmt.Errorf("grating controller not available for device %s", selectedDevice.ID)
	}

	// 执行光栅操作
	var result GratingControlResponse
	result.DeviceID = selectedDevice.ID
	result.Timestamp = time.Now()

	switch request.Operation {
	case "measure_height":
		height, err := hardwareManager.GratingController.MeasureHeight(request.SensorID)
		if err != nil {
			return nil, fmt.Errorf("failed to measure height: %w", err)
		}
		result.Success = true
		result.Height = height
		result.Message = "Height measured successfully"
	case "calibrate":
		err := hardwareManager.GratingController.Calibrate(request.SensorID)
		if err != nil {
			return nil, fmt.Errorf("failed to calibrate grating: %w", err)
		}
		result.Success = true
		result.Message = "Calibration completed"
	case "get_range":
		min, max := hardwareManager.GratingController.GetMeasurementRange()
		result.Success = true
		result.Data = map[string]interface{}{
			"min_height": min,
			"max_height": max,
		}
	default:
		return nil, fmt.Errorf("unsupported grating operation: %s", request.Operation)
	}

	// 记录操作到离线缓存
	if mds.deviceManager.Configuration.OfflineModeEnabled {
		operationData := map[string]interface{}{
			"operation": request.Operation,
			"sensor_id": request.SensorID,
			"result":    result,
		}
		mds.deviceManager.AddOfflineData(selectedDevice.ID, entity.OfflineDataTypeOperation, operationData)
	}

	return &result, nil
}

// 生命周期管理

// Start 启动多设备服务
func (mds *MultiDeviceService) Start(ctx context.Context) error {
	// 启动心跳管理器
	err := mds.heartbeatManager.Start()
	if err != nil {
		return fmt.Errorf("failed to start heartbeat manager: %w", err)
	}

	// 启动同步调度器
	err = mds.syncScheduler.Start()
	if err != nil {
		return fmt.Errorf("failed to start sync scheduler: %w", err)
	}

	return nil
}

// Stop 停止多设备服务
func (mds *MultiDeviceService) Stop(ctx context.Context) error {
	// 停止心跳管理器
	mds.heartbeatManager.Stop()

	// 停止同步调度器
	mds.syncScheduler.Stop()

	// 关闭所有硬件管理器
	for deviceID, hardwareManager := range mds.hardwareManagers {
		mds.closeHardwareManager(deviceID, hardwareManager)
	}

	return nil
}

// closeHardwareManager 关闭硬件管理器
func (mds *MultiDeviceService) closeHardwareManager(deviceID string, hardwareManager *HardwareManager) {
	if hardwareManager.PLCClient != nil {
		mds.plcClientFactory.ClosePLCClient(deviceID)
	}
	if hardwareManager.LaserController != nil {
		hardwareManager.LaserController.Disconnect()
	}
	if hardwareManager.LEDController != nil {
		hardwareManager.LEDController.Disconnect()
	}
	if hardwareManager.GratingController != nil {
		hardwareManager.GratingController.Disconnect()
	}
}

// 心跳管理器方法

// Start 启动心跳管理器
func (hm *HeartbeatManager) Start() error {
	hm.mutex.Lock()
	defer hm.mutex.Unlock()

	if hm.isRunning {
		return nil
	}

	hm.ticker = time.NewTicker(hm.interval)
	hm.isRunning = true

	go hm.run()
	return nil
}

// Stop 停止心跳管理器
func (hm *HeartbeatManager) Stop() {
	hm.mutex.Lock()
	defer hm.mutex.Unlock()

	if !hm.isRunning {
		return
	}

	if hm.ticker != nil {
		hm.ticker.Stop()
	}

	close(hm.stopCh)
	hm.isRunning = false
}

// run 运行心跳检查
func (hm *HeartbeatManager) run() {
	for {
		select {
		case <-hm.ticker.C:
			hm.performHeartbeatCheck()
		case <-hm.stopCh:
			return
		}
	}
}

// performHeartbeatCheck 执行心跳检查
func (hm *HeartbeatManager) performHeartbeatCheck() {
	for deviceID, device := range hm.service.deviceManager.VLMDevices {
		// 检查设备心跳超时
		if time.Since(device.LastHeartbeat) > hm.service.deviceManager.Configuration.HeartbeatInterval*2 {
			// 设备离线
			device.IsOnline = false
			device.Status = entity.VLMDeviceStatusOffline

			// 记录离线事件
			offlineData := map[string]interface{}{
				"event":          "device_offline",
				"last_heartbeat": device.LastHeartbeat,
				"offline_time":   time.Now(),
			}
			hm.service.deviceManager.AddOfflineData(deviceID, entity.OfflineDataTypeAlerts, offlineData)
		}
	}
}

// 同步调度器方法

// Start 启动同步调度器
func (ss *SyncScheduler) Start() error {
	ss.mutex.Lock()
	defer ss.mutex.Unlock()

	if ss.isRunning {
		return nil
	}

	ss.ticker = time.NewTicker(ss.interval)
	ss.isRunning = true

	go ss.run()
	return nil
}

// Stop 停止同步调度器
func (ss *SyncScheduler) Stop() {
	ss.mutex.Lock()
	defer ss.mutex.Unlock()

	if !ss.isRunning {
		return
	}

	if ss.ticker != nil {
		ss.ticker.Stop()
	}

	close(ss.stopCh)
	ss.isRunning = false
}

// run 运行同步调度
func (ss *SyncScheduler) run() {
	for {
		select {
		case <-ss.ticker.C:
			ss.performSync()
		case <-ss.stopCh:
			return
		}
	}
}

// performSync 执行同步
func (ss *SyncScheduler) performSync() {
	// 使用带超时的context,避免同步任务无限期阻塞
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()

	err := ss.service.deviceManager.SyncOfflineDataToUpstream(ctx)
	if err != nil {
		// 记录同步错误
		fmt.Printf("Sync error: %v\n", err)
	}
}

// 请求和响应类型定义

type RegisterVLMDeviceRequest struct {
	DeviceID       string                `json:"device_id"`
	DeviceName     string                `json:"device_name"`
	SerialNumber   string                `json:"serial_number"`
	Location       string                `json:"location"`
	NetworkInfo    NetworkInfoRequest    `json:"network_info"`
	HardwareConfig HardwareConfigRequest `json:"hardware_config"`
	MaxConnections int                   `json:"max_connections"`
}

type NetworkInfoRequest struct {
	IPAddress  string `json:"ip_address"`
	Port       int    `json:"port"`
	MACAddress string `json:"mac_address"`
}

type HardwareConfigRequest struct {
	PLCEnabled          bool                   `json:"plc_enabled"`
	PLCIPAddress        string                 `json:"plc_ip_address"`
	PLCPort             int                    `json:"plc_port"`
	PLCConfig           map[string]interface{} `json:"plc_config"`
	LaserEnabled        bool                   `json:"laser_enabled"`
	LaserAddress        string                 `json:"laser_address"`
	LaserPrecision      float64                `json:"laser_precision"`
	LaserConfig         map[string]interface{} `json:"laser_config"`
	LEDEnabled          bool                   `json:"led_enabled"`
	LEDDisplayCount     int                    `json:"led_display_count"`
	LEDMaxChars         int                    `json:"led_max_chars"`
	LEDConfig           map[string]interface{} `json:"led_config"`
	GratingEnabled      bool                   `json:"grating_enabled"`
	GratingSensorCount  int                    `json:"grating_sensor_count"`
	GratingMinHeight    float64                `json:"grating_min_height"`
	GratingMaxHeight    float64                `json:"grating_max_height"`
	GratingAccuracy     float64                `json:"grating_accuracy"`
	GratingSamplingRate int                    `json:"grating_sampling_rate"`
	GratingConfig       map[string]interface{} `json:"grating_config"`
}

type RegisterVLMDeviceResponse struct {
	DeviceID     string    `json:"device_id"`
	Status       string    `json:"status"`
	Message      string    `json:"message"`
	RegisteredAt time.Time `json:"registered_at"`
}

type LaserControlRequest struct {
	DeviceID  string  `json:"device_id,omitempty"`
	Operation string  `json:"operation"`
	PointID   string  `json:"point_id,omitempty"`
	X         float64 `json:"x,omitempty"`
	Y         float64 `json:"y,omitempty"`
}

type LaserControlResponse struct {
	DeviceID  string                 `json:"device_id"`
	Success   bool                   `json:"success"`
	Message   string                 `json:"message,omitempty"`
	Data      map[string]interface{} `json:"data,omitempty"`
	Timestamp time.Time              `json:"timestamp"`
}

type LEDControlRequest struct {
	DeviceID   string `json:"device_id,omitempty"`
	Operation  string `json:"operation"`
	DisplayID  string `json:"display_id"`
	Text       string `json:"text,omitempty"`
	Mode       string `json:"mode,omitempty"`
	Brightness int    `json:"brightness,omitempty"`
}

type LEDControlResponse struct {
	DeviceID  string    `json:"device_id"`
	Success   bool      `json:"success"`
	Message   string    `json:"message,omitempty"`
	Timestamp time.Time `json:"timestamp"`
}

type GratingControlRequest struct {
	DeviceID  string `json:"device_id,omitempty"`
	Operation string `json:"operation"`
	SensorID  string `json:"sensor_id,omitempty"`
}

type GratingControlResponse struct {
	DeviceID  string                 `json:"device_id"`
	Success   bool                   `json:"success"`
	Message   string                 `json:"message,omitempty"`
	Height    float64                `json:"height,omitempty"`
	Data      map[string]interface{} `json:"data,omitempty"`
	Timestamp time.Time              `json:"timestamp"`
}

// 硬件控制器实现（简化版本，实际应该根据具体硬件实现）

func NewLaserController() LaserController {
	return &DefaultLaserController{}
}

func NewLEDController() LEDController {
	return &DefaultLEDController{}
}

func NewGratingController() GratingController {
	return &DefaultGratingController{}
}

type DefaultLaserController struct{}

func (c *DefaultLaserController) Connect(config map[string]interface{}) error { return nil }
func (c *DefaultLaserController) Disconnect() error                           { return nil }
func (c *DefaultLaserController) Calibrate() error                            { return nil }
func (c *DefaultLaserController) GetPosition(pointID string) (x, y float64, err error) {
	return 0, 0, nil
}
func (c *DefaultLaserController) SetPosition(pointID string, x, y float64) error { return nil }
func (c *DefaultLaserController) IsConnected() bool                              { return true }
func (c *DefaultLaserController) GetStatus() entity.DriverStatus                 { return entity.DriverStatusConnected }

type DefaultLEDController struct{}

func (c *DefaultLEDController) Connect(config map[string]interface{}) error { return nil }
func (c *DefaultLEDController) Disconnect() error                           { return nil }
func (c *DefaultLEDController) DisplayText(displayID string, text string, mode entity.LEDDisplayMode) error {
	return nil
}
func (c *DefaultLEDController) ClearDisplay(displayID string) error                  { return nil }
func (c *DefaultLEDController) SetBrightness(displayID string, brightness int) error { return nil }
func (c *DefaultLEDController) IsConnected() bool                                    { return true }
func (c *DefaultLEDController) GetStatus() entity.DriverStatus                       { return entity.DriverStatusConnected }

type DefaultGratingController struct{}

func (c *DefaultGratingController) Connect(config map[string]interface{}) error { return nil }
func (c *DefaultGratingController) Disconnect() error                           { return nil }
func (c *DefaultGratingController) MeasureHeight(sensorID string) (height float64, err error) {
	return 45.8, nil
}
func (c *DefaultGratingController) Calibrate(sensorID string) error         { return nil }
func (c *DefaultGratingController) GetMeasurementRange() (min, max float64) { return 0, 2000 }
func (c *DefaultGratingController) IsConnected() bool                       { return true }
func (c *DefaultGratingController) GetStatus() entity.DriverStatus {
	return entity.DriverStatusConnected
}
