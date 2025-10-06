package handlers

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"

	"go-backend/internal/application/services"
	"go-backend/internal/shared/types"
	"go-backend/pkg/response"
)

// AuthV2Handler 认证处理器（使用Application Service）
type AuthV2Handler struct {
	authService *services.AuthenticationService
}

// NewAuthV2Handler 创建认证处理器
func NewAuthV2Handler(authService *services.AuthenticationService) *AuthV2Handler {
	return &AuthV2Handler{
		authService: authService,
	}
}

// RegisterRoutes 注册路由
func (h *AuthV2Handler) RegisterRoutes(router types.RouteGroup) {
	auth := router.Group("/v2/auth")
	{
		auth.POST("/login", h.Login)
		auth.POST("/logout", h.Logout)
		auth.POST("/change-password", h.ChangePassword)
		auth.POST("/reset-password", h.ResetPassword)
		auth.GET("/validate", h.ValidateSession)
	}
}

// LoginV2Request 登录请求
type LoginV2Request struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
}

// LoginV2Response 登录响应
type LoginV2Response struct {
	User         interface{} `json:"user"`
	SessionToken string      `json:"session_token"`
	ExpiresAt    time.Time   `json:"expires_at"`
}

// Login 用户登录
// @Summary 用户登录
// @Description 用户登录认证
// @Tags 认证
// @Accept json
// @Produce json
// @Param request body LoginV2Request true "登录请求"
// @Success 200 {object} response.Response{data=LoginV2Response}
// @Failure 400 {object} response.Response
// @Router /v2/auth/login [post]
func (h *AuthV2Handler) Login(c *gin.Context) {
	var req LoginV2Request
	if err := c.ShouldBindJSON(&req); err != nil {
		response.NewBuilder(c).
			WithCode(http.StatusBadRequest).
			WithMessage("Invalid request parameters").
			WithError(err).
			Build()
		return
	}

	cmd := &services.LoginCommand{
		Username:  req.Username,
		Password:  req.Password,
		IPAddress: c.ClientIP(),
		UserAgent: c.Request.UserAgent(),
	}

	result, err := h.authService.Login(c.Request.Context(), cmd)
	if err != nil {
		response.NewBuilder(c).
			WithCode(http.StatusUnauthorized).
			WithMessage("Login failed").
			WithError(err).
			Build()
		return
	}

	// 隐藏密码字段
	userResp := map[string]interface{}{
		"id":                  result.User.ID,
		"username":            result.User.Username,
		"display_name":        result.User.DisplayName,
		"email":               result.User.Email,
		"phone":               result.User.Phone,
		"role":                result.User.Role,
		"status":              result.User.Status,
		"language":            result.User.Language,
		"auto_logout_minutes": result.User.AutoLogoutMinutes,
		"can_extract_tray":    result.User.CanExtractTray,
		"show_warnings":       result.User.ShowWarnings,
		"last_login_at":       result.User.LastLoginAt,
	}

	response.NewBuilder(c).
		WithData(LoginV2Response{
			User:         userResp,
			SessionToken: result.SessionToken,
			ExpiresAt:    result.ExpiresAt,
		}).
		WithMessage("Login successful").
		Build()
}

// LogoutRequest 登出请求
type LogoutRequest struct {
	SessionToken string `json:"session_token" binding:"required"`
}

// Logout 用户登出
// @Summary 用户登出
// @Description 用户登出
// @Tags 认证
// @Accept json
// @Produce json
// @Param request body LogoutRequest true "登出请求"
// @Success 200 {object} response.Response
// @Failure 400 {object} response.Response
// @Router /v2/auth/logout [post]
func (h *AuthV2Handler) Logout(c *gin.Context) {
	var req LogoutRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.NewBuilder(c).
			WithCode(http.StatusBadRequest).
			WithMessage("Invalid request parameters").
			WithError(err).
			Build()
		return
	}

	cmd := &services.LogoutCommand{
		SessionToken: req.SessionToken,
		IPAddress:    c.ClientIP(),
	}

	if err := h.authService.Logout(c.Request.Context(), cmd); err != nil {
		response.NewBuilder(c).
			WithCode(http.StatusBadRequest).
			WithMessage("Logout failed").
			WithError(err).
			Build()
		return
	}

	response.NewBuilder(c).
		WithMessage("Logout successful").
		Build()
}

// ChangePasswordV2Request 修改密码请求
type ChangePasswordV2Request struct {
	UserID      uint   `json:"user_id" binding:"required"`
	OldPassword string `json:"old_password" binding:"required"`
	NewPassword string `json:"new_password" binding:"required,min=6"`
}

// ChangePassword 修改密码
// @Summary 修改密码
// @Description 用户修改自己的密码
// @Tags 认证
// @Accept json
// @Produce json
// @Param request body ChangePasswordV2Request true "修改密码请求"
// @Success 200 {object} response.Response
// @Failure 400 {object} response.Response
// @Router /v2/auth/change-password [post]
func (h *AuthV2Handler) ChangePassword(c *gin.Context) {
	var req ChangePasswordV2Request
	if err := c.ShouldBindJSON(&req); err != nil {
		response.NewBuilder(c).
			WithCode(http.StatusBadRequest).
			WithMessage("Invalid request parameters").
			WithError(err).
			Build()
		return
	}

	cmd := &services.ChangePasswordCommand{
		UserID:      req.UserID,
		OldPassword: req.OldPassword,
		NewPassword: req.NewPassword,
	}

	if err := h.authService.ChangePassword(c.Request.Context(), cmd); err != nil {
		response.NewBuilder(c).
			WithCode(http.StatusBadRequest).
			WithMessage("Change password failed").
			WithError(err).
			Build()
		return
	}

	response.NewBuilder(c).
		WithMessage("Password changed successfully").
		Build()
}

// ResetPasswordV2Request 重置密码请求
type ResetPasswordV2Request struct {
	UserID      uint   `json:"user_id" binding:"required"`
	NewPassword string `json:"new_password" binding:"required,min=6"`
}

// ResetPassword 重置密码（管理员操作）
// @Summary 重置密码
// @Description 管理员重置用户密码
// @Tags 认证
// @Accept json
// @Produce json
// @Param request body ResetPasswordV2Request true "重置密码请求"
// @Success 200 {object} response.Response
// @Failure 400 {object} response.Response
// @Router /v2/auth/reset-password [post]
func (h *AuthV2Handler) ResetPassword(c *gin.Context) {
	var req ResetPasswordV2Request
	if err := c.ShouldBindJSON(&req); err != nil {
		response.NewBuilder(c).
			WithCode(http.StatusBadRequest).
			WithMessage("Invalid request parameters").
			WithError(err).
			Build()
		return
	}

	// 从上下文获取管理员用户名（需要中间件支持）
	adminUser, _ := c.Get("username")
	adminUsername, ok := adminUser.(string)
	if !ok {
		adminUsername = "system"
	}

	cmd := &services.ResetPasswordCommand{
		UserID:      req.UserID,
		NewPassword: req.NewPassword,
		AdminUser:   adminUsername,
	}

	if err := h.authService.ResetPassword(c.Request.Context(), cmd); err != nil {
		response.NewBuilder(c).
			WithCode(http.StatusBadRequest).
			WithMessage("Reset password failed").
			WithError(err).
			Build()
		return
	}

	response.NewBuilder(c).
		WithMessage("Password reset successfully").
		Build()
}

// ValidateSessionRequest 验证会话请求
type ValidateSessionRequest struct {
	SessionToken string `form:"session_token" binding:"required"`
}

// ValidateSession 验证会话
// @Summary 验证会话
// @Description 验证会话令牌是否有效
// @Tags 认证
// @Accept json
// @Produce json
// @Param session_token query string true "会话令牌"
// @Success 200 {object} response.Response
// @Failure 401 {object} response.Response
// @Router /v2/auth/validate [get]
func (h *AuthV2Handler) ValidateSession(c *gin.Context) {
	var req ValidateSessionRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		response.NewBuilder(c).
			WithCode(http.StatusBadRequest).
			WithMessage("Invalid request parameters").
			WithError(err).
			Build()
		return
	}

	cmd := &services.ValidateSessionCommand{
		SessionToken: req.SessionToken,
	}

	result, err := h.authService.ValidateSession(c.Request.Context(), cmd)
	if err != nil {
		response.NewBuilder(c).
			WithCode(http.StatusInternalServerError).
			WithMessage("Validation failed").
			WithError(err).
			Build()
		return
	}

	if !result.Valid {
		response.NewBuilder(c).
			WithCode(http.StatusUnauthorized).
			WithMessage("Invalid or expired session").
			Build()
		return
	}

	response.NewBuilder(c).
		WithData(map[string]interface{}{
			"valid": true,
			"user_id": result.User.ID,
			"username": result.User.Username,
			"role": result.User.Role,
		}).
		WithMessage("Session is valid").
		Build()
}
