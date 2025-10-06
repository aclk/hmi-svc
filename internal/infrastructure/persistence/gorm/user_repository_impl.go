package gorm

import (
	"context"
	"fmt"
	"time"

	"gorm.io/gorm"

	"go-backend/internal/domain/core/entity"
	"go-backend/internal/domain/core/repository"
)

// UserRepositoryImpl GORM实现的用户仓储
type UserRepositoryImpl struct {
	db *gorm.DB
}

// NewUserRepository 创建用户仓储实现
func NewUserRepository(db *gorm.DB) repository.UserRepository {
	return &UserRepositoryImpl{db: db}
}

// FindByID 根据ID查找用户
func (r *UserRepositoryImpl) FindByID(ctx context.Context, id uint) (*entity.User, error) {
	var user entity.User
	err := r.db.WithContext(ctx).Where("id = ?", id).First(&user).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, nil
		}
		return nil, fmt.Errorf("查询用户失败: %w", err)
	}
	return &user, nil
}

// FindByUsername 根据用户名查找用户
func (r *UserRepositoryImpl) FindByUsername(ctx context.Context, username string) (*entity.User, error) {
	var user entity.User
	err := r.db.WithContext(ctx).Where("username = ?", username).First(&user).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, nil
		}
		return nil, fmt.Errorf("查询用户失败: %w", err)
	}
	return &user, nil
}

// List 分页查询用户列表
func (r *UserRepositoryImpl) List(ctx context.Context, offset, limit int) ([]*entity.User, int64, error) {
	var users []*entity.User
	var total int64

	err := r.db.WithContext(ctx).Model(&entity.User{}).Count(&total).Error
	if err != nil {
		return nil, 0, fmt.Errorf("统计用户总数失败: %w", err)
	}

	err = r.db.WithContext(ctx).
		Order("created_at DESC").
		Offset(offset).
		Limit(limit).
		Find(&users).Error
	if err != nil {
		return nil, 0, fmt.Errorf("查询用户列表失败: %w", err)
	}

	return users, total, nil
}

// ListByRole 根据角色查询用户列表
func (r *UserRepositoryImpl) ListByRole(ctx context.Context, role entity.UserRole) ([]*entity.User, error) {
	var users []*entity.User
	err := r.db.WithContext(ctx).
		Where("role = ?", role).
		Order("created_at DESC").
		Find(&users).Error
	if err != nil {
		return nil, fmt.Errorf("查询角色用户列表失败: %w", err)
	}
	return users, nil
}

// Save 保存用户
func (r *UserRepositoryImpl) Save(ctx context.Context, user *entity.User) error {
	err := r.db.WithContext(ctx).Create(user).Error
	if err != nil {
		return fmt.Errorf("保存用户失败: %w", err)
	}
	return nil
}

// Update 更新用户
func (r *UserRepositoryImpl) Update(ctx context.Context, user *entity.User) error {
	err := r.db.WithContext(ctx).Save(user).Error
	if err != nil {
		return fmt.Errorf("更新用户失败: %w", err)
	}
	return nil
}

// Delete 删除用户
func (r *UserRepositoryImpl) Delete(ctx context.Context, id uint) error {
	err := r.db.WithContext(ctx).Delete(&entity.User{}, id).Error
	if err != nil {
		return fmt.Errorf("删除用户失败: %w", err)
	}
	return nil
}

// UpdateLastLogin 更新最后登录时间
func (r *UserRepositoryImpl) UpdateLastLogin(ctx context.Context, id uint) error {
	now := time.Now()
	err := r.db.WithContext(ctx).Model(&entity.User{}).
		Where("id = ?", id).
		Update("last_login_at", now).Error
	if err != nil {
		return fmt.Errorf("更新最后登录时间失败: %w", err)
	}
	return nil
}

// Lock 锁定用户
func (r *UserRepositoryImpl) Lock(ctx context.Context, id uint) error {
	err := r.db.WithContext(ctx).Model(&entity.User{}).
		Where("id = ?", id).
		Update("status", entity.UserStatusLocked).Error
	if err != nil {
		return fmt.Errorf("锁定用户失败: %w", err)
	}
	return nil
}

// Unlock 解锁用户
func (r *UserRepositoryImpl) Unlock(ctx context.Context, id uint) error {
	err := r.db.WithContext(ctx).Model(&entity.User{}).
		Where("id = ?", id).
		Update("status", entity.UserStatusActive).Error
	if err != nil {
		return fmt.Errorf("解锁用户失败: %w", err)
	}
	return nil
}
