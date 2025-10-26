package services

import (
	"context"
	"fmt"

	"go-backend/internal/domain/auth/entity"
	"go-backend/internal/domain/auth/repository"
	"go-backend/internal/shared/types"
)

// PermissionService 权限管理服务
type PermissionService struct {
	permissionRepo repository.PermissionRepository
	logger         types.Logger
}

// NewPermissionService 创建权限管理服务
func NewPermissionService(
	permissionRepo repository.PermissionRepository,
	logger types.Logger,
) *PermissionService {
	return &PermissionService{
		permissionRepo: permissionRepo,
		logger:         logger,
	}
}

// CreatePermissionCommand 创建权限命令
type CreatePermissionCommand struct {
	PermissionCode string
	PermissionName string
	Description    string
	PermissionType string
	ParentID       *uint
	SortOrder      int
	IsEnabled      bool
	CreatedBy      string
}

// CreatePermission 创建权限
func (s *PermissionService) CreatePermission(ctx context.Context, cmd *CreatePermissionCommand) (*entity.Permission, error) {
	// 检查权限编码是否已存在
	existing, err := s.permissionRepo.GetPermissionByCode(ctx, cmd.PermissionCode)
	if err == nil && existing != nil {
		return nil, fmt.Errorf("permission code already exists: %s", cmd.PermissionCode)
	}

	permission := &entity.Permission{
		PermissionCode: cmd.PermissionCode,
		PermissionName: cmd.PermissionName,
		Description:    cmd.Description,
		PermissionType: cmd.PermissionType,
		ParentID:       cmd.ParentID,
		SortOrder:      cmd.SortOrder,
		IsEnabled:      cmd.IsEnabled,
		CreatedBy:      cmd.CreatedBy,
	}

	if err := s.permissionRepo.CreatePermission(ctx, permission); err != nil {
		s.logger.Error("Failed to create permission", "error", err)
		return nil, err
	}

	s.logger.Info("Permission created", "code", permission.PermissionCode, "id", permission.ID)
	return permission, nil
}

// UpdatePermissionCommand 更新权限命令
type UpdatePermissionCommand struct {
	ID             uint
	PermissionName string
	Description    string
	PermissionType string
	ParentID       *uint
	SortOrder      int
	IsEnabled      bool
	UpdatedBy      string
}

// UpdatePermission 更新权限
func (s *PermissionService) UpdatePermission(ctx context.Context, cmd *UpdatePermissionCommand) (*entity.Permission, error) {
	permission, err := s.permissionRepo.GetPermissionByID(ctx, cmd.ID)
	if err != nil {
		return nil, fmt.Errorf("permission not found: %w", err)
	}

	permission.PermissionName = cmd.PermissionName
	permission.Description = cmd.Description
	permission.PermissionType = cmd.PermissionType
	permission.ParentID = cmd.ParentID
	permission.SortOrder = cmd.SortOrder
	permission.IsEnabled = cmd.IsEnabled
	permission.UpdatedBy = cmd.UpdatedBy

	if err := s.permissionRepo.UpdatePermission(ctx, permission); err != nil {
		s.logger.Error("Failed to update permission", "error", err, "id", cmd.ID)
		return nil, err
	}

	s.logger.Info("Permission updated", "id", permission.ID)
	return permission, nil
}

// DeletePermission 删除权限
func (s *PermissionService) DeletePermission(ctx context.Context, id uint) error {
	if err := s.permissionRepo.DeletePermission(ctx, id); err != nil {
		s.logger.Error("Failed to delete permission", "error", err, "id", id)
		return err
	}

	s.logger.Info("Permission deleted", "id", id)
	return nil
}

// GetPermissionByID 根据ID获取权限
func (s *PermissionService) GetPermissionByID(ctx context.Context, id uint) (*entity.Permission, error) {
	return s.permissionRepo.GetPermissionByID(ctx, id)
}

// GetPermissionTree 获取权限树
func (s *PermissionService) GetPermissionTree(ctx context.Context) ([]*entity.Permission, error) {
	return s.permissionRepo.GetPermissionTree(ctx)
}

// ListPermissionsQuery 查询权限列表查询
type ListPermissionsQuery struct {
	IsEnabled *bool
	Page      int
	PageSize  int
}

// ListPermissionsResult 权限列表结果
type ListPermissionsResult struct {
	Permissions []*entity.Permission `json:"permissions"`
	Total       int64                `json:"total"`
	Page        int                  `json:"page"`
	PageSize    int                  `json:"page_size"`
}

// ListPermissions 查询权限列表
func (s *PermissionService) ListPermissions(ctx context.Context, query *ListPermissionsQuery) (*ListPermissionsResult, error) {
	offset := (query.Page - 1) * query.PageSize
	permissions, total, err := s.permissionRepo.ListPermissions(ctx, query.IsEnabled, query.PageSize, offset)
	if err != nil {
		return nil, err
	}

	return &ListPermissionsResult{
		Permissions: permissions,
		Total:       total,
		Page:        query.Page,
		PageSize:    query.PageSize,
	}, nil
}

// CreateRoleCommand 创建角色命令
type CreateRoleCommand struct {
	RoleCode    string
	RoleName    string
	Description string
	IsSystem    bool
	IsEnabled   bool
	SortOrder   int
	CreatedBy   string
}

// CreateRole 创建角色
func (s *PermissionService) CreateRole(ctx context.Context, cmd *CreateRoleCommand) (*entity.Role, error) {
	// 检查角色编码是否已存在
	existing, err := s.permissionRepo.GetRoleByCode(ctx, cmd.RoleCode)
	if err == nil && existing != nil {
		return nil, fmt.Errorf("role code already exists: %s", cmd.RoleCode)
	}

	role := &entity.Role{
		RoleCode:    cmd.RoleCode,
		RoleName:    cmd.RoleName,
		Description: cmd.Description,
		IsSystem:    cmd.IsSystem,
		IsEnabled:   cmd.IsEnabled,
		SortOrder:   cmd.SortOrder,
		CreatedBy:   cmd.CreatedBy,
	}

	if err := s.permissionRepo.CreateRole(ctx, role); err != nil {
		s.logger.Error("Failed to create role", "error", err)
		return nil, err
	}

	s.logger.Info("Role created", "code", role.RoleCode, "id", role.ID)
	return role, nil
}

// UpdateRoleCommand 更新角色命令
type UpdateRoleCommand struct {
	ID          uint
	RoleName    string
	Description string
	IsEnabled   bool
	SortOrder   int
	UpdatedBy   string
}

// UpdateRole 更新角色
func (s *PermissionService) UpdateRole(ctx context.Context, cmd *UpdateRoleCommand) (*entity.Role, error) {
	role, err := s.permissionRepo.GetRoleByID(ctx, cmd.ID)
	if err != nil {
		return nil, fmt.Errorf("role not found: %w", err)
	}

	role.RoleName = cmd.RoleName
	role.Description = cmd.Description
	role.IsEnabled = cmd.IsEnabled
	role.SortOrder = cmd.SortOrder
	role.UpdatedBy = cmd.UpdatedBy

	if err := s.permissionRepo.UpdateRole(ctx, role); err != nil {
		s.logger.Error("Failed to update role", "error", err, "id", cmd.ID)
		return nil, err
	}

	s.logger.Info("Role updated", "id", role.ID)
	return role, nil
}

// DeleteRole 删除角色
func (s *PermissionService) DeleteRole(ctx context.Context, id uint) error {
	role, err := s.permissionRepo.GetRoleByID(ctx, id)
	if err != nil {
		return fmt.Errorf("role not found: %w", err)
	}

	if !role.CanBeDeleted() {
		return fmt.Errorf("system role cannot be deleted")
	}

	if err := s.permissionRepo.DeleteRole(ctx, id); err != nil {
		s.logger.Error("Failed to delete role", "error", err, "id", id)
		return err
	}

	s.logger.Info("Role deleted", "id", id)
	return nil
}

// GetRoleByID 根据ID获取角色
func (s *PermissionService) GetRoleByID(ctx context.Context, id uint) (*entity.Role, error) {
	return s.permissionRepo.GetRoleByID(ctx, id)
}

// ListRolesQuery 查询角色列表查询
type ListRolesQuery struct {
	IsEnabled *bool
	Page      int
	PageSize  int
}

// ListRolesResult 角色列表结果
type ListRolesResult struct {
	Roles    []*entity.Role `json:"roles"`
	Total    int64          `json:"total"`
	Page     int            `json:"page"`
	PageSize int            `json:"page_size"`
}

// ListRoles 查询角色列表
func (s *PermissionService) ListRoles(ctx context.Context, query *ListRolesQuery) (*ListRolesResult, error) {
	offset := (query.Page - 1) * query.PageSize
	roles, total, err := s.permissionRepo.ListRoles(ctx, query.IsEnabled, query.PageSize, offset)
	if err != nil {
		return nil, err
	}

	return &ListRolesResult{
		Roles:    roles,
		Total:    total,
		Page:     query.Page,
		PageSize: query.PageSize,
	}, nil
}

// AssignRolesToUserCommand 分配角色给用户命令
type AssignRolesToUserCommand struct {
	UserID     uint
	RoleIDs    []uint
	AssignedBy string
}

// AssignRolesToUser 分配角色给用户
func (s *PermissionService) AssignRolesToUser(ctx context.Context, cmd *AssignRolesToUserCommand) error {
	if err := s.permissionRepo.BatchAssignRolesToUser(ctx, cmd.UserID, cmd.RoleIDs, cmd.AssignedBy); err != nil {
		s.logger.Error("Failed to assign roles to user", "error", err, "userID", cmd.UserID)
		return err
	}

	s.logger.Info("Roles assigned to user", "userID", cmd.UserID, "roleCount", len(cmd.RoleIDs))
	return nil
}

// GetUserRoles 获取用户角色
func (s *PermissionService) GetUserRoles(ctx context.Context, userID uint) ([]*entity.Role, error) {
	return s.permissionRepo.GetUserRoles(ctx, userID)
}

// AssignPermissionsToRoleCommand 分配权限给角色命令
type AssignPermissionsToRoleCommand struct {
	RoleID        uint
	PermissionIDs []uint
	AssignedBy    string
}

// AssignPermissionsToRole 分配权限给角色
func (s *PermissionService) AssignPermissionsToRole(ctx context.Context, cmd *AssignPermissionsToRoleCommand) error {
	if err := s.permissionRepo.BatchAssignPermissionsToRole(ctx, cmd.RoleID, cmd.PermissionIDs, cmd.AssignedBy); err != nil {
		s.logger.Error("Failed to assign permissions to role", "error", err, "roleID", cmd.RoleID)
		return err
	}

	s.logger.Info("Permissions assigned to role", "roleID", cmd.RoleID, "permissionCount", len(cmd.PermissionIDs))
	return nil
}

// GetRolePermissions 获取角色权限
func (s *PermissionService) GetRolePermissions(ctx context.Context, roleID uint) ([]*entity.Permission, error) {
	return s.permissionRepo.GetRolePermissions(ctx, roleID)
}

// GetUserPermissionTree 获取用户权限树
func (s *PermissionService) GetUserPermissionTree(ctx context.Context, userID uint) ([]*entity.Permission, error) {
	return s.permissionRepo.GetUserPermissionTree(ctx, userID)
}

// CreateResourceCommand 创建资源命令
type CreateResourceCommand struct {
	ResourceCode string
	ResourceName string
	ResourceType string
	ResourcePath string
	HttpMethod   string
	Icon         string
	ParentID     *uint
	SortOrder    int
	IsEnabled    bool
	Description  string
	CreatedBy    string
}

// CreateResource 创建资源
func (s *PermissionService) CreateResource(ctx context.Context, cmd *CreateResourceCommand) (*entity.Resource, error) {
	// 检查资源编码是否已存在
	existing, err := s.permissionRepo.GetResourceByCode(ctx, cmd.ResourceCode)
	if err == nil && existing != nil {
		return nil, fmt.Errorf("resource code already exists: %s", cmd.ResourceCode)
	}

	resource := &entity.Resource{
		ResourceCode: cmd.ResourceCode,
		ResourceName: cmd.ResourceName,
		ResourceType: cmd.ResourceType,
		ResourcePath: cmd.ResourcePath,
		HttpMethod:   cmd.HttpMethod,
		Icon:         cmd.Icon,
		ParentID:     cmd.ParentID,
		SortOrder:    cmd.SortOrder,
		IsEnabled:    cmd.IsEnabled,
		Description:  cmd.Description,
		CreatedBy:    cmd.CreatedBy,
	}

	if err := s.permissionRepo.CreateResource(ctx, resource); err != nil {
		s.logger.Error("Failed to create resource", "error", err)
		return nil, err
	}

	s.logger.Info("Resource created", "code", resource.ResourceCode, "id", resource.ID)
	return resource, nil
}

// UpdateResourceCommand 更新资源命令
type UpdateResourceCommand struct {
	ID           uint
	ResourceName string
	ResourceType string
	ResourcePath string
	HttpMethod   string
	Icon         string
	ParentID     *uint
	SortOrder    int
	IsEnabled    bool
	Description  string
	UpdatedBy    string
}

// UpdateResource 更新资源
func (s *PermissionService) UpdateResource(ctx context.Context, cmd *UpdateResourceCommand) (*entity.Resource, error) {
	resource, err := s.permissionRepo.GetResourceByID(ctx, cmd.ID)
	if err != nil {
		return nil, fmt.Errorf("resource not found: %w", err)
	}

	resource.ResourceName = cmd.ResourceName
	resource.ResourceType = cmd.ResourceType
	resource.ResourcePath = cmd.ResourcePath
	resource.HttpMethod = cmd.HttpMethod
	resource.Icon = cmd.Icon
	resource.ParentID = cmd.ParentID
	resource.SortOrder = cmd.SortOrder
	resource.IsEnabled = cmd.IsEnabled
	resource.Description = cmd.Description
	resource.UpdatedBy = cmd.UpdatedBy

	if err := s.permissionRepo.UpdateResource(ctx, resource); err != nil {
		s.logger.Error("Failed to update resource", "error", err, "id", cmd.ID)
		return nil, err
	}

	s.logger.Info("Resource updated", "id", resource.ID)
	return resource, nil
}

// DeleteResource 删除资源
func (s *PermissionService) DeleteResource(ctx context.Context, id uint) error {
	if err := s.permissionRepo.DeleteResource(ctx, id); err != nil {
		s.logger.Error("Failed to delete resource", "error", err, "id", id)
		return err
	}

	s.logger.Info("Resource deleted", "id", id)
	return nil
}

// GetResourceByID 根据ID获取资源
func (s *PermissionService) GetResourceByID(ctx context.Context, id uint) (*entity.Resource, error) {
	return s.permissionRepo.GetResourceByID(ctx, id)
}

// ListResourcesQuery 查询资源列表查询
type ListResourcesQuery struct {
	ResourceType string
	IsEnabled    *bool
	Page         int
	PageSize     int
}

// ListResourcesResult 资源列表结果
type ListResourcesResult struct {
	Resources []*entity.Resource `json:"resources"`
	Total     int64              `json:"total"`
	Page      int                `json:"page"`
	PageSize  int                `json:"page_size"`
}

// ListResources 查询资源列表
func (s *PermissionService) ListResources(ctx context.Context, query *ListResourcesQuery) (*ListResourcesResult, error) {
	offset := (query.Page - 1) * query.PageSize
	resources, total, err := s.permissionRepo.ListResources(ctx, query.ResourceType, query.IsEnabled, query.PageSize, offset)
	if err != nil {
		return nil, err
	}

	return &ListResourcesResult{
		Resources: resources,
		Total:     total,
		Page:      query.Page,
		PageSize:  query.PageSize,
	}, nil
}

// GetResourceTree 获取资源树
func (s *PermissionService) GetResourceTree(ctx context.Context, resourceType string) ([]*entity.Resource, error) {
	return s.permissionRepo.GetResourceTree(ctx, resourceType)
}

// CheckUserPermission 检查用户权限
func (s *PermissionService) CheckUserPermission(ctx context.Context, userID uint, permissionCode string) (bool, error) {
	return s.permissionRepo.CheckUserPermission(ctx, userID, permissionCode)
}

// CheckUserResourceAccess 检查用户资源访问权限
func (s *PermissionService) CheckUserResourceAccess(ctx context.Context, userID uint, resourcePath, httpMethod string) (bool, error) {
	return s.permissionRepo.CheckUserResourceAccess(ctx, userID, resourcePath, httpMethod)
}
