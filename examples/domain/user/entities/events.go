package entities

import (
	"time"

	"go-backend/examples/domain/user/values"
)

// UserCreatedEvent 用户创建事件
type UserCreatedEvent struct {
	UserID     values.UserID   `json:"user_id"`
	Username   values.Username `json:"username"`
	Email      values.Email    `json:"email"`
	Role       values.UserRole `json:"role"`
	OccurredAt time.Time       `json:"occurred_at"`
}

// EventType 事件类型
func (e *UserCreatedEvent) EventType() string {
	return "user.created"
}

// AggregateID 聚合ID
func (e *UserCreatedEvent) AggregateID() interface{} {
	return e.UserID
}

// OccurredAt 发生时间
func (e *UserCreatedEvent) OccurredAt() time.Time {
	return e.OccurredAt
}

// EventData 事件数据
func (e *UserCreatedEvent) EventData() interface{} {
	return e
}

// UserLoggedInEvent 用户登录事件
type UserLoggedInEvent struct {
	UserID     values.UserID `json:"user_id"`
	LoginAt    time.Time     `json:"login_at"`
	OccurredAt time.Time     `json:"occurred_at"`
}

// EventType 事件类型
func (e *UserLoggedInEvent) EventType() string {
	return "user.logged_in"
}

// AggregateID 聚合ID
func (e *UserLoggedInEvent) AggregateID() interface{} {
	return e.UserID
}

// OccurredAt 发生时间
func (e *UserLoggedInEvent) OccurredAt() time.Time {
	return e.OccurredAt
}

// EventData 事件数据
func (e *UserLoggedInEvent) EventData() interface{} {
	return e
}

// LoginFailedEvent 登录失败事件
type LoginFailedEvent struct {
	UserID     values.UserID `json:"user_id"`
	Reason     string        `json:"reason"`
	Attempts   int           `json:"attempts"`
	OccurredAt time.Time     `json:"occurred_at"`
}

// EventType 事件类型
func (e *LoginFailedEvent) EventType() string {
	return "user.login_failed"
}

// AggregateID 聚合ID
func (e *LoginFailedEvent) AggregateID() interface{} {
	return e.UserID
}

// OccurredAt 发生时间
func (e *LoginFailedEvent) OccurredAt() time.Time {
	return e.OccurredAt
}

// EventData 事件数据
func (e *LoginFailedEvent) EventData() interface{} {
	return e
}

// UserLockedEvent 用户锁定事件
type UserLockedEvent struct {
	UserID     values.UserID `json:"user_id"`
	Reason     string        `json:"reason"`
	OccurredAt time.Time     `json:"occurred_at"`
}

// EventType 事件类型
func (e *UserLockedEvent) EventType() string {
	return "user.locked"
}

// AggregateID 聚合ID
func (e *UserLockedEvent) AggregateID() interface{} {
	return e.UserID
}

// OccurredAt 发生时间
func (e *UserLockedEvent) OccurredAt() time.Time {
	return e.OccurredAt
}

// EventData 事件数据
func (e *UserLockedEvent) EventData() interface{} {
	return e
}

// UserUnlockedEvent 用户解锁事件
type UserUnlockedEvent struct {
	UserID     values.UserID     `json:"user_id"`
	OldStatus  values.UserStatus `json:"old_status"`
	OccurredAt time.Time         `json:"occurred_at"`
}

// EventType 事件类型
func (e *UserUnlockedEvent) EventType() string {
	return "user.unlocked"
}

// AggregateID 聚合ID
func (e *UserUnlockedEvent) AggregateID() interface{} {
	return e.UserID
}

// OccurredAt 发生时间
func (e *UserUnlockedEvent) OccurredAt() time.Time {
	return e.OccurredAt
}

// EventData 事件数据
func (e *UserUnlockedEvent) EventData() interface{} {
	return e
}

// UserSuspendedEvent 用户暂停事件
type UserSuspendedEvent struct {
	UserID     values.UserID `json:"user_id"`
	Reason     string        `json:"reason"`
	OccurredAt time.Time     `json:"occurred_at"`
}

// EventType 事件类型
func (e *UserSuspendedEvent) EventType() string {
	return "user.suspended"
}

// AggregateID 聚合ID
func (e *UserSuspendedEvent) AggregateID() interface{} {
	return e.UserID
}

// OccurredAt 发生时间
func (e *UserSuspendedEvent) OccurredAt() time.Time {
	return e.OccurredAt
}

// EventData 事件数据
func (e *UserSuspendedEvent) EventData() interface{} {
	return e
}

// UserStatusChangedEvent 用户状态变更事件
type UserStatusChangedEvent struct {
	UserID     values.UserID     `json:"user_id"`
	OldStatus  values.UserStatus `json:"old_status"`
	NewStatus  values.UserStatus `json:"new_status"`
	OccurredAt time.Time         `json:"occurred_at"`
}

// EventType 事件类型
func (e *UserStatusChangedEvent) EventType() string {
	return "user.status.changed"
}

// AggregateID 聚合ID
func (e *UserStatusChangedEvent) AggregateID() interface{} {
	return e.UserID
}

// OccurredAt 发生时间
func (e *UserStatusChangedEvent) OccurredAt() time.Time {
	return e.OccurredAt
}

// EventData 事件数据
func (e *UserStatusChangedEvent) EventData() interface{} {
	return e
}

// UserRoleChangedEvent 用户角色变更事件
type UserRoleChangedEvent struct {
	UserID     values.UserID   `json:"user_id"`
	OldRole    values.UserRole `json:"old_role"`
	NewRole    values.UserRole `json:"new_role"`
	OccurredAt time.Time       `json:"occurred_at"`
}

// EventType 事件类型
func (e *UserRoleChangedEvent) EventType() string {
	return "user.role.changed"
}

// AggregateID 聚合ID
func (e *UserRoleChangedEvent) AggregateID() interface{} {
	return e.UserID
}

// OccurredAt 发生时间
func (e *UserRoleChangedEvent) OccurredAt() time.Time {
	return e.OccurredAt
}

// EventData 事件数据
func (e *UserRoleChangedEvent) EventData() interface{} {
	return e
}

// PasswordChangedEvent 密码变更事件
type PasswordChangedEvent struct {
	UserID     values.UserID `json:"user_id"`
	OccurredAt time.Time     `json:"occurred_at"`
}

// EventType 事件类型
func (e *PasswordChangedEvent) EventType() string {
	return "user.password.changed"
}

// AggregateID 聚合ID
func (e *PasswordChangedEvent) AggregateID() interface{} {
	return e.UserID
}

// OccurredAt 发生时间
func (e *PasswordChangedEvent) OccurredAt() time.Time {
	return e.OccurredAt
}

// EventData 事件数据
func (e *PasswordChangedEvent) EventData() interface{} {
	return e
}

// UserProfileUpdatedEvent 用户资料更新事件
type UserProfileUpdatedEvent struct {
	UserID     values.UserID `json:"user_id"`
	OldProfile *UserProfile  `json:"old_profile"`
	NewProfile *UserProfile  `json:"new_profile"`
	OccurredAt time.Time     `json:"occurred_at"`
}

// EventType 事件类型
func (e *UserProfileUpdatedEvent) EventType() string {
	return "user.profile.updated"
}

// AggregateID 聚合ID
func (e *UserProfileUpdatedEvent) AggregateID() interface{} {
	return e.UserID
}

// OccurredAt 发生时间
func (e *UserProfileUpdatedEvent) OccurredAt() time.Time {
	return e.OccurredAt
}

// EventData 事件数据
func (e *UserProfileUpdatedEvent) EventData() interface{} {
	return e
}

// UserSettingsUpdatedEvent 用户设置更新事件
type UserSettingsUpdatedEvent struct {
	UserID      values.UserID `json:"user_id"`
	OldSettings *UserSettings `json:"old_settings"`
	NewSettings *UserSettings `json:"new_settings"`
	OccurredAt  time.Time     `json:"occurred_at"`
}

// EventType 事件类型
func (e *UserSettingsUpdatedEvent) EventType() string {
	return "user.settings.updated"
}

// AggregateID 聚合ID
func (e *UserSettingsUpdatedEvent) AggregateID() interface{} {
	return e.UserID
}

// OccurredAt 发生时间
func (e *UserSettingsUpdatedEvent) OccurredAt() time.Time {
	return e.OccurredAt
}

// EventData 事件数据
func (e *UserSettingsUpdatedEvent) EventData() interface{} {
	return e
}

// SessionCreatedEvent 会话创建事件
type SessionCreatedEvent struct {
	UserID     values.UserID `json:"user_id"`
	SessionID  string        `json:"session_id"`
	DeviceID   string        `json:"device_id"`
	IPAddress  string        `json:"ip_address"`
	ExpiresAt  time.Time     `json:"expires_at"`
	OccurredAt time.Time     `json:"occurred_at"`
}

// EventType 事件类型
func (e *SessionCreatedEvent) EventType() string {
	return "user.session.created"
}

// AggregateID 聚合ID
func (e *SessionCreatedEvent) AggregateID() interface{} {
	return e.UserID
}

// OccurredAt 发生时间
func (e *SessionCreatedEvent) OccurredAt() time.Time {
	return e.OccurredAt
}

// EventData 事件数据
func (e *SessionCreatedEvent) EventData() interface{} {
	return e
}

// SessionTerminatedEvent 会话终止事件
type SessionTerminatedEvent struct {
	UserID     values.UserID `json:"user_id"`
	SessionID  string        `json:"session_id"`
	OccurredAt time.Time     `json:"occurred_at"`
}

// EventType 事件类型
func (e *SessionTerminatedEvent) EventType() string {
	return "user.session.terminated"
}

// AggregateID 聚合ID
func (e *SessionTerminatedEvent) AggregateID() interface{} {
	return e.UserID
}

// OccurredAt 发生时间
func (e *SessionTerminatedEvent) OccurredAt() time.Time {
	return e.OccurredAt
}

// EventData 事件数据
func (e *SessionTerminatedEvent) EventData() interface{} {
	return e
}

// AllSessionsTerminatedEvent 所有会话终止事件
type AllSessionsTerminatedEvent struct {
	UserID       values.UserID `json:"user_id"`
	SessionCount int           `json:"session_count"`
	OccurredAt   time.Time     `json:"occurred_at"`
}

// EventType 事件类型
func (e *AllSessionsTerminatedEvent) EventType() string {
	return "user.sessions.all_terminated"
}

// AggregateID 聚合ID
func (e *AllSessionsTerminatedEvent) AggregateID() interface{} {
	return e.UserID
}

// OccurredAt 发生时间
func (e *AllSessionsTerminatedEvent) OccurredAt() time.Time {
	return e.OccurredAt
}

// EventData 事件数据
func (e *AllSessionsTerminatedEvent) EventData() interface{} {
	return e
}