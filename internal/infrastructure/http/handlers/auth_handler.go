package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"go-backend/internal/shared/types"
	"go-backend/pkg/response"
	"go-backend/pkg/errors"
)

// AuthHandler 认证处理器
type AuthHandler struct {
	authService types.AuthService
	logger      types.Logger
}

// NewAuthHandler 创建认证处理器
func NewAuthHandler(authService types.AuthService, logger types.Logger) *AuthHandler {
	return &AuthHandler{
		authService: authService,
		logger:      logger,
	}
}

// RegisterRoutes 注册路由
func (h *AuthHandler) RegisterRoutes(group types.RouteGroup) {
	// 认证相关路由
	auth := group.Group("/auth")

	// RESTful API 标准路由
	auth.POST("/login", h.Login)           // 用户登录
	auth.POST("/logout", h.Logout)         // 用户登出
	auth.POST("/refresh", h.RefreshToken)  // 刷新令牌
	auth.GET("/profile", h.GetProfile)     // 获取用户配置文件
	auth.PUT("/profile", h.UpdateProfile)  // 更新用户配置文件
	auth.POST("/password", h.ChangePassword) // 修改密码

	// 兼容性路由（保持与原系统兼容）
	legacy := group.Group("")
	legacy.POST("/gw/screenDev/v1/sys/tologining", h.LegacyLogin)
	legacy.POST("/gw/screenDev/v1/sys/loginOut", h.LegacyLogout)
}

// LoginRequest 登录请求
type LoginRequest struct {
	Username string `json:"username" binding:"required,min=3,max=50" example:"admin"`
	Password string `json:"password" binding:"required,min=6,max=100" example:"password123"`
	Remember bool   `json:"remember" example:"false"`
}

// LoginResponse 登录响应
type LoginResponse struct {
	AccessToken  string            `json:"access_token" example:"eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9..."`
	RefreshToken string            `json:"refresh_token" example:"eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9..."`
	ExpiresIn    int64             `json:"expires_in" example:"3600"`
	TokenType    string            `json:"token_type" example:"Bearer"`
	User         UserProfile       `json:"user"`
	Permissions  []string          `json:"permissions"`
	Metadata     map[string]interface{} `json:"metadata,omitempty"`
}

// UserProfile 用户配置文件
type UserProfile struct {
	ID          uint     `json:"id" example:"1"`
	Username    string   `json:"username" example:"admin"`
	Email       string   `json:"email" example:"admin@example.com"`
	Role        string   `json:"role" example:"admin"`
	Status      string   `json:"status" example:"active"`
	LastLoginAt string   `json:"last_login_at" example:"2023-01-01T00:00:00Z"`
	Permissions []string `json:"permissions"`
}

// RefreshTokenRequest 刷新令牌请求
type RefreshTokenRequest struct {
	RefreshToken string `json:"refresh_token" binding:"required" example:"eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9..."`
}

// ChangePasswordRequest 修改密码请求
type ChangePasswordRequest struct {
	CurrentPassword string `json:"current_password" binding:"required,min=6" example:"oldpassword"`
	NewPassword     string `json:"new_password" binding:"required,min=6,max=100" example:"newpassword123"`
	ConfirmPassword string `json:"confirm_password" binding:"required,eqfield=NewPassword" example:"newpassword123"`
}

// Login 用户登录
// @Summary 用户登录
// @Description 用户使用用户名和密码进行身份验证
// @Tags 认证
// @Accept json
// @Produce json
// @Param request body LoginRequest true "登录请求"
// @Success 200 {object} response.Response{data=LoginResponse} "登录成功"
// @Failure 400 {object} response.Response "请求参数错误"
// @Failure 401 {object} response.Response "认证失败"
// @Failure 500 {object} response.Response "内部错误"
// @Router /api/v1/auth/login [post]
func (h *AuthHandler) Login(c *gin.Context) {
	var req LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid request parameters", err.Error())
		return
	}

	// 调用认证服务
	authResult, err := h.authService.Login(c.Request.Context(), req.Username, req.Password)
	if err != nil {
		h.logger.Error("Login failed", map[string]interface{}{
			"username": req.Username,
			"error":    err.Error(),
		})

		if errors.Is(err, errors.CodeUnauthorized) {
			response.Unauthorized(c, "Invalid username or password")
			return
		}

		response.InternalError(c, "Login failed")
		return
	}

	// 构建响应
	loginResp := LoginResponse{
		AccessToken:  authResult.AccessToken,
		RefreshToken: authResult.RefreshToken,
		ExpiresIn:    authResult.ExpiresAt.Unix(),
		TokenType:    "Bearer",
		User: UserProfile{
			ID:       authResult.User.ID,
			Username: authResult.User.Username,
			Email:    authResult.User.Email,
			Role:     authResult.User.Role,
			Status:   authResult.User.Status,
		},
		Permissions: authResult.User.Permissions,
	}

	h.logger.Info("User logged in successfully", map[string]interface{}{
		"user_id":  authResult.User.ID,
		"username": authResult.User.Username,
		"role":     authResult.User.Role,
	})

	response.Success(c, loginResp, "Login successful")
}

// Logout 用户登出
// @Summary 用户登出
// @Description 使用户的访问令牌失效
// @Tags 认证
// @Security ApiKeyAuth
// @Produce json
// @Success 200 {object} response.Response "登出成功"
// @Failure 401 {object} response.Response "未授权"
// @Failure 500 {object} response.Response "内部错误"
// @Router /api/v1/auth/logout [post]
func (h *AuthHandler) Logout(c *gin.Context) {
	token := extractTokenFromHeader(c)
	if token == "" {
		response.Unauthorized(c, "Missing authorization token")
		return
	}

	err := h.authService.Logout(c.Request.Context(), token)
	if err != nil {
		h.logger.Error("Logout failed", map[string]interface{}{
			"error": err.Error(),
		})
		response.InternalError(c, "Logout failed")
		return
	}

	h.logger.Info("User logged out successfully")
	response.Success(c, nil, "Logout successful")
}

// RefreshToken 刷新令牌
// @Summary 刷新访问令牌
// @Description 使用刷新令牌获取新的访问令牌
// @Tags 认证
// @Accept json
// @Produce json
// @Param request body RefreshTokenRequest true "刷新令牌请求"
// @Success 200 {object} response.Response{data=LoginResponse} "刷新成功"
// @Failure 400 {object} response.Response "请求参数错误"
// @Failure 401 {object} response.Response "刷新令牌无效"
// @Failure 500 {object} response.Response "内部错误"
// @Router /api/v1/auth/refresh [post]
func (h *AuthHandler) RefreshToken(c *gin.Context) {
	var req RefreshTokenRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid request parameters", err.Error())
		return
	}

	authResult, err := h.authService.RefreshToken(c.Request.Context(), req.RefreshToken)
	if err != nil {
		h.logger.Error("Token refresh failed", map[string]interface{}{
			"error": err.Error(),
		})

		if errors.Is(err, errors.CodeUnauthorized) {
			response.Unauthorized(c, "Invalid refresh token")
			return
		}

		response.InternalError(c, "Token refresh failed")
		return
	}

	loginResp := LoginResponse{
		AccessToken:  authResult.AccessToken,
		RefreshToken: authResult.RefreshToken,
		ExpiresIn:    authResult.ExpiresAt.Unix(),
		TokenType:    "Bearer",
		User: UserProfile{
			ID:       authResult.User.ID,
			Username: authResult.User.Username,
			Email:    authResult.User.Email,
			Role:     authResult.User.Role,
			Status:   authResult.User.Status,
		},
		Permissions: authResult.User.Permissions,
	}

	response.Success(c, loginResp, "Token refreshed successfully")
}

// GetProfile 获取用户配置文件
// @Summary 获取用户配置文件
// @Description 获取当前用户的详细信息
// @Tags 认证
// @Security ApiKeyAuth
// @Produce json
// @Success 200 {object} response.Response{data=UserProfile} "获取成功"
// @Failure 401 {object} response.Response "未授权"
// @Failure 500 {object} response.Response "内部错误"
// @Router /api/v1/auth/profile [get]
func (h *AuthHandler) GetProfile(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		response.Unauthorized(c, "User not authenticated")
		return
	}

	// 这里应该从数据库获取用户信息
	// 为了示例，我们返回一个模拟的用户配置文件
	profile := UserProfile{
		ID:       userID.(uint),
		Username: c.GetString("username"),
		Email:    c.GetString("email"),
		Role:     c.GetString("role"),
		Status:   "active",
	}

	response.Success(c, profile, "Profile retrieved successfully")
}

// UpdateProfile 更新用户配置文件
// @Summary 更新用户配置文件
// @Description 更新当前用户的个人信息
// @Tags 认证
// @Security ApiKeyAuth
// @Accept json
// @Produce json
// @Param request body UserProfile true "用户配置文件"
// @Success 200 {object} response.Response{data=UserProfile} "更新成功"
// @Failure 400 {object} response.Response "请求参数错误"
// @Failure 401 {object} response.Response "未授权"
// @Failure 500 {object} response.Response "内部错误"
// @Router /api/v1/auth/profile [put]
func (h *AuthHandler) UpdateProfile(c *gin.Context) {
	var profile UserProfile
	if err := c.ShouldBindJSON(&profile); err != nil {
		response.BadRequest(c, "Invalid request parameters", err.Error())
		return
	}

	// 这里应该更新数据库中的用户信息
	// 为了示例，我们直接返回更新后的配置文件
	response.Success(c, profile, "Profile updated successfully")
}

// ChangePassword 修改密码
// @Summary 修改密码
// @Description 修改当前用户的密码
// @Tags 认证
// @Security ApiKeyAuth
// @Accept json
// @Produce json
// @Param request body ChangePasswordRequest true "修改密码请求"
// @Success 200 {object} response.Response "密码修改成功"
// @Failure 400 {object} response.Response "请求参数错误"
// @Failure 401 {object} response.Response "未授权"
// @Failure 500 {object} response.Response "内部错误"
// @Router /api/v1/auth/password [post]
func (h *AuthHandler) ChangePassword(c *gin.Context) {
	var req ChangePasswordRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid request parameters", err.Error())
		return
	}

	// 这里应该验证当前密码并更新新密码
	// 为了示例，我们直接返回成功响应
	response.Success(c, nil, "Password changed successfully")
}

// LegacyLogin 兼容旧版登录接口
func (h *AuthHandler) LegacyLogin(c *gin.Context) {
	// 兼容旧版本的登录逻辑
	var req struct {
		Username string `json:"username"`
		Password string `json:"password"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"message": "Invalid parameters",
		})
		return
	}

	authResult, err := h.authService.Login(c.Request.Context(), req.Username, req.Password)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{
			"success": false,
			"message": "Login failed",
		})
		return
	}

	// 返回旧版本格式的响应
	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"token":   authResult.AccessToken,
		"user": gin.H{
			"id":       authResult.User.ID,
			"username": authResult.User.Username,
			"role":     authResult.User.Role,
		},
	})
}

// LegacyLogout 兼容旧版登出接口
func (h *AuthHandler) LegacyLogout(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "Logged out successfully",
	})
}

// extractTokenFromHeader 从请求头中提取令牌
func extractTokenFromHeader(c *gin.Context) string {
	authHeader := c.GetHeader("Authorization")
	if authHeader == "" {
		return ""
	}

	// 移除 "Bearer " 前缀
	if len(authHeader) > 7 && authHeader[:7] == "Bearer " {
		return authHeader[7:]
	}

	return ""
}