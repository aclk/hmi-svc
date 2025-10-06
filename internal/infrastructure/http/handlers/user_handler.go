package handlers

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"go-backend/internal/application/services"
	"go-backend/internal/domain/core/entity"
	"go-backend/internal/shared/types"
	"go-backend/pkg/response"
)

// UserHandler 用户管理处理器
type UserHandler struct {
	userService *services.UserManagementService
}

// NewUserHandler 创建用户管理处理器
func NewUserHandler(userService *services.UserManagementService) *UserHandler {
	return &UserHandler{
		userService: userService,
	}
}

// RegisterRoutes 注册路由
func (h *UserHandler) RegisterRoutes(router types.RouteGroup) {
	users := router.Group("/v2/users")
	{
		users.POST("", h.CreateUser)
		users.GET("", h.ListUsers)
		users.GET("/:id", h.GetUser)
		users.PUT("/:id", h.UpdateUser)
		users.DELETE("/:id", h.DeleteUser)
		users.POST("/:id/lock", h.LockUser)
		users.POST("/:id/unlock", h.UnlockUser)
		users.GET("/:id/tray-permissions", h.GetUserTrayPermissions)
		users.POST("/:id/tray-permissions", h.GrantTrayPermission)
		users.DELETE("/:id/tray-permissions/:tray_code", h.RevokeTrayPermission)
	}
}

// CreateUserV2Request 创建用户请求
type CreateUserV2Request struct {
	Username          string          `json:"username" binding:"required,min=3,max=64"`
	Password          string          `json:"password" binding:"required,min=6"`
	DisplayName       string          `json:"display_name"`
	Email             string          `json:"email" binding:"omitempty,email"`
	Phone             string          `json:"phone"`
	Role              entity.UserRole `json:"role" binding:"required"`
	Language          string          `json:"language"`
	AutoLogoutMinutes int             `json:"auto_logout_minutes"`
	CanExtractTray    bool            `json:"can_extract_tray"`
	ShowWarnings      bool            `json:"show_warnings"`
}

// CreateUser 创建用户
// @Summary 创建用户
// @Description 创建新用户
// @Tags 用户管理
// @Accept json
// @Produce json
// @Param request body CreateUserV2Request true "创建用户请求"
// @Success 200 {object} response.Response{data=entity.User}
// @Failure 400 {object} response.Response
// @Router /v2/users [post]
func (h *UserHandler) CreateUser(c *gin.Context) {
	var req CreateUserV2Request
	if err := c.ShouldBindJSON(&req); err != nil {
		response.NewBuilder(c).
			WithCode(http.StatusBadRequest).
			WithMessage("Invalid request parameters").
			WithError(err).
			Build()
		return
	}

	// 从上下文获取创建者
	createdBy, _ := c.Get("username")
	createdByUsername, ok := createdBy.(string)
	if !ok {
		createdByUsername = "system"
	}

	cmd := &services.CreateUserCommand{
		Username:          req.Username,
		Password:          req.Password,
		DisplayName:       req.DisplayName,
		Email:             req.Email,
		Phone:             req.Phone,
		Role:              req.Role,
		Language:          req.Language,
		AutoLogoutMinutes: req.AutoLogoutMinutes,
		CanExtractTray:    req.CanExtractTray,
		ShowWarnings:      req.ShowWarnings,
		CreatedBy:         createdByUsername,
	}

	user, err := h.userService.CreateUser(c.Request.Context(), cmd)
	if err != nil {
		response.NewBuilder(c).
			WithCode(http.StatusBadRequest).
			WithMessage("Create user failed").
			WithError(err).
			Build()
		return
	}

	// 隐藏密码
	user.Password = ""

	response.NewBuilder(c).
		WithData(user).
		WithMessage("User created successfully").
		Build()
}

// ListUsersRequest 用户列表请求
type ListUsersRequest struct {
	Role     *entity.UserRole `form:"role"`
	Page     int              `form:"page" binding:"min=1"`
	PageSize int              `form:"page_size" binding:"min=1,max=100"`
}

// ListUsers 查询用户列表
// @Summary 查询用户列表
// @Description 查询用户列表
// @Tags 用户管理
// @Accept json
// @Produce json
// @Param role query string false "角色"
// @Param page query int false "页码" default(1)
// @Param page_size query int false "每页数量" default(20)
// @Success 200 {object} response.Response{data=services.ListUsersResult}
// @Failure 400 {object} response.Response
// @Router /v2/users [get]
func (h *UserHandler) ListUsers(c *gin.Context) {
	var req ListUsersRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		response.NewBuilder(c).
			WithCode(http.StatusBadRequest).
			WithMessage("Invalid request parameters").
			WithError(err).
			Build()
		return
	}

	// 设置默认值
	if req.Page == 0 {
		req.Page = 1
	}
	if req.PageSize == 0 {
		req.PageSize = 20
	}

	query := &services.ListUsersQuery{
		Role:     req.Role,
		Page:     req.Page,
		PageSize: req.PageSize,
	}

	result, err := h.userService.ListUsers(c.Request.Context(), query)
	if err != nil {
		response.NewBuilder(c).
			WithCode(http.StatusInternalServerError).
			WithMessage("Query users failed").
			WithError(err).
			Build()
		return
	}

	// 隐藏所有用户的密码
	for _, user := range result.Users {
		user.Password = ""
	}

	response.NewBuilder(c).
		WithData(result).
		Build()
}

// GetUser 获取用户详情
// @Summary 获取用户详情
// @Description 获取用户详情
// @Tags 用户管理
// @Accept json
// @Produce json
// @Param id path int true "用户ID"
// @Success 200 {object} response.Response{data=entity.User}
// @Failure 400 {object} response.Response
// @Router /v2/users/{id} [get]
func (h *UserHandler) GetUser(c *gin.Context) {
	idStr := c.Param("id")
	userID, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		response.NewBuilder(c).
			WithCode(http.StatusBadRequest).
			WithMessage("Invalid user ID").
			WithError(err).
			Build()
		return
	}

	user, err := h.userService.GetUser(c.Request.Context(), uint(userID))
	if err != nil {
		response.NewBuilder(c).
			WithCode(http.StatusNotFound).
			WithMessage("User not found").
			WithError(err).
			Build()
		return
	}

	// 隐藏密码
	user.Password = ""

	response.NewBuilder(c).
		WithData(user).
		Build()
}

// UpdateUserV2Request 更新用户请求
type UpdateUserV2Request struct {
	DisplayName       *string          `json:"display_name"`
	Email             *string          `json:"email" binding:"omitempty,email"`
	Phone             *string          `json:"phone"`
	Role              *entity.UserRole `json:"role"`
	Language          *string          `json:"language"`
	AutoLogoutMinutes *int             `json:"auto_logout_minutes"`
	CanExtractTray    *bool            `json:"can_extract_tray"`
	ShowWarnings      *bool            `json:"show_warnings"`
}

// UpdateUser 更新用户
// @Summary 更新用户
// @Description 更新用户信息
// @Tags 用户管理
// @Accept json
// @Produce json
// @Param id path int true "用户ID"
// @Param request body UpdateUserV2Request true "更新用户请求"
// @Success 200 {object} response.Response{data=entity.User}
// @Failure 400 {object} response.Response
// @Router /v2/users/{id} [put]
func (h *UserHandler) UpdateUser(c *gin.Context) {
	idStr := c.Param("id")
	userID, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		response.NewBuilder(c).
			WithCode(http.StatusBadRequest).
			WithMessage("Invalid user ID").
			WithError(err).
			Build()
		return
	}

	var req UpdateUserV2Request
	if err := c.ShouldBindJSON(&req); err != nil {
		response.NewBuilder(c).
			WithCode(http.StatusBadRequest).
			WithMessage("Invalid request parameters").
			WithError(err).
			Build()
		return
	}

	// 从上下文获取更新者
	updatedBy, _ := c.Get("username")
	updatedByUsername, ok := updatedBy.(string)
	if !ok {
		updatedByUsername = "system"
	}

	cmd := &services.UpdateUserCommand{
		UserID:            uint(userID),
		DisplayName:       req.DisplayName,
		Email:             req.Email,
		Phone:             req.Phone,
		Role:              req.Role,
		Language:          req.Language,
		AutoLogoutMinutes: req.AutoLogoutMinutes,
		CanExtractTray:    req.CanExtractTray,
		ShowWarnings:      req.ShowWarnings,
		UpdatedBy:         updatedByUsername,
	}

	user, err := h.userService.UpdateUser(c.Request.Context(), cmd)
	if err != nil {
		response.NewBuilder(c).
			WithCode(http.StatusBadRequest).
			WithMessage("Update user failed").
			WithError(err).
			Build()
		return
	}

	// 隐藏密码
	user.Password = ""

	response.NewBuilder(c).
		WithData(user).
		WithMessage("User updated successfully").
		Build()
}

// DeleteUser 删除用户
// @Summary 删除用户
// @Description 删除用户
// @Tags 用户管理
// @Accept json
// @Produce json
// @Param id path int true "用户ID"
// @Success 200 {object} response.Response
// @Failure 400 {object} response.Response
// @Router /v2/users/{id} [delete]
func (h *UserHandler) DeleteUser(c *gin.Context) {
	idStr := c.Param("id")
	userID, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		response.NewBuilder(c).
			WithCode(http.StatusBadRequest).
			WithMessage("Invalid user ID").
			WithError(err).
			Build()
		return
	}

	// 从上下文获取删除者
	deletedBy, _ := c.Get("username")
	deletedByUsername, ok := deletedBy.(string)
	if !ok {
		deletedByUsername = "system"
	}

	if err := h.userService.DeleteUser(c.Request.Context(), uint(userID), deletedByUsername); err != nil {
		response.NewBuilder(c).
			WithCode(http.StatusBadRequest).
			WithMessage("Delete user failed").
			WithError(err).
			Build()
		return
	}

	response.NewBuilder(c).
		WithMessage("User deleted successfully").
		Build()
}

// LockUser 锁定用户
// @Summary 锁定用户
// @Description 锁定用户账号
// @Tags 用户管理
// @Accept json
// @Produce json
// @Param id path int true "用户ID"
// @Success 200 {object} response.Response
// @Failure 400 {object} response.Response
// @Router /v2/users/{id}/lock [post]
func (h *UserHandler) LockUser(c *gin.Context) {
	idStr := c.Param("id")
	userID, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		response.NewBuilder(c).
			WithCode(http.StatusBadRequest).
			WithMessage("Invalid user ID").
			WithError(err).
			Build()
		return
	}

	lockedBy, _ := c.Get("username")
	lockedByUsername, ok := lockedBy.(string)
	if !ok {
		lockedByUsername = "system"
	}

	if err := h.userService.LockUser(c.Request.Context(), uint(userID), lockedByUsername); err != nil {
		response.NewBuilder(c).
			WithCode(http.StatusBadRequest).
			WithMessage("Lock user failed").
			WithError(err).
			Build()
		return
	}

	response.NewBuilder(c).
		WithMessage("User locked successfully").
		Build()
}

// UnlockUser 解锁用户
// @Summary 解锁用户
// @Description 解锁用户账号
// @Tags 用户管理
// @Accept json
// @Produce json
// @Param id path int true "用户ID"
// @Success 200 {object} response.Response
// @Failure 400 {object} response.Response
// @Router /v2/users/{id}/unlock [post]
func (h *UserHandler) UnlockUser(c *gin.Context) {
	idStr := c.Param("id")
	userID, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		response.NewBuilder(c).
			WithCode(http.StatusBadRequest).
			WithMessage("Invalid user ID").
			WithError(err).
			Build()
		return
	}

	unlockedBy, _ := c.Get("username")
	unlockedByUsername, ok := unlockedBy.(string)
	if !ok {
		unlockedByUsername = "system"
	}

	if err := h.userService.UnlockUser(c.Request.Context(), uint(userID), unlockedByUsername); err != nil {
		response.NewBuilder(c).
			WithCode(http.StatusBadRequest).
			WithMessage("Unlock user failed").
			WithError(err).
			Build()
		return
	}

	response.NewBuilder(c).
		WithMessage("User unlocked successfully").
		Build()
}

// GetUserTrayPermissions 获取用户托盘权限
// @Summary 获取用户托盘权限
// @Description 获取用户的托盘权限列表
// @Tags 用户管理
// @Accept json
// @Produce json
// @Param id path int true "用户ID"
// @Success 200 {object} response.Response{data=[]entity.UserTrayPermission}
// @Failure 400 {object} response.Response
// @Router /v2/users/{id}/tray-permissions [get]
func (h *UserHandler) GetUserTrayPermissions(c *gin.Context) {
	idStr := c.Param("id")
	userID, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		response.NewBuilder(c).
			WithCode(http.StatusBadRequest).
			WithMessage("Invalid user ID").
			WithError(err).
			Build()
		return
	}

	permissions, err := h.userService.GetUserTrayPermissions(c.Request.Context(), uint(userID))
	if err != nil {
		response.NewBuilder(c).
			WithCode(http.StatusInternalServerError).
			WithMessage("Query permissions failed").
			WithError(err).
			Build()
		return
	}

	response.NewBuilder(c).
		WithData(permissions).
		Build()
}

// GrantTrayPermissionRequest 授予托盘权限请求
type GrantTrayPermissionRequest struct {
	TrayCode string `json:"tray_code" binding:"required"`
	CanRead  bool   `json:"can_read"`
	CanWrite bool   `json:"can_write"`
}

// GrantTrayPermission 授予托盘权限
// @Summary 授予托盘权限
// @Description 授予用户托盘权限
// @Tags 用户管理
// @Accept json
// @Produce json
// @Param id path int true "用户ID"
// @Param request body GrantTrayPermissionRequest true "授予权限请求"
// @Success 200 {object} response.Response
// @Failure 400 {object} response.Response
// @Router /v2/users/{id}/tray-permissions [post]
func (h *UserHandler) GrantTrayPermission(c *gin.Context) {
	idStr := c.Param("id")
	userID, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		response.NewBuilder(c).
			WithCode(http.StatusBadRequest).
			WithMessage("Invalid user ID").
			WithError(err).
			Build()
		return
	}

	var req GrantTrayPermissionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.NewBuilder(c).
			WithCode(http.StatusBadRequest).
			WithMessage("Invalid request parameters").
			WithError(err).
			Build()
		return
	}

	grantedBy, _ := c.Get("username")
	grantedByUsername, ok := grantedBy.(string)
	if !ok {
		grantedByUsername = "system"
	}

	cmd := &services.GrantTrayPermissionCommand{
		UserID:    uint(userID),
		TrayCode:  req.TrayCode,
		CanRead:   req.CanRead,
		CanWrite:  req.CanWrite,
		GrantedBy: grantedByUsername,
	}

	if err := h.userService.GrantTrayPermission(c.Request.Context(), cmd); err != nil {
		response.NewBuilder(c).
			WithCode(http.StatusBadRequest).
			WithMessage("Grant permission failed").
			WithError(err).
			Build()
		return
	}

	response.NewBuilder(c).
		WithMessage("Permission granted successfully").
		Build()
}

// RevokeTrayPermission 撤销托盘权限
// @Summary 撤销托盘权限
// @Description 撤销用户托盘权限
// @Tags 用户管理
// @Accept json
// @Produce json
// @Param id path int true "用户ID"
// @Param tray_code path string true "托盘编码"
// @Success 200 {object} response.Response
// @Failure 400 {object} response.Response
// @Router /v2/users/{id}/tray-permissions/{tray_code} [delete]
func (h *UserHandler) RevokeTrayPermission(c *gin.Context) {
	idStr := c.Param("id")
	userID, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		response.NewBuilder(c).
			WithCode(http.StatusBadRequest).
			WithMessage("Invalid user ID").
			WithError(err).
			Build()
		return
	}

	trayCode := c.Param("tray_code")
	if trayCode == "" {
		response.NewBuilder(c).
			WithCode(http.StatusBadRequest).
			WithMessage("Tray code is required").
			Build()
		return
	}

	revokedBy, _ := c.Get("username")
	revokedByUsername, ok := revokedBy.(string)
	if !ok {
		revokedByUsername = "system"
	}

	if err := h.userService.RevokeTrayPermission(c.Request.Context(), uint(userID), trayCode, revokedByUsername); err != nil {
		response.NewBuilder(c).
			WithCode(http.StatusBadRequest).
			WithMessage("Revoke permission failed").
			WithError(err).
			Build()
		return
	}

	response.NewBuilder(c).
		WithMessage("Permission revoked successfully").
		Build()
}
