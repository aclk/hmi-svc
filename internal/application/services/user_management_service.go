package services

import (
	"context"
	"fmt"

	"go-backend/internal/domain/core/entity"
	"go-backend/internal/domain/core/repository"
	"go-backend/internal/infrastructure/events"
	"go-backend/internal/infrastructure/logging"
)

// UserManagementService 用户管理服务
type UserManagementService struct {
	logger           logging.Logger
	eventPublisher   events.EventPublisher
	userRepo         repository.UserRepository
	trayPermRepo     repository.UserTrayPermissionRepository
	operationLogRepo repository.OperationLogRepository
}

// NewUserManagementService 创建用户管理服务
func NewUserManagementService(
	logger logging.Logger,
	eventPublisher events.EventPublisher,
	userRepo repository.UserRepository,
	trayPermRepo repository.UserTrayPermissionRepository,
	operationLogRepo repository.OperationLogRepository,
) *UserManagementService {
	return &UserManagementService{
		logger:           logger,
		eventPublisher:   eventPublisher,
		userRepo:         userRepo,
		trayPermRepo:     trayPermRepo,
		operationLogRepo: operationLogRepo,
	}
}

// CreateUserCommand 创建用户命令
type CreateUserCommand struct {
	Username          string          `json:"username" validate:"required,min=3,max=64"`
	Password          string          `json:"password" validate:"required,min=6"`
	DisplayName       string          `json:"display_name"`
	Email             string          `json:"email" validate:"omitempty,email"`
	Phone             string          `json:"phone"`
	Role              entity.UserRole `json:"role" validate:"required"`
	Language          string          `json:"language"`
	AutoLogoutMinutes int             `json:"auto_logout_minutes"`
	CanExtractTray    bool            `json:"can_extract_tray"`
	ShowWarnings      bool            `json:"show_warnings"`
	CreatedBy         string          `json:"created_by"`
}

// CreateUser 创建用户
func (s *UserManagementService) CreateUser(ctx context.Context, cmd *CreateUserCommand) (*entity.User, error) {
	s.logger.Info(ctx, "创建用户", "username", cmd.Username, "role", cmd.Role)

	// 检查用户名是否已存在
	existing, err := s.userRepo.FindByUsername(ctx, cmd.Username)
	if err != nil {
		return nil, fmt.Errorf("查询用户失败: %w", err)
	}

	if existing != nil {
		return nil, fmt.Errorf("用户名已存在")
	}

	// 加密密码
	hashedPassword, err := HashPassword(cmd.Password)
	if err != nil {
		return nil, fmt.Errorf("加密密码失败: %w", err)
	}

	// 创建用户实体
	user := &entity.User{
		Username:          cmd.Username,
		Password:          hashedPassword,
		DisplayName:       cmd.DisplayName,
		Email:             cmd.Email,
		Phone:             cmd.Phone,
		Role:              cmd.Role,
		Status:            entity.UserStatusActive,
		Language:          cmd.Language,
		AutoLogoutMinutes: cmd.AutoLogoutMinutes,
		CanExtractTray:    cmd.CanExtractTray,
		ShowWarnings:      cmd.ShowWarnings,
		CreatedBy:         cmd.CreatedBy,
	}

	// 设置默认值
	if user.Language == "" {
		user.Language = "zh_CN"
	}
	if user.AutoLogoutMinutes == 0 {
		user.AutoLogoutMinutes = 30
	}

	// 保存用户
	if err := s.userRepo.Save(ctx, user); err != nil {
		return nil, fmt.Errorf("保存用户失败: %w", err)
	}

	s.logger.Info(ctx, "用户创建成功", "user_id", user.ID, "username", user.Username)

	return user, nil
}

// UpdateUserCommand 更新用户命令
type UpdateUserCommand struct {
	UserID            uint            `json:"user_id" validate:"required"`
	DisplayName       *string         `json:"display_name"`
	Email             *string         `json:"email" validate:"omitempty,email"`
	Phone             *string         `json:"phone"`
	Role              *entity.UserRole `json:"role"`
	Language          *string         `json:"language"`
	AutoLogoutMinutes *int            `json:"auto_logout_minutes"`
	CanExtractTray    *bool           `json:"can_extract_tray"`
	ShowWarnings      *bool           `json:"show_warnings"`
	UpdatedBy         string          `json:"updated_by"`
}

// UpdateUser 更新用户
func (s *UserManagementService) UpdateUser(ctx context.Context, cmd *UpdateUserCommand) (*entity.User, error) {
	s.logger.Info(ctx, "更新用户", "user_id", cmd.UserID)

	// 查找用户
	user, err := s.userRepo.FindByID(ctx, cmd.UserID)
	if err != nil {
		return nil, fmt.Errorf("查询用户失败: %w", err)
	}

	if user == nil {
		return nil, fmt.Errorf("用户不存在")
	}

	// 更新字段
	if cmd.DisplayName != nil {
		user.DisplayName = *cmd.DisplayName
	}
	if cmd.Email != nil {
		user.Email = *cmd.Email
	}
	if cmd.Phone != nil {
		user.Phone = *cmd.Phone
	}
	if cmd.Role != nil {
		user.Role = *cmd.Role
	}
	if cmd.Language != nil {
		user.Language = *cmd.Language
	}
	if cmd.AutoLogoutMinutes != nil {
		user.AutoLogoutMinutes = *cmd.AutoLogoutMinutes
	}
	if cmd.CanExtractTray != nil {
		user.CanExtractTray = *cmd.CanExtractTray
	}
	if cmd.ShowWarnings != nil {
		user.ShowWarnings = *cmd.ShowWarnings
	}

	user.UpdatedBy = cmd.UpdatedBy

	// 保存更新
	if err := s.userRepo.Update(ctx, user); err != nil {
		return nil, fmt.Errorf("更新用户失败: %w", err)
	}

	s.logger.Info(ctx, "用户更新成功", "user_id", user.ID)

	return user, nil
}

// DeleteUser 删除用户
func (s *UserManagementService) DeleteUser(ctx context.Context, userID uint, deletedBy string) error {
	s.logger.Info(ctx, "删除用户", "user_id", userID, "deleted_by", deletedBy)

	// 检查用户是否存在
	user, err := s.userRepo.FindByID(ctx, userID)
	if err != nil {
		return fmt.Errorf("查询用户失败: %w", err)
	}

	if user == nil {
		return fmt.Errorf("用户不存在")
	}

	// 删除用户
	if err := s.userRepo.Delete(ctx, userID); err != nil {
		return fmt.Errorf("删除用户失败: %w", err)
	}

	// 删除用户托盘权限
	if err := s.trayPermRepo.DeleteByUserID(ctx, userID); err != nil {
		s.logger.Warn(ctx, "删除用户托盘权限失败", "error", err)
	}

	s.logger.Info(ctx, "用户删除成功", "user_id", userID)

	return nil
}

// GetUser 获取用户详情
func (s *UserManagementService) GetUser(ctx context.Context, userID uint) (*entity.User, error) {
	user, err := s.userRepo.FindByID(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("查询用户失败: %w", err)
	}

	if user == nil {
		return nil, fmt.Errorf("用户不存在")
	}

	return user, nil
}

// ListUsersQuery 用户列表查询
type ListUsersQuery struct {
	Role     *entity.UserRole `json:"role"`
	Page     int              `json:"page" validate:"min=1"`
	PageSize int              `json:"page_size" validate:"min=1,max=100"`
}

// ListUsersResult 用户列表结果
type ListUsersResult struct {
	Users      []*entity.User `json:"users"`
	Total      int64          `json:"total"`
	Page       int            `json:"page"`
	PageSize   int            `json:"page_size"`
	TotalPages int            `json:"total_pages"`
}

// ListUsers 查询用户列表
func (s *UserManagementService) ListUsers(ctx context.Context, query *ListUsersQuery) (*ListUsersResult, error) {
	var users []*entity.User
	var total int64
	var err error

	offset := (query.Page - 1) * query.PageSize

	if query.Role != nil {
		// 按角色过滤
		users, err = s.userRepo.ListByRole(ctx, *query.Role)
		if err != nil {
			return nil, fmt.Errorf("查询用户列表失败: %w", err)
		}
		total = int64(len(users))

		// 手动分页
		start := offset
		end := offset + query.PageSize
		if start > len(users) {
			users = []*entity.User{}
		} else {
			if end > len(users) {
				end = len(users)
			}
			users = users[start:end]
		}
	} else {
		// 查询所有
		users, total, err = s.userRepo.List(ctx, offset, query.PageSize)
		if err != nil {
			return nil, fmt.Errorf("查询用户列表失败: %w", err)
		}
	}

	totalPages := int(total) / query.PageSize
	if int(total)%query.PageSize > 0 {
		totalPages++
	}

	return &ListUsersResult{
		Users:      users,
		Total:      total,
		Page:       query.Page,
		PageSize:   query.PageSize,
		TotalPages: totalPages,
	}, nil
}

// LockUser 锁定用户
func (s *UserManagementService) LockUser(ctx context.Context, userID uint, lockedBy string) error {
	s.logger.Info(ctx, "锁定用户", "user_id", userID, "locked_by", lockedBy)

	if err := s.userRepo.Lock(ctx, userID); err != nil {
		return fmt.Errorf("锁定用户失败: %w", err)
	}

	s.logger.Info(ctx, "用户锁定成功", "user_id", userID)

	return nil
}

// UnlockUser 解锁用户
func (s *UserManagementService) UnlockUser(ctx context.Context, userID uint, unlockedBy string) error {
	s.logger.Info(ctx, "解锁用户", "user_id", userID, "unlocked_by", unlockedBy)

	if err := s.userRepo.Unlock(ctx, userID); err != nil {
		return fmt.Errorf("解锁用户失败: %w", err)
	}

	s.logger.Info(ctx, "用户解锁成功", "user_id", userID)

	return nil
}

// GrantTrayPermissionCommand 授予托盘权限命令
type GrantTrayPermissionCommand struct {
	UserID    uint   `json:"user_id" validate:"required"`
	TrayCode  string `json:"tray_code" validate:"required"`
	CanRead   bool   `json:"can_read"`
	CanWrite  bool   `json:"can_write"`
	GrantedBy string `json:"granted_by"`
}

// GrantTrayPermission 授予托盘权限
func (s *UserManagementService) GrantTrayPermission(ctx context.Context, cmd *GrantTrayPermissionCommand) error {
	s.logger.Info(ctx, "授予托盘权限", "user_id", cmd.UserID, "tray_code", cmd.TrayCode)

	// 检查权限是否已存在
	existing, err := s.trayPermRepo.FindByUserAndTray(ctx, cmd.UserID, cmd.TrayCode)
	if err != nil {
		return fmt.Errorf("查询托盘权限失败: %w", err)
	}

	if existing != nil {
		return fmt.Errorf("托盘权限已存在")
	}

	// 创建权限
	perm := &entity.UserTrayPermission{
		UserID:    cmd.UserID,
		TrayCode:  cmd.TrayCode,
		CanRead:   cmd.CanRead,
		CanWrite:  cmd.CanWrite,
		CreatedBy: cmd.GrantedBy,
	}

	if err := s.trayPermRepo.Save(ctx, perm); err != nil {
		return fmt.Errorf("保存托盘权限失败: %w", err)
	}

	s.logger.Info(ctx, "托盘权限授予成功", "user_id", cmd.UserID, "tray_code", cmd.TrayCode)

	return nil
}

// RevokeTrayPermission 撤销托盘权限
func (s *UserManagementService) RevokeTrayPermission(ctx context.Context, userID uint, trayCode string, revokedBy string) error {
	s.logger.Info(ctx, "撤销托盘权限", "user_id", userID, "tray_code", trayCode)

	// 查找权限
	perm, err := s.trayPermRepo.FindByUserAndTray(ctx, userID, trayCode)
	if err != nil {
		return fmt.Errorf("查询托盘权限失败: %w", err)
	}

	if perm == nil {
		return fmt.Errorf("托盘权限不存在")
	}

	// 删除权限
	if err := s.trayPermRepo.Delete(ctx, perm.ID); err != nil {
		return fmt.Errorf("删除托盘权限失败: %w", err)
	}

	s.logger.Info(ctx, "托盘权限撤销成功", "user_id", userID, "tray_code", trayCode)

	return nil
}

// GetUserTrayPermissions 获取用户托盘权限列表
func (s *UserManagementService) GetUserTrayPermissions(ctx context.Context, userID uint) ([]*entity.UserTrayPermission, error) {
	perms, err := s.trayPermRepo.FindByUserID(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("查询用户托盘权限失败: %w", err)
	}

	return perms, nil
}
