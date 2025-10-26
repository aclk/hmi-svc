package services

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"fmt"
	"time"

	"golang.org/x/crypto/bcrypt"

	"go-backend/internal/domain/core/entity"
	"go-backend/internal/domain/core/repository"
	"go-backend/internal/infrastructure/events"
	"go-backend/internal/infrastructure/logging"
)

// AuthenticationService 认证服务
type AuthenticationService struct {
	logger           logging.Logger
	eventPublisher   events.EventPublisher
	userRepo         repository.UserRepository
	sessionRepo      repository.UserSessionRepository
	operationLogRepo repository.OperationLogRepository
	sessionTimeout   time.Duration
	maxLoginAttempts int
	lockoutDuration  time.Duration
}

// NewAuthenticationService 创建认证服务
func NewAuthenticationService(
	logger logging.Logger,
	eventPublisher events.EventPublisher,
	userRepo repository.UserRepository,
	sessionRepo repository.UserSessionRepository,
	operationLogRepo repository.OperationLogRepository,
) *AuthenticationService {
	return &AuthenticationService{
		logger:           logger,
		eventPublisher:   eventPublisher,
		userRepo:         userRepo,
		sessionRepo:      sessionRepo,
		operationLogRepo: operationLogRepo,
		sessionTimeout:   30 * time.Minute,
		maxLoginAttempts: 5,
		lockoutDuration:  5 * time.Minute,
	}
}

// SetSessionTimeout 设置会话超时时间
func (s *AuthenticationService) SetSessionTimeout(timeout time.Duration) {
	if timeout > 0 {
		s.sessionTimeout = timeout
	}
}

// LoginCommand 登录命令
type LoginCommand struct {
	Username  string `json:"username" validate:"required"`
	Password  string `json:"password" validate:"required"`
	IPAddress string `json:"ip_address"`
	UserAgent string `json:"user_agent"`
}

// LoginResult 登录结果
type LoginResult struct {
	User         *entity.User `json:"user"`
	SessionToken string       `json:"session_token"`
	ExpiresAt    time.Time    `json:"expires_at"`
}

// Login 用户登录
func (s *AuthenticationService) Login(ctx context.Context, cmd *LoginCommand) (*LoginResult, error) {
	startTime := time.Now()

	// 记录操作日志
	opLog := &entity.OperationLog{
		Username:      cmd.Username,
		OperationType: entity.OperationTypeLogin,
		OperationName: "用户登录",
		APIEndpoint:   "/api/v1/auth/login",
		HTTPMethod:    "POST",
		IPAddress:     cmd.IPAddress,
		UserAgent:     cmd.UserAgent,
		StartedAt:     startTime,
	}
	defer func() {
		_ = s.operationLogRepo.Save(ctx, opLog)
	}()

	s.logger.Info(ctx, "用户尝试登录", "username", cmd.Username, "ip", cmd.IPAddress)

	// 1. 查找用户
	user, err := s.userRepo.FindByUsername(ctx, cmd.Username)
	if err != nil {
		opLog.Complete(false, "DB_ERROR", err.Error())
		return nil, fmt.Errorf("查询用户失败: %w", err)
	}

	if user == nil {
		opLog.Complete(false, "USER_NOT_FOUND", "用户不存在")
		s.logger.Warn(ctx, "登录失败: 用户不存在", "username", cmd.Username)
		return nil, fmt.Errorf("用户名或密码错误")
	}

	// 2. 检查用户状态
	if !user.IsActive() {
		opLog.Complete(false, "USER_INACTIVE", "用户已被锁定或禁用")
		s.logger.Warn(ctx, "登录失败: 用户已被锁定", "username", cmd.Username)
		return nil, fmt.Errorf("用户已被锁定，请联系管理员")
	}

	// 3. 验证密码
	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(cmd.Password)); err != nil {
		opLog.Complete(false, "INVALID_PASSWORD", "密码错误")
		s.logger.Warn(ctx, "登录失败: 密码错误", "username", cmd.Username)
		return nil, fmt.Errorf("用户名或密码错误")
	}

	// 4. 创建会话
	sessionToken, err := s.generateSessionToken()
	if err != nil {
		opLog.Complete(false, "TOKEN_ERROR", err.Error())
		return nil, fmt.Errorf("生成会话令牌失败: %w", err)
	}

	expiresAt := time.Now().Add(s.sessionTimeout)
	session := &entity.UserSession{
		UserID:       user.ID,
		SessionToken: sessionToken,
		IPAddress:    cmd.IPAddress,
		UserAgent:    cmd.UserAgent,
		ExpiresAt:    expiresAt,
		IsActive:     true,
	}

	if err := s.sessionRepo.Save(ctx, session); err != nil {
		opLog.Complete(false, "SESSION_ERROR", err.Error())
		return nil, fmt.Errorf("创建会话失败: %w", err)
	}

	// 5. 更新最后登录时间
	if err := s.userRepo.UpdateLastLogin(ctx, user.ID); err != nil {
		s.logger.Warn(ctx, "更新最后登录时间失败", "error", err)
	}

	// 6. 记录成功
	opLog.UserID = &user.ID
	opLog.Complete(true, "", "")

	s.logger.Info(ctx, "用户登录成功", "username", cmd.Username, "user_id", user.ID)

	// 发布登录事件
	// s.eventPublisher.Publish(ctx, &UserLoggedInEvent{...})

	return &LoginResult{
		User:         user,
		SessionToken: sessionToken,
		ExpiresAt:    expiresAt,
	}, nil
}

// LogoutCommand 登出命令
type LogoutCommand struct {
	SessionToken string `json:"session_token" validate:"required"`
	Username     string `json:"username"`
	IPAddress    string `json:"ip_address"`
}

// Logout 用户登出
func (s *AuthenticationService) Logout(ctx context.Context, cmd *LogoutCommand) error {
	startTime := time.Now()

	opLog := &entity.OperationLog{
		Username:      cmd.Username,
		OperationType: entity.OperationTypeLogout,
		OperationName: "用户登出",
		APIEndpoint:   "/api/v1/auth/logout",
		HTTPMethod:    "POST",
		IPAddress:     cmd.IPAddress,
		StartedAt:     startTime,
	}
	defer func() {
		_ = s.operationLogRepo.Save(ctx, opLog)
	}()

	s.logger.Info(ctx, "用户登出", "session_token", cmd.SessionToken)

	// 查找会话
	session, err := s.sessionRepo.FindByToken(ctx, cmd.SessionToken)
	if err != nil {
		opLog.Complete(false, "DB_ERROR", err.Error())
		return fmt.Errorf("查询会话失败: %w", err)
	}

	if session == nil {
		opLog.Complete(false, "SESSION_NOT_FOUND", "会话不存在")
		return fmt.Errorf("会话不存在或已过期")
	}

	// 登出会话
	session.Logout()
	if err := s.sessionRepo.Update(ctx, session); err != nil {
		opLog.Complete(false, "UPDATE_ERROR", err.Error())
		return fmt.Errorf("更新会话失败: %w", err)
	}

	opLog.UserID = &session.UserID
	opLog.Complete(true, "", "")

	s.logger.Info(ctx, "用户登出成功", "user_id", session.UserID)

	return nil
}

// RefreshSessionCommand 刷新会话命令
// 说明:
// - Go 版后端沿用旧系统“刷新 AccessToken 等于续期登录态”的语义。
// - 前端会把老的 RefreshToken 直接提交给此命令；我们据此生成一条全新的会话记录。
// - 这样既能满足审计（老记录被标记退出）、又能沿用原系统的黑名单逻辑。
type RefreshSessionCommand struct {
	SessionToken string `json:"session_token" validate:"required"`
	IPAddress    string `json:"ip_address"`
	UserAgent    string `json:"user_agent"`
}

// RefreshSession 刷新用户会话并返回新的登录结果
// 业务语义:
// 1. 校验提交的刷新令牌仍然有效（未过期、未人为失效）。
// 2. 将旧会话标记为退出, 生成一条包含新 SessionToken 的记录 —— 对齐 Java 版的“会话轮换”行为。
// 3. 传回新的 SessionToken, 供 JWT 适配层作为 RefreshToken 回给前端。
// 4. IP / UserAgent 优先使用调用方传入的最新信息, 缺省则沿用旧值, 便于审计追踪。
func (s *AuthenticationService) RefreshSession(ctx context.Context, cmd *RefreshSessionCommand) (*LoginResult, error) {
	if cmd.SessionToken == "" {
		return nil, fmt.Errorf("刷新令牌不能为空")
	}

	session, err := s.sessionRepo.FindByToken(ctx, cmd.SessionToken)
	if err != nil {
		return nil, fmt.Errorf("查询会话失败: %w", err)
	}
	if session == nil {
		return nil, fmt.Errorf("刷新令牌无效")
	}

	if !session.IsValid() {
		return nil, fmt.Errorf("刷新令牌已过期")
	}

	user := session.User
	if user == nil {
		user, err = s.userRepo.FindByID(ctx, session.UserID)
		if err != nil {
			return nil, fmt.Errorf("查询用户失败: %w", err)
		}
		if user == nil {
			return nil, fmt.Errorf("用户不存在")
		}
	}

	newToken, err := s.generateSessionToken()
	if err != nil {
		return nil, fmt.Errorf("生成会话令牌失败: %w", err)
	}

	// 标记旧会话失效
	session.Logout()
	if err := s.sessionRepo.Update(ctx, session); err != nil {
		return nil, fmt.Errorf("更新旧会话失败: %w", err)
	}

	// 创建新的会话记录
	expiresAt := time.Now().Add(s.sessionTimeout)
	newSession := &entity.UserSession{
		UserID:       user.ID,
		SessionToken: newToken,
		IPAddress:    coalesce(cmd.IPAddress, session.IPAddress),
		UserAgent:    coalesce(cmd.UserAgent, session.UserAgent),
		ExpiresAt:    expiresAt,
		IsActive:     true,
	}

	if err := s.sessionRepo.Save(ctx, newSession); err != nil {
		return nil, fmt.Errorf("创建新会话失败: %w", err)
	}

	s.logger.Info(ctx, "刷新用户会话成功", "user_id", user.ID)

	return &LoginResult{
		User:         user,
		SessionToken: newToken,
		ExpiresAt:    expiresAt,
	}, nil
}

// coalesce 返回第一个非空字符串
// 说明: 刷新登录时, 调用方可能未显式传 IP/UserAgent, 这里保证审计字段不会被清空。
func coalesce(values ...string) string {
	for _, v := range values {
		if v != "" {
			return v
		}
	}
	return ""
}

// ValidateSessionCommand 验证会话命令
type ValidateSessionCommand struct {
	SessionToken string `json:"session_token" validate:"required"`
}

// ValidateSessionResult 验证会话结果
type ValidateSessionResult struct {
	Valid   bool                `json:"valid"`
	User    *entity.User        `json:"user,omitempty"`
	Session *entity.UserSession `json:"session,omitempty"`
}

// ValidateSession 验证会话
func (s *AuthenticationService) ValidateSession(ctx context.Context, cmd *ValidateSessionCommand) (*ValidateSessionResult, error) {
	// 查找会话
	session, err := s.sessionRepo.FindByToken(ctx, cmd.SessionToken)
	if err != nil {
		return nil, fmt.Errorf("查询会话失败: %w", err)
	}

	if session == nil {
		return &ValidateSessionResult{Valid: false}, nil
	}

	// 检查会话是否有效
	if !session.IsValid() {
		return &ValidateSessionResult{Valid: false}, nil
	}

	// 检查用户状态
	if session.User != nil && !session.User.IsActive() {
		return &ValidateSessionResult{Valid: false}, nil
	}

	return &ValidateSessionResult{
		Valid:   true,
		User:    session.User,
		Session: session,
	}, nil
}

// ChangePasswordCommand 修改密码命令
type ChangePasswordCommand struct {
	UserID      uint   `json:"user_id" validate:"required"`
	OldPassword string `json:"old_password" validate:"required"`
	NewPassword string `json:"new_password" validate:"required,min=6"`
}

// ChangePassword 修改密码
func (s *AuthenticationService) ChangePassword(ctx context.Context, cmd *ChangePasswordCommand) error {
	s.logger.Info(ctx, "用户修改密码", "user_id", cmd.UserID)

	// 查找用户
	user, err := s.userRepo.FindByID(ctx, cmd.UserID)
	if err != nil {
		return fmt.Errorf("查询用户失败: %w", err)
	}

	if user == nil {
		return fmt.Errorf("用户不存在")
	}

	// 验证旧密码
	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(cmd.OldPassword)); err != nil {
		s.logger.Warn(ctx, "修改密码失败: 旧密码错误", "user_id", cmd.UserID)
		return fmt.Errorf("旧密码错误")
	}

	// 加密新密码
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(cmd.NewPassword), bcrypt.DefaultCost)
	if err != nil {
		return fmt.Errorf("加密密码失败: %w", err)
	}

	// 更新密码
	user.Password = string(hashedPassword)
	if err := s.userRepo.Update(ctx, user); err != nil {
		return fmt.Errorf("更新密码失败: %w", err)
	}

	// 使所有会话失效
	if err := s.sessionRepo.InvalidateUserSessions(ctx, user.ID); err != nil {
		s.logger.Warn(ctx, "使会话失效失败", "error", err)
	}

	s.logger.Info(ctx, "密码修改成功", "user_id", cmd.UserID)

	return nil
}

// ResetPasswordCommand 重置密码命令
type ResetPasswordCommand struct {
	UserID      uint   `json:"user_id" validate:"required"`
	NewPassword string `json:"new_password" validate:"required,min=6"`
	AdminUser   string `json:"admin_user" validate:"required"`
}

// ResetPassword 重置密码（管理员操作）
func (s *AuthenticationService) ResetPassword(ctx context.Context, cmd *ResetPasswordCommand) error {
	s.logger.Info(ctx, "管理员重置密码", "user_id", cmd.UserID, "admin", cmd.AdminUser)

	// 查找用户
	user, err := s.userRepo.FindByID(ctx, cmd.UserID)
	if err != nil {
		return fmt.Errorf("查询用户失败: %w", err)
	}

	if user == nil {
		return fmt.Errorf("用户不存在")
	}

	// 加密新密码
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(cmd.NewPassword), bcrypt.DefaultCost)
	if err != nil {
		return fmt.Errorf("加密密码失败: %w", err)
	}

	// 更新密码
	user.Password = string(hashedPassword)
	user.UpdatedBy = cmd.AdminUser
	if err := s.userRepo.Update(ctx, user); err != nil {
		return fmt.Errorf("更新密码失败: %w", err)
	}

	// 使所有会话失效
	if err := s.sessionRepo.InvalidateUserSessions(ctx, user.ID); err != nil {
		s.logger.Warn(ctx, "使会话失效失败", "error", err)
	}

	s.logger.Info(ctx, "密码重置成功", "user_id", cmd.UserID, "admin", cmd.AdminUser)

	return nil
}

// CleanupExpiredSessions 清理过期会话
func (s *AuthenticationService) CleanupExpiredSessions(ctx context.Context) error {
	s.logger.Info(ctx, "清理过期会话")

	if err := s.sessionRepo.DeleteExpired(ctx); err != nil {
		return fmt.Errorf("清理过期会话失败: %w", err)
	}

	s.logger.Info(ctx, "过期会话清理完成")
	return nil
}

// generateSessionToken 生成会话令牌
func (s *AuthenticationService) generateSessionToken() (string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return base64.URLEncoding.EncodeToString(b), nil
}

// HashPassword 加密密码（工具方法）
func HashPassword(password string) (string, error) {
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return "", err
	}
	return string(hashedPassword), nil
}
