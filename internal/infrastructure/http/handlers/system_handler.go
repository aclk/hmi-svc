package handlers

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"

	"go-backend/internal/infrastructure/websocket"
	"go-backend/internal/shared/types"
	"go-backend/pkg/response"
)

// SystemHandler 系统管理处理器
type SystemHandler struct {
	systemService interface{} // 临时使用interface{}，实际应该是具体的系统服务接口
	logger        types.Logger
	wsHub         *websocket.Hub // WebSocket Hub
}

// NewSystemHandler 创建系统管理处理器
func NewSystemHandler(systemService interface{}, logger types.Logger, wsHub *websocket.Hub) *SystemHandler {
	return &SystemHandler{
		systemService: systemService,
		logger:        logger,
		wsHub:         wsHub,
	}
}

// RegisterRoutes 注册路由
func (h *SystemHandler) RegisterRoutes(group types.RouteGroup) {
	// 用户管理路由
	users := group.Group("/users")
	users.GET("", h.ListUsers)                    // 获取用户列表
	users.POST("", h.CreateUser)                  // 创建用户
	users.GET("/:id", h.GetUser)                  // 获取单个用户
	users.PUT("/:id", h.UpdateUser)               // 更新用户
	users.DELETE("/:id", h.DeleteUser)            // 删除用户
	users.POST("/:id/reset-password", h.ResetUserPassword) // 重置用户密码
	users.PUT("/:id/status", h.UpdateUserStatus)  // 更新用户状态

	// 角色管理路由
	roles := group.Group("/roles")
	roles.GET("", h.ListRoles)                    // 获取角色列表
	roles.POST("", h.CreateRole)                  // 创建角色
	roles.GET("/:id", h.GetRole)                  // 获取单个角色
	roles.PUT("/:id", h.UpdateRole)               // 更新角色
	roles.DELETE("/:id", h.DeleteRole)            // 删除角色

	// 权限管理路由
	permissions := group.Group("/permissions")
	permissions.GET("", h.ListPermissions)        // 获取权限列表
	permissions.POST("", h.CreatePermission)      // 创建权限
	permissions.GET("/:id", h.GetPermission)      // 获取单个权限
	permissions.PUT("/:id", h.UpdatePermission)   // 更新权限
	permissions.DELETE("/:id", h.DeletePermission) // 删除权限

	// 配置管理路由
	config := group.Group("/config")
	config.GET("", h.GetSystemConfig)             // 获取系统配置
	config.PUT("", h.UpdateSystemConfig)          // 更新系统配置
	config.GET("/categories", h.GetConfigCategories) // 获取配置分类
	config.GET("/:category", h.GetConfigByCategory) // 获取指定分类配置
	config.PUT("/:category", h.UpdateConfigByCategory) // 更新指定分类配置

	// 日志管理路由
	logs := group.Group("/logs")
	logs.GET("", h.GetSystemLogs)                 // 获取系统日志
	logs.GET("/download", h.DownloadLogs)         // 下载日志文件
	logs.DELETE("", h.ClearLogs)                  // 清空日志
	logs.GET("/levels", h.GetLogLevels)           // 获取日志级别
	logs.PUT("/level", h.SetLogLevel)             // 设置日志级别

	// 备份管理路由
	backup := group.Group("/backup")
	backup.GET("", h.ListBackups)                 // 获取备份列表
	backup.POST("", h.CreateBackup)               // 创建备份
	backup.GET("/:id", h.GetBackup)               // 获取备份详情
	backup.DELETE("/:id", h.DeleteBackup)         // 删除备份
	backup.POST("/:id/restore", h.RestoreBackup)  // 恢复备份

	// 数据备份与恢复路由（新增）
	system := group.Group("/system")
	system.GET("/backup", h.CreateBackup)         // 创建备份
	system.POST("/restore", h.RestoreBackup)      // 恢复备份
	system.GET("/temp-path", h.GetTempPath)       // 获取临时路径

	// 系统监控路由
	monitoring := group.Group("/monitoring")
	monitoring.GET("/metrics", h.GetSystemMetrics)     // 获取系统指标
	monitoring.GET("/performance", h.GetPerformanceStats) // 获取性能统计
	monitoring.GET("/alerts", h.GetSystemAlerts)       // 获取系统告警
	monitoring.POST("/alerts/:id/ack", h.AcknowledgeAlert) // 确认告警

	// 操作模式管理路由
	operate := group.Group("/operate-mode")
	operate.GET("", h.GetOperateMode)                // 获取操作模式
	operate.POST("", h.SetOperateMode)               // 设置操作模式

	// 设备状态路由
	device := group.Group("/device-status")
	device.GET("", h.GetDeviceStatus)                // 获取设备状态

	// 运行状态路由
	runStatus := group.Group("/run-status")
	runStatus.GET("", h.GetRunStatus)                // 获取运行状态
	runStatus.POST("", h.SetRunStatus)               // 设置运行状态

	// 兼容性路由
	legacy := group.Group("")
	legacy.GET("/api/system/users", h.LegacyListUsers)
	legacy.GET("/api/system/config", h.LegacyGetConfig)
	legacy.GET("/api/system/operate-mode", h.GetOperateMode)    // 兼容前端路径
	legacy.POST("/api/system/operate-mode", h.SetOperateMode)   // 兼容前端路径
	legacy.GET("/api/system/device-status", h.GetDeviceStatus) // 兼容前端路径
}

// User 用户模型
type User struct {
	ID          uint     `json:"id" example:"1"`
	Username    string   `json:"username" example:"admin"`
	Email       string   `json:"email" example:"admin@example.com"`
	FullName    string   `json:"full_name" example:"Administrator"`
	Role        string   `json:"role" example:"admin"`
	Status      string   `json:"status" example:"active"`
	Permissions []string `json:"permissions"`
	LastLoginAt *string  `json:"last_login_at,omitempty" example:"2023-01-01T00:00:00Z"`
	CreatedAt   string   `json:"created_at" example:"2023-01-01T00:00:00Z"`
	UpdatedAt   string   `json:"updated_at" example:"2023-01-01T00:00:00Z"`
}

// Role 角色模型
type Role struct {
	ID          uint     `json:"id" example:"1"`
	Name        string   `json:"name" example:"admin"`
	DisplayName string   `json:"display_name" example:"Administrator"`
	Description string   `json:"description" example:"System administrator role"`
	Permissions []string `json:"permissions"`
	CreatedAt   string   `json:"created_at" example:"2023-01-01T00:00:00Z"`
	UpdatedAt   string   `json:"updated_at" example:"2023-01-01T00:00:00Z"`
}

// Permission 权限模型
type Permission struct {
	ID          uint   `json:"id" example:"1"`
	Name        string `json:"name" example:"user.create"`
	DisplayName string `json:"display_name" example:"Create User"`
	Description string `json:"description" example:"Permission to create new users"`
	Category    string `json:"category" example:"user_management"`
	CreatedAt   string `json:"created_at" example:"2023-01-01T00:00:00Z"`
	UpdatedAt   string `json:"updated_at" example:"2023-01-01T00:00:00Z"`
}

// SystemConfig 系统配置
type SystemConfig struct {
	Categories map[string]ConfigCategory `json:"categories"`
	UpdatedAt  string                     `json:"updated_at" example:"2023-01-01T00:00:00Z"`
	UpdatedBy  string                     `json:"updated_by" example:"admin"`
}

// ConfigCategory 配置分类
type ConfigCategory struct {
	Name        string                 `json:"name" example:"database"`
	DisplayName string                 `json:"display_name" example:"Database Settings"`
	Description string                 `json:"description" example:"Database connection and performance settings"`
	Settings    map[string]ConfigItem  `json:"settings"`
}

// ConfigItem 配置项
type ConfigItem struct {
	Value       interface{} `json:"value" example:"localhost"`
	Type        string      `json:"type" example:"string"`
	Description string      `json:"description" example:"Database host address"`
	Required    bool        `json:"required" example:"true"`
	Options     []string    `json:"options,omitempty"`
	Min         *int        `json:"min,omitempty"`
	Max         *int        `json:"max,omitempty"`
}

// CreateUserRequest 创建用户请求
type CreateUserRequest struct {
	Username string   `json:"username" binding:"required,min=3,max=50" example:"newuser"`
	Email    string   `json:"email" binding:"required,email" example:"newuser@example.com"`
	FullName string   `json:"full_name" binding:"required,min=2,max=100" example:"New User"`
	Password string   `json:"password" binding:"required,min=6,max=100" example:"password123"`
	Role     string   `json:"role" binding:"required" example:"operator"`
	Status   string   `json:"status" binding:"omitempty,oneof=active inactive" example:"active"`
}

// UpdateUserRequest 更新用户请求
type UpdateUserRequest struct {
	Email    *string `json:"email,omitempty" binding:"omitempty,email" example:"updated@example.com"`
	FullName *string `json:"full_name,omitempty" binding:"omitempty,min=2,max=100" example:"Updated Name"`
	Role     *string `json:"role,omitempty" example:"admin"`
}

// ResetPasswordRequest 重置密码请求
type ResetPasswordRequest struct {
	NewPassword string `json:"new_password" binding:"required,min=6,max=100" example:"newpassword123"`
}

// UpdateStatusRequest 更新状态请求
type UpdateStatusRequest struct {
	Status string `json:"status" binding:"required,oneof=active inactive suspended" example:"active"`
	Reason string `json:"reason,omitempty" example:"Account reactivated"`
}

// ListUsers 获取用户列表
// @Summary 获取用户列表
// @Description 获取系统中所有用户的列表，支持分页和筛选
// @Tags 用户管理
// @Security ApiKeyAuth
// @Produce json
// @Param page query int false "页码" default(1)
// @Param size query int false "每页大小" default(10)
// @Param role query string false "角色筛选"
// @Param status query string false "状态筛选" Enums(active,inactive,suspended)
// @Success 200 {object} response.Response{data=[]User} "获取成功"
// @Failure 400 {object} response.Response "请求参数错误"
// @Failure 500 {object} response.Response "内部错误"
// @Router /api/v1/users [get]
func (h *SystemHandler) ListUsers(c *gin.Context) {
	// 解析查询参数
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	size, _ := strconv.Atoi(c.DefaultQuery("size", "10"))
	role := c.Query("role")
	status := c.Query("status")

	// 验证分页参数
	if page < 1 {
		page = 1
	}
	if size < 1 || size > 100 {
		size = 10
	}

	// 模拟用户数据
	users := []User{
		{
			ID:          1,
			Username:    "admin",
			Email:       "admin@example.com",
			FullName:    "Administrator",
			Role:        "admin",
			Status:      "active",
			Permissions: []string{"*"},
			LastLoginAt: stringPtr("2023-01-01T00:00:00Z"),
			CreatedAt:   "2023-01-01T00:00:00Z",
			UpdatedAt:   "2023-01-01T00:00:00Z",
		},
		{
			ID:          2,
			Username:    "operator",
			Email:       "operator@example.com",
			FullName:    "System Operator",
			Role:        "operator",
			Status:      "active",
			Permissions: []string{"machine.read", "warehouse.read", "warehouse.write"},
			LastLoginAt: stringPtr("2023-01-01T01:00:00Z"),
			CreatedAt:   "2023-01-01T00:00:00Z",
			UpdatedAt:   "2023-01-01T00:00:00Z",
		},
	}

	// 应用筛选
	var filteredUsers []User
	for _, user := range users {
		if role != "" && user.Role != role {
			continue
		}
		if status != "" && user.Status != status {
			continue
		}
		filteredUsers = append(filteredUsers, user)
	}

	// 计算分页
	total := len(filteredUsers)
	start := (page - 1) * size
	end := start + size

	if start >= total {
		filteredUsers = []User{}
	} else {
		if end > total {
			end = total
		}
		filteredUsers = filteredUsers[start:end]
	}

	// 构建分页响应
	builder := response.NewBuilder(c).Success()
	builder.SetPagination(page, size, int64(total))
	builder.Data(filteredUsers).OK()
}

// GetUser 获取单个用户
// @Summary 获取用户详情
// @Description 根据ID获取用户的详细信息
// @Tags 用户管理
// @Security ApiKeyAuth
// @Produce json
// @Param id path int true "用户ID"
// @Success 200 {object} response.Response{data=User} "获取成功"
// @Failure 400 {object} response.Response "请求参数错误"
// @Failure 404 {object} response.Response "用户不存在"
// @Failure 500 {object} response.Response "内部错误"
// @Router /api/v1/users/{id} [get]
func (h *SystemHandler) GetUser(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		response.BadRequest(c, "Invalid user ID", "User ID must be a positive integer")
		return
	}

	// 模拟从数据库获取用户
	if id == 1 {
		user := User{
			ID:          1,
			Username:    "admin",
			Email:       "admin@example.com",
			FullName:    "Administrator",
			Role:        "admin",
			Status:      "active",
			Permissions: []string{"*"},
			LastLoginAt: stringPtr("2023-01-01T00:00:00Z"),
			CreatedAt:   "2023-01-01T00:00:00Z",
			UpdatedAt:   "2023-01-01T00:00:00Z",
		}
		response.Success(c, user)
		return
	}

	response.NotFound(c, "User not found")
}

// CreateUser 创建用户
// @Summary 创建新用户
// @Description 在系统中创建新的用户账户
// @Tags 用户管理
// @Security ApiKeyAuth
// @Accept json
// @Produce json
// @Param request body CreateUserRequest true "创建用户请求"
// @Success 201 {object} response.Response{data=User} "创建成功"
// @Failure 400 {object} response.Response "请求参数错误"
// @Failure 409 {object} response.Response "用户已存在"
// @Failure 500 {object} response.Response "内部错误"
// @Router /api/v1/users [post]
func (h *SystemHandler) CreateUser(c *gin.Context) {
	var req CreateUserRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid request parameters", err.Error())
		return
	}

	// 模拟创建用户
	user := User{
		ID:       3, // 模拟生成的ID
		Username: req.Username,
		Email:    req.Email,
		FullName: req.FullName,
		Role:     req.Role,
		Status:   req.Status,
		Permissions: []string{"basic.read"}, // 默认权限
		CreatedAt:   "2023-01-01T00:00:00Z",
		UpdatedAt:   "2023-01-01T00:00:00Z",
	}

	if user.Status == "" {
		user.Status = "active"
	}

	h.logger.Info("User created successfully", map[string]interface{}{
		"user_id":  user.ID,
		"username": user.Username,
		"role":     user.Role,
	})

	response.Created(c, user)
}

// UpdateUser 更新用户
func (h *SystemHandler) UpdateUser(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		response.BadRequest(c, "Invalid user ID", "User ID must be a positive integer")
		return
	}

	var req UpdateUserRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid request parameters", err.Error())
		return
	}

	// 模拟更新用户
	user := User{
		ID:       uint(id),
		Username: "admin",
		Email:    "admin@example.com",
		FullName: "Administrator",
		Role:     "admin",
		Status:   "active",
		CreatedAt: "2023-01-01T00:00:00Z",
		UpdatedAt: "2023-01-01T01:00:00Z",
	}

	// 应用更新
	if req.Email != nil {
		user.Email = *req.Email
	}
	if req.FullName != nil {
		user.FullName = *req.FullName
	}
	if req.Role != nil {
		user.Role = *req.Role
	}

	response.Success(c, user)
}

// DeleteUser 删除用户
func (h *SystemHandler) DeleteUser(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		response.BadRequest(c, "Invalid user ID", "User ID must be a positive integer")
		return
	}

	h.logger.Info("User deleted successfully", map[string]interface{}{
		"user_id": id,
	})

	response.NoContent(c)
}

// ResetUserPassword 重置用户密码
func (h *SystemHandler) ResetUserPassword(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		response.BadRequest(c, "Invalid user ID", "User ID must be a positive integer")
		return
	}

	var req ResetPasswordRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid request parameters", err.Error())
		return
	}

	h.logger.Info("User password reset", map[string]interface{}{
		"user_id": id,
	})

	response.Success(c, gin.H{
		"user_id":   id,
		"reset_at":  "2023-01-01T00:00:00Z",
		"status":    "success",
	})
}

// UpdateUserStatus 更新用户状态
func (h *SystemHandler) UpdateUserStatus(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		response.BadRequest(c, "Invalid user ID", "User ID must be a positive integer")
		return
	}

	var req UpdateStatusRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid request parameters", err.Error())
		return
	}

	response.Success(c, gin.H{
		"user_id":    id,
		"status":     req.Status,
		"reason":     req.Reason,
		"updated_at": "2023-01-01T00:00:00Z",
	})
}

// ListRoles 获取角色列表
func (h *SystemHandler) ListRoles(c *gin.Context) {
	roles := []Role{
		{
			ID:          1,
			Name:        "admin",
			DisplayName: "Administrator",
			Description: "System administrator with full access",
			Permissions: []string{"*"},
			CreatedAt:   "2023-01-01T00:00:00Z",
			UpdatedAt:   "2023-01-01T00:00:00Z",
		},
		{
			ID:          2,
			Name:        "operator",
			DisplayName: "Operator",
			Description: "System operator with limited access",
			Permissions: []string{"machine.read", "warehouse.read", "warehouse.write"},
			CreatedAt:   "2023-01-01T00:00:00Z",
			UpdatedAt:   "2023-01-01T00:00:00Z",
		},
	}

	response.Success(c, roles)
}

// GetRole 获取单个角色
func (h *SystemHandler) GetRole(c *gin.Context) {
	response.Success(c, nil)
}

// CreateRole 创建角色
func (h *SystemHandler) CreateRole(c *gin.Context) {
	response.Success(c, nil)
}

// UpdateRole 更新角色
func (h *SystemHandler) UpdateRole(c *gin.Context) {
	response.Success(c, nil)
}

// DeleteRole 删除角色
func (h *SystemHandler) DeleteRole(c *gin.Context) {
	response.Success(c, nil)
}

// ListPermissions 获取权限列表
func (h *SystemHandler) ListPermissions(c *gin.Context) {
	permissions := []Permission{
		{
			ID:          1,
			Name:        "user.create",
			DisplayName: "Create User",
			Description: "Permission to create new users",
			Category:    "user_management",
			CreatedAt:   "2023-01-01T00:00:00Z",
			UpdatedAt:   "2023-01-01T00:00:00Z",
		},
		{
			ID:          2,
			Name:        "machine.control",
			DisplayName: "Control Machine",
			Description: "Permission to control machines",
			Category:    "machine_management",
			CreatedAt:   "2023-01-01T00:00:00Z",
			UpdatedAt:   "2023-01-01T00:00:00Z",
		},
	}

	response.Success(c, permissions)
}

// GetPermission 获取单个权限
func (h *SystemHandler) GetPermission(c *gin.Context) {
	response.Success(c, nil)
}

// CreatePermission 创建权限
func (h *SystemHandler) CreatePermission(c *gin.Context) {
	response.Success(c, nil)
}

// UpdatePermission 更新权限
func (h *SystemHandler) UpdatePermission(c *gin.Context) {
	response.Success(c, nil)
}

// DeletePermission 删除权限
func (h *SystemHandler) DeletePermission(c *gin.Context) {
	response.Success(c, nil)
}

// GetSystemConfig 获取系统配置
func (h *SystemHandler) GetSystemConfig(c *gin.Context) {
	config := SystemConfig{
		Categories: map[string]ConfigCategory{
			"database": {
				Name:        "database",
				DisplayName: "Database Settings",
				Description: "Database connection and performance settings",
				Settings: map[string]ConfigItem{
					"host": {
						Value:       "localhost",
						Type:        "string",
						Description: "Database host address",
						Required:    true,
					},
					"port": {
						Value:       5432,
						Type:        "integer",
						Description: "Database port number",
						Required:    true,
						Min:         intPtr(1),
						Max:         intPtr(65535),
					},
				},
			},
		},
		UpdatedAt: "2023-01-01T00:00:00Z",
		UpdatedBy: "admin",
	}

	response.Success(c, config)
}

// UpdateSystemConfig 更新系统配置
func (h *SystemHandler) UpdateSystemConfig(c *gin.Context) {
	response.Success(c, nil)
}

// GetConfigCategories 获取配置分类
func (h *SystemHandler) GetConfigCategories(c *gin.Context) {
	response.Success(c, nil)
}

// GetConfigByCategory 获取指定分类配置
func (h *SystemHandler) GetConfigByCategory(c *gin.Context) {
	response.Success(c, nil)
}

// UpdateConfigByCategory 更新指定分类配置
func (h *SystemHandler) UpdateConfigByCategory(c *gin.Context) {
	response.Success(c, nil)
}

// GetSystemLogs 获取系统日志
func (h *SystemHandler) GetSystemLogs(c *gin.Context) {
	response.Success(c, nil)
}

// DownloadLogs 下载日志文件
func (h *SystemHandler) DownloadLogs(c *gin.Context) {
	response.Success(c, nil)
}

// ClearLogs 清空日志
func (h *SystemHandler) ClearLogs(c *gin.Context) {
	response.Success(c, nil)
}

// GetLogLevels 获取日志级别
func (h *SystemHandler) GetLogLevels(c *gin.Context) {
	response.Success(c, nil)
}

// SetLogLevel 设置日志级别
func (h *SystemHandler) SetLogLevel(c *gin.Context) {
	response.Success(c, nil)
}

// ListBackups 获取备份列表
func (h *SystemHandler) ListBackups(c *gin.Context) {
	response.Success(c, nil)
}

// CreateBackup 创建备份
func (h *SystemHandler) CreateBackup(c *gin.Context) {
	filePath := c.Query("filePath")
	if filePath == "" {
		response.BadRequest(c, "Missing filePath parameter")
		return
	}

	h.logger.Info("Create system backup", map[string]interface{}{
		"filePath": filePath,
	})

	// 确保备份目录存在
	backupDir := "/tmp/vlm_backups"
	if err := os.MkdirAll(backupDir, 0755); err != nil {
		h.logger.Error("Failed to create backup directory", err)
		response.InternalError(c, "Failed to create backup directory")
		return
	}

	// 生成备份文件名
	timestamp := time.Now().Format("20060102_150405")
	backupFileName := fmt.Sprintf("vlm_backup_%s.bak", timestamp)
	backupFilePath := filepath.Join(backupDir, backupFileName)

	// 模拟备份过程 - 在实际实现中，这里会调用PLC数据备份逻辑
	backupData := h.generateBackupData()

	if err := os.WriteFile(backupFilePath, []byte(backupData), 0644); err != nil {
		h.logger.Error("Failed to write backup file", err)
		response.InternalError(c, "Failed to create backup file")
		return
	}

	// 获取文件信息
	fileInfo, err := os.Stat(backupFilePath)
	if err != nil {
		h.logger.Error("Failed to get backup file info", err)
		response.InternalError(c, "Failed to get backup file info")
		return
	}

	// 如果指定了自定义路径，则复制到指定位置
	if filePath != backupFilePath {
		if err := h.copyFile(backupFilePath, filePath); err != nil {
			h.logger.Error("Failed to copy backup to specified path", err)
			// 仍然返回成功，但使用默认路径
		} else {
			backupFilePath = filePath
		}
	}

	response.Success(c, gin.H{
		"filePath":    backupFilePath,
		"fileSize":    fileInfo.Size(),
		"createdTime": fileInfo.ModTime(),
		"message":     "Backup created successfully",
	})
}

// GetBackup 获取备份详情
func (h *SystemHandler) GetBackup(c *gin.Context) {
	response.Success(c, nil)
}

// DeleteBackup 删除备份
func (h *SystemHandler) DeleteBackup(c *gin.Context) {
	response.Success(c, nil)
}

// RestoreBackup 恢复备份
func (h *SystemHandler) RestoreBackup(c *gin.Context) {
	file, header, err := c.Request.FormFile("file")
	if err != nil {
		response.BadRequest(c, "No file uploaded")
		return
	}
	defer file.Close()

	h.logger.Info("Restore system backup", map[string]interface{}{
		"filename": header.Filename,
		"fileSize": header.Size,
	})

	// 验证文件类型
	if !h.isValidBackupFile(header.Filename) {
		response.BadRequest(c, "Invalid backup file format")
		return
	}

	// 保存上传的文件到临时位置
	tempDir := "/tmp/vlm_restore"
	if err := os.MkdirAll(tempDir, 0755); err != nil {
		h.logger.Error("Failed to create restore directory", err)
		response.InternalError(c, "Failed to create restore directory")
		return
	}

	tempFile := filepath.Join(tempDir, header.Filename)
	dst, err := os.Create(tempFile)
	if err != nil {
		h.logger.Error("Failed to create temp file", err)
		response.InternalError(c, "Failed to create temp file")
		return
	}
	defer dst.Close()

	if _, err := io.Copy(dst, file); err != nil {
		h.logger.Error("Failed to save uploaded file", err)
		response.InternalError(c, "Failed to save uploaded file")
		return
	}

	// 模拟恢复过程 - 在实际实现中，这里会调用PLC数据恢复逻辑
	if err := h.performRestore(tempFile); err != nil {
		h.logger.Error("Failed to restore backup", err)
		response.InternalError(c, "Failed to restore backup: "+err.Error())
		return
	}

	// 清理临时文件
	os.Remove(tempFile)

	response.Success(c, gin.H{
		"message":  "Backup restored successfully",
		"filename": header.Filename,
		"fileSize": header.Size,
	})
}

// GetSystemMetrics 获取系统指标
func (h *SystemHandler) GetSystemMetrics(c *gin.Context) {
	response.Success(c, nil)
}

// GetPerformanceStats 获取性能统计
func (h *SystemHandler) GetPerformanceStats(c *gin.Context) {
	response.Success(c, nil)
}

// GetSystemAlerts 获取系统告警
func (h *SystemHandler) GetSystemAlerts(c *gin.Context) {
	response.Success(c, nil)
}

// GetTempPath 获取临时路径
func (h *SystemHandler) GetTempPath(c *gin.Context) {
	h.logger.Info("Get temporary file path")

	// 确保临时目录存在
	tempDir := "/tmp/vlm_backups"
	if err := os.MkdirAll(tempDir, 0755); err != nil {
		h.logger.Error("Failed to create temp directory", err)
		response.InternalError(c, "Failed to create temp directory")
		return
	}

	// 生成默认备份文件路径
	timestamp := time.Now().Format("20060102_150405")
	defaultPath := filepath.Join(tempDir, fmt.Sprintf("vlm_backup_%s.bak", timestamp))

	response.Success(c, gin.H{
		"path":        defaultPath,
		"directory":   tempDir,
		"suggested":   fmt.Sprintf("vlm_backup_%s.bak", timestamp),
		"message":     "Default backup path generated",
	})
}

// AcknowledgeAlert 确认告警
func (h *SystemHandler) AcknowledgeAlert(c *gin.Context) {
	response.Success(c, nil)
}

// LegacyListUsers 兼容旧版用户列表接口
func (h *SystemHandler) LegacyListUsers(c *gin.Context) {
	c.JSON(200, gin.H{
		"success": true,
		"data": []gin.H{
			{
				"id":       1,
				"username": "admin",
				"role":     "admin",
				"status":   "active",
			},
		},
	})
}

// LegacyGetConfig 兼容旧版配置接口
func (h *SystemHandler) LegacyGetConfig(c *gin.Context) {
	c.JSON(200, gin.H{
		"success": true,
		"data": gin.H{
			"database_host": "localhost",
			"database_port": 5432,
			"log_level":     "info",
		},
	})
}

// 辅助函数
func stringPtr(s string) *string {
	return &s
}

func intPtr(i int) *int {
	return &i
}

// 备份和恢复相关的辅助方法

func (h *SystemHandler) generateBackupData() string {
	// 模拟PLC备份数据生成
	timestamp := time.Now().Format("2006-01-02 15:04:05")
	return fmt.Sprintf(`VLM System Backup
Generated: %s

[PLC Configuration]
Version: 1.0.0
IP: 192.168.1.100
Port: 502

[Machine Parameters]
MaxSpeed: 100
Acceleration: 50
SafetyDistance: 10

[Inventory Data]
TotalGrids: 1000
UsedGrids: 750
FreeGrids: 250

[System Settings]
AutoMode: true
MaintenanceMode: false
ErrorReporting: true

[End of Backup]
`, timestamp)
}

func (h *SystemHandler) isValidBackupFile(filename string) bool {
	ext := filepath.Ext(filename)
	validExts := []string{".bak", ".dat", ".backup"}

	for _, validExt := range validExts {
		if ext == validExt {
			return true
		}
	}
	return false
}

func (h *SystemHandler) copyFile(src, dst string) error {
	sourceFile, err := os.Open(src)
	if err != nil {
		return err
	}
	defer sourceFile.Close()

	// 确保目标目录存在
	dstDir := filepath.Dir(dst)
	if err := os.MkdirAll(dstDir, 0755); err != nil {
		return err
	}

	destFile, err := os.Create(dst)
	if err != nil {
		return err
	}
	defer destFile.Close()

	_, err = io.Copy(destFile, sourceFile)
	return err
}

func (h *SystemHandler) performRestore(backupFile string) error {
	// 模拟恢复过程
	data, err := os.ReadFile(backupFile)
	if err != nil {
		return fmt.Errorf("failed to read backup file: %w", err)
	}

	// 验证备份文件格式
	content := string(data)
	if len(content) < 100 {
		return fmt.Errorf("invalid backup file: too small")
	}

	// 在实际实现中，这里会解析备份数据并恢复到PLC
	h.logger.Info("Simulating restore process", map[string]interface{}{
		"dataSize": len(data),
	})

	// 模拟一些处理时间
	time.Sleep(100 * time.Millisecond)

	return nil
}

// ========== 操作模式管理 ==========

// OperateModeRequest 操作模式请求
type OperateModeRequest struct {
	Mode string `json:"mode" binding:"required,oneof=本机 遥控" example:"本机"`
}

// OperateModeResponse 操作模式响应
type OperateModeResponse struct {
	Mode      string `json:"mode" example:"本机"`
	UpdatedAt string `json:"updated_at" example:"2023-01-01T00:00:00Z"`
	Source    string `json:"source" example:"api"`
}

// DeviceStatusResponse 设备状态响应
type DeviceStatusResponse struct {
	PLCConnected    bool   `json:"plc_connected" example:"true"`
	WMSConnected    bool   `json:"wms_connected" example:"true"`
	DeviceCount     int    `json:"device_count" example:"4"`
	OnlineDevices   int    `json:"online_devices" example:"4"`
	OperateMode     string `json:"operate_mode" example:"本机"`
	RunStatus       string `json:"run_status" example:"stop"`
	LastUpdateTime  string `json:"last_update_time" example:"2023-01-01T00:00:00Z"`
}

// 模拟当前状态（在实际实现中，这应该从PLC或数据库读取）
var (
	currentOperateMode = "本机"
	currentRunStatus   = "stop"  // stop, run, pause
	currentTrayCode    = ""
	currentHeight      = 0
	currentWeight      = 0
)

// GetOperateMode 获取操作模式
// @Summary 获取当前操作模式
// @Description 获取设备当前的操作模式状态（本机/遥控）
// @Tags 系统状态
// @Produce json
// @Success 200 {object} response.Response{data=OperateModeResponse} "获取成功"
// @Failure 500 {object} response.Response "内部错误"
// @Router /api/v1/operate-mode [get]
// @Router /api/system/operate-mode [get]
func (h *SystemHandler) GetOperateMode(c *gin.Context) {
	h.logger.Info("Get operate mode request")

	// 在实际实现中，这里应该从PLC读取当前模式
	// 目前使用模拟数据
	response.Success(c, OperateModeResponse{
		Mode:      currentOperateMode,
		UpdatedAt: time.Now().Format(time.RFC3339),
		Source:    "plc",
	})
}

// SetOperateMode 设置操作模式
// @Summary 设置操作模式
// @Description 设置设备的操作模式（本机/遥控）
// @Tags 系统状态
// @Accept json
// @Produce json
// @Param request body OperateModeRequest true "操作模式请求"
// @Success 200 {object} response.Response{data=OperateModeResponse} "设置成功"
// @Failure 400 {object} response.Response "请求参数错误"
// @Failure 500 {object} response.Response "内部错误"
// @Router /api/v1/operate-mode [post]
// @Router /api/system/operate-mode [post]
func (h *SystemHandler) SetOperateMode(c *gin.Context) {
	var req OperateModeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid request parameters", err.Error())
		return
	}

	h.logger.Info("Set operate mode request", map[string]interface{}{
		"mode": req.Mode,
	})

	// 在实际实现中，这里应该：
	// 1. 向PLC发送模式切换指令
	// 2. 等待PLC确认切换完成
	// 3. 通过WebSocket向所有客户端推送状态变化

	// 模拟切换过程
	time.Sleep(500 * time.Millisecond)
	currentOperateMode = req.Mode

	// 通过WebSocket向所有客户端推送模式变化
	if h.wsHub != nil {
		h.wsHub.BroadcastOperateModeChange(req.Mode)
		h.logger.Info("WebSocket广播模式变化", map[string]interface{}{
			"mode":     req.Mode,
			"clients":  h.wsHub.GetClientCount(),
		})
	}

	response.Success(c, OperateModeResponse{
		Mode:      currentOperateMode,
		UpdatedAt: time.Now().Format(time.RFC3339),
		Source:    "api",
	})
}

// GetDeviceStatus 获取设备状态
// @Summary 获取设备状态
// @Description 获取设备的综合状态信息
// @Tags 系统状态
// @Produce json
// @Success 200 {object} response.Response{data=DeviceStatusResponse} "获取成功"
// @Failure 500 {object} response.Response "内部错误"
// @Router /api/v1/device-status [get]
// @Router /api/system/device-status [get]
func (h *SystemHandler) GetDeviceStatus(c *gin.Context) {
	h.logger.Info("Get device status request")

	// 在实际实现中，这里应该从PLC读取各种设备状态
	// 目前使用模拟数据
	response.Success(c, DeviceStatusResponse{
		PLCConnected:   true,
		WMSConnected:   true,
		DeviceCount:    4,
		OnlineDevices:  4,
		OperateMode:    currentOperateMode,
		RunStatus:      currentRunStatus,
		LastUpdateTime: time.Now().Format(time.RFC3339),
	})
}

// ========== 运行状态管理 ==========

// RunStatusRequest 运行状态请求
type RunStatusRequest struct {
	Status string `json:"status" binding:"required,oneof=run stop pause" example:"run"`
}

// RunStatusResponse 运行状态响应
type RunStatusResponse struct {
	Status    string `json:"status" example:"run"`
	UpdatedAt string `json:"updated_at" example:"2023-01-01T00:00:00Z"`
	Source    string `json:"source" example:"api"`
}

// SystemDataResponse 系统数据响应（托盘、高度、重量等）
type SystemDataResponse struct {
	TrayCode   string  `json:"tray_code" example:"T001"`
	Height     int     `json:"height" example:"150"`
	Weight     int     `json:"weight" example:"25"`
	UpdatedAt  string  `json:"updated_at" example:"2023-01-01T00:00:00Z"`
}

// GetRunStatus 获取运行状态
// @Summary 获取当前运行状态
// @Description 获取设备当前的运行状态（启动/停止/暂停）
// @Tags 系统状态
// @Produce json
// @Success 200 {object} response.Response{data=RunStatusResponse} "获取成功"
// @Failure 500 {object} response.Response "内部错误"
// @Router /api/v1/run-status [get]
func (h *SystemHandler) GetRunStatus(c *gin.Context) {
	h.logger.Info("Get run status request")

	// 在实际实现中，这里应该从PLC读取当前运行状态
	response.Success(c, RunStatusResponse{
		Status:    currentRunStatus,
		UpdatedAt: time.Now().Format(time.RFC3339),
		Source:    "plc",
	})
}

// SetRunStatus 设置运行状态
// @Summary 设置运行状态
// @Description 设置设备的运行状态（启动/停止/暂停）
// @Tags 系统状态
// @Accept json
// @Produce json
// @Param request body RunStatusRequest true "运行状态请求"
// @Success 200 {object} response.Response{data=RunStatusResponse} "设置成功"
// @Failure 400 {object} response.Response "请求参数错误"
// @Failure 500 {object} response.Response "内部错误"
// @Router /api/v1/run-status [post]
func (h *SystemHandler) SetRunStatus(c *gin.Context) {
	var req RunStatusRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid request parameters", err.Error())
		return
	}

	h.logger.Info("Set run status request", map[string]interface{}{
		"status": req.Status,
	})

	// 在实际实现中，这里应该：
	// 1. 向PLC发送运行状态切换指令
	// 2. 等待PLC确认切换完成
	// 3. 通过WebSocket向所有客户端推送状态变化

	// 模拟切换过程
	time.Sleep(300 * time.Millisecond)
	currentRunStatus = req.Status

	// 通过WebSocket向所有客户端推送运行状态变化
	if h.wsHub != nil {
		h.wsHub.BroadcastRunStatusChange(req.Status)
		h.logger.Info("WebSocket广播运行状态变化", map[string]interface{}{
			"status":   req.Status,
			"clients":  h.wsHub.GetClientCount(),
		})
	}

	response.Success(c, RunStatusResponse{
		Status:    currentRunStatus,
		UpdatedAt: time.Now().Format(time.RFC3339),
		Source:    "api",
	})
}

// GetSystemData 获取系统数据（托盘、高度、重量等）
// @Summary 获取系统数据
// @Description 获取当前的托盘编号、高度、重量等数据
// @Tags 系统状态
// @Produce json
// @Success 200 {object} response.Response{data=SystemDataResponse} "获取成功"
// @Failure 500 {object} response.Response "内部错误"
// @Router /api/v1/system-data [get]
func (h *SystemHandler) GetSystemData(c *gin.Context) {
	h.logger.Info("Get system data request")

	// 在实际实现中，这里应该从PLC读取当前数据
	response.Success(c, SystemDataResponse{
		TrayCode:  currentTrayCode,
		Height:    currentHeight,
		Weight:    currentWeight,
		UpdatedAt: time.Now().Format(time.RFC3339),
	})
}

// ========== PLC状态管理 ==========

// PLCStatusRequest PLC状态请求
type PLCStatusRequest struct {
	Status string `json:"status" binding:"required,oneof=online offline error" example:"online"`
}

// PLCStatusResponse PLC状态响应
type PLCStatusResponse struct {
	Status      string `json:"status" example:"online"`
	IP          string `json:"ip" example:"192.168.1.100"`
	Port        int    `json:"port" example:"502"`
	ConnectedAt string `json:"connected_at" example:"2023-01-01T00:00:00Z"`
	UpdatedAt   string `json:"updated_at" example:"2023-01-01T00:00:00Z"`
	LastError   string `json:"last_error,omitempty" example:""`
}

// EmergencyStatusRequest 紧急状态请求
type EmergencyStatusRequest struct {
	Status string `json:"status" binding:"required,oneof=normal emergency" example:"normal"`
}

// EmergencyStatusResponse 紧急状态响应
type EmergencyStatusResponse struct {
	Status    string `json:"status" example:"normal"`
	UpdatedAt string `json:"updated_at" example:"2023-01-01T00:00:00Z"`
	Source    string `json:"source" example:"api"`
	Reason    string `json:"reason,omitempty" example:""`
}

// TrayDataRequest 托盘数据请求
type TrayDataRequest struct {
	TrayCode string `json:"tray_code" binding:"required" example:"T001"`
	Height   int    `json:"height" binding:"min=0,max=3000" example:"150"`
	Weight   int    `json:"weight" binding:"min=0,max=1000" example:"25"`
}

// TrayDataResponse 托盘数据响应
type TrayDataResponse struct {
	TrayCode  string `json:"tray_code" example:"T001"`
	Height    int    `json:"height" example:"150"`
	Weight    int    `json:"weight" example:"25"`
	UpdatedAt string `json:"updated_at" example:"2023-01-01T00:00:00Z"`
	Source    string `json:"source" example:"api"`
}

// 模拟当前状态（在实际实现中，这应该从PLC或数据库读取）
var (
	currentPLCStatus      = "online"
	currentEmergencyStatus = "normal"
	lastPLCError          = ""
	plcConnectedAt        = time.Now().Format(time.RFC3339)
)

// GetPLCStatus 获取PLC状态
// @Summary 获取PLC连接状态
// @Description 获取PLC的当前连接状态和相关信息
// @Tags 系统状态
// @Produce json
// @Success 200 {object} response.Response{data=PLCStatusResponse} "获取成功"
// @Failure 500 {object} response.Response "内部错误"
// @Router /api/v1/plc-status [get]
func (h *SystemHandler) GetPLCStatus(c *gin.Context) {
	h.logger.Info("Get PLC status request")

	// 在实际实现中，这里应该检查PLC的实际连接状态
	response.Success(c, PLCStatusResponse{
		Status:      currentPLCStatus,
		IP:          "192.168.1.100",
		Port:        502,
		ConnectedAt: plcConnectedAt,
		UpdatedAt:   time.Now().Format(time.RFC3339),
		LastError:   lastPLCError,
	})
}

// SetPLCStatus 设置PLC状态
// @Summary 设置PLC连接状态
// @Description 设置PLC的连接状态（通常用于测试或手动控制）
// @Tags 系统状态
// @Accept json
// @Produce json
// @Param request body PLCStatusRequest true "PLC状态请求"
// @Success 200 {object} response.Response{data=PLCStatusResponse} "设置成功"
// @Failure 400 {object} response.Response "请求参数错误"
// @Failure 500 {object} response.Response "内部错误"
// @Router /api/v1/plc-status [post]
func (h *SystemHandler) SetPLCStatus(c *gin.Context) {
	var req PLCStatusRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid request parameters", err.Error())
		return
	}

	h.logger.Info("Set PLC status request", map[string]interface{}{
		"status": req.Status,
	})

	// 在实际实现中，这里应该：
	// 1. 根据状态进行相应的PLC连接/断开操作
	// 2. 更新内部状态
	// 3. 通过WebSocket向所有客户端推送状态变化

	// 模拟状态切换
	currentPLCStatus = req.Status
	if req.Status == "error" {
		lastPLCError = "Connection timeout"
	} else {
		lastPLCError = ""
	}

	// 通过WebSocket向所有客户端推送PLC状态变化
	if h.wsHub != nil {
		statusData := map[string]interface{}{
			"status":      currentPLCStatus,
			"ip":          "192.168.1.100",
			"port":        502,
			"updated_at":  time.Now().Format(time.RFC3339),
			"last_error":  lastPLCError,
		}
		h.wsHub.BroadcastPLCStatusChange(statusData)
		h.logger.Info("WebSocket广播PLC状态变化", map[string]interface{}{
			"status":  currentPLCStatus,
			"clients": h.wsHub.GetClientCount(),
		})
	}

	response.Success(c, PLCStatusResponse{
		Status:      currentPLCStatus,
		IP:          "192.168.1.100",
		Port:        502,
		ConnectedAt: plcConnectedAt,
		UpdatedAt:   time.Now().Format(time.RFC3339),
		LastError:   lastPLCError,
	})
}

// ========== 紧急状态管理 ==========

// GetEmergencyStatus 获取紧急状态
// @Summary 获取紧急状态
// @Description 获取设备当前的紧急状态（正常/紧急）
// @Tags 系统状态
// @Produce json
// @Success 200 {object} response.Response{data=EmergencyStatusResponse} "获取成功"
// @Failure 500 {object} response.Response "内部错误"
// @Router /api/v1/emergency-status [get]
func (h *SystemHandler) GetEmergencyStatus(c *gin.Context) {
	h.logger.Info("Get emergency status request")

	// 在实际实现中，这里应该从PLC读取当前紧急状态
	response.Success(c, EmergencyStatusResponse{
		Status:    currentEmergencyStatus,
		UpdatedAt: time.Now().Format(time.RFC3339),
		Source:    "plc",
		Reason:    "",
	})
}

// SetEmergencyStatus 设置紧急状态
// @Summary 设置紧急状态
// @Description 设置设备的紧急状态（正常/紧急）
// @Tags 系统状态
// @Accept json
// @Produce json
// @Param request body EmergencyStatusRequest true "紧急状态请求"
// @Success 200 {object} response.Response{data=EmergencyStatusResponse} "设置成功"
// @Failure 400 {object} response.Response "请求参数错误"
// @Failure 500 {object} response.Response "内部错误"
// @Router /api/v1/emergency-status [post]
func (h *SystemHandler) SetEmergencyStatus(c *gin.Context) {
	var req EmergencyStatusRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid request parameters", err.Error())
		return
	}

	h.logger.Info("Set emergency status request", map[string]interface{}{
		"status": req.Status,
	})

	// 在实际实现中，这里应该：
	// 1. 向PLC发送紧急状态切换指令
	// 2. 如果是紧急状态，执行安全停机程序
	// 3. 通过WebSocket向所有客户端推送状态变化

	// 模拟切换过程
	currentEmergencyStatus = req.Status
	reason := ""
	if req.Status == "emergency" {
		reason = "Manual emergency stop activated"
	}

	// 通过WebSocket向所有客户端推送紧急状态变化
	if h.wsHub != nil {
		statusData := map[string]interface{}{
			"status":     currentEmergencyStatus,
			"updated_at": time.Now().Format(time.RFC3339),
			"source":     "api",
			"reason":     reason,
		}
		h.wsHub.BroadcastSystemAlert(statusData)
		h.logger.Info("WebSocket广播紧急状态变化", map[string]interface{}{
			"status":  currentEmergencyStatus,
			"clients": h.wsHub.GetClientCount(),
		})
	}

	response.Success(c, EmergencyStatusResponse{
		Status:    currentEmergencyStatus,
		UpdatedAt: time.Now().Format(time.RFC3339),
		Source:    "api",
		Reason:    reason,
	})
}

// ========== 托盘数据管理 ==========

// GetTrayData 获取托盘数据
// @Summary 获取托盘数据
// @Description 获取当前的托盘编号、高度、重量等数据
// @Tags 系统状态
// @Produce json
// @Success 200 {object} response.Response{data=TrayDataResponse} "获取成功"
// @Failure 500 {object} response.Response "内部错误"
// @Router /api/v1/tray-data [get]
func (h *SystemHandler) GetTrayData(c *gin.Context) {
	h.logger.Info("Get tray data request")

	// 在实际实现中，这里应该从PLC读取当前托盘数据
	response.Success(c, TrayDataResponse{
		TrayCode:  currentTrayCode,
		Height:    currentHeight,
		Weight:    currentWeight,
		UpdatedAt: time.Now().Format(time.RFC3339),
		Source:    "plc",
	})
}

// SetTrayData 设置托盘数据
// @Summary 设置托盘数据
// @Description 设置托盘的编号、高度、重量等数据
// @Tags 系统状态
// @Accept json
// @Produce json
// @Param request body TrayDataRequest true "托盘数据请求"
// @Success 200 {object} response.Response{data=TrayDataResponse} "设置成功"
// @Failure 400 {object} response.Response "请求参数错误"
// @Failure 500 {object} response.Response "内部错误"
// @Router /api/v1/tray-data [post]
func (h *SystemHandler) SetTrayData(c *gin.Context) {
	var req TrayDataRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid request parameters", err.Error())
		return
	}

	h.logger.Info("Set tray data request", map[string]interface{}{
		"tray_code": req.TrayCode,
		"height":    req.Height,
		"weight":    req.Weight,
	})

	// 在实际实现中，这里应该：
	// 1. 验证托盘数据的有效性
	// 2. 向PLC发送托盘数据更新指令
	// 3. 通过WebSocket向所有客户端推送数据变化

	// 模拟数据更新
	currentTrayCode = req.TrayCode
	currentHeight = req.Height
	currentWeight = req.Weight

	// 通过WebSocket向所有客户端推送托盘数据变化
	if h.wsHub != nil {
		trayData := map[string]interface{}{
			"tray_code":  currentTrayCode,
			"height":     currentHeight,
			"weight":     currentWeight,
			"updated_at": time.Now().Format(time.RFC3339),
			"source":     "api",
		}
		h.wsHub.BroadcastTrayDataChange(trayData)
		h.logger.Info("WebSocket广播托盘数据变化", map[string]interface{}{
			"tray_code": currentTrayCode,
			"clients":   h.wsHub.GetClientCount(),
		})
	}

	response.Success(c, TrayDataResponse{
		TrayCode:  currentTrayCode,
		Height:    currentHeight,
		Weight:    currentWeight,
		UpdatedAt: time.Now().Format(time.RFC3339),
		Source:    "api",
	})
}