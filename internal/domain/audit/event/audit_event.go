package event

import (
	"time"
	"go-backend/internal/domain/audit/entity"
)

// AuditEvent 审计事件接口
type AuditEvent interface {
	EventType() string
	EventID() string
	Timestamp() time.Time
	ToOperationLog() *entity.OperationLog
}

// BaseAuditEvent 基础审计事件
type BaseAuditEvent struct {
	eventID      string
	timestamp    time.Time
	userID       string
	username     string
	displayName  string
	clientIP     string
	userAgent    string
}

// DeviceOperationEvent 设备操作事件
type DeviceOperationEvent struct {
	BaseAuditEvent
	DeviceID      string
	DeviceName    string
	Operation     entity.OperationType
	TargetObject  string
	Success       bool
	ErrorMessage  string
}

// UserOperationEvent 用户操作事件
type UserOperationEvent struct {
	BaseAuditEvent
	Operation    entity.OperationType
	TargetUserID string
	Success      bool
	ErrorMessage string
}

// SystemOperationEvent 系统操作事件
type SystemOperationEvent struct {
	BaseAuditEvent
	Operation    entity.OperationType
	Component    string
	Success      bool
	ErrorMessage string
}

// PLCOperationEvent PLC操作事件
type PLCOperationEvent struct {
	BaseAuditEvent
	PLCAddress   string
	Operation    entity.OperationType
	TagName      string
	Value        interface{}
	Success      bool
	ErrorMessage string
}

// NewDeviceOperationEvent 创建设备操作事件
func NewDeviceOperationEvent(
	userID, username, displayName, clientIP, userAgent string,
	deviceID, deviceName string,
	operation entity.OperationType,
	targetObject string,
) *DeviceOperationEvent {
	return &DeviceOperationEvent{
		BaseAuditEvent: BaseAuditEvent{
			eventID:     generateEventID(),
			timestamp:   time.Now(),
			userID:      userID,
			username:    username,
			displayName: displayName,
			clientIP:    clientIP,
			userAgent:   userAgent,
		},
		DeviceID:     deviceID,
		DeviceName:   deviceName,
		Operation:    operation,
		TargetObject: targetObject,
		Success:      true,
	}
}

// MarkFailure 标记事件失败
func (e *DeviceOperationEvent) MarkFailure(errorMessage string) {
	e.Success = false
	e.ErrorMessage = errorMessage
}

// EventType 返回事件类型
func (e *DeviceOperationEvent) EventType() string {
	return "device_operation"
}

// EventID 返回事件ID
func (e *DeviceOperationEvent) EventID() string {
	return e.eventID
}

// Timestamp 返回事件时间戳
func (e *DeviceOperationEvent) Timestamp() time.Time {
	return e.timestamp
}

// ToOperationLog 转换为操作日志
func (e *DeviceOperationEvent) ToOperationLog() *entity.OperationLog {
	log := entity.NewOperationLog(
		e.userID,
		e.username,
		e.displayName,
		e.DeviceID,
		e.DeviceName,
		e.Operation,
		entity.GetOperationTypeDescription(e.Operation),
		e.TargetObject,
		e.clientIP,
		e.userAgent,
	)

	if !e.Success {
		log.RecordFailure(e.ErrorMessage)
	}

	return log
}

// NewSystemOperationEvent 创建系统操作事件
func NewSystemOperationEvent(
	userID, username, displayName, clientIP, userAgent string,
	operation entity.OperationType,
	component string,
) *SystemOperationEvent {
	return &SystemOperationEvent{
		BaseAuditEvent: BaseAuditEvent{
			eventID:     generateEventID(),
			timestamp:   time.Now(),
			userID:      userID,
			username:    username,
			displayName: displayName,
			clientIP:    clientIP,
			userAgent:   userAgent,
		},
		Operation: operation,
		Component: component,
		Success:   true,
	}
}

// MarkFailure 标记系统事件失败
func (e *SystemOperationEvent) MarkFailure(errorMessage string) {
	e.Success = false
	e.ErrorMessage = errorMessage
}

// EventType 返回事件类型
func (e *SystemOperationEvent) EventType() string {
	return "system_operation"
}

// EventID 返回事件ID
func (e *SystemOperationEvent) EventID() string {
	return e.eventID
}

// Timestamp 返回事件时间戳
func (e *SystemOperationEvent) Timestamp() time.Time {
	return e.timestamp
}

// ToOperationLog 转换为操作日志
func (e *SystemOperationEvent) ToOperationLog() *entity.OperationLog {
	log := entity.NewOperationLog(
		e.userID,
		e.username,
		e.displayName,
		"",
		"",
		e.Operation,
		entity.GetOperationTypeDescription(e.Operation),
		e.Component,
		e.clientIP,
		e.userAgent,
	)

	if !e.Success {
		log.RecordFailure(e.ErrorMessage)
	}

	return log
}

// NewPLCOperationEvent 创建PLC操作事件
func NewPLCOperationEvent(
	userID, username, displayName, clientIP, userAgent string,
	plcAddress string,
	operation entity.OperationType,
	tagName string,
	value interface{},
) *PLCOperationEvent {
	return &PLCOperationEvent{
		BaseAuditEvent: BaseAuditEvent{
			eventID:     generateEventID(),
			timestamp:   time.Now(),
			userID:      userID,
			username:    username,
			displayName: displayName,
			clientIP:    clientIP,
			userAgent:   userAgent,
		},
		PLCAddress: plcAddress,
		Operation:  operation,
		TagName:    tagName,
		Value:      value,
		Success:    true,
	}
}

// MarkFailure 标记PLC事件失败
func (e *PLCOperationEvent) MarkFailure(errorMessage string) {
	e.Success = false
	e.ErrorMessage = errorMessage
}

// EventType 返回事件类型
func (e *PLCOperationEvent) EventType() string {
	return "plc_operation"
}

// EventID 返回事件ID
func (e *PLCOperationEvent) EventID() string {
	return e.eventID
}

// Timestamp 返回事件时间戳
func (e *PLCOperationEvent) Timestamp() time.Time {
	return e.timestamp
}

// ToOperationLog 转换为操作日志
func (e *PLCOperationEvent) ToOperationLog() *entity.OperationLog {
	log := entity.NewOperationLog(
		e.userID,
		e.username,
		e.displayName,
		e.PLCAddress,
		"PLC设备",
		e.Operation,
		entity.GetOperationTypeDescription(e.Operation),
		e.TagName,
		e.clientIP,
		e.userAgent,
	)

	if !e.Success {
		log.RecordFailure(e.ErrorMessage)
	}

	return log
}

// NewUserOperationEvent 创建用户操作事件
func NewUserOperationEvent(
	userID, username, displayName, clientIP, userAgent string,
	operation entity.OperationType,
	targetUserID string,
) *UserOperationEvent {
	return &UserOperationEvent{
		BaseAuditEvent: BaseAuditEvent{
			eventID:     generateEventID(),
			timestamp:   time.Now(),
			userID:      userID,
			username:    username,
			displayName: displayName,
			clientIP:    clientIP,
			userAgent:   userAgent,
		},
		Operation:    operation,
		TargetUserID: targetUserID,
		Success:      true,
	}
}

// MarkFailure 标记事件失败
func (e *UserOperationEvent) MarkFailure(errorMessage string) {
	e.Success = false
	e.ErrorMessage = errorMessage
}

// EventType 返回事件类型
func (e *UserOperationEvent) EventType() string {
	return "user_operation"
}

// EventID 返回事件ID
func (e *UserOperationEvent) EventID() string {
	return e.eventID
}

// Timestamp 返回事件时间戳
func (e *UserOperationEvent) Timestamp() time.Time {
	return e.timestamp
}

// ToOperationLog 转换为操作日志
func (e *UserOperationEvent) ToOperationLog() *entity.OperationLog {
	log := entity.NewOperationLog(
		e.userID,
		e.username,
		e.displayName,
		"",
		"",
		e.Operation,
		entity.GetOperationTypeDescription(e.Operation),
		e.TargetUserID,
		e.clientIP,
		e.userAgent,
	)

	if !e.Success {
		log.RecordFailure(e.ErrorMessage)
	}

	return log
}

// generateEventID 生成事件ID
func generateEventID() string {
	return "evt_" + time.Now().Format("20060102150405") + "_" + randomString(6)
}

// randomString 生成随机字符串
func randomString(length int) string {
	const charset = "abcdefghijklmnopqrstuvwxyz0123456789"
	b := make([]byte, length)
	for i := range b {
		b[i] = charset[time.Now().UnixNano()%int64(len(charset))]
	}
	return string(b)
}