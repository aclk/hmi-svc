package repository

import (
	"context"

	"go-backend/internal/domain/core/entity"
)

// UserRepository 用户仓储接口
type UserRepository interface {
	// FindByID 根据ID查找用户
	FindByID(ctx context.Context, id uint) (*entity.User, error)

	// FindByUsername 根据用户名查找用户
	FindByUsername(ctx context.Context, username string) (*entity.User, error)

	// List 分页查询用户列表
	List(ctx context.Context, offset, limit int) ([]*entity.User, int64, error)

	// ListByRole 根据角色查询用户列表
	ListByRole(ctx context.Context, role entity.UserRole) ([]*entity.User, error)

	// Save 保存用户
	Save(ctx context.Context, user *entity.User) error

	// Update 更新用户
	Update(ctx context.Context, user *entity.User) error

	// Delete 删除用户
	Delete(ctx context.Context, id uint) error

	// UpdateLastLogin 更新最后登录时间
	UpdateLastLogin(ctx context.Context, id uint) error

	// Lock 锁定用户
	Lock(ctx context.Context, id uint) error

	// Unlock 解锁用户
	Unlock(ctx context.Context, id uint) error
}

// UserSessionRepository 用户会话仓储接口
type UserSessionRepository interface {
	// FindByToken 根据token查找会话
	FindByToken(ctx context.Context, token string) (*entity.UserSession, error)

	// FindActiveByUserID 查找用户的活跃会话
	FindActiveByUserID(ctx context.Context, userID uint) ([]*entity.UserSession, error)

	// Save 保存会话
	Save(ctx context.Context, session *entity.UserSession) error

	// Update 更新会话
	Update(ctx context.Context, session *entity.UserSession) error

	// DeleteExpired 删除过期会话
	DeleteExpired(ctx context.Context) error

	// InvalidateUserSessions 使用户所有会话失效
	InvalidateUserSessions(ctx context.Context, userID uint) error
}

// UserTrayPermissionRepository 用户托盘权限仓储接口
type UserTrayPermissionRepository interface {
	// FindByUserID 查找用户的所有托盘权限
	FindByUserID(ctx context.Context, userID uint) ([]*entity.UserTrayPermission, error)

	// FindByUserAndTray 查找用户对特定托盘的权限
	FindByUserAndTray(ctx context.Context, userID uint, trayCode string) (*entity.UserTrayPermission, error)

	// Save 保存权限
	Save(ctx context.Context, permission *entity.UserTrayPermission) error

	// Delete 删除权限
	Delete(ctx context.Context, id uint) error

	// DeleteByUserID 删除用户所有托盘权限
	DeleteByUserID(ctx context.Context, userID uint) error
}
