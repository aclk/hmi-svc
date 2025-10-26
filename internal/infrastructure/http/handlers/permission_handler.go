package handlers

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"go-backend/internal/application/services"
	"go-backend/internal/shared/types"
	"go-backend/pkg/response"
)

// PermissionHandler 权限管理处理器
type PermissionHandler struct {
	permissionService *services.PermissionService
	logger            types.Logger
}

// NewPermissionHandler 创建权限管理处理器
func NewPermissionHandler(
	permissionService *services.PermissionService,
	logger types.Logger,
) *PermissionHandler {
	return &PermissionHandler{
		permissionService: permissionService,
		logger:            logger,
	}
}

// RegisterRoutes 注册路由
func (h *PermissionHandler) RegisterRoutes(router types.RouteGroup) {
	permissions := router.Group("/permissions")
	{
		// 权限管理
		permissions.POST("", h.CreatePermission)
		permissions.GET("", h.ListPermissions)
		permissions.GET("/tree", h.GetPermissionTree)
		permissions.GET("/:id", h.GetPermission)
		permissions.PUT("/:id", h.UpdatePermission)
		permissions.DELETE("/:id", h.DeletePermission)

		// 角色管理
		permissions.POST("/roles", h.CreateRole)
		permissions.GET("/roles", h.ListRoles)
		permissions.GET("/roles/:id", h.GetRole)
		permissions.PUT("/roles/:id", h.UpdateRole)
		permissions.DELETE("/roles/:id", h.DeleteRole)

		// 用户角色分配
		permissions.POST("/users/:userId/roles", h.AssignRolesToUser)
		permissions.GET("/users/:userId/roles", h.GetUserRoles)
		permissions.GET("/users/:userId/tree", h.GetUserPermissionTree)

		// 角色权限分配
		permissions.POST("/roles/:roleId/permissions", h.AssignPermissionsToRole)
		permissions.GET("/roles/:roleId/permissions", h.GetRolePermissions)

		// 资源管理
		permissions.POST("/resources", h.CreateResource)
		permissions.GET("/resources", h.ListResources)
		permissions.GET("/resources/tree", h.GetResourceTree)
		permissions.GET("/resources/:id", h.GetResource)
		permissions.PUT("/resources/:id", h.UpdateResource)
		permissions.DELETE("/resources/:id", h.DeleteResource)
	}
}

// CreatePermissionRequest 创建权限请求
type CreatePermissionRequest struct {
	PermissionCode string `json:"permission_code" binding:"required,max=100"`
	PermissionName string `json:"permission_name" binding:"required,max=100"`
	Description    string `json:"description" binding:"max=500"`
	PermissionType string `json:"permission_type" binding:"required,oneof=menu button api"`
	ParentID       *uint  `json:"parent_id"`
	SortOrder      int    `json:"sort_order"`
	IsEnabled      *bool  `json:"is_enabled"`
}

// CreatePermission 创建权限
// @Summary 创建权限
// @Description 创建新的权限
// @Tags 权限管理
// @Accept json
// @Produce json
// @Param request body CreatePermissionRequest true "创建权限请求"
// @Success 200 {object} response.Response{data=entity.Permission}
// @Failure 400 {object} response.Response
// @Router /api/v1/permissions [post]
func (h *PermissionHandler) CreatePermission(c *gin.Context) {
	var req CreatePermissionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.NewBuilder(c).
			WithCode(http.StatusBadRequest).
			WithMessage("Invalid request parameters").
			WithError(err).
			Build()
		return
	}

	createdBy := h.getUsernameFromContext(c)
	isEnabled := true
	if req.IsEnabled != nil {
		isEnabled = *req.IsEnabled
	}

	cmd := &services.CreatePermissionCommand{
		PermissionCode: req.PermissionCode,
		PermissionName: req.PermissionName,
		Description:    req.Description,
		PermissionType: req.PermissionType,
		ParentID:       req.ParentID,
		SortOrder:      req.SortOrder,
		IsEnabled:      isEnabled,
		CreatedBy:      createdBy,
	}

	permission, err := h.permissionService.CreatePermission(c.Request.Context(), cmd)
	if err != nil {
		response.NewBuilder(c).
			WithCode(http.StatusBadRequest).
			WithMessage("Failed to create permission").
			WithError(err).
			Build()
		return
	}

	response.NewBuilder(c).
		WithData(permission).
		WithMessage("Permission created successfully").
		Build()
}

// ListPermissionsRequest 权限列表请求
type ListPermissionsRequest struct {
	IsEnabled *bool `form:"is_enabled"`
	Page      int   `form:"page,default=1" binding:"min=1"`
	PageSize  int   `form:"page_size,default=20" binding:"min=1,max=100"`
}

// ListPermissions 权限列表
// @Summary 权限列表
// @Description 查询权限列表（支持分页）
// @Tags 权限管理
// @Accept json
// @Produce json
// @Param is_enabled query bool false "是否启用"
// @Param page query int false "页码" default(1)
// @Param page_size query int false "每页数量" default(20)
// @Success 200 {object} response.Response{data=services.ListPermissionsResult}
// @Failure 400 {object} response.Response
// @Router /api/v1/permissions [get]
func (h *PermissionHandler) ListPermissions(c *gin.Context) {
	var req ListPermissionsRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		response.NewBuilder(c).
			WithCode(http.StatusBadRequest).
			WithMessage("Invalid request parameters").
			WithError(err).
			Build()
		return
	}

	query := &services.ListPermissionsQuery{
		IsEnabled: req.IsEnabled,
		Page:      req.Page,
		PageSize:  req.PageSize,
	}

	result, err := h.permissionService.ListPermissions(c.Request.Context(), query)
	if err != nil {
		response.NewBuilder(c).
			WithCode(http.StatusInternalServerError).
			WithMessage("Failed to list permissions").
			WithError(err).
			Build()
		return
	}

	response.NewBuilder(c).WithData(result).Build()
}

// GetPermissionTree 获取权限树
// @Summary 获取权限树
// @Description 获取完整的权限树结构
// @Tags 权限管理
// @Accept json
// @Produce json
// @Success 200 {object} response.Response{data=[]entity.Permission}
// @Failure 500 {object} response.Response
// @Router /api/v1/permissions/tree [get]
func (h *PermissionHandler) GetPermissionTree(c *gin.Context) {
	tree, err := h.permissionService.GetPermissionTree(c.Request.Context())
	if err != nil {
		response.NewBuilder(c).
			WithCode(http.StatusInternalServerError).
			WithMessage("Failed to get permission tree").
			WithError(err).
			Build()
		return
	}

	response.NewBuilder(c).WithData(tree).Build()
}

// GetPermission 获取权限详情
// @Summary 获取权限详情
// @Description 根据ID获取权限详情
// @Tags 权限管理
// @Accept json
// @Produce json
// @Param id path int true "权限ID"
// @Success 200 {object} response.Response{data=entity.Permission}
// @Failure 404 {object} response.Response
// @Router /api/v1/permissions/{id} [get]
func (h *PermissionHandler) GetPermission(c *gin.Context) {
	id, err := h.getIDFromPath(c, "id")
	if err != nil {
		response.NewBuilder(c).
			WithCode(http.StatusBadRequest).
			WithMessage("Invalid permission ID").
			WithError(err).
			Build()
		return
	}

	permission, err := h.permissionService.GetPermissionByID(c.Request.Context(), id)
	if err != nil {
		response.NewBuilder(c).
			WithCode(http.StatusNotFound).
			WithMessage("Permission not found").
			WithError(err).
			Build()
		return
	}

	response.NewBuilder(c).WithData(permission).Build()
}

// UpdatePermissionRequest 更新权限请求
type UpdatePermissionRequest struct {
	PermissionName string `json:"permission_name" binding:"required,max=100"`
	Description    string `json:"description" binding:"max=500"`
	PermissionType string `json:"permission_type" binding:"required,oneof=menu button api"`
	ParentID       *uint  `json:"parent_id"`
	SortOrder      int    `json:"sort_order"`
	IsEnabled      *bool  `json:"is_enabled"`
}

// UpdatePermission 更新权限
// @Summary 更新权限
// @Description 更新权限信息
// @Tags 权限管理
// @Accept json
// @Produce json
// @Param id path int true "权限ID"
// @Param request body UpdatePermissionRequest true "更新权限请求"
// @Success 200 {object} response.Response{data=entity.Permission}
// @Failure 400 {object} response.Response
// @Router /api/v1/permissions/{id} [put]
func (h *PermissionHandler) UpdatePermission(c *gin.Context) {
	id, err := h.getIDFromPath(c, "id")
	if err != nil {
		response.NewBuilder(c).
			WithCode(http.StatusBadRequest).
			WithMessage("Invalid permission ID").
			WithError(err).
			Build()
		return
	}

	var req UpdatePermissionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.NewBuilder(c).
			WithCode(http.StatusBadRequest).
			WithMessage("Invalid request parameters").
			WithError(err).
			Build()
		return
	}

	updatedBy := h.getUsernameFromContext(c)
	isEnabled := true
	if req.IsEnabled != nil {
		isEnabled = *req.IsEnabled
	}

	cmd := &services.UpdatePermissionCommand{
		ID:             id,
		PermissionName: req.PermissionName,
		Description:    req.Description,
		PermissionType: req.PermissionType,
		ParentID:       req.ParentID,
		SortOrder:      req.SortOrder,
		IsEnabled:      isEnabled,
		UpdatedBy:      updatedBy,
	}

	permission, err := h.permissionService.UpdatePermission(c.Request.Context(), cmd)
	if err != nil {
		response.NewBuilder(c).
			WithCode(http.StatusBadRequest).
			WithMessage("Failed to update permission").
			WithError(err).
			Build()
		return
	}

	response.NewBuilder(c).
		WithData(permission).
		WithMessage("Permission updated successfully").
		Build()
}

// DeletePermission 删除权限
// @Summary 删除权限
// @Description 删除指定的权限
// @Tags 权限管理
// @Accept json
// @Produce json
// @Param id path int true "权限ID"
// @Success 200 {object} response.Response
// @Failure 400 {object} response.Response
// @Router /api/v1/permissions/{id} [delete]
func (h *PermissionHandler) DeletePermission(c *gin.Context) {
	id, err := h.getIDFromPath(c, "id")
	if err != nil {
		response.NewBuilder(c).
			WithCode(http.StatusBadRequest).
			WithMessage("Invalid permission ID").
			WithError(err).
			Build()
		return
	}

	if err := h.permissionService.DeletePermission(c.Request.Context(), id); err != nil {
		response.NewBuilder(c).
			WithCode(http.StatusBadRequest).
			WithMessage("Failed to delete permission").
			WithError(err).
			Build()
		return
	}

	response.NewBuilder(c).WithMessage("Permission deleted successfully").Build()
}

// CreateRoleRequest 创建角色请求
type CreateRoleRequest struct {
	RoleCode    string `json:"role_code" binding:"required,max=50"`
	RoleName    string `json:"role_name" binding:"required,max=100"`
	Description string `json:"description" binding:"max=500"`
	IsSystem    *bool  `json:"is_system"`
	IsEnabled   *bool  `json:"is_enabled"`
	SortOrder   int    `json:"sort_order"`
}

// CreateRole 创建角色
// @Summary 创建角色
// @Description 创建新的角色
// @Tags 权限管理
// @Accept json
// @Produce json
// @Param request body CreateRoleRequest true "创建角色请求"
// @Success 200 {object} response.Response{data=entity.Role}
// @Failure 400 {object} response.Response
// @Router /api/v1/permissions/roles [post]
func (h *PermissionHandler) CreateRole(c *gin.Context) {
	var req CreateRoleRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.NewBuilder(c).
			WithCode(http.StatusBadRequest).
			WithMessage("Invalid request parameters").
			WithError(err).
			Build()
		return
	}

	createdBy := h.getUsernameFromContext(c)
	isSystem := false
	if req.IsSystem != nil {
		isSystem = *req.IsSystem
	}
	isEnabled := true
	if req.IsEnabled != nil {
		isEnabled = *req.IsEnabled
	}

	cmd := &services.CreateRoleCommand{
		RoleCode:    req.RoleCode,
		RoleName:    req.RoleName,
		Description: req.Description,
		IsSystem:    isSystem,
		IsEnabled:   isEnabled,
		SortOrder:   req.SortOrder,
		CreatedBy:   createdBy,
	}

	role, err := h.permissionService.CreateRole(c.Request.Context(), cmd)
	if err != nil {
		response.NewBuilder(c).
			WithCode(http.StatusBadRequest).
			WithMessage("Failed to create role").
			WithError(err).
			Build()
		return
	}

	response.NewBuilder(c).
		WithData(role).
		WithMessage("Role created successfully").
		Build()
}

// ListRolesRequest 角色列表请求
type ListRolesRequest struct {
	IsEnabled *bool `form:"is_enabled"`
	Page      int   `form:"page,default=1" binding:"min=1"`
	PageSize  int   `form:"page_size,default=20" binding:"min=1,max=100"`
}

// ListRoles 角色列表
// @Summary 角色列表
// @Description 查询角色列表（支持分页）
// @Tags 权限管理
// @Accept json
// @Produce json
// @Param is_enabled query bool false "是否启用"
// @Param page query int false "页码" default(1)
// @Param page_size query int false "每页数量" default(20)
// @Success 200 {object} response.Response{data=services.ListRolesResult}
// @Failure 400 {object} response.Response
// @Router /api/v1/permissions/roles [get]
func (h *PermissionHandler) ListRoles(c *gin.Context) {
	var req ListRolesRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		response.NewBuilder(c).
			WithCode(http.StatusBadRequest).
			WithMessage("Invalid request parameters").
			WithError(err).
			Build()
		return
	}

	query := &services.ListRolesQuery{
		IsEnabled: req.IsEnabled,
		Page:      req.Page,
		PageSize:  req.PageSize,
	}

	result, err := h.permissionService.ListRoles(c.Request.Context(), query)
	if err != nil {
		response.NewBuilder(c).
			WithCode(http.StatusInternalServerError).
			WithMessage("Failed to list roles").
			WithError(err).
			Build()
		return
	}

	response.NewBuilder(c).WithData(result).Build()
}

// GetRole 获取角色详情
// @Summary 获取角色详情
// @Description 根据ID获取角色详情
// @Tags 权限管理
// @Accept json
// @Produce json
// @Param id path int true "角色ID"
// @Success 200 {object} response.Response{data=entity.Role}
// @Failure 404 {object} response.Response
// @Router /api/v1/permissions/roles/{id} [get]
func (h *PermissionHandler) GetRole(c *gin.Context) {
	id, err := h.getIDFromPath(c, "id")
	if err != nil {
		response.NewBuilder(c).
			WithCode(http.StatusBadRequest).
			WithMessage("Invalid role ID").
			WithError(err).
			Build()
		return
	}

	role, err := h.permissionService.GetRoleByID(c.Request.Context(), id)
	if err != nil {
		response.NewBuilder(c).
			WithCode(http.StatusNotFound).
			WithMessage("Role not found").
			WithError(err).
			Build()
		return
	}

	response.NewBuilder(c).WithData(role).Build()
}

// UpdateRoleRequest 更新角色请求
type UpdateRoleRequest struct {
	RoleName    string `json:"role_name" binding:"required,max=100"`
	Description string `json:"description" binding:"max=500"`
	IsEnabled   *bool  `json:"is_enabled"`
	SortOrder   int    `json:"sort_order"`
}

// UpdateRole 更新角色
// @Summary 更新角色
// @Description 更新角色信息
// @Tags 权限管理
// @Accept json
// @Produce json
// @Param id path int true "角色ID"
// @Param request body UpdateRoleRequest true "更新角色请求"
// @Success 200 {object} response.Response{data=entity.Role}
// @Failure 400 {object} response.Response
// @Router /api/v1/permissions/roles/{id} [put]
func (h *PermissionHandler) UpdateRole(c *gin.Context) {
	id, err := h.getIDFromPath(c, "id")
	if err != nil {
		response.NewBuilder(c).
			WithCode(http.StatusBadRequest).
			WithMessage("Invalid role ID").
			WithError(err).
			Build()
		return
	}

	var req UpdateRoleRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.NewBuilder(c).
			WithCode(http.StatusBadRequest).
			WithMessage("Invalid request parameters").
			WithError(err).
			Build()
		return
	}

	updatedBy := h.getUsernameFromContext(c)
	isEnabled := true
	if req.IsEnabled != nil {
		isEnabled = *req.IsEnabled
	}

	cmd := &services.UpdateRoleCommand{
		ID:          id,
		RoleName:    req.RoleName,
		Description: req.Description,
		IsEnabled:   isEnabled,
		SortOrder:   req.SortOrder,
		UpdatedBy:   updatedBy,
	}

	role, err := h.permissionService.UpdateRole(c.Request.Context(), cmd)
	if err != nil {
		response.NewBuilder(c).
			WithCode(http.StatusBadRequest).
			WithMessage("Failed to update role").
			WithError(err).
			Build()
		return
	}

	response.NewBuilder(c).
		WithData(role).
		WithMessage("Role updated successfully").
		Build()
}

// DeleteRole 删除角色
// @Summary 删除角色
// @Description 删除指定的角色
// @Tags 权限管理
// @Accept json
// @Produce json
// @Param id path int true "角色ID"
// @Success 200 {object} response.Response
// @Failure 400 {object} response.Response
// @Router /api/v1/permissions/roles/{id} [delete]
func (h *PermissionHandler) DeleteRole(c *gin.Context) {
	id, err := h.getIDFromPath(c, "id")
	if err != nil {
		response.NewBuilder(c).
			WithCode(http.StatusBadRequest).
			WithMessage("Invalid role ID").
			WithError(err).
			Build()
		return
	}

	if err := h.permissionService.DeleteRole(c.Request.Context(), id); err != nil {
		response.NewBuilder(c).
			WithCode(http.StatusBadRequest).
			WithMessage("Failed to delete role").
			WithError(err).
			Build()
		return
	}

	response.NewBuilder(c).WithMessage("Role deleted successfully").Build()
}

// AssignRolesToUserRequest 分配角色给用户请求
type AssignRolesToUserRequest struct {
	RoleIDs []uint `json:"role_ids" binding:"required,min=1"`
}

// AssignRolesToUser 分配角色给用户
// @Summary 分配角色给用户
// @Description 为指定用户分配一个或多个角色
// @Tags 权限管理
// @Accept json
// @Produce json
// @Param userId path int true "用户ID"
// @Param request body AssignRolesToUserRequest true "分配角色请求"
// @Success 200 {object} response.Response
// @Failure 400 {object} response.Response
// @Router /api/v1/permissions/users/{userId}/roles [post]
func (h *PermissionHandler) AssignRolesToUser(c *gin.Context) {
	userID, err := h.getIDFromPath(c, "userId")
	if err != nil {
		response.NewBuilder(c).
			WithCode(http.StatusBadRequest).
			WithMessage("Invalid user ID").
			WithError(err).
			Build()
		return
	}

	var req AssignRolesToUserRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.NewBuilder(c).
			WithCode(http.StatusBadRequest).
			WithMessage("Invalid request parameters").
			WithError(err).
			Build()
		return
	}

	assignedBy := h.getUsernameFromContext(c)

	cmd := &services.AssignRolesToUserCommand{
		UserID:     userID,
		RoleIDs:    req.RoleIDs,
		AssignedBy: assignedBy,
	}

	if err := h.permissionService.AssignRolesToUser(c.Request.Context(), cmd); err != nil {
		response.NewBuilder(c).
			WithCode(http.StatusBadRequest).
			WithMessage("Failed to assign roles to user").
			WithError(err).
			Build()
		return
	}

	response.NewBuilder(c).WithMessage("Roles assigned successfully").Build()
}

// GetUserRoles 获取用户角色
// @Summary 获取用户角色
// @Description 获取指定用户的所有角色
// @Tags 权限管理
// @Accept json
// @Produce json
// @Param userId path int true "用户ID"
// @Success 200 {object} response.Response{data=[]entity.Role}
// @Failure 400 {object} response.Response
// @Router /api/v1/permissions/users/{userId}/roles [get]
func (h *PermissionHandler) GetUserRoles(c *gin.Context) {
	userID, err := h.getIDFromPath(c, "userId")
	if err != nil {
		response.NewBuilder(c).
			WithCode(http.StatusBadRequest).
			WithMessage("Invalid user ID").
			WithError(err).
			Build()
		return
	}

	roles, err := h.permissionService.GetUserRoles(c.Request.Context(), userID)
	if err != nil {
		response.NewBuilder(c).
			WithCode(http.StatusInternalServerError).
			WithMessage("Failed to get user roles").
			WithError(err).
			Build()
		return
	}

	response.NewBuilder(c).WithData(roles).Build()
}

// GetUserPermissionTree 获取用户权限树
// @Summary 获取用户权限树
// @Description 获取指定用户的权限树结构
// @Tags 权限管理
// @Accept json
// @Produce json
// @Param userId path int true "用户ID"
// @Success 200 {object} response.Response{data=[]entity.Permission}
// @Failure 400 {object} response.Response
// @Router /api/v1/permissions/users/{userId}/tree [get]
func (h *PermissionHandler) GetUserPermissionTree(c *gin.Context) {
	userID, err := h.getIDFromPath(c, "userId")
	if err != nil {
		response.NewBuilder(c).
			WithCode(http.StatusBadRequest).
			WithMessage("Invalid user ID").
			WithError(err).
			Build()
		return
	}

	tree, err := h.permissionService.GetUserPermissionTree(c.Request.Context(), userID)
	if err != nil {
		response.NewBuilder(c).
			WithCode(http.StatusInternalServerError).
			WithMessage("Failed to get user permission tree").
			WithError(err).
			Build()
		return
	}

	response.NewBuilder(c).WithData(tree).Build()
}

// AssignPermissionsToRoleRequest 分配权限给角色请求
type AssignPermissionsToRoleRequest struct {
	PermissionIDs []uint `json:"permission_ids" binding:"required,min=1"`
}

// AssignPermissionsToRole 分配权限给角色
// @Summary 分配权限给角色
// @Description 为指定角色分配一个或多个权限
// @Tags 权限管理
// @Accept json
// @Produce json
// @Param roleId path int true "角色ID"
// @Param request body AssignPermissionsToRoleRequest true "分配权限请求"
// @Success 200 {object} response.Response
// @Failure 400 {object} response.Response
// @Router /api/v1/permissions/roles/{roleId}/permissions [post]
func (h *PermissionHandler) AssignPermissionsToRole(c *gin.Context) {
	roleID, err := h.getIDFromPath(c, "roleId")
	if err != nil {
		response.NewBuilder(c).
			WithCode(http.StatusBadRequest).
			WithMessage("Invalid role ID").
			WithError(err).
			Build()
		return
	}

	var req AssignPermissionsToRoleRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.NewBuilder(c).
			WithCode(http.StatusBadRequest).
			WithMessage("Invalid request parameters").
			WithError(err).
			Build()
		return
	}

	assignedBy := h.getUsernameFromContext(c)

	cmd := &services.AssignPermissionsToRoleCommand{
		RoleID:        roleID,
		PermissionIDs: req.PermissionIDs,
		AssignedBy:    assignedBy,
	}

	if err := h.permissionService.AssignPermissionsToRole(c.Request.Context(), cmd); err != nil {
		response.NewBuilder(c).
			WithCode(http.StatusBadRequest).
			WithMessage("Failed to assign permissions to role").
			WithError(err).
			Build()
		return
	}

	response.NewBuilder(c).WithMessage("Permissions assigned successfully").Build()
}

// GetRolePermissions 获取角色权限
// @Summary 获取角色权限
// @Description 获取指定角色的所有权限
// @Tags 权限管理
// @Accept json
// @Produce json
// @Param roleId path int true "角色ID"
// @Success 200 {object} response.Response{data=[]entity.Permission}
// @Failure 400 {object} response.Response
// @Router /api/v1/permissions/roles/{roleId}/permissions [get]
func (h *PermissionHandler) GetRolePermissions(c *gin.Context) {
	roleID, err := h.getIDFromPath(c, "roleId")
	if err != nil {
		response.NewBuilder(c).
			WithCode(http.StatusBadRequest).
			WithMessage("Invalid role ID").
			WithError(err).
			Build()
		return
	}

	permissions, err := h.permissionService.GetRolePermissions(c.Request.Context(), roleID)
	if err != nil {
		response.NewBuilder(c).
			WithCode(http.StatusInternalServerError).
			WithMessage("Failed to get role permissions").
			WithError(err).
			Build()
		return
	}

	response.NewBuilder(c).WithData(permissions).Build()
}

// CreateResourceRequest 创建资源请求
type CreateResourceRequest struct {
	ResourceCode string `json:"resource_code" binding:"required,max=100"`
	ResourceName string `json:"resource_name" binding:"required,max=100"`
	ResourceType string `json:"resource_type" binding:"required,oneof=menu button api"`
	ResourcePath string `json:"resource_path" binding:"max=500"`
	HttpMethod   string `json:"http_method" binding:"omitempty,oneof=GET POST PUT DELETE PATCH"`
	Icon         string `json:"icon" binding:"max=100"`
	ParentID     *uint  `json:"parent_id"`
	SortOrder    int    `json:"sort_order"`
	IsEnabled    *bool  `json:"is_enabled"`
	Description  string `json:"description" binding:"max=500"`
}

// CreateResource 创建资源
// @Summary 创建资源
// @Description 创建新的资源（菜单/按钮/API）
// @Tags 权限管理
// @Accept json
// @Produce json
// @Param request body CreateResourceRequest true "创建资源请求"
// @Success 200 {object} response.Response{data=entity.Resource}
// @Failure 400 {object} response.Response
// @Router /api/v1/permissions/resources [post]
func (h *PermissionHandler) CreateResource(c *gin.Context) {
	var req CreateResourceRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.NewBuilder(c).
			WithCode(http.StatusBadRequest).
			WithMessage("Invalid request parameters").
			WithError(err).
			Build()
		return
	}

	createdBy := h.getUsernameFromContext(c)
	isEnabled := true
	if req.IsEnabled != nil {
		isEnabled = *req.IsEnabled
	}

	cmd := &services.CreateResourceCommand{
		ResourceCode: req.ResourceCode,
		ResourceName: req.ResourceName,
		ResourceType: req.ResourceType,
		ResourcePath: req.ResourcePath,
		HttpMethod:   req.HttpMethod,
		Icon:         req.Icon,
		ParentID:     req.ParentID,
		SortOrder:    req.SortOrder,
		IsEnabled:    isEnabled,
		Description:  req.Description,
		CreatedBy:    createdBy,
	}

	resource, err := h.permissionService.CreateResource(c.Request.Context(), cmd)
	if err != nil {
		response.NewBuilder(c).
			WithCode(http.StatusBadRequest).
			WithMessage("Failed to create resource").
			WithError(err).
			Build()
		return
	}

	response.NewBuilder(c).
		WithData(resource).
		WithMessage("Resource created successfully").
		Build()
}

// ListResourcesRequest 资源列表请求
type ListResourcesRequest struct {
	ResourceType string `form:"resource_type" binding:"omitempty,oneof=menu button api"`
	IsEnabled    *bool  `form:"is_enabled"`
	Page         int    `form:"page,default=1" binding:"min=1"`
	PageSize     int    `form:"page_size,default=20" binding:"min=1,max=100"`
}

// ListResources 资源列表
// @Summary 资源列表
// @Description 查询资源列表（支持分页）
// @Tags 权限管理
// @Accept json
// @Produce json
// @Param resource_type query string false "资源类型" Enums(menu, button, api)
// @Param is_enabled query bool false "是否启用"
// @Param page query int false "页码" default(1)
// @Param page_size query int false "每页数量" default(20)
// @Success 200 {object} response.Response{data=services.ListResourcesResult}
// @Failure 400 {object} response.Response
// @Router /api/v1/permissions/resources [get]
func (h *PermissionHandler) ListResources(c *gin.Context) {
	var req ListResourcesRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		response.NewBuilder(c).
			WithCode(http.StatusBadRequest).
			WithMessage("Invalid request parameters").
			WithError(err).
			Build()
		return
	}

	query := &services.ListResourcesQuery{
		ResourceType: req.ResourceType,
		IsEnabled:    req.IsEnabled,
		Page:         req.Page,
		PageSize:     req.PageSize,
	}

	result, err := h.permissionService.ListResources(c.Request.Context(), query)
	if err != nil {
		response.NewBuilder(c).
			WithCode(http.StatusInternalServerError).
			WithMessage("Failed to list resources").
			WithError(err).
			Build()
		return
	}

	response.NewBuilder(c).WithData(result).Build()
}

// GetResourceTree 获取资源树
// @Summary 获取资源树
// @Description 获取完整的资源树结构
// @Tags 权限管理
// @Accept json
// @Produce json
// @Param resource_type query string false "资源类型" Enums(menu, button, api)
// @Success 200 {object} response.Response{data=[]entity.Resource}
// @Failure 500 {object} response.Response
// @Router /api/v1/permissions/resources/tree [get]
func (h *PermissionHandler) GetResourceTree(c *gin.Context) {
	resourceType := c.Query("resource_type")

	tree, err := h.permissionService.GetResourceTree(c.Request.Context(), resourceType)
	if err != nil {
		response.NewBuilder(c).
			WithCode(http.StatusInternalServerError).
			WithMessage("Failed to get resource tree").
			WithError(err).
			Build()
		return
	}

	response.NewBuilder(c).WithData(tree).Build()
}

// GetResource 获取资源详情
// @Summary 获取资源详情
// @Description 根据ID获取资源详情
// @Tags 权限管理
// @Accept json
// @Produce json
// @Param id path int true "资源ID"
// @Success 200 {object} response.Response{data=entity.Resource}
// @Failure 404 {object} response.Response
// @Router /api/v1/permissions/resources/{id} [get]
func (h *PermissionHandler) GetResource(c *gin.Context) {
	id, err := h.getIDFromPath(c, "id")
	if err != nil {
		response.NewBuilder(c).
			WithCode(http.StatusBadRequest).
			WithMessage("Invalid resource ID").
			WithError(err).
			Build()
		return
	}

	resource, err := h.permissionService.GetResourceByID(c.Request.Context(), id)
	if err != nil {
		response.NewBuilder(c).
			WithCode(http.StatusNotFound).
			WithMessage("Resource not found").
			WithError(err).
			Build()
		return
	}

	response.NewBuilder(c).WithData(resource).Build()
}

// UpdateResourceRequest 更新资源请求
type UpdateResourceRequest struct {
	ResourceName string `json:"resource_name" binding:"required,max=100"`
	ResourceType string `json:"resource_type" binding:"required,oneof=menu button api"`
	ResourcePath string `json:"resource_path" binding:"max=500"`
	HttpMethod   string `json:"http_method" binding:"omitempty,oneof=GET POST PUT DELETE PATCH"`
	Icon         string `json:"icon" binding:"max=100"`
	ParentID     *uint  `json:"parent_id"`
	SortOrder    int    `json:"sort_order"`
	IsEnabled    *bool  `json:"is_enabled"`
	Description  string `json:"description" binding:"max=500"`
}

// UpdateResource 更新资源
// @Summary 更新资源
// @Description 更新资源信息
// @Tags 权限管理
// @Accept json
// @Produce json
// @Param id path int true "资源ID"
// @Param request body UpdateResourceRequest true "更新资源请求"
// @Success 200 {object} response.Response{data=entity.Resource}
// @Failure 400 {object} response.Response
// @Router /api/v1/permissions/resources/{id} [put]
func (h *PermissionHandler) UpdateResource(c *gin.Context) {
	id, err := h.getIDFromPath(c, "id")
	if err != nil {
		response.NewBuilder(c).
			WithCode(http.StatusBadRequest).
			WithMessage("Invalid resource ID").
			WithError(err).
			Build()
		return
	}

	var req UpdateResourceRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.NewBuilder(c).
			WithCode(http.StatusBadRequest).
			WithMessage("Invalid request parameters").
			WithError(err).
			Build()
		return
	}

	updatedBy := h.getUsernameFromContext(c)
	isEnabled := true
	if req.IsEnabled != nil {
		isEnabled = *req.IsEnabled
	}

	cmd := &services.UpdateResourceCommand{
		ID:           id,
		ResourceName: req.ResourceName,
		ResourceType: req.ResourceType,
		ResourcePath: req.ResourcePath,
		HttpMethod:   req.HttpMethod,
		Icon:         req.Icon,
		ParentID:     req.ParentID,
		SortOrder:    req.SortOrder,
		IsEnabled:    isEnabled,
		Description:  req.Description,
		UpdatedBy:    updatedBy,
	}

	resource, err := h.permissionService.UpdateResource(c.Request.Context(), cmd)
	if err != nil {
		response.NewBuilder(c).
			WithCode(http.StatusBadRequest).
			WithMessage("Failed to update resource").
			WithError(err).
			Build()
		return
	}

	response.NewBuilder(c).
		WithData(resource).
		WithMessage("Resource updated successfully").
		Build()
}

// DeleteResource 删除资源
// @Summary 删除资源
// @Description 删除指定的资源
// @Tags 权限管理
// @Accept json
// @Produce json
// @Param id path int true "资源ID"
// @Success 200 {object} response.Response
// @Failure 400 {object} response.Response
// @Router /api/v1/permissions/resources/{id} [delete]
func (h *PermissionHandler) DeleteResource(c *gin.Context) {
	id, err := h.getIDFromPath(c, "id")
	if err != nil {
		response.NewBuilder(c).
			WithCode(http.StatusBadRequest).
			WithMessage("Invalid resource ID").
			WithError(err).
			Build()
		return
	}

	if err := h.permissionService.DeleteResource(c.Request.Context(), id); err != nil {
		response.NewBuilder(c).
			WithCode(http.StatusBadRequest).
			WithMessage("Failed to delete resource").
			WithError(err).
			Build()
		return
	}

	response.NewBuilder(c).WithMessage("Resource deleted successfully").Build()
}

// Helper methods

func (h *PermissionHandler) getIDFromPath(c *gin.Context, param string) (uint, error) {
	idStr := c.Param(param)
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		return 0, err
	}
	return uint(id), nil
}

func (h *PermissionHandler) getUsernameFromContext(c *gin.Context) string {
	username, exists := c.Get("username")
	if !exists {
		return "system"
	}
	if usernameStr, ok := username.(string); ok {
		return usernameStr
	}
	return "system"
}
