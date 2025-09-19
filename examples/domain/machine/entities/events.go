package entities

import (
	"time"

	"go-backend/examples/domain/machine/values"
)

// MachineCreatedEvent 机器创建事件
type MachineCreatedEvent struct {
	MachineID  values.MachineID   `json:"machine_id"`
	Name       values.MachineName `json:"name"`
	Type       values.MachineType `json:"type"`
	Location   values.Location    `json:"location"`
	OccurredAt time.Time          `json:"occurred_at"`
}

// EventType 事件类型
func (e *MachineCreatedEvent) EventType() string {
	return "machine.created"
}

// AggregateID 聚合ID
func (e *MachineCreatedEvent) AggregateID() interface{} {
	return e.MachineID
}

// OccurredAt 发生时间
func (e *MachineCreatedEvent) OccurredAt() time.Time {
	return e.OccurredAt
}

// EventData 事件数据
func (e *MachineCreatedEvent) EventData() interface{} {
	return e
}

// MachineStartedEvent 机器启动事件
type MachineStartedEvent struct {
	MachineID  values.MachineID `json:"machine_id"`
	StartedAt  time.Time        `json:"started_at"`
	OccurredAt time.Time        `json:"occurred_at"`
}

// EventType 事件类型
func (e *MachineStartedEvent) EventType() string {
	return "machine.started"
}

// AggregateID 聚合ID
func (e *MachineStartedEvent) AggregateID() interface{} {
	return e.MachineID
}

// OccurredAt 发生时间
func (e *MachineStartedEvent) OccurredAt() time.Time {
	return e.OccurredAt
}

// EventData 事件数据
func (e *MachineStartedEvent) EventData() interface{} {
	return e
}

// MachineStoppedEvent 机器停止事件
type MachineStoppedEvent struct {
	MachineID  values.MachineID `json:"machine_id"`
	StoppedAt  time.Time        `json:"stopped_at"`
	OccurredAt time.Time        `json:"occurred_at"`
}

// EventType 事件类型
func (e *MachineStoppedEvent) EventType() string {
	return "machine.stopped"
}

// AggregateID 聚合ID
func (e *MachineStoppedEvent) AggregateID() interface{} {
	return e.MachineID
}

// OccurredAt 发生时间
func (e *MachineStoppedEvent) OccurredAt() time.Time {
	return e.OccurredAt
}

// EventData 事件数据
func (e *MachineStoppedEvent) EventData() interface{} {
	return e
}

// MachineResetEvent 机器重置事件
type MachineResetEvent struct {
	MachineID  values.MachineID `json:"machine_id"`
	ResetAt    time.Time        `json:"reset_at"`
	OccurredAt time.Time        `json:"occurred_at"`
}

// EventType 事件类型
func (e *MachineResetEvent) EventType() string {
	return "machine.reset"
}

// AggregateID 聚合ID
func (e *MachineResetEvent) AggregateID() interface{} {
	return e.MachineID
}

// OccurredAt 发生时间
func (e *MachineResetEvent) OccurredAt() time.Time {
	return e.OccurredAt
}

// EventData 事件数据
func (e *MachineResetEvent) EventData() interface{} {
	return e
}

// MachinePositionChangedEvent 机器位置变更事件
type MachinePositionChangedEvent struct {
	MachineID   values.MachineID `json:"machine_id"`
	OldPosition values.Position  `json:"old_position"`
	NewPosition values.Position  `json:"new_position"`
	OccurredAt  time.Time        `json:"occurred_at"`
}

// EventType 事件类型
func (e *MachinePositionChangedEvent) EventType() string {
	return "machine.position.changed"
}

// AggregateID 聚合ID
func (e *MachinePositionChangedEvent) AggregateID() interface{} {
	return e.MachineID
}

// OccurredAt 发生时间
func (e *MachinePositionChangedEvent) OccurredAt() time.Time {
	return e.OccurredAt
}

// EventData 事件数据
func (e *MachinePositionChangedEvent) EventData() interface{} {
	return e
}

// MachineConfigUpdatedEvent 机器配置更新事件
type MachineConfigUpdatedEvent struct {
	MachineID  values.MachineID `json:"machine_id"`
	OldConfig  *MachineConfig   `json:"old_config"`
	NewConfig  *MachineConfig   `json:"new_config"`
	OccurredAt time.Time        `json:"occurred_at"`
}

// EventType 事件类型
func (e *MachineConfigUpdatedEvent) EventType() string {
	return "machine.config.updated"
}

// AggregateID 聚合ID
func (e *MachineConfigUpdatedEvent) AggregateID() interface{} {
	return e.MachineID
}

// OccurredAt 发生时间
func (e *MachineConfigUpdatedEvent) OccurredAt() time.Time {
	return e.OccurredAt
}

// EventData 事件数据
func (e *MachineConfigUpdatedEvent) EventData() interface{} {
	return e
}

// SensorUpdatedEvent 传感器更新事件
type SensorUpdatedEvent struct {
	MachineID  values.MachineID `json:"machine_id"`
	SensorName string           `json:"sensor_name"`
	Value      interface{}      `json:"value"`
	Unit       string           `json:"unit"`
	OccurredAt time.Time        `json:"occurred_at"`
}

// EventType 事件类型
func (e *SensorUpdatedEvent) EventType() string {
	return "machine.sensor.updated"
}

// AggregateID 聚合ID
func (e *SensorUpdatedEvent) AggregateID() interface{} {
	return e.MachineID
}

// OccurredAt 发生时间
func (e *SensorUpdatedEvent) OccurredAt() time.Time {
	return e.OccurredAt
}

// EventData 事件数据
func (e *SensorUpdatedEvent) EventData() interface{} {
	return e
}

// MachineErrorEvent 机器错误事件
type MachineErrorEvent struct {
	MachineID    values.MachineID `json:"machine_id"`
	ErrorMessage string           `json:"error_message"`
	OccurredAt   time.Time        `json:"occurred_at"`
}

// EventType 事件类型
func (e *MachineErrorEvent) EventType() string {
	return "machine.error"
}

// AggregateID 聚合ID
func (e *MachineErrorEvent) AggregateID() interface{} {
	return e.MachineID
}

// OccurredAt 发生时间
func (e *MachineErrorEvent) OccurredAt() time.Time {
	return e.OccurredAt
}

// EventData 事件数据
func (e *MachineErrorEvent) EventData() interface{} {
	return e
}

// MachineErrorClearedEvent 机器错误清除事件
type MachineErrorClearedEvent struct {
	MachineID  values.MachineID `json:"machine_id"`
	ClearedAt  time.Time        `json:"cleared_at"`
	OccurredAt time.Time        `json:"occurred_at"`
}

// EventType 事件类型
func (e *MachineErrorClearedEvent) EventType() string {
	return "machine.error.cleared"
}

// AggregateID 聚合ID
func (e *MachineErrorClearedEvent) AggregateID() interface{} {
	return e.MachineID
}

// OccurredAt 发生时间
func (e *MachineErrorClearedEvent) OccurredAt() time.Time {
	return e.OccurredAt
}

// EventData 事件数据
func (e *MachineErrorClearedEvent) EventData() interface{} {
	return e
}