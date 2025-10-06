package gorm

import (
	"context"
	"fmt"
	"time"

	"gorm.io/gorm"

	"go-backend/internal/domain/core/entity"
	"go-backend/internal/domain/core/repository"
)

// UserSessionRepositoryImpl GORM实现的用户会话仓储
type UserSessionRepositoryImpl struct {
	db *gorm.DB
}

// NewUserSessionRepository 创建用户会话仓储实现
func NewUserSessionRepository(db *gorm.DB) repository.UserSessionRepository {
	return &UserSessionRepositoryImpl{db: db}
}

// FindByToken 根据会话令牌查找
func (r *UserSessionRepositoryImpl) FindByToken(ctx context.Context, token string) (*entity.UserSession, error) {
	var session entity.UserSession
	err := r.db.WithContext(ctx).
		Preload("User").
		Where("session_token = ?", token).
		First(&session).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, nil
		}
		return nil, fmt.Errorf("查询会话失败: %w", err)
	}
	return &session, nil
}

// FindByUserID 根据用户ID查找所有会话
func (r *UserSessionRepositoryImpl) FindByUserID(ctx context.Context, userID uint) ([]*entity.UserSession, error) {
	var sessions []*entity.UserSession
	err := r.db.WithContext(ctx).
		Where("user_id = ?", userID).
		Order("created_at DESC").
		Find(&sessions).Error
	if err != nil {
		return nil, fmt.Errorf("查询用户会话失败: %w", err)
	}
	return sessions, nil
}

// FindActiveByUserID 根据用户ID查找活跃会话
func (r *UserSessionRepositoryImpl) FindActiveByUserID(ctx context.Context, userID uint) ([]*entity.UserSession, error) {
	var sessions []*entity.UserSession
	err := r.db.WithContext(ctx).
		Where("user_id = ?", userID).
		Where("is_active = ?", true).
		Where("expires_at > ?", time.Now()).
		Order("created_at DESC").
		Find(&sessions).Error
	if err != nil {
		return nil, fmt.Errorf("查询活跃会话失败: %w", err)
	}
	return sessions, nil
}

// Save 保存会话
func (r *UserSessionRepositoryImpl) Save(ctx context.Context, session *entity.UserSession) error {
	err := r.db.WithContext(ctx).Create(session).Error
	if err != nil {
		return fmt.Errorf("保存会话失败: %w", err)
	}
	return nil
}

// Update 更新会话
func (r *UserSessionRepositoryImpl) Update(ctx context.Context, session *entity.UserSession) error {
	err := r.db.WithContext(ctx).Save(session).Error
	if err != nil {
		return fmt.Errorf("更新会话失败: %w", err)
	}
	return nil
}

// Delete 删除会话
func (r *UserSessionRepositoryImpl) Delete(ctx context.Context, id uint) error {
	err := r.db.WithContext(ctx).Delete(&entity.UserSession{}, id).Error
	if err != nil {
		return fmt.Errorf("删除会话失败: %w", err)
	}
	return nil
}

// DeleteExpired 删除过期会话
func (r *UserSessionRepositoryImpl) DeleteExpired(ctx context.Context) error {
	err := r.db.WithContext(ctx).
		Where("expires_at < ?", time.Now()).
		Delete(&entity.UserSession{}).Error
	if err != nil {
		return fmt.Errorf("删除过期会话失败: %w", err)
	}
	return nil
}

// InvalidateUserSessions 使用户的所有会话失效
func (r *UserSessionRepositoryImpl) InvalidateUserSessions(ctx context.Context, userID uint) error {
	err := r.db.WithContext(ctx).
		Model(&entity.UserSession{}).
		Where("user_id = ?", userID).
		Where("is_active = ?", true).
		Update("is_active", false).Error
	if err != nil {
		return fmt.Errorf("使会话失效失败: %w", err)
	}
	return nil
}
