package entity

import (
	"time"
)

// UserRole 用户角色枚举
type UserRole string

const (
	UserRoleAdmin      UserRole = "admin"
	UserRoleSupervisor UserRole = "supervisor"
	UserRoleOperator   UserRole = "operator"
	UserRoleViewer     UserRole = "viewer"
)

// UserStatus 用户状态
type UserStatus string

const (
	UserStatusActive   UserStatus = "active"
	UserStatusInactive UserStatus = "inactive"
	UserStatusLocked   UserStatus = "locked"
)

// User 用户实体
type User struct {
	ID                 uint       `gorm:"primaryKey;autoIncrement" json:"id"`
	Username           string     `gorm:"uniqueIndex;size:64;not null" json:"username"`
	Password           string     `gorm:"size:256;not null" json:"-"` // 不序列化密码
	DisplayName        string     `gorm:"size:100" json:"display_name"`
	Email              string     `gorm:"size:128" json:"email"`
	Phone              string     `gorm:"size:32" json:"phone"`
	Role               UserRole   `gorm:"size:32;not null;default:operator;index" json:"role"`
	Status             UserStatus `gorm:"size:32;default:active;index" json:"status"`
	Language           string     `gorm:"size:10;default:zh_CN" json:"language"`
	AutoLogoutMinutes  int        `gorm:"default:30" json:"auto_logout_minutes"`
	CanExtractTray     bool       `gorm:"default:true" json:"can_extract_tray"`
	ShowWarnings       bool       `gorm:"default:true" json:"show_warnings"`
	CreatedAt          time.Time  `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt          time.Time  `gorm:"autoUpdateTime" json:"updated_at"`
	LastLoginAt        *time.Time `json:"last_login_at,omitempty"`
	CreatedBy          string     `gorm:"size:64" json:"created_by,omitempty"`
	UpdatedBy          string     `gorm:"size:64" json:"updated_by,omitempty"`
}

// TableName 指定表名
func (User) TableName() string {
	return "users"
}

// IsAdmin 判断是否是管理员
func (u *User) IsAdmin() bool {
	return u.Role == UserRoleAdmin
}

// IsSupervisor 判断是否是主管
func (u *User) IsSupervisor() bool {
	return u.Role == UserRoleSupervisor
}

// IsOperator 判断是否是操作员
func (u *User) IsOperator() bool {
	return u.Role == UserRoleOperator
}

// IsActive 判断用户是否活跃
func (u *User) IsActive() bool {
	return u.Status == UserStatusActive
}

// CanPerformOperation 判断是否可以执行操作
func (u *User) CanPerformOperation() bool {
	return u.IsActive() && (u.IsAdmin() || u.IsSupervisor() || u.IsOperator())
}

// HasPermission 判断是否有指定权限（简化版，基于角色）
func (u *User) HasPermission(requiredRole UserRole) bool {
	if !u.IsActive() {
		return false
	}

	// 权限层级：admin > supervisor > operator > viewer
	roleLevel := map[UserRole]int{
		UserRoleAdmin:      4,
		UserRoleSupervisor: 3,
		UserRoleOperator:   2,
		UserRoleViewer:     1,
	}

	return roleLevel[u.Role] >= roleLevel[requiredRole]
}

// UpdateLastLogin 更新最后登录时间
func (u *User) UpdateLastLogin() {
	now := time.Now()
	u.LastLoginAt = &now
}

// Lock 锁定用户
func (u *User) Lock() {
	u.Status = UserStatusLocked
}

// Unlock 解锁用户
func (u *User) Unlock() {
	u.Status = UserStatusActive
}

// UserSession 用户会话实体
type UserSession struct {
	ID           uint      `gorm:"primaryKey;autoIncrement" json:"id"`
	UserID       uint      `gorm:"not null;index" json:"user_id"`
	SessionToken string    `gorm:"uniqueIndex;size:256;not null" json:"session_token"`
	IPAddress    string    `gorm:"size:50" json:"ip_address"`
	UserAgent    string    `gorm:"type:text" json:"user_agent"`
	LoginAt      time.Time `gorm:"autoCreateTime" json:"login_at"`
	LogoutAt     *time.Time `json:"logout_at,omitempty"`
	ExpiresAt    time.Time `gorm:"not null" json:"expires_at"`
	IsActive     bool      `gorm:"default:true;index" json:"is_active"`

	// 关联
	User *User `gorm:"foreignKey:UserID" json:"user,omitempty"`
}

// TableName 指定表名
func (UserSession) TableName() string {
	return "user_sessions"
}

// IsExpired 判断会话是否过期
func (s *UserSession) IsExpired() bool {
	return time.Now().After(s.ExpiresAt)
}

// IsValid 判断会话是否有效
func (s *UserSession) IsValid() bool {
	return s.IsActive && !s.IsExpired()
}

// Logout 登出
func (s *UserSession) Logout() {
	now := time.Now()
	s.LogoutAt = &now
	s.IsActive = false
}

// UserTrayPermission 用户托盘权限实体
type UserTrayPermission struct {
	ID        uint      `gorm:"primaryKey;autoIncrement" json:"id"`
	UserID    uint      `gorm:"not null;index" json:"user_id"`
	TrayCode  string    `gorm:"size:50;not null;index" json:"tray_code"`
	CanRead   bool      `gorm:"default:true" json:"can_read"`
	CanWrite  bool      `gorm:"default:true" json:"can_write"`
	CreatedAt time.Time `gorm:"autoCreateTime" json:"created_at"`
	CreatedBy string    `gorm:"size:64" json:"created_by,omitempty"`

	// 关联
	User *User `gorm:"foreignKey:UserID" json:"user,omitempty"`
}

// TableName 指定表名
func (UserTrayPermission) TableName() string {
	return "user_tray_permissions"
}
