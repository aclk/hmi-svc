package entity

import (
	"time"

	coreentity "go-backend/internal/domain/core/entity"
)

// Permission 权限实体
type Permission struct {
	ID             uint      `gorm:"primaryKey;autoIncrement" json:"id"`
	PermissionCode string    `gorm:"uniqueIndex;size:100;not null" json:"permission_code"` // 权限编码，如 user:create
	PermissionName string    `gorm:"size:100;not null" json:"permission_name"`             // 权限名称
	Description    string    `gorm:"size:500" json:"description"`                          // 权限描述
	PermissionType string    `gorm:"size:50;default:menu" json:"permission_type"`          // 权限类型: menu, button, api
	ParentID       *uint     `gorm:"index" json:"parent_id"`                               // 父权限ID
	SortOrder      int       `gorm:"default:0" json:"sort_order"`                          // 排序顺序
	IsEnabled      bool      `gorm:"default:true;index" json:"is_enabled"`                 // 是否启用
	CreatedAt      time.Time `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt      time.Time `gorm:"autoUpdateTime" json:"updated_at"`
	CreatedBy      string    `gorm:"size:64" json:"created_by,omitempty"`
	UpdatedBy      string    `gorm:"size:64" json:"updated_by,omitempty"`

	// 关联
	Parent   *Permission   `gorm:"foreignKey:ParentID" json:"parent,omitempty"`
	Children []*Permission `gorm:"foreignKey:ParentID" json:"children,omitempty"`
}

// TableName 指定表名
func (Permission) TableName() string {
	return "permissions"
}

// IsActive 判断权限是否激活
func (p *Permission) IsActive() bool {
	return p.IsEnabled
}

// HasParent 判断是否有父权限
func (p *Permission) HasParent() bool {
	return p.ParentID != nil
}

// Role 角色实体
type Role struct {
	ID          uint      `gorm:"primaryKey;autoIncrement" json:"id"`
	RoleCode    string    `gorm:"uniqueIndex;size:50;not null" json:"role_code"`  // 角色编码
	RoleName    string    `gorm:"size:100;not null" json:"role_name"`             // 角色名称
	Description string    `gorm:"size:500" json:"description"`                    // 角色描述
	IsSystem    bool      `gorm:"default:false" json:"is_system"`                 // 是否系统角色（不可删除）
	IsEnabled   bool      `gorm:"default:true;index" json:"is_enabled"`           // 是否启用
	SortOrder   int       `gorm:"default:0" json:"sort_order"`                    // 排序顺序
	CreatedAt   time.Time `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt   time.Time `gorm:"autoUpdateTime" json:"updated_at"`
	CreatedBy   string    `gorm:"size:64" json:"created_by,omitempty"`
	UpdatedBy   string    `gorm:"size:64" json:"updated_by,omitempty"`

	// 关联
	Permissions []*Permission         `gorm:"many2many:role_permissions;" json:"permissions,omitempty"`
	Users       []*coreentity.User    `gorm:"many2many:user_roles;" json:"users,omitempty"`
}

// TableName 指定表名
func (Role) TableName() string {
	return "roles"
}

// IsActive 判断角色是否激活
func (r *Role) IsActive() bool {
	return r.IsEnabled
}

// CanBeDeleted 判断角色是否可以被删除
func (r *Role) CanBeDeleted() bool {
	return !r.IsSystem
}

// UserRole 用户角色关联表
type UserRole struct {
	ID         uint      `gorm:"primaryKey;autoIncrement" json:"id"`
	UserID     uint      `gorm:"not null;index" json:"user_id"`
	RoleID     uint      `gorm:"not null;index" json:"role_id"`
	AssignedAt time.Time `gorm:"autoCreateTime" json:"assigned_at"`
	AssignedBy string    `gorm:"size:64" json:"assigned_by,omitempty"`

	// 关联
	User *coreentity.User `gorm:"foreignKey:UserID" json:"user,omitempty"`
	Role *Role            `gorm:"foreignKey:RoleID" json:"role,omitempty"`
}

// TableName 指定表名
func (UserRole) TableName() string {
	return "user_roles"
}

// RolePermission 角色权限关联表
type RolePermission struct {
	ID           uint      `gorm:"primaryKey;autoIncrement" json:"id"`
	RoleID       uint      `gorm:"not null;index" json:"role_id"`
	PermissionID uint      `gorm:"not null;index" json:"permission_id"`
	AssignedAt   time.Time `gorm:"autoCreateTime" json:"assigned_at"`
	AssignedBy   string    `gorm:"size:64" json:"assigned_by,omitempty"`

	// 关联
	Role       *Role       `gorm:"foreignKey:RoleID" json:"role,omitempty"`
	Permission *Permission `gorm:"foreignKey:PermissionID" json:"permission,omitempty"`
}

// TableName 指定表名
func (RolePermission) TableName() string {
	return "role_permissions"
}

// Resource 资源实体（菜单/按钮/API等）
type Resource struct {
	ID           uint      `gorm:"primaryKey;autoIncrement" json:"id"`
	ResourceCode string    `gorm:"uniqueIndex;size:100;not null" json:"resource_code"` // 资源编码
	ResourceName string    `gorm:"size:100;not null" json:"resource_name"`             // 资源名称
	ResourceType string    `gorm:"size:50;not null;index" json:"resource_type"`        // 资源类型: menu, button, api
	ResourcePath string    `gorm:"size:500" json:"resource_path"`                      // 资源路径/URL
	HttpMethod   string    `gorm:"size:20" json:"http_method"`                         // HTTP方法（API资源）
	Icon         string    `gorm:"size:100" json:"icon"`                               // 图标（菜单资源）
	ParentID     *uint     `gorm:"index" json:"parent_id"`                             // 父资源ID
	SortOrder    int       `gorm:"default:0" json:"sort_order"`                        // 排序顺序
	IsEnabled    bool      `gorm:"default:true;index" json:"is_enabled"`               // 是否启用
	Description  string    `gorm:"size:500" json:"description"`                        // 描述
	CreatedAt    time.Time `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt    time.Time `gorm:"autoUpdateTime" json:"updated_at"`
	CreatedBy    string    `gorm:"size:64" json:"created_by,omitempty"`
	UpdatedBy    string    `gorm:"size:64" json:"updated_by,omitempty"`

	// 关联
	Parent      *Resource     `gorm:"foreignKey:ParentID" json:"parent,omitempty"`
	Children    []*Resource   `gorm:"foreignKey:ParentID" json:"children,omitempty"`
	Permissions []*Permission `gorm:"many2many:permission_resources;" json:"permissions,omitempty"`
}

// TableName 指定表名
func (Resource) TableName() string {
	return "resources"
}

// IsActive 判断资源是否激活
func (r *Resource) IsActive() bool {
	return r.IsEnabled
}

// IsMenu 判断是否为菜单资源
func (r *Resource) IsMenu() bool {
	return r.ResourceType == "menu"
}

// IsButton 判断是否为按钮资源
func (r *Resource) IsButton() bool {
	return r.ResourceType == "button"
}

// IsAPI 判断是否为API资源
func (r *Resource) IsAPI() bool {
	return r.ResourceType == "api"
}

// PermissionResource 权限资源关联表
type PermissionResource struct {
	ID           uint      `gorm:"primaryKey;autoIncrement" json:"id"`
	PermissionID uint      `gorm:"not null;index" json:"permission_id"`
	ResourceID   uint      `gorm:"not null;index" json:"resource_id"`
	AssignedAt   time.Time `gorm:"autoCreateTime" json:"assigned_at"`
	AssignedBy   string    `gorm:"size:64" json:"assigned_by,omitempty"`

	// 关联
	Permission *Permission `gorm:"foreignKey:PermissionID" json:"permission,omitempty"`
	Resource   *Resource   `gorm:"foreignKey:ResourceID" json:"resource,omitempty"`
}

// TableName 指定表名
func (PermissionResource) TableName() string {
	return "permission_resources"
}
