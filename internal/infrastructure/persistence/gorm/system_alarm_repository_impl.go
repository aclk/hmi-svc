package gorm

import (
	"context"
	"fmt"

	"gorm.io/gorm"

	"go-backend/internal/domain/core/entity"
	"go-backend/internal/domain/plc/repository"
)

// SystemAlarmRepositoryImpl GORM实现的系统告警仓储
type SystemAlarmRepositoryImpl struct {
	db *gorm.DB
}

// NewSystemAlarmRepository 创建系统告警仓储实现
func NewSystemAlarmRepository(db *gorm.DB) repository.SystemAlarmRepository {
	return &SystemAlarmRepositoryImpl{db: db}
}

// FindByID 根据ID查找告警
func (r *SystemAlarmRepositoryImpl) FindByID(ctx context.Context, id uint) (*entity.SystemAlarm, error) {
	var alarm entity.SystemAlarm
	err := r.db.WithContext(ctx).First(&alarm, id).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, nil
		}
		return nil, fmt.Errorf("查询告警失败: %w", err)
	}
	return &alarm, nil
}

// FindByCode 根据告警代码查找
func (r *SystemAlarmRepositoryImpl) FindByCode(ctx context.Context, alarmCode string) ([]*entity.SystemAlarm, error) {
	var alarms []*entity.SystemAlarm
	err := r.db.WithContext(ctx).
		Where("alarm_code = ?", alarmCode).
		Order("created_at DESC").
		Find(&alarms).Error
	if err != nil {
		return nil, fmt.Errorf("查询告警失败: %w", err)
	}
	return alarms, nil
}

// FindByStatus 根据状态查找告警
func (r *SystemAlarmRepositoryImpl) FindByStatus(ctx context.Context, status entity.AlarmStatus) ([]*entity.SystemAlarm, error) {
	var alarms []*entity.SystemAlarm
	err := r.db.WithContext(ctx).
		Where("status = ?", status).
		Order("created_at DESC").
		Find(&alarms).Error
	if err != nil {
		return nil, fmt.Errorf("查询告警失败: %w", err)
	}
	return alarms, nil
}

// FindByLevel 根据告警级别查找
func (r *SystemAlarmRepositoryImpl) FindByLevel(ctx context.Context, level entity.AlarmLevel) ([]*entity.SystemAlarm, error) {
	var alarms []*entity.SystemAlarm
	err := r.db.WithContext(ctx).
		Where("alarm_level = ?", level).
		Order("created_at DESC").
		Find(&alarms).Error
	if err != nil {
		return nil, fmt.Errorf("查询告警失败: %w", err)
	}
	return alarms, nil
}

// FindUnacknowledged 查找未确认的告警
func (r *SystemAlarmRepositoryImpl) FindUnacknowledged(ctx context.Context) ([]*entity.SystemAlarm, error) {
	var alarms []*entity.SystemAlarm
	err := r.db.WithContext(ctx).
		Where("status = ?", entity.AlarmStatusActive).
		Order("created_at DESC").
		Find(&alarms).Error
	if err != nil {
		return nil, fmt.Errorf("查询未确认告警失败: %w", err)
	}
	return alarms, nil
}

// List 获取所有告警
func (r *SystemAlarmRepositoryImpl) List(ctx context.Context) ([]*entity.SystemAlarm, error) {
	var alarms []*entity.SystemAlarm
	err := r.db.WithContext(ctx).
		Order("created_at DESC").
		Find(&alarms).Error
	if err != nil {
		return nil, fmt.Errorf("查询告警列表失败: %w", err)
	}
	return alarms, nil
}

// Save 保存告警
func (r *SystemAlarmRepositoryImpl) Save(ctx context.Context, alarm *entity.SystemAlarm) error {
	err := r.db.WithContext(ctx).Create(alarm).Error
	if err != nil {
		return fmt.Errorf("保存告警失败: %w", err)
	}
	return nil
}

// Update 更新告警
func (r *SystemAlarmRepositoryImpl) Update(ctx context.Context, alarm *entity.SystemAlarm) error {
	err := r.db.WithContext(ctx).Save(alarm).Error
	if err != nil {
		return fmt.Errorf("更新告警失败: %w", err)
	}
	return nil
}

// Delete 删除告警
func (r *SystemAlarmRepositoryImpl) Delete(ctx context.Context, id uint) error {
	err := r.db.WithContext(ctx).Delete(&entity.SystemAlarm{}, id).Error
	if err != nil {
		return fmt.Errorf("删除告警失败: %w", err)
	}
	return nil
}
