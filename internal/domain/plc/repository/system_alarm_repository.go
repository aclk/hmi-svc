package repository

import (
	"context"

	"go-backend/internal/domain/core/entity"
)

// SystemAlarmRepository 系统告警仓储接口
type SystemAlarmRepository interface {
	// FindByID 根据ID查找告警
	FindByID(ctx context.Context, id uint) (*entity.SystemAlarm, error)

	// FindByCode 根据告警代码查找
	FindByCode(ctx context.Context, alarmCode string) ([]*entity.SystemAlarm, error)

	// FindByStatus 根据状态查找告警
	FindByStatus(ctx context.Context, status entity.AlarmStatus) ([]*entity.SystemAlarm, error)

	// FindByLevel 根据告警级别查找
	FindByLevel(ctx context.Context, level entity.AlarmLevel) ([]*entity.SystemAlarm, error)

	// FindUnacknowledged 查找未确认的告警
	FindUnacknowledged(ctx context.Context) ([]*entity.SystemAlarm, error)

	// List 获取所有告警
	List(ctx context.Context) ([]*entity.SystemAlarm, error)

	// Save 保存告警
	Save(ctx context.Context, alarm *entity.SystemAlarm) error

	// Update 更新告警
	Update(ctx context.Context, alarm *entity.SystemAlarm) error

	// Delete 删除告警
	Delete(ctx context.Context, id uint) error
}
