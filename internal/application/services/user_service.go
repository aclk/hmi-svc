package services

import (
	"context"
	"fmt"
	"time"

	"go-backend/internal/infrastructure/events"
	"go-backend/internal/infrastructure/logging"
	"go-backend/pkg/errors"
)

// UserApplicationService 用户应用服务
type UserApplicationService struct {
	logger             logging.Logger
	eventPublisher     events.EventPublisher
	transactionManager TransactionManager
}

// TransactionManager 事务管理器接口
type TransactionManager interface {
	WithTransaction(ctx context.Context, fn func(ctx context.Context) error) error
}

// NewUserApplicationService 创建用户应用服务
func NewUserApplicationService(
	logger logging.Logger,
	eventPublisher events.EventPublisher,
	transactionManager TransactionManager,
) *UserApplicationService {
	return &UserApplicationService{
		logger:             logger,
		eventPublisher:     eventPublisher,
		transactionManager: transactionManager,
	}
}

// AuthenticateUserCommand 用户认证命令
type AuthenticateUserCommand struct {
	Username string `json:"username" validate:"required"`
	Password string `json:"password" validate:"required"`
	ClientIP string `json:"client_ip"`
}

// AuthenticateUserResult 用户认证结果
type AuthenticateUserResult struct {
	UserID       string    `json:"user_id"`
	Username     string    `json:"username"`
	Role         string    `json:"role"`
	Token        string    `json:"token"`
	RefreshToken string    `json:"refresh_token"`
	ExpiresAt    time.Time `json:"expires_at"`
	Permissions  []string  `json:"permissions"`
}

// AuthenticateUser 认证用户
func (s *UserApplicationService) AuthenticateUser(ctx context.Context, cmd *AuthenticateUserCommand) (*AuthenticateUserResult, error) {
	s.logger.Info(ctx, "用户认证请求", "username", cmd.Username, "client_ip", cmd.ClientIP)

	// 示例认证逻辑（需要与实际领域层集成）
	if cmd.Username == "" || cmd.Password == "" {
		return nil, errors.New(errors.CodeInvalidParameter, "用户名和密码不能为空")
	}

	// 模拟认证成功
	result := &AuthenticateUserResult{
		UserID:       "user_123",
		Username:     cmd.Username,
		Role:         "operator",
		Token:        fmt.Sprintf("token_%d", time.Now().Unix()),
		RefreshToken: fmt.Sprintf("refresh_%d", time.Now().Unix()),
		ExpiresAt:    time.Now().Add(24 * time.Hour),
		Permissions:  []string{"machine.read", "machine.operate", "warehouse.read"},
	}

	s.logger.Info(ctx, "用户认证成功", "user_id", result.UserID, "username", result.Username)
	return result, nil
}

// LegacyCreateUserCommand 创建用户命令（旧版）
type LegacyCreateUserCommand struct {
	Username string `json:"username" validate:"required"`
	Password string `json:"password" validate:"required,min=6"`
	Email    string `json:"email" validate:"required,email"`
	Role     string `json:"role" validate:"required"`
	RealName string `json:"real_name"`
}

// CreateUserResult 创建用户结果
type CreateUserResult struct {
	UserID   string `json:"user_id"`
	Username string `json:"username"`
	Email    string `json:"email"`
	Role     string `json:"role"`
	RealName string `json:"real_name"`
	Status   string `json:"status"`
}

// CreateUser 创建用户
func (s *UserApplicationService) CreateUser(ctx context.Context, cmd *LegacyCreateUserCommand) (*CreateUserResult, error) {
	s.logger.Info(ctx, "创建用户", "username", cmd.Username, "role", cmd.Role)

	return s.withTransactionResult(ctx, func(ctx context.Context) (*CreateUserResult, error) {
		// 检查用户名是否已存在
		// 这里需要调用领域层的用户仓储

		// 创建用户实体
		userID := fmt.Sprintf("user_%d", time.Now().Unix())

		result := &CreateUserResult{
			UserID:   userID,
			Username: cmd.Username,
			Email:    cmd.Email,
			Role:     cmd.Role,
			RealName: cmd.RealName,
			Status:   "active",
		}

		s.logger.Info(ctx, "用户创建成功", "user_id", result.UserID, "username", result.Username)
		return result, nil
	})
}

// UpdateUserPasswordCommand 更新用户密码命令
type UpdateUserPasswordCommand struct {
	UserID      string `json:"user_id" validate:"required"`
	OldPassword string `json:"old_password" validate:"required"`
	NewPassword string `json:"new_password" validate:"required,min=6"`
}

// UpdateUserPassword 更新用户密码
func (s *UserApplicationService) UpdateUserPassword(ctx context.Context, cmd *UpdateUserPasswordCommand) error {
	s.logger.Info(ctx, "更新用户密码", "user_id", cmd.UserID)

	return s.withTransaction(ctx, func(ctx context.Context) error {
		// 验证旧密码
		// 更新新密码
		// 发布密码更新事件

		s.logger.Info(ctx, "用户密码更新成功", "user_id", cmd.UserID)
		return nil
	})
}

// GetUserQuery 获取用户查询
type GetUserQuery struct {
	UserID string `json:"user_id" validate:"required"`
}

// UserDTO 用户数据传输对象
type UserDTO struct {
	UserID      string    `json:"user_id"`
	Username    string    `json:"username"`
	Email       string    `json:"email"`
	Role        string    `json:"role"`
	RealName    string    `json:"real_name"`
	Status      string    `json:"status"`
	LastLoginAt *int64    `json:"last_login_at,omitempty"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// GetUser 获取用户信息
func (s *UserApplicationService) GetUser(ctx context.Context, query *GetUserQuery) (*UserDTO, error) {
	// 从仓储获取用户
	user := &UserDTO{
		UserID:    query.UserID,
		Username:  "admin",
		Email:     "admin@example.com",
		Role:      "admin",
		RealName:  "系统管理员",
		Status:    "active",
		CreatedAt: time.Now().Add(-30 * 24 * time.Hour),
		UpdatedAt: time.Now(),
	}

	return user, nil
}

// LegacyListUsersQuery 用户列表查询（旧版）
type LegacyListUsersQuery struct {
	Role     string `json:"role"`
	Status   string `json:"status"`
	Page     int    `json:"page" validate:"min=1"`
	PageSize int    `json:"page_size" validate:"min=1,max=1000"`
}

// PaginatedUserResult 分页用户结果
type PaginatedUserResult struct {
	Items      []*UserDTO `json:"items"`
	Total      int64      `json:"total"`
	Page       int        `json:"page"`
	PageSize   int        `json:"page_size"`
	TotalPages int        `json:"total_pages"`
	HasNext    bool       `json:"has_next"`
	HasPrev    bool       `json:"has_prev"`
}

// ListUsers 获取用户列表
func (s *UserApplicationService) ListUsers(ctx context.Context, query *LegacyListUsersQuery) (*PaginatedUserResult, error) {
	// 模拟用户列表
	users := []*UserDTO{
		{
			UserID:    "user_1",
			Username:  "admin",
			Email:     "admin@example.com",
			Role:      "admin",
			RealName:  "系统管理员",
			Status:    "active",
			CreatedAt: time.Now().Add(-30 * 24 * time.Hour),
			UpdatedAt: time.Now(),
		},
		{
			UserID:    "user_2",
			Username:  "operator",
			Email:     "operator@example.com",
			Role:      "operator",
			RealName:  "操作员",
			Status:    "active",
			CreatedAt: time.Now().Add(-15 * 24 * time.Hour),
			UpdatedAt: time.Now(),
		},
	}

	total := int64(len(users))
	totalPages := int(total / int64(query.PageSize))
	if total%int64(query.PageSize) > 0 {
		totalPages++
	}

	return &PaginatedUserResult{
		Items:      users,
		Total:      total,
		Page:       query.Page,
		PageSize:   query.PageSize,
		TotalPages: totalPages,
		HasNext:    query.Page < totalPages,
		HasPrev:    query.Page > 1,
	}, nil
}

// ValidateTokenQuery Token验证查询
type ValidateTokenQuery struct {
	Token string `json:"token" validate:"required"`
}

// TokenValidationResult Token验证结果
type TokenValidationResult struct {
	Valid       bool     `json:"valid"`
	UserID      string   `json:"user_id,omitempty"`
	Username    string   `json:"username,omitempty"`
	Role        string   `json:"role,omitempty"`
	Permissions []string `json:"permissions,omitempty"`
	ExpiresAt   *int64   `json:"expires_at,omitempty"`
}

// ValidateToken 验证Token
func (s *UserApplicationService) ValidateToken(ctx context.Context, query *ValidateTokenQuery) (*TokenValidationResult, error) {
	// JWT Token验证逻辑
	if query.Token == "" {
		return &TokenValidationResult{Valid: false}, nil
	}

	// 模拟验证成功
	expiresAt := time.Now().Add(24 * time.Hour).Unix()
	return &TokenValidationResult{
		Valid:       true,
		UserID:      "user_123",
		Username:    "admin",
		Role:        "admin",
		Permissions: []string{"machine.read", "machine.write", "user.read", "user.write"},
		ExpiresAt:   &expiresAt,
	}, nil
}

// RefreshTokenCommand 刷新Token命令
type RefreshTokenCommand struct {
	RefreshToken string `json:"refresh_token" validate:"required"`
}

// RefreshTokenResult 刷新Token结果
type RefreshTokenResult struct {
	Token        string    `json:"token"`
	RefreshToken string    `json:"refresh_token"`
	ExpiresAt    time.Time `json:"expires_at"`
}

// RefreshToken 刷新Token
func (s *UserApplicationService) RefreshToken(ctx context.Context, cmd *RefreshTokenCommand) (*RefreshTokenResult, error) {
	s.logger.Info(ctx, "刷新Token", "refresh_token", cmd.RefreshToken[:10]+"...")

	// 验证Refresh Token
	// 生成新的Token对

	result := &RefreshTokenResult{
		Token:        fmt.Sprintf("new_token_%d", time.Now().Unix()),
		RefreshToken: fmt.Sprintf("new_refresh_%d", time.Now().Unix()),
		ExpiresAt:    time.Now().Add(24 * time.Hour),
	}

	s.logger.Info(ctx, "Token刷新成功")
	return result, nil
}

// withTransaction 在事务中执行操作
func (s *UserApplicationService) withTransaction(ctx context.Context, fn func(ctx context.Context) error) error {
	return s.transactionManager.WithTransaction(ctx, fn)
}

// withTransactionResult 在事务中执行操作并返回结果
func (s *UserApplicationService) withTransactionResult(ctx context.Context, fn func(ctx context.Context) (*CreateUserResult, error)) (*CreateUserResult, error) {
	var result *CreateUserResult
	err := s.transactionManager.WithTransaction(ctx, func(txCtx context.Context) error {
		var txErr error
		result, txErr = fn(txCtx)
		return txErr
	})
	return result, err
}