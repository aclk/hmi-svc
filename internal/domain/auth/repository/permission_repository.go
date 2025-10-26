package repository

import (
	"context"

	"go-backend/internal/domain/auth/entity"
	coreentity "go-backend/internal/domain/core/entity"
)

// PermissionRepository 权限仓储接口
type PermissionRepository interface {
	// Permission CRUD
	CreatePermission(ctx context.Context, permission *entity.Permission) error
	GetPermissionByID(ctx context.Context, id uint) (*entity.Permission, error)
	GetPermissionByCode(ctx context.Context, code string) (*entity.Permission, error)
	UpdatePermission(ctx context.Context, permission *entity.Permission) error
	DeletePermission(ctx context.Context, id uint) error
	ListPermissions(ctx context.Context, isEnabled *bool, limit, offset int) ([]*entity.Permission, int64, error)
	GetPermissionTree(ctx context.Context) ([]*entity.Permission, error)

	// Role CRUD
	CreateRole(ctx context.Context, role *entity.Role) error
	GetRoleByID(ctx context.Context, id uint) (*entity.Role, error)
	GetRoleByCode(ctx context.Context, code string) (*entity.Role, error)
	UpdateRole(ctx context.Context, role *entity.Role) error
	DeleteRole(ctx context.Context, id uint) error
	ListRoles(ctx context.Context, isEnabled *bool, limit, offset int) ([]*entity.Role, int64, error)

	// Resource CRUD
	CreateResource(ctx context.Context, resource *entity.Resource) error
	GetResourceByID(ctx context.Context, id uint) (*entity.Resource, error)
	GetResourceByCode(ctx context.Context, code string) (*entity.Resource, error)
	UpdateResource(ctx context.Context, resource *entity.Resource) error
	DeleteResource(ctx context.Context, id uint) error
	ListResources(ctx context.Context, resourceType string, isEnabled *bool, limit, offset int) ([]*entity.Resource, int64, error)
	GetResourceTree(ctx context.Context, resourceType string) ([]*entity.Resource, error)

	// User-Role Relationships
	AssignRoleToUser(ctx context.Context, userID, roleID uint, assignedBy string) error
	RemoveRoleFromUser(ctx context.Context, userID, roleID uint) error
	GetUserRoles(ctx context.Context, userID uint) ([]*entity.Role, error)
	GetRoleUsers(ctx context.Context, roleID uint) ([]*coreentity.User, error)
	BatchAssignRolesToUser(ctx context.Context, userID uint, roleIDs []uint, assignedBy string) error
	BatchRemoveRolesFromUser(ctx context.Context, userID uint, roleIDs []uint) error

	// Role-Permission Relationships
	AssignPermissionToRole(ctx context.Context, roleID, permissionID uint, assignedBy string) error
	RemovePermissionFromRole(ctx context.Context, roleID, permissionID uint) error
	GetRolePermissions(ctx context.Context, roleID uint) ([]*entity.Permission, error)
	GetPermissionRoles(ctx context.Context, permissionID uint) ([]*entity.Role, error)
	BatchAssignPermissionsToRole(ctx context.Context, roleID uint, permissionIDs []uint, assignedBy string) error
	BatchRemovePermissionsFromRole(ctx context.Context, roleID uint, permissionIDs []uint) error

	// Permission-Resource Relationships
	AssignResourceToPermission(ctx context.Context, permissionID, resourceID uint, assignedBy string) error
	RemoveResourceFromPermission(ctx context.Context, permissionID, resourceID uint) error
	GetPermissionResources(ctx context.Context, permissionID uint) ([]*entity.Resource, error)
	GetResourcePermissions(ctx context.Context, resourceID uint) ([]*entity.Permission, error)

	// User Permission Tree
	GetUserPermissionTree(ctx context.Context, userID uint) ([]*entity.Permission, error)
	GetUserResources(ctx context.Context, userID uint, resourceType string) ([]*entity.Resource, error)
	CheckUserPermission(ctx context.Context, userID uint, permissionCode string) (bool, error)
	CheckUserResourceAccess(ctx context.Context, userID uint, resourcePath, httpMethod string) (bool, error)
}
