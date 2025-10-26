package migrations

import (
	"gorm.io/gorm"

	"go-backend/internal/domain/auth/entity"
	coreentity "go-backend/internal/domain/core/entity"
)

// Migration006AddPermissionSystem 添加权限管理系统
type Migration006AddPermissionSystem struct{}

// ID 迁移ID
func (m *Migration006AddPermissionSystem) ID() string {
	return "006_add_permission_system"
}

// Up 执行迁移
func (m *Migration006AddPermissionSystem) Up(db *gorm.DB) error {
	// 创建权限表
	if err := db.AutoMigrate(&entity.Permission{}); err != nil {
		return err
	}

	// 创建角色表
	if err := db.AutoMigrate(&entity.Role{}); err != nil {
		return err
	}

	// 创建资源表
	if err := db.AutoMigrate(&entity.Resource{}); err != nil {
		return err
	}

	// 创建用户角色关联表
	if err := db.AutoMigrate(&entity.UserRole{}); err != nil {
		return err
	}

	// 创建角色权限关联表
	if err := db.AutoMigrate(&entity.RolePermission{}); err != nil {
		return err
	}

	// 创建权限资源关联表
	if err := db.AutoMigrate(&entity.PermissionResource{}); err != nil {
		return err
	}

	// 插入默认角色
	defaultRoles := []*entity.Role{
		{
			RoleCode:    "admin",
			RoleName:    "系统管理员",
			Description: "系统最高权限管理员",
			IsSystem:    true,
			IsEnabled:   true,
			SortOrder:   1,
			CreatedBy:   "system",
		},
		{
			RoleCode:    "supervisor",
			RoleName:    "主管",
			Description: "车间主管，具有管理权限",
			IsSystem:    true,
			IsEnabled:   true,
			SortOrder:   2,
			CreatedBy:   "system",
		},
		{
			RoleCode:    "operator",
			RoleName:    "操作员",
			Description: "普通操作员，具有基本操作权限",
			IsSystem:    true,
			IsEnabled:   true,
			SortOrder:   3,
			CreatedBy:   "system",
		},
		{
			RoleCode:    "viewer",
			RoleName:    "查看者",
			Description: "只读用户，只能查看不能操作",
			IsSystem:    true,
			IsEnabled:   true,
			SortOrder:   4,
			CreatedBy:   "system",
		},
	}

	for _, role := range defaultRoles {
		if err := db.FirstOrCreate(role, "role_code = ?", role.RoleCode).Error; err != nil {
			return err
		}
	}

	// 插入默认权限
	defaultPermissions := []*entity.Permission{
		// 系统管理权限
		{PermissionCode: "system:manage", PermissionName: "系统管理", PermissionType: "menu", SortOrder: 1, IsEnabled: true, CreatedBy: "system"},
		{PermissionCode: "user:view", PermissionName: "查看用户", PermissionType: "menu", SortOrder: 10, IsEnabled: true, CreatedBy: "system"},
		{PermissionCode: "user:create", PermissionName: "创建用户", PermissionType: "button", SortOrder: 11, IsEnabled: true, CreatedBy: "system"},
		{PermissionCode: "user:update", PermissionName: "更新用户", PermissionType: "button", SortOrder: 12, IsEnabled: true, CreatedBy: "system"},
		{PermissionCode: "user:delete", PermissionName: "删除用户", PermissionType: "button", SortOrder: 13, IsEnabled: true, CreatedBy: "system"},

		// 权限管理
		{PermissionCode: "permission:manage", PermissionName: "权限管理", PermissionType: "menu", SortOrder: 20, IsEnabled: true, CreatedBy: "system"},
		{PermissionCode: "role:view", PermissionName: "查看角色", PermissionType: "menu", SortOrder: 21, IsEnabled: true, CreatedBy: "system"},
		{PermissionCode: "role:create", PermissionName: "创建角色", PermissionType: "button", SortOrder: 22, IsEnabled: true, CreatedBy: "system"},
		{PermissionCode: "role:update", PermissionName: "更新角色", PermissionType: "button", SortOrder: 23, IsEnabled: true, CreatedBy: "system"},
		{PermissionCode: "role:delete", PermissionName: "删除角色", PermissionType: "button", SortOrder: 24, IsEnabled: true, CreatedBy: "system"},

		// 仓库操作权限
		{PermissionCode: "warehouse:manage", PermissionName: "仓库管理", PermissionType: "menu", SortOrder: 30, IsEnabled: true, CreatedBy: "system"},
		{PermissionCode: "warehouse:inbound", PermissionName: "入库操作", PermissionType: "button", SortOrder: 31, IsEnabled: true, CreatedBy: "system"},
		{PermissionCode: "warehouse:outbound", PermissionName: "出库操作", PermissionType: "button", SortOrder: 32, IsEnabled: true, CreatedBy: "system"},
		{PermissionCode: "warehouse:move", PermissionName: "移库操作", PermissionType: "button", SortOrder: 33, IsEnabled: true, CreatedBy: "system"},
		{PermissionCode: "warehouse:inventory", PermissionName: "盘点操作", PermissionType: "button", SortOrder: 34, IsEnabled: true, CreatedBy: "system"},

		// 队列管理权限
		{PermissionCode: "queue:manage", PermissionName: "队列管理", PermissionType: "menu", SortOrder: 40, IsEnabled: true, CreatedBy: "system"},
		{PermissionCode: "queue:view", PermissionName: "查看队列", PermissionType: "menu", SortOrder: 41, IsEnabled: true, CreatedBy: "system"},
		{PermissionCode: "queue:create", PermissionName: "创建队列", PermissionType: "button", SortOrder: 42, IsEnabled: true, CreatedBy: "system"},
		{PermissionCode: "queue:update", PermissionName: "更新队列", PermissionType: "button", SortOrder: 43, IsEnabled: true, CreatedBy: "system"},
		{PermissionCode: "queue:delete", PermissionName: "删除队列", PermissionType: "button", SortOrder: 44, IsEnabled: true, CreatedBy: "system"},
		{PermissionCode: "queue:retry", PermissionName: "重试队列", PermissionType: "button", SortOrder: 45, IsEnabled: true, CreatedBy: "system"},

		// 设备操作权限
		{PermissionCode: "device:manage", PermissionName: "设备管理", PermissionType: "menu", SortOrder: 50, IsEnabled: true, CreatedBy: "system"},
		{PermissionCode: "device:control", PermissionName: "设备控制", PermissionType: "button", SortOrder: 51, IsEnabled: true, CreatedBy: "system"},
		{PermissionCode: "device:monitor", PermissionName: "设备监控", PermissionType: "menu", SortOrder: 52, IsEnabled: true, CreatedBy: "system"},

		// 报表查询权限
		{PermissionCode: "report:view", PermissionName: "查看报表", PermissionType: "menu", SortOrder: 60, IsEnabled: true, CreatedBy: "system"},
		{PermissionCode: "report:export", PermissionName: "导出报表", PermissionType: "button", SortOrder: 61, IsEnabled: true, CreatedBy: "system"},
	}

	for _, perm := range defaultPermissions {
		if err := db.FirstOrCreate(perm, "permission_code = ?", perm.PermissionCode).Error; err != nil {
			return err
		}
	}

	// 为管理员角色分配所有权限
	var adminRole entity.Role
	if err := db.Where("role_code = ?", "admin").First(&adminRole).Error; err != nil {
		return err
	}

	var allPermissions []entity.Permission
	if err := db.Find(&allPermissions).Error; err != nil {
		return err
	}

	for _, perm := range allPermissions {
		rolePermission := &entity.RolePermission{
			RoleID:       adminRole.ID,
			PermissionID: perm.ID,
			AssignedBy:   "system",
		}
		db.FirstOrCreate(rolePermission, "role_id = ? AND permission_id = ?", adminRole.ID, perm.ID)
	}

	// 为默认admin用户分配admin角色（如果admin用户存在）
	var adminUser coreentity.User
	if err := db.Where("username = ?", "admin").First(&adminUser).Error; err == nil {
		userRole := &entity.UserRole{
			UserID:     adminUser.ID,
			RoleID:     adminRole.ID,
			AssignedBy: "system",
		}
		db.FirstOrCreate(userRole, "user_id = ? AND role_id = ?", adminUser.ID, adminRole.ID)
	}

	return nil
}

// Down 回滚迁移
func (m *Migration006AddPermissionSystem) Down(db *gorm.DB) error {
	// 删除关联表
	if err := db.Migrator().DropTable(&entity.PermissionResource{}); err != nil {
		return err
	}
	if err := db.Migrator().DropTable(&entity.RolePermission{}); err != nil {
		return err
	}
	if err := db.Migrator().DropTable(&entity.UserRole{}); err != nil {
		return err
	}

	// 删除主表
	if err := db.Migrator().DropTable(&entity.Resource{}); err != nil {
		return err
	}
	if err := db.Migrator().DropTable(&entity.Role{}); err != nil {
		return err
	}
	if err := db.Migrator().DropTable(&entity.Permission{}); err != nil {
		return err
	}

	return nil
}
