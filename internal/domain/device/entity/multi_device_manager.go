package entity

import (
	"context"
	"fmt"
	"sync"
	"time"
)

// MultiDeviceManager 多设备管理器 - 默认单机管理，支持扩展到多VLM设备
type MultiDeviceManager struct {
	ID              string                 `json:"id" gorm:"primaryKey"`
	Name            string                 `json:"name"`               // 管理器名称
	CurrentDevice   *VLMDevice             `json:"current_device"`     // 当前关联的VLM设备（默认单机模式）
	VLMDevices      map[string]*VLMDevice  `json:"vlm_devices"`        // VLM设备映射（扩展模式）
	OperationMode   DeviceOperationMode    `json:"operation_mode"`     // 操作模式
	DeviceRegistry  DeviceRegistry         `json:"device_registry"`    // 设备注册表
	LoadBalancer    SimpleLoadBalancer     `json:"load_balancer"`      // 简单负载均衡（多设备时启用）
	OfflineManager  OfflineManager         `json:"offline_manager"`    // 离线管理器
	Configuration   MultiDeviceConfig      `json:"configuration"`      // 多设备配置
	Status          MultiDeviceStatus      `json:"status"`             // 管理器状态
	CreatedAt       time.Time              `json:"created_at"`
	UpdatedAt       time.Time              `json:"updated_at"`
	Metadata        map[string]interface{} `json:"metadata,omitempty"`
	mutex           sync.RWMutex           `json:"-"`
}

// VLMDevice VLM设备实体
type VLMDevice struct {
	ID               string                 `json:"id"`                // 设备ID
	Name             string                 `json:"name"`              // 设备名称
	SerialNumber     string                 `json:"serial_number"`     // 序列号
	Location         string                 `json:"location"`          // 位置
	Status           VLMDeviceStatus        `json:"status"`            // 设备状态
	NetworkInfo      VLMNetworkInfo         `json:"network_info"`      // 网络信息
	HardwareDrivers  HardwareDrivers        `json:"hardware_drivers"`  // 硬件驱动
	OfflineBuffer    VLMOfflineBuffer       `json:"offline_buffer"`    // 离线缓存
	LoadInfo         VLMLoadInfo            `json:"load_info"`         // 负载信息
	LastHeartbeat    time.Time              `json:"last_heartbeat"`    // 最后心跳
	IsOnline         bool                   `json:"is_online"`         // 是否在线
	CreatedAt        time.Time              `json:"created_at"`
	UpdatedAt        time.Time              `json:"updated_at"`
	Metadata         map[string]interface{} `json:"metadata,omitempty"`
}

// VLMDeviceStatus VLM设备状态
type VLMDeviceStatus string

const (
	VLMDeviceStatusActive      VLMDeviceStatus = "active"       // 活跃
	VLMDeviceStatusStandby     VLMDeviceStatus = "standby"      // 待机
	VLMDeviceStatusMaintenance VLMDeviceStatus = "maintenance"  // 维护中
	VLMDeviceStatusOffline     VLMDeviceStatus = "offline"      // 离线
	VLMDeviceStatusFault       VLMDeviceStatus = "fault"        // 故障
)

// VLMNetworkInfo VLM网络信息
type VLMNetworkInfo struct {
	IPAddress   string `json:"ip_address"`   // IP地址
	Port        int    `json:"port"`         // 端口
	MACAddress  string `json:"mac_address"`  // MAC地址
	Bandwidth   int64  `json:"bandwidth"`    // 带宽
	Latency     int    `json:"latency"`      // 延迟(ms)
	IsReachable bool   `json:"is_reachable"` // 是否可达
}

// HardwareDrivers 硬件驱动集合
type HardwareDrivers struct {
	PLCDriver     PLCDriverInfo     `json:"plc_driver"`     // PLC驱动
	LaserDriver   LaserDriverInfo   `json:"laser_driver"`   // 激光驱动
	LEDDriver     LEDDriverInfo     `json:"led_driver"`     // LED驱动
	GratingDriver GratingDriverInfo `json:"grating_driver"` // 光栅驱动
}

// PLCDriverInfo PLC驱动信息
type PLCDriverInfo struct {
	Enabled     bool               `json:"enabled"`      // 是否启用
	IPAddress   string             `json:"ip_address"`   // PLC IP地址
	Port        int                `json:"port"`         // PLC端口
	Protocol    string             `json:"protocol"`     // 协议类型 (Modbus TCP等)
	Status      DriverStatus       `json:"status"`       // 驱动状态
	LastConnect time.Time          `json:"last_connect"` // 最后连接时间
	Config      map[string]interface{} `json:"config"`   // 驱动配置
}

// LaserDriverInfo 激光驱动信息
type LaserDriverInfo struct {
	Enabled        bool               `json:"enabled"`         // 是否启用
	DeviceAddress  string             `json:"device_address"`  // 设备地址
	CalibrationData map[string]float64 `json:"calibration_data"` // 校准数据
	Precision      float64            `json:"precision"`       // 精度(mm)
	Status         DriverStatus       `json:"status"`          // 驱动状态
	LastCalibration time.Time         `json:"last_calibration"` // 最后校准时间
	Config         map[string]interface{} `json:"config"`      // 驱动配置
}

// LEDDriverInfo LED驱动信息
type LEDDriverInfo struct {
	Enabled      bool               `json:"enabled"`       // 是否启用
	DisplayCount int                `json:"display_count"` // 显示屏数量
	MaxChars     int                `json:"max_chars"`     // 最大字符数
	SupportModes []LEDDisplayMode   `json:"support_modes"` // 支持的显示模式
	Status       DriverStatus       `json:"status"`        // 驱动状态
	LastDisplay  time.Time          `json:"last_display"`  // 最后显示时间
	Config       map[string]interface{} `json:"config"`    // 驱动配置
}

// LEDDisplayMode LED显示模式
type LEDDisplayMode string

const (
	LEDDisplayModeFixed  LEDDisplayMode = "fixed"  // 固定显示
	LEDDisplayModeScroll LEDDisplayMode = "scroll" // 滚动显示
	LEDDisplayModeBlink  LEDDisplayMode = "blink"  // 闪烁显示
)

// GratingDriverInfo 光栅驱动信息
type GratingDriverInfo struct {
	Enabled           bool               `json:"enabled"`             // 是否启用
	SensorCount       int                `json:"sensor_count"`        // 传感器数量
	MeasurementRange  MeasurementRange   `json:"measurement_range"`   // 测量范围
	Accuracy          float64            `json:"accuracy"`            // 精度(mm)
	SamplingRate      int                `json:"sampling_rate"`       // 采样率(Hz)
	Status            DriverStatus       `json:"status"`              // 驱动状态
	LastMeasurement   time.Time          `json:"last_measurement"`    // 最后测量时间
	Config            map[string]interface{} `json:"config"`          // 驱动配置
}

// MeasurementRange 测量范围
type MeasurementRange struct {
	MinHeight float64 `json:"min_height"` // 最小高度(mm)
	MaxHeight float64 `json:"max_height"` // 最大高度(mm)
}

// DriverStatus 驱动状态
type DriverStatus string

const (
	DriverStatusConnected    DriverStatus = "connected"    // 已连接
	DriverStatusDisconnected DriverStatus = "disconnected" // 已断开
	DriverStatusError        DriverStatus = "error"        // 错误
	DriverStatusCalibrating  DriverStatus = "calibrating"  // 校准中
)

// VLMOfflineBuffer VLM离线缓存
type VLMOfflineBuffer struct {
	MaxSize     int                  `json:"max_size"`     // 最大缓存大小
	CurrentSize int                  `json:"current_size"` // 当前缓存大小
	DataBuffer  []OfflineDataItem    `json:"data_buffer"`  // 数据缓存
	SyncStatus  OfflineSyncStatus    `json:"sync_status"`  // 同步状态
	LastSync    time.Time            `json:"last_sync"`    // 最后同步时间
}

// OfflineDataItem 离线数据项
type OfflineDataItem struct {
	ID          string                 `json:"id"`           // 数据ID
	Type        OfflineDataType        `json:"type"`         // 数据类型
	DeviceID    string                 `json:"device_id"`    // 设备ID
	Data        map[string]interface{} `json:"data"`         // 数据内容
	Timestamp   time.Time              `json:"timestamp"`    // 时间戳
	Priority    int                    `json:"priority"`     // 优先级
	SyncAttempts int                   `json:"sync_attempts"` // 同步尝试次数
	Status      OfflineDataStatus      `json:"status"`       // 数据状态
}

// OfflineDataType 离线数据类型
type OfflineDataType string

const (
	OfflineDataTypeOperation OfflineDataType = "operation" // 操作数据
	OfflineDataTypeMetrics   OfflineDataType = "metrics"   // 指标数据
	OfflineDataTypeAlerts    OfflineDataType = "alerts"    // 告警数据
	OfflineDataTypeConfig    OfflineDataType = "config"    // 配置数据
)

// OfflineDataStatus 离线数据状态
type OfflineDataStatus string

const (
	OfflineDataStatusPending   OfflineDataStatus = "pending"   // 待同步
	OfflineDataStatusSyncing   OfflineDataStatus = "syncing"   // 同步中
	OfflineDataStatusCompleted OfflineDataStatus = "completed" // 已完成
	OfflineDataStatusFailed    OfflineDataStatus = "failed"    // 失败
)

// OfflineSyncStatus 离线同步状态
type OfflineSyncStatus string

const (
	OfflineSyncStatusIdle    OfflineSyncStatus = "idle"    // 空闲
	OfflineSyncStatusSyncing OfflineSyncStatus = "syncing" // 同步中
	OfflineSyncStatusError   OfflineSyncStatus = "error"   // 错误
)

// VLMLoadInfo VLM负载信息
type VLMLoadInfo struct {
	CurrentConnections int     `json:"current_connections"` // 当前连接数
	MaxConnections     int     `json:"max_connections"`     // 最大连接数
	CPUUsage           float64 `json:"cpu_usage"`           // CPU使用率
	MemoryUsage        float64 `json:"memory_usage"`        // 内存使用率
	ResponseTime       int     `json:"response_time"`       // 响应时间(ms)
	LoadScore          float64 `json:"load_score"`          // 负载评分(0-1)
}

// DeviceRegistry 设备注册表
type DeviceRegistry struct {
	RegisteredDevices map[string]DeviceRegistryEntry `json:"registered_devices"` // 注册设备
	AutoDiscovery     AutoDiscoveryConfig            `json:"auto_discovery"`     // 自动发现配置
	LastUpdate        time.Time                      `json:"last_update"`        // 最后更新时间
}

// DeviceRegistryEntry 设备注册条目
type DeviceRegistryEntry struct {
	DeviceID         string    `json:"device_id"`          // 设备ID
	RegistrationTime time.Time `json:"registration_time"`  // 注册时间
	LastSeen         time.Time `json:"last_seen"`          // 最后见到时间
	IsActive         bool      `json:"is_active"`          // 是否活跃
	HealthStatus     string    `json:"health_status"`      // 健康状态
}

// AutoDiscoveryConfig 自动发现配置
type AutoDiscoveryConfig struct {
	Enabled        bool          `json:"enabled"`         // 是否启用
	ScanInterval   time.Duration `json:"scan_interval"`   // 扫描间隔
	NetworkRange   string        `json:"network_range"`   // 网络范围
	DiscoveryPorts []int         `json:"discovery_ports"` // 发现端口
}

// SimpleLoadBalancer 简单负载均衡器
type SimpleLoadBalancer struct {
	Strategy        LoadBalanceStrategy    `json:"strategy"`         // 负载均衡策略
	CurrentIndex    int                    `json:"current_index"`    // 当前索引(轮询用)
	WeightMap       map[string]int         `json:"weight_map"`       // 权重映射
	Enabled         bool                   `json:"enabled"`          // 是否启用
	HealthThreshold float64                `json:"health_threshold"` // 健康阈值
}

// LoadBalanceStrategy 负载均衡策略
type LoadBalanceStrategy string

const (
	LoadBalanceStrategyRoundRobin LoadBalanceStrategy = "round_robin" // 轮询
	LoadBalanceStrategyWeighted   LoadBalanceStrategy = "weighted"    // 加权
	LoadBalanceStrategyLeastLoad  LoadBalanceStrategy = "least_load"  // 最少负载
	LoadBalanceStrategyHealthy    LoadBalanceStrategy = "healthy"     // 健康优先
)

// OfflineManager 离线管理器
type OfflineManager struct {
	Enabled         bool              `json:"enabled"`          // 是否启用
	SyncInterval    time.Duration     `json:"sync_interval"`    // 同步间隔
	BatchSize       int               `json:"batch_size"`       // 批量大小
	RetryAttempts   int               `json:"retry_attempts"`   // 重试次数
	UpstreamConfig  UpstreamConfig    `json:"upstream_config"`  // 上游配置
	SyncProgress    SyncProgress      `json:"sync_progress"`    // 同步进度
	LastSyncTime    time.Time         `json:"last_sync_time"`   // 最后同步时间
	SyncStatistics  SyncStatistics    `json:"sync_statistics"`  // 同步统计
}

// UpstreamConfig 上游系统配置
type UpstreamConfig struct {
	URL           string            `json:"url"`            // 上游系统URL
	APIKey        string            `json:"api_key"`        // API密钥
	Timeout       time.Duration     `json:"timeout"`        // 超时时间
	Headers       map[string]string `json:"headers"`        // 请求头
	RetryInterval time.Duration     `json:"retry_interval"` // 重试间隔
}

// SyncProgress 同步进度
type SyncProgress struct {
	TotalItems     int       `json:"total_items"`     // 总项目数
	CompletedItems int       `json:"completed_items"` // 完成项目数
	FailedItems    int       `json:"failed_items"`    // 失败项目数
	StartTime      time.Time `json:"start_time"`      // 开始时间
	EstimatedETA   time.Time `json:"estimated_eta"`   // 预计完成时间
}

// SyncStatistics 同步统计
type SyncStatistics struct {
	TotalSyncs    int           `json:"total_syncs"`     // 总同步次数
	SuccessSyncs  int           `json:"success_syncs"`   // 成功同步次数
	FailedSyncs   int           `json:"failed_syncs"`    // 失败同步次数
	AverageDuration time.Duration `json:"average_duration"` // 平均持续时间
	LastSyncResult  string       `json:"last_sync_result"`  // 最后同步结果
}

// MultiDeviceConfig 多设备配置
type MultiDeviceConfig struct {
	MaxDevices         int           `json:"max_devices"`          // 最大设备数
	HeartbeatInterval  time.Duration `json:"heartbeat_interval"`   // 心跳间隔
	ConnectionTimeout  time.Duration `json:"connection_timeout"`   // 连接超时
	AutoFailover       bool          `json:"auto_failover"`        // 自动故障转移
	LoadBalancingEnabled bool        `json:"load_balancing_enabled"` // 负载均衡启用
	OfflineModeEnabled   bool        `json:"offline_mode_enabled"`   // 离线模式启用
	DataRetentionDays    int         `json:"data_retention_days"`    // 数据保留天数
}

// DeviceOperationMode 设备操作模式
type DeviceOperationMode string

const (
	DeviceOperationModeSingle DeviceOperationMode = "single"  // 单机模式（默认）
	DeviceOperationModeMulti  DeviceOperationMode = "multi"   // 多设备模式
	DeviceOperationModeCluster DeviceOperationMode = "cluster" // 集群模式
)

// MultiDeviceStatus 多设备管理器状态
type MultiDeviceStatus string

const (
	MultiDeviceStatusHealthy  MultiDeviceStatus = "healthy"   // 健康
	MultiDeviceStatusDegraded MultiDeviceStatus = "degraded"  // 降级
	MultiDeviceStatusCritical MultiDeviceStatus = "critical"  // 危险
	MultiDeviceStatusOffline  MultiDeviceStatus = "offline"   // 离线
)

// 业务方法

// SetCurrentDevice 设置当前设备（单机模式）
func (mdm *MultiDeviceManager) SetCurrentDevice(device *VLMDevice) error {
	mdm.mutex.Lock()
	defer mdm.mutex.Unlock()

	if device == nil {
		return fmt.Errorf("device cannot be nil")
	}

	// 设置为单机模式
	mdm.OperationMode = DeviceOperationModeSingle
	mdm.CurrentDevice = device

	// 同时添加到设备映射中以保持一致性
	if mdm.VLMDevices == nil {
		mdm.VLMDevices = make(map[string]*VLMDevice)
	}
	mdm.VLMDevices[device.ID] = device

	// 禁用负载均衡（单机模式不需要）
	mdm.LoadBalancer.Enabled = false

	mdm.UpdatedAt = time.Now()
	mdm.updateManagerStatus()

	return nil
}

// GetCurrentDevice 获取当前设备（单机模式）
func (mdm *MultiDeviceManager) GetCurrentDevice() (*VLMDevice, error) {
	mdm.mutex.RLock()
	defer mdm.mutex.RUnlock()

	if mdm.OperationMode != DeviceOperationModeSingle {
		return nil, fmt.Errorf("not in single device mode")
	}

	if mdm.CurrentDevice == nil {
		return nil, fmt.Errorf("no current device set")
	}

	return mdm.CurrentDevice, nil
}

// SwitchToMultiDeviceMode 切换到多设备模式
func (mdm *MultiDeviceManager) SwitchToMultiDeviceMode() error {
	mdm.mutex.Lock()
	defer mdm.mutex.Unlock()

	mdm.OperationMode = DeviceOperationModeMulti
	mdm.LoadBalancer.Enabled = true
	mdm.UpdatedAt = time.Now()

	return nil
}

// SwitchToSingleDeviceMode 切换回单机模式
func (mdm *MultiDeviceManager) SwitchToSingleDeviceMode(deviceID string) error {
	mdm.mutex.Lock()
	defer mdm.mutex.Unlock()

	device, exists := mdm.VLMDevices[deviceID]
	if !exists {
		return fmt.Errorf("device %s not found", deviceID)
	}

	mdm.OperationMode = DeviceOperationModeSingle
	mdm.CurrentDevice = device
	mdm.LoadBalancer.Enabled = false
	mdm.UpdatedAt = time.Now()

	return nil
}

// IsCurrentDeviceOnline 检查当前设备是否在线（单机模式）
func (mdm *MultiDeviceManager) IsCurrentDeviceOnline() bool {
	mdm.mutex.RLock()
	defer mdm.mutex.RUnlock()

	if mdm.OperationMode != DeviceOperationModeSingle || mdm.CurrentDevice == nil {
		return false
	}

	return mdm.CurrentDevice.IsOnline && mdm.CurrentDevice.Status == VLMDeviceStatusActive
}

// AddVLMDevice 添加VLM设备
func (mdm *MultiDeviceManager) AddVLMDevice(device VLMDevice) error {
	mdm.mutex.Lock()
	defer mdm.mutex.Unlock()

	// 检查设备是否已存在
	if _, exists := mdm.VLMDevices[device.ID]; exists {
		return fmt.Errorf("device %s already exists", device.ID)
	}

	// 检查设备数量限制
	if len(mdm.VLMDevices) >= mdm.Configuration.MaxDevices {
		return fmt.Errorf("maximum device limit reached")
	}

	// 添加设备
	mdm.VLMDevices[device.ID] = &device

	// 注册设备
	entry := DeviceRegistryEntry{
		DeviceID:         device.ID,
		RegistrationTime: time.Now(),
		LastSeen:         time.Now(),
		IsActive:         true,
		HealthStatus:     "healthy",
	}
	mdm.DeviceRegistry.RegisteredDevices[device.ID] = entry
	mdm.DeviceRegistry.LastUpdate = time.Now()

	mdm.UpdatedAt = time.Now()
	mdm.updateManagerStatus()

	return nil
}

// RemoveVLMDevice 移除VLM设备
func (mdm *MultiDeviceManager) RemoveVLMDevice(deviceID string) error {
	mdm.mutex.Lock()
	defer mdm.mutex.Unlock()

	// 检查设备是否存在
	if _, exists := mdm.VLMDevices[deviceID]; !exists {
		return fmt.Errorf("device %s not found", deviceID)
	}

	// 移除设备
	delete(mdm.VLMDevices, deviceID)
	delete(mdm.DeviceRegistry.RegisteredDevices, deviceID)

	mdm.UpdatedAt = time.Now()
	mdm.updateManagerStatus()

	return nil
}

// SelectActiveDevice 选择活跃设备（单机模式优先，支持负载均衡）
func (mdm *MultiDeviceManager) SelectActiveDevice() (*VLMDevice, error) {
	mdm.mutex.RLock()
	defer mdm.mutex.RUnlock()

	// 单机模式：优先返回当前设备
	if mdm.OperationMode == DeviceOperationModeSingle && mdm.CurrentDevice != nil {
		if mdm.CurrentDevice.IsOnline && mdm.CurrentDevice.Status == VLMDeviceStatusActive {
			return mdm.CurrentDevice, nil
		}
		return nil, fmt.Errorf("current device is not available")
	}

	// 多设备模式：使用负载均衡或返回第一个可用设备
	if !mdm.LoadBalancer.Enabled || mdm.OperationMode == DeviceOperationModeSingle {
		// 如果负载均衡未启用或单机模式，返回第一个在线设备
		for _, device := range mdm.VLMDevices {
			if device.IsOnline && device.Status == VLMDeviceStatusActive {
				return device, nil
			}
		}
		return nil, fmt.Errorf("no active devices available")
	}

	// 获取健康设备列表
	var healthyDevices []*VLMDevice
	for _, device := range mdm.VLMDevices {
		if device.IsOnline &&
		   device.Status == VLMDeviceStatusActive &&
		   device.LoadInfo.LoadScore >= mdm.LoadBalancer.HealthThreshold {
			healthyDevices = append(healthyDevices, device)
		}
	}

	if len(healthyDevices) == 0 {
		return nil, fmt.Errorf("no healthy devices available")
	}

	// 根据策略选择设备
	switch mdm.LoadBalancer.Strategy {
	case LoadBalanceStrategyRoundRobin:
		return mdm.selectRoundRobin(healthyDevices)
	case LoadBalanceStrategyWeighted:
		return mdm.selectWeighted(healthyDevices)
	case LoadBalanceStrategyLeastLoad:
		return mdm.selectLeastLoad(healthyDevices)
	case LoadBalanceStrategyHealthy:
		return mdm.selectHealthiest(healthyDevices)
	default:
		return healthyDevices[0], nil
	}
}

// selectRoundRobin 轮询选择
func (mdm *MultiDeviceManager) selectRoundRobin(devices []*VLMDevice) (*VLMDevice, error) {
	if len(devices) == 0 {
		return nil, fmt.Errorf("no devices available")
	}

	if mdm.LoadBalancer.CurrentIndex >= len(devices) {
		mdm.LoadBalancer.CurrentIndex = 0
	}

	device := devices[mdm.LoadBalancer.CurrentIndex]
	mdm.LoadBalancer.CurrentIndex = (mdm.LoadBalancer.CurrentIndex + 1) % len(devices)
	return device, nil
}

// selectWeighted 加权选择
func (mdm *MultiDeviceManager) selectWeighted(devices []*VLMDevice) (*VLMDevice, error) {
	if len(devices) == 0 {
		return nil, fmt.Errorf("no devices available")
	}

	// 计算总权重
	totalWeight := 0
	for _, device := range devices {
		if weight, exists := mdm.LoadBalancer.WeightMap[device.ID]; exists {
			totalWeight += weight
		} else {
			totalWeight += 1 // 默认权重1
		}
	}

	if totalWeight == 0 {
		return devices[0], nil
	}

	// 随机选择（简化实现）
	selectedIndex := time.Now().UnixNano() % int64(totalWeight)
	currentWeight := int64(0)

	for _, device := range devices {
		weight := 1
		if w, exists := mdm.LoadBalancer.WeightMap[device.ID]; exists {
			weight = w
		}
		currentWeight += int64(weight)
		if selectedIndex < currentWeight {
			return device, nil
		}
	}

	return devices[0], nil
}

// selectLeastLoad 最少负载选择
func (mdm *MultiDeviceManager) selectLeastLoad(devices []*VLMDevice) (*VLMDevice, error) {
	if len(devices) == 0 {
		return nil, fmt.Errorf("no devices available")
	}

	var selectedDevice *VLMDevice
	lowestLoad := float64(1.0)

	for _, device := range devices {
		load := float64(device.LoadInfo.CurrentConnections) / float64(device.LoadInfo.MaxConnections)
		if load < lowestLoad {
			lowestLoad = load
			selectedDevice = device
		}
	}

	if selectedDevice == nil {
		return devices[0], nil
	}

	return selectedDevice, nil
}

// selectHealthiest 最健康选择
func (mdm *MultiDeviceManager) selectHealthiest(devices []*VLMDevice) (*VLMDevice, error) {
	if len(devices) == 0 {
		return nil, fmt.Errorf("no devices available")
	}

	var selectedDevice *VLMDevice
	highestScore := float64(0.0)

	for _, device := range devices {
		if device.LoadInfo.LoadScore > highestScore {
			highestScore = device.LoadInfo.LoadScore
			selectedDevice = device
		}
	}

	if selectedDevice == nil {
		return devices[0], nil
	}

	return selectedDevice, nil
}

// UpdateDeviceStatus 更新设备状态
func (mdm *MultiDeviceManager) UpdateDeviceStatus(deviceID string, status VLMDeviceStatus) error {
	mdm.mutex.Lock()
	defer mdm.mutex.Unlock()

	device, exists := mdm.VLMDevices[deviceID]
	if !exists {
		return fmt.Errorf("device %s not found", deviceID)
	}

	device.Status = status
	device.UpdatedAt = time.Now()
	device.LastHeartbeat = time.Now()

	// 更新注册表
	if entry, exists := mdm.DeviceRegistry.RegisteredDevices[deviceID]; exists {
		entry.LastSeen = time.Now()
		entry.IsActive = (status == VLMDeviceStatusActive)
		mdm.DeviceRegistry.RegisteredDevices[deviceID] = entry
	}

	mdm.updateManagerStatus()
	return nil
}

// AddOfflineData 添加离线数据
func (mdm *MultiDeviceManager) AddOfflineData(deviceID string, dataType OfflineDataType, data map[string]interface{}) error {
	mdm.mutex.Lock()
	defer mdm.mutex.Unlock()

	device, exists := mdm.VLMDevices[deviceID]
	if !exists {
		return fmt.Errorf("device %s not found", deviceID)
	}

	// 检查缓存大小
	if device.OfflineBuffer.CurrentSize >= device.OfflineBuffer.MaxSize {
		// 清理最老的数据
		if len(device.OfflineBuffer.DataBuffer) > 0 {
			device.OfflineBuffer.DataBuffer = device.OfflineBuffer.DataBuffer[1:]
			device.OfflineBuffer.CurrentSize--
		}
	}

	// 创建离线数据项
	item := OfflineDataItem{
		ID:        fmt.Sprintf("%s-%d", deviceID, time.Now().UnixNano()),
		Type:      dataType,
		DeviceID:  deviceID,
		Data:      data,
		Timestamp: time.Now(),
		Priority:  1,
		Status:    OfflineDataStatusPending,
	}

	// 添加到缓存
	device.OfflineBuffer.DataBuffer = append(device.OfflineBuffer.DataBuffer, item)
	device.OfflineBuffer.CurrentSize++

	return nil
}

// SyncOfflineDataToUpstream 同步离线数据到上游系统
func (mdm *MultiDeviceManager) SyncOfflineDataToUpstream(ctx context.Context) error {
	if !mdm.OfflineManager.Enabled {
		return nil
	}

	mdm.mutex.Lock()
	defer mdm.mutex.Unlock()

	// 更新同步进度
	mdm.OfflineManager.SyncProgress.StartTime = time.Now()
	totalItems := 0

	// 计算总数
	for _, device := range mdm.VLMDevices {
		for _, item := range device.OfflineBuffer.DataBuffer {
			if item.Status == OfflineDataStatusPending {
				totalItems++
			}
		}
	}

	mdm.OfflineManager.SyncProgress.TotalItems = totalItems
	mdm.OfflineManager.SyncProgress.CompletedItems = 0
	mdm.OfflineManager.SyncProgress.FailedItems = 0

	// 同步每个设备的离线数据
	for deviceID, device := range mdm.VLMDevices {
		for i, item := range device.OfflineBuffer.DataBuffer {
			if item.Status == OfflineDataStatusPending {
				// 模拟同步到上游系统
				device.OfflineBuffer.DataBuffer[i].Status = OfflineDataStatusSyncing

				// 这里应该实现真正的上游系统同步逻辑
				// 例如：HTTP POST 到上游系统API
				success := mdm.syncItemToUpstream(item)

				if success {
					device.OfflineBuffer.DataBuffer[i].Status = OfflineDataStatusCompleted
					mdm.OfflineManager.SyncProgress.CompletedItems++
				} else {
					device.OfflineBuffer.DataBuffer[i].Status = OfflineDataStatusFailed
					device.OfflineBuffer.DataBuffer[i].SyncAttempts++
					mdm.OfflineManager.SyncProgress.FailedItems++
				}
			}
		}

		// 清理已完成的数据
		mdm.cleanupCompletedOfflineData(deviceID)
	}

	// 更新同步统计
	mdm.OfflineManager.SyncStatistics.TotalSyncs++
	if mdm.OfflineManager.SyncProgress.FailedItems == 0 {
		mdm.OfflineManager.SyncStatistics.SuccessSyncs++
		mdm.OfflineManager.SyncStatistics.LastSyncResult = "success"
	} else {
		mdm.OfflineManager.SyncStatistics.FailedSyncs++
		mdm.OfflineManager.SyncStatistics.LastSyncResult = "partial_failure"
	}

	mdm.OfflineManager.LastSyncTime = time.Now()
	return nil
}

// syncItemToUpstream 同步单个数据项到上游系统
func (mdm *MultiDeviceManager) syncItemToUpstream(item OfflineDataItem) bool {
	// 这里应该实现真正的上游系统同步逻辑
	// 例如：HTTP POST 到 mdm.OfflineManager.UpstreamConfig.URL
	// 目前返回模拟结果
	return true
}

// cleanupCompletedOfflineData 清理已完成的离线数据
func (mdm *MultiDeviceManager) cleanupCompletedOfflineData(deviceID string) {
	device, exists := mdm.VLMDevices[deviceID]
	if !exists {
		return
	}

	var activeItems []OfflineDataItem
	for _, item := range device.OfflineBuffer.DataBuffer {
		if item.Status != OfflineDataStatusCompleted {
			activeItems = append(activeItems, item)
		}
	}

	device.OfflineBuffer.DataBuffer = activeItems
	device.OfflineBuffer.CurrentSize = len(activeItems)
}

// updateManagerStatus 更新管理器状态
func (mdm *MultiDeviceManager) updateManagerStatus() {
	totalDevices := len(mdm.VLMDevices)
	activeDevices := 0
	onlineDevices := 0

	for _, device := range mdm.VLMDevices {
		if device.Status == VLMDeviceStatusActive {
			activeDevices++
		}
		if device.IsOnline {
			onlineDevices++
		}
	}

	// 根据设备状态更新管理器状态
	if totalDevices == 0 {
		mdm.Status = MultiDeviceStatusOffline
	} else if activeDevices == 0 {
		mdm.Status = MultiDeviceStatusCritical
	} else if float64(activeDevices)/float64(totalDevices) < 0.5 {
		mdm.Status = MultiDeviceStatusDegraded
	} else {
		mdm.Status = MultiDeviceStatusHealthy
	}
}