package gorm

import (
	"context"
	"fmt"

	"gorm.io/gorm"

	"go-backend/internal/domain/core/entity"
	"go-backend/internal/domain/core/repository"
)

// UserTrayPermissionRepositoryImpl GORM实现的用户托盘权限仓储
type UserTrayPermissionRepositoryImpl struct {
	db *gorm.DB
}

// NewUserTrayPermissionRepository 创建用户托盘权限仓储实现
func NewUserTrayPermissionRepository(db *gorm.DB) repository.UserTrayPermissionRepository {
	return &UserTrayPermissionRepositoryImpl{db: db}
}

// FindByUserID 根据用户ID查找权限
func (r *UserTrayPermissionRepositoryImpl) FindByUserID(ctx context.Context, userID uint) ([]*entity.UserTrayPermission, error) {
	var permissions []*entity.UserTrayPermission
	err := r.db.WithContext(ctx).
		Where("user_id = ?", userID).
		Find(&permissions).Error
	if err != nil {
		return nil, fmt.Errorf("查询用户托盘权限失败: %w", err)
	}
	return permissions, nil
}

// FindByTrayCode 根据托盘编码查找权限
func (r *UserTrayPermissionRepositoryImpl) FindByTrayCode(ctx context.Context, trayCode string) ([]*entity.UserTrayPermission, error) {
	var permissions []*entity.UserTrayPermission
	err := r.db.WithContext(ctx).
		Preload("User").
		Where("tray_code = ?", trayCode).
		Find(&permissions).Error
	if err != nil {
		return nil, fmt.Errorf("查询托盘权限失败: %w", err)
	}
	return permissions, nil
}

// FindByUserAndTray 根据用户和托盘查找权限
func (r *UserTrayPermissionRepositoryImpl) FindByUserAndTray(ctx context.Context, userID uint, trayCode string) (*entity.UserTrayPermission, error) {
	var permission entity.UserTrayPermission
	err := r.db.WithContext(ctx).
		Where("user_id = ? AND tray_code = ?", userID, trayCode).
		First(&permission).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, nil
		}
		return nil, fmt.Errorf("查询托盘权限失败: %w", err)
	}
	return &permission, nil
}

// Save 保存权限
func (r *UserTrayPermissionRepositoryImpl) Save(ctx context.Context, permission *entity.UserTrayPermission) error {
	err := r.db.WithContext(ctx).Create(permission).Error
	if err != nil {
		return fmt.Errorf("保存托盘权限失败: %w", err)
	}
	return nil
}

// Update 更新权限
func (r *UserTrayPermissionRepositoryImpl) Update(ctx context.Context, permission *entity.UserTrayPermission) error {
	err := r.db.WithContext(ctx).Save(permission).Error
	if err != nil {
		return fmt.Errorf("更新托盘权限失败: %w", err)
	}
	return nil
}

// Delete 删除权限
func (r *UserTrayPermissionRepositoryImpl) Delete(ctx context.Context, id uint) error {
	err := r.db.WithContext(ctx).Delete(&entity.UserTrayPermission{}, id).Error
	if err != nil {
		return fmt.Errorf("删除托盘权限失败: %w", err)
	}
	return nil
}

// DeleteByUserID 删除用户的所有权限
func (r *UserTrayPermissionRepositoryImpl) DeleteByUserID(ctx context.Context, userID uint) error {
	err := r.db.WithContext(ctx).
		Where("user_id = ?", userID).
		Delete(&entity.UserTrayPermission{}).Error
	if err != nil {
		return fmt.Errorf("删除用户托盘权限失败: %w", err)
	}
	return nil
}

// DeleteByTrayCode 删除托盘的所有权限
func (r *UserTrayPermissionRepositoryImpl) DeleteByTrayCode(ctx context.Context, trayCode string) error {
	err := r.db.WithContext(ctx).
		Where("tray_code = ?", trayCode).
		Delete(&entity.UserTrayPermission{}).Error
	if err != nil {
		return fmt.Errorf("删除托盘权限失败: %w", err)
	}
	return nil
}
