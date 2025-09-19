package values

import (
	"fmt"
	"regexp"
	"strings"
	"time"

	"go-backend/internal/shared/types"
)

// UserID 用户ID值对象
type UserID struct {
	value string
}

// NewUserID 创建用户ID
func NewUserID(value string) (UserID, error) {
	id := UserID{value: strings.TrimSpace(value)}
	if err := id.Validate(); err != nil {
		return UserID{}, err
	}
	return id, nil
}

// MustUserID 创建用户ID（会panic）
func MustUserID(value string) UserID {
	id, err := NewUserID(value)
	if err != nil {
		panic(err)
	}
	return id
}

// Validate 验证用户ID
func (id UserID) Validate() error {
	if id.value == "" {
		return fmt.Errorf("user ID cannot be empty")
	}

	if len(id.value) < 3 || len(id.value) > 50 {
		return fmt.Errorf("user ID must be between 3 and 50 characters")
	}

	// 验证格式：字母开头，可包含字母、数字、下划线、点
	matched, _ := regexp.MatchString(`^[a-zA-Z][a-zA-Z0-9._]*$`, id.value)
	if !matched {
		return fmt.Errorf("user ID must start with a letter and contain only letters, numbers, underscores, and dots")
	}

	return nil
}

// Value 获取值
func (id UserID) Value() string {
	return id.value
}

// String 字符串表示
func (id UserID) String() string {
	return id.value
}

// Equals 比较相等性
func (id UserID) Equals(other types.ValueObject) bool {
	if otherID, ok := other.(UserID); ok {
		return id.value == otherID.value
	}
	return false
}

// IsEmpty 检查是否为空
func (id UserID) IsEmpty() bool {
	return id.value == ""
}

// Username 用户名值对象
type Username struct {
	value string
}

// NewUsername 创建用户名
func NewUsername(value string) (Username, error) {
	username := Username{value: strings.TrimSpace(value)}
	if err := username.Validate(); err != nil {
		return Username{}, err
	}
	return username, nil
}

// Validate 验证用户名
func (u Username) Validate() error {
	if u.value == "" {
		return fmt.Errorf("username cannot be empty")
	}
	if len(u.value) < 2 || len(u.value) > 50 {
		return fmt.Errorf("username must be between 2 and 50 characters")
	}
	return nil
}

// Value 获取值
func (u Username) Value() string {
	return u.value
}

// String 字符串表示
func (u Username) String() string {
	return u.value
}

// Equals 比较相等性
func (u Username) Equals(other types.ValueObject) bool {
	if otherUsername, ok := other.(Username); ok {
		return u.value == otherUsername.value
	}
	return false
}

// Email 邮箱值对象
type Email struct {
	value string
}

// NewEmail 创建邮箱
func NewEmail(value string) (Email, error) {
	email := Email{value: strings.TrimSpace(strings.ToLower(value))}
	if err := email.Validate(); err != nil {
		return Email{}, err
	}
	return email, nil
}

// Validate 验证邮箱
func (e Email) Validate() error {
	if e.value == "" {
		return fmt.Errorf("email cannot be empty")
	}

	// 简单的邮箱格式验证
	emailRegex := `^[a-zA-Z0-9._%+-]+@[a-zA-Z0-9.-]+\.[a-zA-Z]{2,}$`
	matched, _ := regexp.MatchString(emailRegex, e.value)
	if !matched {
		return fmt.Errorf("invalid email format")
	}

	return nil
}

// Value 获取值
func (e Email) Value() string {
	return e.value
}

// String 字符串表示
func (e Email) String() string {
	return e.value
}

// Equals 比较相等性
func (e Email) Equals(other types.ValueObject) bool {
	if otherEmail, ok := other.(Email); ok {
		return e.value == otherEmail.value
	}
	return false
}

// Domain 获取邮箱域名
func (e Email) Domain() string {
	parts := strings.Split(e.value, "@")
	if len(parts) == 2 {
		return parts[1]
	}
	return ""
}

// UserRole 用户角色值对象
type UserRole struct {
	value string
}

const (
	UserRoleAdmin     = "admin"
	UserRoleOperator  = "operator"
	UserRoleSupervisor = "supervisor"
	UserRoleViewer    = "viewer"
	UserRoleMaintainer = "maintainer"
)

var validUserRoles = map[string]bool{
	UserRoleAdmin:      true,
	UserRoleOperator:   true,
	UserRoleSupervisor: true,
	UserRoleViewer:     true,
	UserRoleMaintainer: true,
}

// NewUserRole 创建用户角色
func NewUserRole(value string) (UserRole, error) {
	role := UserRole{value: strings.TrimSpace(strings.ToLower(value))}
	if err := role.Validate(); err != nil {
		return UserRole{}, err
	}
	return role, nil
}

// Validate 验证用户角色
func (r UserRole) Validate() error {
	if r.value == "" {
		return fmt.Errorf("user role cannot be empty")
	}
	if !validUserRoles[r.value] {
		return fmt.Errorf("invalid user role: %s", r.value)
	}
	return nil
}

// Value 获取值
func (r UserRole) Value() string {
	return r.value
}

// String 字符串表示
func (r UserRole) String() string {
	return r.value
}

// Equals 比较相等性
func (r UserRole) Equals(other types.ValueObject) bool {
	if otherRole, ok := other.(UserRole); ok {
		return r.value == otherRole.value
	}
	return false
}

// IsAdmin 是否为管理员
func (r UserRole) IsAdmin() bool {
	return r.value == UserRoleAdmin
}

// IsOperator 是否为操作员
func (r UserRole) IsOperator() bool {
	return r.value == UserRoleOperator
}

// IsSupervisor 是否为主管
func (r UserRole) IsSupervisor() bool {
	return r.value == UserRoleSupervisor
}

// IsViewer 是否为查看者
func (r UserRole) IsViewer() bool {
	return r.value == UserRoleViewer
}

// IsMaintainer 是否为维护员
func (r UserRole) IsMaintainer() bool {
	return r.value == UserRoleMaintainer
}

// CanManageUsers 是否可以管理用户
func (r UserRole) CanManageUsers() bool {
	return r.IsAdmin()
}

// CanOperateMachines 是否可以操作机器
func (r UserRole) CanOperateMachines() bool {
	return r.IsAdmin() || r.IsOperator() || r.IsSupervisor()
}

// CanViewData 是否可以查看数据
func (r UserRole) CanViewData() bool {
	return true // 所有角色都可以查看数据
}

// CanMaintainSystem 是否可以维护系统
func (r UserRole) CanMaintainSystem() bool {
	return r.IsAdmin() || r.IsMaintainer()
}

// UserStatus 用户状态值对象
type UserStatus struct {
	value string
}

const (
	UserStatusActive    = "active"
	UserStatusInactive  = "inactive"
	UserStatusSuspended = "suspended"
	UserStatusLocked    = "locked"
)

var validUserStatuses = map[string]bool{
	UserStatusActive:    true,
	UserStatusInactive:  true,
	UserStatusSuspended: true,
	UserStatusLocked:    true,
}

// NewUserStatus 创建用户状态
func NewUserStatus(value string) (UserStatus, error) {
	status := UserStatus{value: strings.TrimSpace(strings.ToLower(value))}
	if err := status.Validate(); err != nil {
		return UserStatus{}, err
	}
	return status, nil
}

// Validate 验证用户状态
func (s UserStatus) Validate() error {
	if s.value == "" {
		return fmt.Errorf("user status cannot be empty")
	}
	if !validUserStatuses[s.value] {
		return fmt.Errorf("invalid user status: %s", s.value)
	}
	return nil
}

// Value 获取值
func (s UserStatus) Value() string {
	return s.value
}

// String 字符串表示
func (s UserStatus) String() string {
	return s.value
}

// Equals 比较相等性
func (s UserStatus) Equals(other types.ValueObject) bool {
	if otherStatus, ok := other.(UserStatus); ok {
		return s.value == otherStatus.value
	}
	return false
}

// IsActive 是否激活
func (s UserStatus) IsActive() bool {
	return s.value == UserStatusActive
}

// IsInactive 是否未激活
func (s UserStatus) IsInactive() bool {
	return s.value == UserStatusInactive
}

// IsSuspended 是否暂停
func (s UserStatus) IsSuspended() bool {
	return s.value == UserStatusSuspended
}

// IsLocked 是否锁定
func (s UserStatus) IsLocked() bool {
	return s.value == UserStatusLocked
}

// CanLogin 是否可以登录
func (s UserStatus) CanLogin() bool {
	return s.IsActive()
}

// SessionDuration 会话持续时间值对象
type SessionDuration struct {
	value time.Duration
}

// NewSessionDuration 创建会话持续时间
func NewSessionDuration(value time.Duration) (SessionDuration, error) {
	duration := SessionDuration{value: value}
	if err := duration.Validate(); err != nil {
		return SessionDuration{}, err
	}
	return duration, nil
}

// Validate 验证会话持续时间
func (d SessionDuration) Validate() error {
	if d.value <= 0 {
		return fmt.Errorf("session duration must be positive")
	}
	if d.value > 24*time.Hour {
		return fmt.Errorf("session duration cannot exceed 24 hours")
	}
	return nil
}

// Value 获取值
func (d SessionDuration) Value() time.Duration {
	return d.value
}

// String 字符串表示
func (d SessionDuration) String() string {
	return d.value.String()
}

// Equals 比较相等性
func (d SessionDuration) Equals(other types.ValueObject) bool {
	if otherDuration, ok := other.(SessionDuration); ok {
		return d.value == otherDuration.value
	}
	return false
}

// Hours 获取小时数
func (d SessionDuration) Hours() float64 {
	return d.value.Hours()
}

// Minutes 获取分钟数
func (d SessionDuration) Minutes() float64 {
	return d.value.Minutes()
}

// Seconds 获取秒数
func (d SessionDuration) Seconds() float64 {
	return d.value.Seconds()
}

// IsExpired 检查是否过期
func (d SessionDuration) IsExpired(startTime time.Time) bool {
	return time.Since(startTime) > d.value
}