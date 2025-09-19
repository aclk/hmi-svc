package entities

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"time"

	"go-backend/examples/domain/user/values"
	"go-backend/internal/shared/types"
)

// User 用户聚合根
type User struct {
	id            values.UserID
	username      values.Username
	email         values.Email
	passwordHash  string
	role          values.UserRole
	status        values.UserStatus
	profile       *UserProfile
	settings      *UserSettings
	sessions      []*UserSession
	events        []types.DomainEvent
	version       int
	createdAt     time.Time
	updatedAt     time.Time
	lastLoginAt   *time.Time
	loginAttempts int
}

// UserProfile 用户资料
type UserProfile struct {
	FirstName    string `json:"first_name"`
	LastName     string `json:"last_name"`
	Department   string `json:"department"`
	Position     string `json:"position"`
	Phone        string `json:"phone"`
	Avatar       string `json:"avatar"`
	Language     string `json:"language"`
	Timezone     string `json:"timezone"`
}

// UserSettings 用户设置
type UserSettings struct {
	Theme                string                     `json:"theme"`
	Notifications        *NotificationSettings      `json:"notifications"`
	Dashboard            *DashboardSettings         `json:"dashboard"`
	SessionTimeout       values.SessionDuration     `json:"session_timeout"`
	TwoFactorEnabled     bool                       `json:"two_factor_enabled"`
	AutoLockTime         time.Duration              `json:"auto_lock_time"`
	PreferredMachineView string                     `json:"preferred_machine_view"`
	CustomFilters        map[string]interface{}     `json:"custom_filters"`
}

// NotificationSettings 通知设置
type NotificationSettings struct {
	Email          bool `json:"email"`
	Browser        bool `json:"browser"`
	Mobile         bool `json:"mobile"`
	MachineAlerts  bool `json:"machine_alerts"`
	SystemAlerts   bool `json:"system_alerts"`
	MaintenanceAlerts bool `json:"maintenance_alerts"`
}

// DashboardSettings 仪表板设置
type DashboardSettings struct {
	Layout      string                 `json:"layout"`
	Widgets     []string               `json:"widgets"`
	RefreshRate time.Duration          `json:"refresh_rate"`
	Favorites   []string               `json:"favorites"`
	CustomViews map[string]interface{} `json:"custom_views"`
}

// UserSession 用户会话
type UserSession struct {
	ID        string    `json:"id"`
	Token     string    `json:"token"`
	DeviceID  string    `json:"device_id"`
	IPAddress string    `json:"ip_address"`
	UserAgent string    `json:"user_agent"`
	CreatedAt time.Time `json:"created_at"`
	ExpiresAt time.Time `json:"expires_at"`
	IsActive  bool      `json:"is_active"`
}

// NewUser 创建新用户
func NewUser(
	id values.UserID,
	username values.Username,
	email values.Email,
	password string,
	role values.UserRole,
) (*User, error) {
	if err := id.Validate(); err != nil {
		return nil, err
	}
	if err := username.Validate(); err != nil {
		return nil, err
	}
	if err := email.Validate(); err != nil {
		return nil, err
	}
	if err := role.Validate(); err != nil {
		return nil, err
	}

	// 验证密码强度
	if err := validatePassword(password); err != nil {
		return nil, err
	}

	// 哈希密码
	passwordHash, err := hashPassword(password)
	if err != nil {
		return nil, fmt.Errorf("failed to hash password: %w", err)
	}

	// 创建默认设置
	defaultSettings := &UserSettings{
		Theme:                "light",
		SessionTimeout:       values.SessionDuration{},
		TwoFactorEnabled:     false,
		AutoLockTime:         30 * time.Minute,
		PreferredMachineView: "grid",
		Notifications: &NotificationSettings{
			Email:             true,
			Browser:           true,
			Mobile:            false,
			MachineAlerts:     true,
			SystemAlerts:      true,
			MaintenanceAlerts: true,
		},
		Dashboard: &DashboardSettings{
			Layout:      "default",
			Widgets:     []string{"machine_status", "alerts", "tasks"},
			RefreshRate: 30 * time.Second,
			Favorites:   []string{},
			CustomViews: make(map[string]interface{}),
		},
		CustomFilters: make(map[string]interface{}),
	}

	// 设置默认会话超时
	sessionTimeout, _ := values.NewSessionDuration(8 * time.Hour)
	defaultSettings.SessionTimeout = sessionTimeout

	user := &User{
		id:            id,
		username:      username,
		email:         email,
		passwordHash:  passwordHash,
		role:          role,
		status:        values.UserStatus{},
		profile:       &UserProfile{Language: "zh-CN", Timezone: "Asia/Shanghai"},
		settings:      defaultSettings,
		sessions:      make([]*UserSession, 0),
		events:        make([]types.DomainEvent, 0),
		version:       1,
		createdAt:     time.Now(),
		updatedAt:     time.Now(),
		loginAttempts: 0,
	}

	// 设置默认状态
	user.status, _ = values.NewUserStatus(values.UserStatusActive)

	// 发布用户创建事件
	user.addEvent(&UserCreatedEvent{
		UserID:     id,
		Username:   username,
		Email:      email,
		Role:       role,
		OccurredAt: time.Now(),
	})

	return user, nil
}

// Reconstruct 重构用户（从存储中恢复）
func Reconstruct(
	id values.UserID,
	username values.Username,
	email values.Email,
	passwordHash string,
	role values.UserRole,
	status values.UserStatus,
	profile *UserProfile,
	settings *UserSettings,
	version int,
	createdAt, updatedAt time.Time,
	lastLoginAt *time.Time,
	loginAttempts int,
) *User {
	return &User{
		id:            id,
		username:      username,
		email:         email,
		passwordHash:  passwordHash,
		role:          role,
		status:        status,
		profile:       profile,
		settings:      settings,
		sessions:      make([]*UserSession, 0),
		events:        make([]types.DomainEvent, 0),
		version:       version,
		createdAt:     createdAt,
		updatedAt:     updatedAt,
		lastLoginAt:   lastLoginAt,
		loginAttempts: loginAttempts,
	}
}

// ID 获取用户ID
func (u *User) ID() interface{} {
	return u.id
}

// Version 获取版本号
func (u *User) Version() int {
	return u.version
}

// DomainEvents 获取领域事件
func (u *User) DomainEvents() []types.DomainEvent {
	return u.events
}

// ClearDomainEvents 清除领域事件
func (u *User) ClearDomainEvents() {
	u.events = make([]types.DomainEvent, 0)
}

// 访问器方法

// GetID 获取用户ID
func (u *User) GetID() values.UserID {
	return u.id
}

// GetUsername 获取用户名
func (u *User) GetUsername() values.Username {
	return u.username
}

// GetEmail 获取邮箱
func (u *User) GetEmail() values.Email {
	return u.email
}

// GetRole 获取角色
func (u *User) GetRole() values.UserRole {
	return u.role
}

// GetStatus 获取状态
func (u *User) GetStatus() values.UserStatus {
	return u.status
}

// GetProfile 获取用户资料
func (u *User) GetProfile() *UserProfile {
	return u.profile
}

// GetSettings 获取用户设置
func (u *User) GetSettings() *UserSettings {
	return u.settings
}

// GetCreatedAt 获取创建时间
func (u *User) GetCreatedAt() time.Time {
	return u.createdAt
}

// GetUpdatedAt 获取更新时间
func (u *User) GetUpdatedAt() time.Time {
	return u.updatedAt
}

// GetLastLoginAt 获取最后登录时间
func (u *User) GetLastLoginAt() *time.Time {
	return u.lastLoginAt
}

// GetLoginAttempts 获取登录尝试次数
func (u *User) GetLoginAttempts() int {
	return u.loginAttempts
}

// 业务方法

// Authenticate 认证用户
func (u *User) Authenticate(password string) error {
	if !u.status.CanLogin() {
		return NewUserError("USER_CANNOT_LOGIN", fmt.Sprintf("User status is %s", u.status.String()))
	}

	if u.loginAttempts >= 5 {
		// 自动锁定账户
		u.status, _ = values.NewUserStatus(values.UserStatusLocked)
		u.updatedAt = time.Now()
		u.version++

		u.addEvent(&UserLockedEvent{
			UserID:     u.id,
			Reason:     "Too many failed login attempts",
			OccurredAt: time.Now(),
		})

		return NewUserError("USER_LOCKED", "Account locked due to too many failed attempts")
	}

	if !verifyPassword(password, u.passwordHash) {
		u.loginAttempts++
		u.updatedAt = time.Now()

		u.addEvent(&LoginFailedEvent{
			UserID:     u.id,
			Reason:     "Invalid password",
			Attempts:   u.loginAttempts,
			OccurredAt: time.Now(),
		})

		return NewUserError("INVALID_CREDENTIALS", "Invalid password")
	}

	// 认证成功
	now := time.Now()
	u.lastLoginAt = &now
	u.loginAttempts = 0
	u.updatedAt = now

	u.addEvent(&UserLoggedInEvent{
		UserID:     u.id,
		LoginAt:    now,
		OccurredAt: now,
	})

	return nil
}

// CreateSession 创建会话
func (u *User) CreateSession(deviceID, ipAddress, userAgent string) (*UserSession, error) {
	if !u.status.CanLogin() {
		return nil, NewUserError("USER_CANNOT_LOGIN", "User cannot login")
	}

	// 生成会话Token
	token, err := generateSessionToken()
	if err != nil {
		return nil, fmt.Errorf("failed to generate session token: %w", err)
	}

	// 生成会话ID
	sessionID, err := generateSessionID()
	if err != nil {
		return nil, fmt.Errorf("failed to generate session ID: %w", err)
	}

	session := &UserSession{
		ID:        sessionID,
		Token:     token,
		DeviceID:  deviceID,
		IPAddress: ipAddress,
		UserAgent: userAgent,
		CreatedAt: time.Now(),
		ExpiresAt: time.Now().Add(u.settings.SessionTimeout.Value()),
		IsActive:  true,
	}

	u.sessions = append(u.sessions, session)
	u.updatedAt = time.Now()

	u.addEvent(&SessionCreatedEvent{
		UserID:    u.id,
		SessionID: sessionID,
		DeviceID:  deviceID,
		IPAddress: ipAddress,
		ExpiresAt: session.ExpiresAt,
		OccurredAt: time.Now(),
	})

	return session, nil
}

// TerminateSession 终止会话
func (u *User) TerminateSession(sessionID string) error {
	for _, session := range u.sessions {
		if session.ID == sessionID && session.IsActive {
			session.IsActive = false
			u.updatedAt = time.Now()

			u.addEvent(&SessionTerminatedEvent{
				UserID:     u.id,
				SessionID:  sessionID,
				OccurredAt: time.Now(),
			})

			return nil
		}
	}

	return NewUserError("SESSION_NOT_FOUND", "Session not found")
}

// TerminateAllSessions 终止所有会话
func (u *User) TerminateAllSessions() {
	activeSessionCount := 0
	for _, session := range u.sessions {
		if session.IsActive {
			session.IsActive = false
			activeSessionCount++
		}
	}

	if activeSessionCount > 0 {
		u.updatedAt = time.Now()
		u.addEvent(&AllSessionsTerminatedEvent{
			UserID:       u.id,
			SessionCount: activeSessionCount,
			OccurredAt:   time.Now(),
		})
	}
}

// ChangePassword 修改密码
func (u *User) ChangePassword(oldPassword, newPassword string) error {
	// 验证旧密码
	if !verifyPassword(oldPassword, u.passwordHash) {
		return NewUserError("INVALID_OLD_PASSWORD", "Invalid old password")
	}

	// 验证新密码强度
	if err := validatePassword(newPassword); err != nil {
		return err
	}

	// 哈希新密码
	newPasswordHash, err := hashPassword(newPassword)
	if err != nil {
		return fmt.Errorf("failed to hash new password: %w", err)
	}

	u.passwordHash = newPasswordHash
	u.updatedAt = time.Now()
	u.version++

	// 终止所有现有会话
	u.TerminateAllSessions()

	u.addEvent(&PasswordChangedEvent{
		UserID:     u.id,
		OccurredAt: time.Now(),
	})

	return nil
}

// UpdateProfile 更新用户资料
func (u *User) UpdateProfile(profile *UserProfile) error {
	if profile == nil {
		return NewUserError("INVALID_PROFILE", "Profile cannot be nil")
	}

	oldProfile := u.profile
	u.profile = profile
	u.updatedAt = time.Now()
	u.version++

	u.addEvent(&UserProfileUpdatedEvent{
		UserID:     u.id,
		OldProfile: oldProfile,
		NewProfile: profile,
		OccurredAt: time.Now(),
	})

	return nil
}

// UpdateSettings 更新用户设置
func (u *User) UpdateSettings(settings *UserSettings) error {
	if settings == nil {
		return NewUserError("INVALID_SETTINGS", "Settings cannot be nil")
	}

	// 验证会话超时
	if err := settings.SessionTimeout.Validate(); err != nil {
		return err
	}

	oldSettings := u.settings
	u.settings = settings
	u.updatedAt = time.Now()
	u.version++

	u.addEvent(&UserSettingsUpdatedEvent{
		UserID:      u.id,
		OldSettings: oldSettings,
		NewSettings: settings,
		OccurredAt:  time.Now(),
	})

	return nil
}

// ChangeRole 修改角色
func (u *User) ChangeRole(newRole values.UserRole) error {
	if err := newRole.Validate(); err != nil {
		return err
	}

	if u.role.Equals(newRole) {
		return NewUserError("SAME_ROLE", "New role is the same as current role")
	}

	oldRole := u.role
	u.role = newRole
	u.updatedAt = time.Now()
	u.version++

	// 终止所有现有会话（角色变更需要重新登录）
	u.TerminateAllSessions()

	u.addEvent(&UserRoleChangedEvent{
		UserID:     u.id,
		OldRole:    oldRole,
		NewRole:    newRole,
		OccurredAt: time.Now(),
	})

	return nil
}

// Activate 激活用户
func (u *User) Activate() error {
	if u.status.IsActive() {
		return NewUserError("ALREADY_ACTIVE", "User is already active")
	}

	oldStatus := u.status
	u.status, _ = values.NewUserStatus(values.UserStatusActive)
	u.loginAttempts = 0
	u.updatedAt = time.Now()
	u.version++

	u.addEvent(&UserStatusChangedEvent{
		UserID:     u.id,
		OldStatus:  oldStatus,
		NewStatus:  u.status,
		OccurredAt: time.Now(),
	})

	return nil
}

// Deactivate 停用用户
func (u *User) Deactivate() error {
	if u.status.IsInactive() {
		return NewUserError("ALREADY_INACTIVE", "User is already inactive")
	}

	oldStatus := u.status
	u.status, _ = values.NewUserStatus(values.UserStatusInactive)
	u.updatedAt = time.Now()
	u.version++

	// 终止所有会话
	u.TerminateAllSessions()

	u.addEvent(&UserStatusChangedEvent{
		UserID:     u.id,
		OldStatus:  oldStatus,
		NewStatus:  u.status,
		OccurredAt: time.Now(),
	})

	return nil
}

// Suspend 暂停用户
func (u *User) Suspend(reason string) error {
	if u.status.IsSuspended() {
		return NewUserError("ALREADY_SUSPENDED", "User is already suspended")
	}

	oldStatus := u.status
	u.status, _ = values.NewUserStatus(values.UserStatusSuspended)
	u.updatedAt = time.Now()
	u.version++

	// 终止所有会话
	u.TerminateAllSessions()

	u.addEvent(&UserSuspendedEvent{
		UserID:     u.id,
		Reason:     reason,
		OccurredAt: time.Now(),
	})

	return nil
}

// Unlock 解锁用户
func (u *User) Unlock() error {
	if !u.status.IsLocked() {
		return NewUserError("NOT_LOCKED", "User is not locked")
	}

	oldStatus := u.status
	u.status, _ = values.NewUserStatus(values.UserStatusActive)
	u.loginAttempts = 0
	u.updatedAt = time.Now()
	u.version++

	u.addEvent(&UserUnlockedEvent{
		UserID:     u.id,
		OldStatus:  oldStatus,
		OccurredAt: time.Now(),
	})

	return nil
}

// 私有辅助方法

// addEvent 添加领域事件
func (u *User) addEvent(event types.DomainEvent) {
	u.events = append(u.events, event)
}

// Equals 比较相等性
func (u *User) Equals(other types.Entity) bool {
	if otherUser, ok := other.(*User); ok {
		return u.id.Equals(otherUser.id)
	}
	return false
}

// IsActive 检查用户是否激活
func (u *User) IsActive() bool {
	return u.status.IsActive()
}

// CanLogin 检查是否可以登录
func (u *User) CanLogin() bool {
	return u.status.CanLogin() && u.loginAttempts < 5
}

// HasPermission 检查是否有权限
func (u *User) HasPermission(permission string) bool {
	switch permission {
	case "manage_users":
		return u.role.CanManageUsers()
	case "operate_machines":
		return u.role.CanOperateMachines()
	case "view_data":
		return u.role.CanViewData()
	case "maintain_system":
		return u.role.CanMaintainSystem()
	default:
		return false
	}
}

// GetActiveSessions 获取活跃会话
func (u *User) GetActiveSessions() []*UserSession {
	activeSessions := make([]*UserSession, 0)
	now := time.Now()

	for _, session := range u.sessions {
		if session.IsActive && session.ExpiresAt.After(now) {
			activeSessions = append(activeSessions, session)
		}
	}

	return activeSessions
}

// GetSessionCount 获取会话数量
func (u *User) GetSessionCount() int {
	return len(u.GetActiveSessions())
}

// 密码相关的辅助函数

// validatePassword 验证密码强度
func validatePassword(password string) error {
	if len(password) < 8 {
		return NewUserError("WEAK_PASSWORD", "Password must be at least 8 characters long")
	}

	if len(password) > 128 {
		return NewUserError("WEAK_PASSWORD", "Password cannot exceed 128 characters")
	}

	// 可以添加更多密码强度验证规则
	return nil
}

// hashPassword 哈希密码
func hashPassword(password string) (string, error) {
	// 生成随机盐
	salt := make([]byte, 32)
	_, err := rand.Read(salt)
	if err != nil {
		return "", err
	}

	// 组合密码和盐
	passwordWithSalt := append([]byte(password), salt...)

	// 计算哈希
	hash := sha256.Sum256(passwordWithSalt)

	// 组合盐和哈希值
	result := append(salt, hash[:]...)

	return hex.EncodeToString(result), nil
}

// verifyPassword 验证密码
func verifyPassword(password, hashedPassword string) bool {
	// 解码哈希密码
	data, err := hex.DecodeString(hashedPassword)
	if err != nil {
		return false
	}

	if len(data) != 64 { // 32字节盐 + 32字节哈希
		return false
	}

	// 提取盐和哈希
	salt := data[:32]
	storedHash := data[32:]

	// 计算提供密码的哈希
	passwordWithSalt := append([]byte(password), salt...)
	computedHash := sha256.Sum256(passwordWithSalt)

	// 比较哈希值
	for i := 0; i < 32; i++ {
		if storedHash[i] != computedHash[i] {
			return false
		}
	}

	return true
}

// generateSessionToken 生成会话Token
func generateSessionToken() (string, error) {
	bytes := make([]byte, 32)
	_, err := rand.Read(bytes)
	if err != nil {
		return "", err
	}
	return hex.EncodeToString(bytes), nil
}

// generateSessionID 生成会话ID
func generateSessionID() (string, error) {
	bytes := make([]byte, 16)
	_, err := rand.Read(bytes)
	if err != nil {
		return "", err
	}
	return hex.EncodeToString(bytes), nil
}