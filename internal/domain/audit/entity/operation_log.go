package entity

import (
	"time"
)

// OperationType 操作类型枚举
type OperationType string

const (
	OperationTypeDeviceStart      OperationType = "device.start"
	OperationTypeDeviceStop       OperationType = "device.stop"
	OperationTypeDeviceReset      OperationType = "device.reset"
	OperationTypeDeviceMaintain   OperationType = "device.maintain"
	OperationTypeTrayMove         OperationType = "tray.move"
	OperationTypeTrayExtract      OperationType = "tray.extract"
	OperationTypeTrayReturn       OperationType = "tray.return"
	OperationTypeTrayCreate       OperationType = "tray.create"
	OperationTypeTrayDelete       OperationType = "tray.delete"
	OperationTypeUserLogin        OperationType = "user.login"
	OperationTypeUserLogout       OperationType = "user.logout"
	OperationTypeUserCreate       OperationType = "user.create"
	OperationTypeUserUpdate       OperationType = "user.update"
	OperationTypeUserDelete       OperationType = "user.delete"
	OperationTypeSystemBackup     OperationType = "system.backup"
	OperationTypeSystemRestore    OperationType = "system.restore"
	OperationTypeSystemConfig     OperationType = "system.config"
	OperationTypeSystemUpdate     OperationType = "system.update"
	OperationTypePLCWrite         OperationType = "plc.write"
	OperationTypePLCRead          OperationType = "plc.read"
	OperationTypeLaserCalibrate   OperationType = "laser.calibrate"
	OperationTypeLEDMessage       OperationType = "led.message"
)

// OperationResult 操作结果枚举
type OperationResult string

const (
	OperationResultSuccess OperationResult = "success"
	OperationResultFailure OperationResult = "failure"
	OperationResultWarning OperationResult = "warning"
)

// OperationLog 操作日志聚合根
type OperationLog struct {
	id              string
	userID          string
	username        string
	userDisplayName string
	deviceID        string
	deviceName      string
	operationType   OperationType
	operationDesc   string
	targetObject    string
	result          OperationResult
	errorMessage    string
	clientIP        string
	userAgent       string
	createdAt       time.Time
	updatedAt       time.Time
}

// NewOperationLog 创建新的操作日志
func NewOperationLog(
	userID, username, userDisplayName, deviceID, deviceName string,
	operationType OperationType,
	operationDesc, targetObject string,
	clientIP, userAgent string,
) *OperationLog {
	return &OperationLog{
		id:              generateID(),
		userID:          userID,
		username:        username,
		userDisplayName: userDisplayName,
		deviceID:        deviceID,
		deviceName:      deviceName,
		operationType:   operationType,
		operationDesc:   operationDesc,
		targetObject:    targetObject,
		result:          OperationResultSuccess, // 默认成功
		clientIP:        clientIP,
		userAgent:       userAgent,
		createdAt:       time.Now(),
		updatedAt:       time.Now(),
	}
}

// RecordFailure 记录操作失败
func (ol *OperationLog) RecordFailure(errorMessage string) {
	ol.result = OperationResultFailure
	ol.errorMessage = errorMessage
	ol.updatedAt = time.Now()
}

// RecordWarning 记录操作警告
func (ol *OperationLog) RecordWarning(warningMessage string) {
	ol.result = OperationResultWarning
	ol.errorMessage = warningMessage
	ol.updatedAt = time.Now()
}

// Getters
func (ol *OperationLog) ID() string                   { return ol.id }
func (ol *OperationLog) UserID() string              { return ol.userID }
func (ol *OperationLog) Username() string            { return ol.username }
func (ol *OperationLog) UserDisplayName() string     { return ol.userDisplayName }
func (ol *OperationLog) DeviceID() string            { return ol.deviceID }
func (ol *OperationLog) DeviceName() string          { return ol.deviceName }
func (ol *OperationLog) OperationType() OperationType { return ol.operationType }
func (ol *OperationLog) OperationDesc() string       { return ol.operationDesc }
func (ol *OperationLog) TargetObject() string        { return ol.targetObject }
func (ol *OperationLog) Result() OperationResult     { return ol.result }
func (ol *OperationLog) ErrorMessage() string        { return ol.errorMessage }
func (ol *OperationLog) ClientIP() string            { return ol.clientIP }
func (ol *OperationLog) UserAgent() string           { return ol.userAgent }
func (ol *OperationLog) CreatedAt() time.Time        { return ol.createdAt }
func (ol *OperationLog) UpdatedAt() time.Time        { return ol.updatedAt }

// GetOperationTypeDescription 获取操作类型描述
func GetOperationTypeDescription(opType OperationType) string {
	descriptions := map[OperationType]string{
		OperationTypeDeviceStart:      "启动设备",
		OperationTypeDeviceStop:       "停止设备",
		OperationTypeDeviceReset:      "重置设备",
		OperationTypeDeviceMaintain:   "设备维护",
		OperationTypeTrayMove:         "移动托盘",
		OperationTypeTrayExtract:      "取出托盘",
		OperationTypeTrayReturn:       "归还托盘",
		OperationTypeTrayCreate:       "创建托盘",
		OperationTypeTrayDelete:       "删除托盘",
		OperationTypeUserLogin:        "用户登录",
		OperationTypeUserLogout:       "用户登出",
		OperationTypeUserCreate:       "创建用户",
		OperationTypeUserUpdate:       "更新用户",
		OperationTypeUserDelete:       "删除用户",
		OperationTypeSystemBackup:     "系统备份",
		OperationTypeSystemRestore:    "系统恢复",
		OperationTypeSystemConfig:     "系统配置",
		OperationTypeSystemUpdate:     "系统更新",
		OperationTypePLCWrite:         "PLC写入操作",
		OperationTypePLCRead:          "PLC读取操作",
		OperationTypeLaserCalibrate:   "激光校准",
		OperationTypeLEDMessage:       "LED消息发送",
	}
	if desc, exists := descriptions[opType]; exists {
		return desc
	}
	return string(opType)
}

// generateID 生成唯一ID (简化实现，实际应使用UUID)
func generateID() string {
	return time.Now().Format("20060102150405") + "001"
}