package repository

import (
	"context"
	"go-backend/internal/domain/plc/entity"
)

// MachinePointRepository PLC点位配置存储接口
type MachinePointRepository interface {
	// FindByPlcAddress 根据PLC地址查找点位配置
	FindByPlcAddress(ctx context.Context, plcDataArea string, plcAddress string, addrOffset int) (*entity.MachinePoint, error)

	// FindByTagName 根据标签名查找点位配置
	FindByTagName(ctx context.Context, tagName string) (*entity.MachinePoint, error)

	// FindAll 查找所有点位配置
	FindAll(ctx context.Context) ([]*entity.MachinePoint, error)

	// FindByCategory 根据类别查找点位配置
	FindByCategory(ctx context.Context, category string) ([]*entity.MachinePoint, error)

	// FindEnabledPoints 查找所有启用的点位配置
	FindEnabledPoints(ctx context.Context) ([]*entity.MachinePoint, error)

	// GetRegisterDescription 获取寄存器描述信息
	GetRegisterDescription(ctx context.Context, plcDataArea string, address uint16) (string, error)
}