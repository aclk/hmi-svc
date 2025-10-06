package repository

import (
	"context"

	"go-backend/internal/domain/warehouse/entity"
)

// TrayRepository 托盘仓储接口
type TrayRepository interface {
	// FindByID 根据ID查找托盘
	FindByID(ctx context.Context, id uint) (*entity.Tray, error)

	// FindByCode 根据托盘编码查找
	FindByCode(ctx context.Context, trayCode string) (*entity.Tray, error)

	// FindByGridCode 根据库位编码查找托盘
	FindByGridCode(ctx context.Context, gridCode string) (*entity.Tray, error)

	// FindByStatus 根据状态查找托盘列表
	FindByStatus(ctx context.Context, status string) ([]*entity.Tray, error)

	// FindByZone 根据区域查找托盘列表
	FindByZone(ctx context.Context, zone string) ([]*entity.Tray, error)

	// FindIdle 查找空闲托盘
	FindIdle(ctx context.Context) ([]*entity.Tray, error)

	// List 分页查询托盘列表
	List(ctx context.Context, offset, limit int) ([]*entity.Tray, int64, error)

	// Save 保存托盘
	Save(ctx context.Context, tray *entity.Tray) error

	// Update 更新托盘
	Update(ctx context.Context, tray *entity.Tray) error

	// Delete 删除托盘
	Delete(ctx context.Context, id uint) error

	// UpdateStatus 更新托盘状态
	UpdateStatus(ctx context.Context, trayCode string, status string) error

	// UpdateLocation 更新托盘位置
	UpdateLocation(ctx context.Context, trayCode string, gridCode string, targetLocation string) error
}
