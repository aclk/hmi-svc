package repositories

import (
	"context"
	"fmt"

	"gorm.io/gorm"

	"go-backend/internal/domain/auth/entity"
	"go-backend/internal/domain/auth/repository"
	coreentity "go-backend/internal/domain/core/entity"
)

// permissionRepository 权限仓储实现
type permissionRepository struct {
	db *gorm.DB
}

// NewPermissionRepository 创建权限仓储
func NewPermissionRepository(db *gorm.DB) repository.PermissionRepository {
	return &permissionRepository{db: db}
}

// CreatePermission 创建权限
func (r *permissionRepository) CreatePermission(ctx context.Context, permission *entity.Permission) error {
	return r.db.WithContext(ctx).Create(permission).Error
}

// GetPermissionByID 根据ID获取权限
func (r *permissionRepository) GetPermissionByID(ctx context.Context, id uint) (*entity.Permission, error) {
	var permission entity.Permission
	err := r.db.WithContext(ctx).
		Preload("Parent").
		Preload("Children").
		First(&permission, id).Error
	if err != nil {
		return nil, err
	}
	return &permission, nil
}

// GetPermissionByCode 根据编码获取权限
func (r *permissionRepository) GetPermissionByCode(ctx context.Context, code string) (*entity.Permission, error) {
	var permission entity.Permission
	err := r.db.WithContext(ctx).
		Preload("Parent").
		Preload("Children").
		Where("permission_code = ?", code).
		First(&permission).Error
	if err != nil {
		return nil, err
	}
	return &permission, nil
}

// UpdatePermission 更新权限
func (r *permissionRepository) UpdatePermission(ctx context.Context, permission *entity.Permission) error {
	return r.db.WithContext(ctx).Save(permission).Error
}

// DeletePermission 删除权限
func (r *permissionRepository) DeletePermission(ctx context.Context, id uint) error {
	return r.db.WithContext(ctx).Delete(&entity.Permission{}, id).Error
}

// ListPermissions 查询权限列表
func (r *permissionRepository) ListPermissions(ctx context.Context, isEnabled *bool, limit, offset int) ([]*entity.Permission, int64, error) {
	var permissions []*entity.Permission
	var total int64

	query := r.db.WithContext(ctx).Model(&entity.Permission{})

	if isEnabled != nil {
		query = query.Where("is_enabled = ?", *isEnabled)
	}

	// 获取总数
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	// 获取列表
	err := query.
		Preload("Parent").
		Order("sort_order ASC, id ASC").
		Limit(limit).
		Offset(offset).
		Find(&permissions).Error

	return permissions, total, err
}

// GetPermissionTree 获取权限树
func (r *permissionRepository) GetPermissionTree(ctx context.Context) ([]*entity.Permission, error) {
	var permissions []*entity.Permission

	// 获取所有根权限（没有父级）
	err := r.db.WithContext(ctx).
		Where("parent_id IS NULL").
		Order("sort_order ASC, id ASC").
		Find(&permissions).Error

	if err != nil {
		return nil, err
	}

	// 递归加载子权限
	for _, perm := range permissions {
		if err := r.loadPermissionChildren(ctx, perm); err != nil {
			return nil, err
		}
	}

	return permissions, nil
}

// loadPermissionChildren 递归加载子权限
func (r *permissionRepository) loadPermissionChildren(ctx context.Context, permission *entity.Permission) error {
	var children []*entity.Permission
	err := r.db.WithContext(ctx).
		Where("parent_id = ?", permission.ID).
		Order("sort_order ASC, id ASC").
		Find(&children).Error

	if err != nil {
		return err
	}

	permission.Children = children

	for _, child := range children {
		if err := r.loadPermissionChildren(ctx, child); err != nil {
			return err
		}
	}

	return nil
}

// CreateRole 创建角色
func (r *permissionRepository) CreateRole(ctx context.Context, role *entity.Role) error {
	return r.db.WithContext(ctx).Create(role).Error
}

// GetRoleByID 根据ID获取角色
func (r *permissionRepository) GetRoleByID(ctx context.Context, id uint) (*entity.Role, error) {
	var role entity.Role
	err := r.db.WithContext(ctx).
		Preload("Permissions").
		First(&role, id).Error
	if err != nil {
		return nil, err
	}
	return &role, nil
}

// GetRoleByCode 根据编码获取角色
func (r *permissionRepository) GetRoleByCode(ctx context.Context, code string) (*entity.Role, error) {
	var role entity.Role
	err := r.db.WithContext(ctx).
		Preload("Permissions").
		Where("role_code = ?", code).
		First(&role).Error
	if err != nil {
		return nil, err
	}
	return &role, nil
}

// UpdateRole 更新角色
func (r *permissionRepository) UpdateRole(ctx context.Context, role *entity.Role) error {
	return r.db.WithContext(ctx).Save(role).Error
}

// DeleteRole 删除角色
func (r *permissionRepository) DeleteRole(ctx context.Context, id uint) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		// 删除角色相关关联
		if err := tx.Where("role_id = ?", id).Delete(&entity.UserRole{}).Error; err != nil {
			return err
		}
		if err := tx.Where("role_id = ?", id).Delete(&entity.RolePermission{}).Error; err != nil {
			return err
		}
		// 删除角色
		return tx.Delete(&entity.Role{}, id).Error
	})
}

// ListRoles 查询角色列表
func (r *permissionRepository) ListRoles(ctx context.Context, isEnabled *bool, limit, offset int) ([]*entity.Role, int64, error) {
	var roles []*entity.Role
	var total int64

	query := r.db.WithContext(ctx).Model(&entity.Role{})

	if isEnabled != nil {
		query = query.Where("is_enabled = ?", *isEnabled)
	}

	// 获取总数
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	// 获取列表
	err := query.
		Preload("Permissions").
		Order("sort_order ASC, id ASC").
		Limit(limit).
		Offset(offset).
		Find(&roles).Error

	return roles, total, err
}

// CreateResource 创建资源
func (r *permissionRepository) CreateResource(ctx context.Context, resource *entity.Resource) error {
	return r.db.WithContext(ctx).Create(resource).Error
}

// GetResourceByID 根据ID获取资源
func (r *permissionRepository) GetResourceByID(ctx context.Context, id uint) (*entity.Resource, error) {
	var resource entity.Resource
	err := r.db.WithContext(ctx).
		Preload("Parent").
		Preload("Children").
		Preload("Permissions").
		First(&resource, id).Error
	if err != nil {
		return nil, err
	}
	return &resource, nil
}

// GetResourceByCode 根据编码获取资源
func (r *permissionRepository) GetResourceByCode(ctx context.Context, code string) (*entity.Resource, error) {
	var resource entity.Resource
	err := r.db.WithContext(ctx).
		Preload("Parent").
		Preload("Children").
		Preload("Permissions").
		Where("resource_code = ?", code).
		First(&resource).Error
	if err != nil {
		return nil, err
	}
	return &resource, nil
}

// UpdateResource 更新资源
func (r *permissionRepository) UpdateResource(ctx context.Context, resource *entity.Resource) error {
	return r.db.WithContext(ctx).Save(resource).Error
}

// DeleteResource 删除资源
func (r *permissionRepository) DeleteResource(ctx context.Context, id uint) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		// 删除资源相关关联
		if err := tx.Where("resource_id = ?", id).Delete(&entity.PermissionResource{}).Error; err != nil {
			return err
		}
		// 删除资源
		return tx.Delete(&entity.Resource{}, id).Error
	})
}

// ListResources 查询资源列表
func (r *permissionRepository) ListResources(ctx context.Context, resourceType string, isEnabled *bool, limit, offset int) ([]*entity.Resource, int64, error) {
	var resources []*entity.Resource
	var total int64

	query := r.db.WithContext(ctx).Model(&entity.Resource{})

	if resourceType != "" {
		query = query.Where("resource_type = ?", resourceType)
	}

	if isEnabled != nil {
		query = query.Where("is_enabled = ?", *isEnabled)
	}

	// 获取总数
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	// 获取列表
	err := query.
		Preload("Parent").
		Order("sort_order ASC, id ASC").
		Limit(limit).
		Offset(offset).
		Find(&resources).Error

	return resources, total, err
}

// GetResourceTree 获取资源树
func (r *permissionRepository) GetResourceTree(ctx context.Context, resourceType string) ([]*entity.Resource, error) {
	query := r.db.WithContext(ctx).Where("parent_id IS NULL")

	if resourceType != "" {
		query = query.Where("resource_type = ?", resourceType)
	}

	var resources []*entity.Resource
	err := query.Order("sort_order ASC, id ASC").Find(&resources).Error
	if err != nil {
		return nil, err
	}

	// 递归加载子资源
	for _, res := range resources {
		if err := r.loadResourceChildren(ctx, res, resourceType); err != nil {
			return nil, err
		}
	}

	return resources, nil
}

// loadResourceChildren 递归加载子资源
func (r *permissionRepository) loadResourceChildren(ctx context.Context, resource *entity.Resource, resourceType string) error {
	query := r.db.WithContext(ctx).Where("parent_id = ?", resource.ID)

	if resourceType != "" {
		query = query.Where("resource_type = ?", resourceType)
	}

	var children []*entity.Resource
	err := query.Order("sort_order ASC, id ASC").Find(&children).Error
	if err != nil {
		return err
	}

	resource.Children = children

	for _, child := range children {
		if err := r.loadResourceChildren(ctx, child, resourceType); err != nil {
			return err
		}
	}

	return nil
}

// AssignRoleToUser 分配角色给用户
func (r *permissionRepository) AssignRoleToUser(ctx context.Context, userID, roleID uint, assignedBy string) error {
	// 检查是否已存在
	var count int64
	r.db.WithContext(ctx).Model(&entity.UserRole{}).
		Where("user_id = ? AND role_id = ?", userID, roleID).
		Count(&count)

	if count > 0 {
		return fmt.Errorf("user role already exists")
	}

	userRole := &entity.UserRole{
		UserID:     userID,
		RoleID:     roleID,
		AssignedBy: assignedBy,
	}
	return r.db.WithContext(ctx).Create(userRole).Error
}

// RemoveRoleFromUser 移除用户角色
func (r *permissionRepository) RemoveRoleFromUser(ctx context.Context, userID, roleID uint) error {
	return r.db.WithContext(ctx).
		Where("user_id = ? AND role_id = ?", userID, roleID).
		Delete(&entity.UserRole{}).Error
}

// GetUserRoles 获取用户的所有角色
func (r *permissionRepository) GetUserRoles(ctx context.Context, userID uint) ([]*entity.Role, error) {
	var roles []*entity.Role
	err := r.db.WithContext(ctx).
		Joins("JOIN user_roles ON user_roles.role_id = roles.id").
		Where("user_roles.user_id = ?", userID).
		Preload("Permissions").
		Find(&roles).Error
	return roles, err
}

// GetRoleUsers 获取角色的所有用户
func (r *permissionRepository) GetRoleUsers(ctx context.Context, roleID uint) ([]*coreentity.User, error) {
	var users []*coreentity.User
	err := r.db.WithContext(ctx).
		Joins("JOIN user_roles ON user_roles.user_id = users.id").
		Where("user_roles.role_id = ?", roleID).
		Find(&users).Error
	return users, err
}

// BatchAssignRolesToUser 批量分配角色给用户
func (r *permissionRepository) BatchAssignRolesToUser(ctx context.Context, userID uint, roleIDs []uint, assignedBy string) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		// 先删除现有角色
		if err := tx.Where("user_id = ?", userID).Delete(&entity.UserRole{}).Error; err != nil {
			return err
		}

		// 批量插入新角色
		for _, roleID := range roleIDs {
			userRole := &entity.UserRole{
				UserID:     userID,
				RoleID:     roleID,
				AssignedBy: assignedBy,
			}
			if err := tx.Create(userRole).Error; err != nil {
				return err
			}
		}
		return nil
	})
}

// BatchRemoveRolesFromUser 批量移除用户角色
func (r *permissionRepository) BatchRemoveRolesFromUser(ctx context.Context, userID uint, roleIDs []uint) error {
	return r.db.WithContext(ctx).
		Where("user_id = ? AND role_id IN ?", userID, roleIDs).
		Delete(&entity.UserRole{}).Error
}

// AssignPermissionToRole 分配权限给角色
func (r *permissionRepository) AssignPermissionToRole(ctx context.Context, roleID, permissionID uint, assignedBy string) error {
	// 检查是否已存在
	var count int64
	r.db.WithContext(ctx).Model(&entity.RolePermission{}).
		Where("role_id = ? AND permission_id = ?", roleID, permissionID).
		Count(&count)

	if count > 0 {
		return fmt.Errorf("role permission already exists")
	}

	rolePermission := &entity.RolePermission{
		RoleID:       roleID,
		PermissionID: permissionID,
		AssignedBy:   assignedBy,
	}
	return r.db.WithContext(ctx).Create(rolePermission).Error
}

// RemovePermissionFromRole 移除角色权限
func (r *permissionRepository) RemovePermissionFromRole(ctx context.Context, roleID, permissionID uint) error {
	return r.db.WithContext(ctx).
		Where("role_id = ? AND permission_id = ?", roleID, permissionID).
		Delete(&entity.RolePermission{}).Error
}

// GetRolePermissions 获取角色的所有权限
func (r *permissionRepository) GetRolePermissions(ctx context.Context, roleID uint) ([]*entity.Permission, error) {
	var permissions []*entity.Permission
	err := r.db.WithContext(ctx).
		Joins("JOIN role_permissions ON role_permissions.permission_id = permissions.id").
		Where("role_permissions.role_id = ?", roleID).
		Find(&permissions).Error
	return permissions, err
}

// GetPermissionRoles 获取权限的所有角色
func (r *permissionRepository) GetPermissionRoles(ctx context.Context, permissionID uint) ([]*entity.Role, error) {
	var roles []*entity.Role
	err := r.db.WithContext(ctx).
		Joins("JOIN role_permissions ON role_permissions.role_id = roles.id").
		Where("role_permissions.permission_id = ?", permissionID).
		Find(&roles).Error
	return roles, err
}

// BatchAssignPermissionsToRole 批量分配权限给角色
func (r *permissionRepository) BatchAssignPermissionsToRole(ctx context.Context, roleID uint, permissionIDs []uint, assignedBy string) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		// 先删除现有权限
		if err := tx.Where("role_id = ?", roleID).Delete(&entity.RolePermission{}).Error; err != nil {
			return err
		}

		// 批量插入新权限
		for _, permissionID := range permissionIDs {
			rolePermission := &entity.RolePermission{
				RoleID:       roleID,
				PermissionID: permissionID,
				AssignedBy:   assignedBy,
			}
			if err := tx.Create(rolePermission).Error; err != nil {
				return err
			}
		}
		return nil
	})
}

// BatchRemovePermissionsFromRole 批量移除角色权限
func (r *permissionRepository) BatchRemovePermissionsFromRole(ctx context.Context, roleID uint, permissionIDs []uint) error {
	return r.db.WithContext(ctx).
		Where("role_id = ? AND permission_id IN ?", roleID, permissionIDs).
		Delete(&entity.RolePermission{}).Error
}

// AssignResourceToPermission 分配资源给权限
func (r *permissionRepository) AssignResourceToPermission(ctx context.Context, permissionID, resourceID uint, assignedBy string) error {
	// 检查是否已存在
	var count int64
	r.db.WithContext(ctx).Model(&entity.PermissionResource{}).
		Where("permission_id = ? AND resource_id = ?", permissionID, resourceID).
		Count(&count)

	if count > 0 {
		return fmt.Errorf("permission resource already exists")
	}

	permissionResource := &entity.PermissionResource{
		PermissionID: permissionID,
		ResourceID:   resourceID,
		AssignedBy:   assignedBy,
	}
	return r.db.WithContext(ctx).Create(permissionResource).Error
}

// RemoveResourceFromPermission 移除权限资源
func (r *permissionRepository) RemoveResourceFromPermission(ctx context.Context, permissionID, resourceID uint) error {
	return r.db.WithContext(ctx).
		Where("permission_id = ? AND resource_id = ?", permissionID, resourceID).
		Delete(&entity.PermissionResource{}).Error
}

// GetPermissionResources 获取权限的所有资源
func (r *permissionRepository) GetPermissionResources(ctx context.Context, permissionID uint) ([]*entity.Resource, error) {
	var resources []*entity.Resource
	err := r.db.WithContext(ctx).
		Joins("JOIN permission_resources ON permission_resources.resource_id = resources.id").
		Where("permission_resources.permission_id = ?", permissionID).
		Find(&resources).Error
	return resources, err
}

// GetResourcePermissions 获取资源的所有权限
func (r *permissionRepository) GetResourcePermissions(ctx context.Context, resourceID uint) ([]*entity.Permission, error) {
	var permissions []*entity.Permission
	err := r.db.WithContext(ctx).
		Joins("JOIN permission_resources ON permission_resources.permission_id = permissions.id").
		Where("permission_resources.resource_id = ?", resourceID).
		Find(&permissions).Error
	return permissions, err
}

// GetUserPermissionTree 获取用户权限树
func (r *permissionRepository) GetUserPermissionTree(ctx context.Context, userID uint) ([]*entity.Permission, error) {
	var permissions []*entity.Permission

	// 通过用户->角色->权限关联查询
	err := r.db.WithContext(ctx).
		Distinct().
		Joins("JOIN role_permissions ON role_permissions.permission_id = permissions.id").
		Joins("JOIN user_roles ON user_roles.role_id = role_permissions.role_id").
		Where("user_roles.user_id = ? AND permissions.is_enabled = ? AND permissions.parent_id IS NULL", userID, true).
		Order("permissions.sort_order ASC, permissions.id ASC").
		Find(&permissions).Error

	if err != nil {
		return nil, err
	}

	// 递归加载子权限
	for _, perm := range permissions {
		if err := r.loadUserPermissionChildren(ctx, userID, perm); err != nil {
			return nil, err
		}
	}

	return permissions, nil
}

// loadUserPermissionChildren 递归加载用户的子权限
func (r *permissionRepository) loadUserPermissionChildren(ctx context.Context, userID uint, permission *entity.Permission) error {
	var children []*entity.Permission

	err := r.db.WithContext(ctx).
		Distinct().
		Joins("JOIN role_permissions ON role_permissions.permission_id = permissions.id").
		Joins("JOIN user_roles ON user_roles.role_id = role_permissions.role_id").
		Where("user_roles.user_id = ? AND permissions.is_enabled = ? AND permissions.parent_id = ?", userID, true, permission.ID).
		Order("permissions.sort_order ASC, permissions.id ASC").
		Find(&children).Error

	if err != nil {
		return err
	}

	permission.Children = children

	for _, child := range children {
		if err := r.loadUserPermissionChildren(ctx, userID, child); err != nil {
			return err
		}
	}

	return nil
}

// GetUserResources 获取用户资源
func (r *permissionRepository) GetUserResources(ctx context.Context, userID uint, resourceType string) ([]*entity.Resource, error) {
	query := r.db.WithContext(ctx).
		Distinct().
		Joins("JOIN permission_resources ON permission_resources.resource_id = resources.id").
		Joins("JOIN role_permissions ON role_permissions.permission_id = permission_resources.permission_id").
		Joins("JOIN user_roles ON user_roles.role_id = role_permissions.role_id").
		Where("user_roles.user_id = ? AND resources.is_enabled = ?", userID, true)

	if resourceType != "" {
		query = query.Where("resources.resource_type = ?", resourceType)
	}

	var resources []*entity.Resource
	err := query.
		Order("resources.sort_order ASC, resources.id ASC").
		Find(&resources).Error

	return resources, err
}

// CheckUserPermission 检查用户是否拥有指定权限
func (r *permissionRepository) CheckUserPermission(ctx context.Context, userID uint, permissionCode string) (bool, error) {
	var count int64
	err := r.db.WithContext(ctx).
		Model(&entity.Permission{}).
		Joins("JOIN role_permissions ON role_permissions.permission_id = permissions.id").
		Joins("JOIN user_roles ON user_roles.role_id = role_permissions.role_id").
		Where("user_roles.user_id = ? AND permissions.permission_code = ? AND permissions.is_enabled = ?", userID, permissionCode, true).
		Count(&count).Error

	if err != nil {
		return false, err
	}

	return count > 0, nil
}

// CheckUserResourceAccess 检查用户是否可以访问指定资源
func (r *permissionRepository) CheckUserResourceAccess(ctx context.Context, userID uint, resourcePath, httpMethod string) (bool, error) {
	var count int64

	query := r.db.WithContext(ctx).
		Model(&entity.Resource{}).
		Joins("JOIN permission_resources ON permission_resources.resource_id = resources.id").
		Joins("JOIN role_permissions ON role_permissions.permission_id = permission_resources.permission_id").
		Joins("JOIN user_roles ON user_roles.role_id = role_permissions.role_id").
		Where("user_roles.user_id = ? AND resources.resource_path = ? AND resources.is_enabled = ?", userID, resourcePath, true)

	if httpMethod != "" {
		query = query.Where("resources.http_method = ?", httpMethod)
	}

	err := query.Count(&count).Error

	if err != nil {
		return false, err
	}

	return count > 0, nil
}
