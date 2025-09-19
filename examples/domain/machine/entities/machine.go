package entities

import (
	"time"

	"go-backend/examples/domain/machine/values"
	"go-backend/internal/shared/types"
)

// Machine 机器聚合根
type Machine struct {
	id          values.MachineID
	name        values.MachineName
	machineType values.MachineType
	location    values.Location
	status      values.MachineStatus
	position    values.Position
	config      *MachineConfig
	sensors     map[string]*Sensor
	events      []types.DomainEvent
	version     int
	createdAt   time.Time
	updatedAt   time.Time
}

// MachineConfig 机器配置
type MachineConfig struct {
	PLCAddress     string            `json:"plc_address"`
	Port           int               `json:"port"`
	Protocol       string            `json:"protocol"`
	Tags           map[string]string `json:"tags"`
	PollingInterval time.Duration     `json:"polling_interval"`
	Timeout        time.Duration     `json:"timeout"`
	MaxRetries     int               `json:"max_retries"`
}

// Sensor 传感器
type Sensor struct {
	Name        string      `json:"name"`
	Type        string      `json:"type"`
	Value       interface{} `json:"value"`
	Unit        string      `json:"unit"`
	LastUpdated time.Time   `json:"last_updated"`
	Status      string      `json:"status"`
}

// NewMachine 创建新机器
func NewMachine(
	id values.MachineID,
	name values.MachineName,
	machineType values.MachineType,
	location values.Location,
) (*Machine, error) {
	if err := id.Validate(); err != nil {
		return nil, err
	}
	if err := name.Validate(); err != nil {
		return nil, err
	}
	if err := machineType.Validate(); err != nil {
		return nil, err
	}
	if err := location.Validate(); err != nil {
		return nil, err
	}

	machine := &Machine{
		id:          id,
		name:        name,
		machineType: machineType,
		location:    location,
		status:      values.MachineStatusStopped,
		position:    values.NewPosition(0, 0, 0),
		sensors:     make(map[string]*Sensor),
		events:      make([]types.DomainEvent, 0),
		version:     1,
		createdAt:   time.Now(),
		updatedAt:   time.Now(),
	}

	// 发布机器创建事件
	machine.addEvent(&MachineCreatedEvent{
		MachineID:   id,
		Name:        name,
		Type:        machineType,
		Location:    location,
		OccurredAt:  time.Now(),
	})

	return machine, nil
}

// Reconstruct 重构机器（从存储中恢复）
func Reconstruct(
	id values.MachineID,
	name values.MachineName,
	machineType values.MachineType,
	location values.Location,
	status values.MachineStatus,
	position values.Position,
	config *MachineConfig,
	version int,
	createdAt, updatedAt time.Time,
) *Machine {
	return &Machine{
		id:          id,
		name:        name,
		machineType: machineType,
		location:    location,
		status:      status,
		position:    position,
		config:      config,
		sensors:     make(map[string]*Sensor),
		events:      make([]types.DomainEvent, 0),
		version:     version,
		createdAt:   createdAt,
		updatedAt:   updatedAt,
	}
}

// ID 获取机器ID
func (m *Machine) ID() interface{} {
	return m.id
}

// Version 获取版本号
func (m *Machine) Version() int {
	return m.version
}

// DomainEvents 获取领域事件
func (m *Machine) DomainEvents() []types.DomainEvent {
	return m.events
}

// ClearDomainEvents 清除领域事件
func (m *Machine) ClearDomainEvents() {
	m.events = make([]types.DomainEvent, 0)
}

// 访问器方法

// GetID 获取机器ID
func (m *Machine) GetID() values.MachineID {
	return m.id
}

// GetName 获取机器名称
func (m *Machine) GetName() values.MachineName {
	return m.name
}

// GetType 获取机器类型
func (m *Machine) GetType() values.MachineType {
	return m.machineType
}

// GetLocation 获取机器位置
func (m *Machine) GetLocation() values.Location {
	return m.location
}

// GetStatus 获取机器状态
func (m *Machine) GetStatus() values.MachineStatus {
	return m.status
}

// GetPosition 获取机器位置坐标
func (m *Machine) GetPosition() values.Position {
	return m.position
}

// GetConfig 获取机器配置
func (m *Machine) GetConfig() *MachineConfig {
	return m.config
}

// GetSensors 获取传感器
func (m *Machine) GetSensors() map[string]*Sensor {
	return m.sensors
}

// GetCreatedAt 获取创建时间
func (m *Machine) GetCreatedAt() time.Time {
	return m.createdAt
}

// GetUpdatedAt 获取更新时间
func (m *Machine) GetUpdatedAt() time.Time {
	return m.updatedAt
}

// 业务方法

// Start 启动机器
func (m *Machine) Start() error {
	if m.status == values.MachineStatusRunning {
		return NewMachineError("ALREADY_RUNNING", "Machine is already running")
	}

	if m.status == values.MachineStatusError {
		return NewMachineError("MACHINE_ERROR", "Cannot start machine in error state")
	}

	// 验证机器是否准备就绪
	if err := m.validateReadiness(); err != nil {
		return err
	}

	m.status = values.MachineStatusRunning
	m.updatedAt = time.Now()
	m.version++

	// 发布机器启动事件
	m.addEvent(&MachineStartedEvent{
		MachineID:  m.id,
		StartedAt:  time.Now(),
		OccurredAt: time.Now(),
	})

	return nil
}

// Stop 停止机器
func (m *Machine) Stop() error {
	if m.status == values.MachineStatusStopped {
		return NewMachineError("ALREADY_STOPPED", "Machine is already stopped")
	}

	m.status = values.MachineStatusStopped
	m.updatedAt = time.Now()
	m.version++

	// 发布机器停止事件
	m.addEvent(&MachineStoppedEvent{
		MachineID:  m.id,
		StoppedAt:  time.Now(),
		OccurredAt: time.Now(),
	})

	return nil
}

// Reset 重置机器
func (m *Machine) Reset() error {
	if m.status == values.MachineStatusRunning {
		return NewMachineError("CANNOT_RESET_RUNNING", "Cannot reset running machine. Stop first.")
	}

	// 重置位置到原点
	m.position = values.NewPosition(0, 0, 0)
	m.status = values.MachineStatusStopped
	m.updatedAt = time.Now()
	m.version++

	// 清空传感器数据
	m.sensors = make(map[string]*Sensor)

	// 发布机器重置事件
	m.addEvent(&MachineResetEvent{
		MachineID:  m.id,
		ResetAt:    time.Now(),
		OccurredAt: time.Now(),
	})

	return nil
}

// MoveTo 移动到指定位置
func (m *Machine) MoveTo(newPosition values.Position) error {
	if m.status != values.MachineStatusRunning {
		return NewMachineError("MACHINE_NOT_RUNNING", "Machine must be running to move")
	}

	if err := newPosition.Validate(); err != nil {
		return err
	}

	// 检查位置是否在安全范围内
	if err := m.validateSafePosition(newPosition); err != nil {
		return err
	}

	oldPosition := m.position
	m.position = newPosition
	m.updatedAt = time.Now()
	m.version++

	// 发布位置变更事件
	m.addEvent(&MachinePositionChangedEvent{
		MachineID:    m.id,
		OldPosition:  oldPosition,
		NewPosition:  newPosition,
		OccurredAt:   time.Now(),
	})

	return nil
}

// UpdateConfig 更新配置
func (m *Machine) UpdateConfig(config *MachineConfig) error {
	if config == nil {
		return NewMachineError("INVALID_CONFIG", "Configuration cannot be nil")
	}

	// 验证配置
	if err := m.validateConfig(config); err != nil {
		return err
	}

	oldConfig := m.config
	m.config = config
	m.updatedAt = time.Now()
	m.version++

	// 发布配置更新事件
	m.addEvent(&MachineConfigUpdatedEvent{
		MachineID:   m.id,
		OldConfig:   oldConfig,
		NewConfig:   config,
		OccurredAt:  time.Now(),
	})

	return nil
}

// UpdateSensor 更新传感器数据
func (m *Machine) UpdateSensor(name string, value interface{}, unit string) error {
	sensor := &Sensor{
		Name:        name,
		Value:       value,
		Unit:        unit,
		LastUpdated: time.Now(),
		Status:      "active",
	}

	m.sensors[name] = sensor
	m.updatedAt = time.Now()

	// 发布传感器更新事件
	m.addEvent(&SensorUpdatedEvent{
		MachineID:   m.id,
		SensorName:  name,
		Value:       value,
		Unit:        unit,
		OccurredAt:  time.Now(),
	})

	return nil
}

// SetError 设置错误状态
func (m *Machine) SetError(errorMessage string) {
	m.status = values.MachineStatusError
	m.updatedAt = time.Now()
	m.version++

	// 发布错误事件
	m.addEvent(&MachineErrorEvent{
		MachineID:    m.id,
		ErrorMessage: errorMessage,
		OccurredAt:   time.Now(),
	})
}

// ClearError 清除错误状态
func (m *Machine) ClearError() error {
	if m.status != values.MachineStatusError {
		return NewMachineError("NO_ERROR", "Machine is not in error state")
	}

	m.status = values.MachineStatusStopped
	m.updatedAt = time.Now()
	m.version++

	// 发布错误清除事件
	m.addEvent(&MachineErrorClearedEvent{
		MachineID:  m.id,
		ClearedAt:  time.Now(),
		OccurredAt: time.Now(),
	})

	return nil
}

// 私有验证方法

// validateReadiness 验证机器就绪状态
func (m *Machine) validateReadiness() error {
	if m.config == nil {
		return NewMachineError("NO_CONFIG", "Machine configuration is required")
	}

	if m.config.PLCAddress == "" {
		return NewMachineError("NO_PLC_ADDRESS", "PLC address is required")
	}

	return nil
}

// validateSafePosition 验证安全位置
func (m *Machine) validateSafePosition(position values.Position) error {
	// 这里应该根据机器类型和配置验证位置是否安全
	// 为了示例，简单检查范围
	if position.X() < 0 || position.X() > 1000 {
		return NewMachineError("UNSAFE_POSITION", "X position out of safe range")
	}
	if position.Y() < 0 || position.Y() > 1000 {
		return NewMachineError("UNSAFE_POSITION", "Y position out of safe range")
	}
	if position.Z() < 0 || position.Z() > 500 {
		return NewMachineError("UNSAFE_POSITION", "Z position out of safe range")
	}

	return nil
}

// validateConfig 验证配置
func (m *Machine) validateConfig(config *MachineConfig) error {
	if config.PLCAddress == "" {
		return NewMachineError("INVALID_CONFIG", "PLC address is required")
	}

	if config.Port <= 0 || config.Port > 65535 {
		return NewMachineError("INVALID_CONFIG", "Invalid port number")
	}

	if config.PollingInterval <= 0 {
		return NewMachineError("INVALID_CONFIG", "Polling interval must be positive")
	}

	return nil
}

// addEvent 添加领域事件
func (m *Machine) addEvent(event types.DomainEvent) {
	m.events = append(m.events, event)
}

// Equals 比较相等性
func (m *Machine) Equals(other types.Entity) bool {
	if otherMachine, ok := other.(*Machine); ok {
		return m.id.Equals(otherMachine.id)
	}
	return false
}

// IsHealthy 检查机器是否健康
func (m *Machine) IsHealthy() bool {
	return m.status != values.MachineStatusError
}

// CanOperate 检查是否可以操作
func (m *Machine) CanOperate() bool {
	return m.status == values.MachineStatusRunning && m.IsHealthy()
}

// GetLastSensorUpdate 获取最后传感器更新时间
func (m *Machine) GetLastSensorUpdate() time.Time {
	var lastUpdate time.Time
	for _, sensor := range m.sensors {
		if sensor.LastUpdated.After(lastUpdate) {
			lastUpdate = sensor.LastUpdated
		}
	}
	return lastUpdate
}