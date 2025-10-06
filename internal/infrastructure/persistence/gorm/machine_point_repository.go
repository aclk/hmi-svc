package gorm

import (
	"context"
	"fmt"
	"strconv"

	"gorm.io/gorm"

	"go-backend/internal/domain/plc/entity"
	"go-backend/internal/domain/plc/repository"
)

// MachinePointRepositoryImpl GORM实现的PLC点位配置存储
type MachinePointRepositoryImpl struct {
	db *gorm.DB
}

// NewMachinePointRepository 创建PLC点位配置存储实现
func NewMachinePointRepository(db *gorm.DB) repository.MachinePointRepository {
	return &MachinePointRepositoryImpl{
		db: db,
	}
}

// FindByPlcAddress 根据PLC地址查找点位配置
func (r *MachinePointRepositoryImpl) FindByPlcAddress(ctx context.Context, plcDataArea string, plcAddress string, addrOffset int) (*entity.MachinePoint, error) {
	var machinePoint entity.MachinePoint

	err := r.db.WithContext(ctx).Where(
		"plc_data_area = ? AND plc_address = ? AND addr_offset = ? AND disable_flag = 0",
		plcDataArea, plcAddress, addrOffset,
	).First(&machinePoint).Error

	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, nil
		}
		return nil, fmt.Errorf("查询PLC点位配置失败: %w", err)
	}

	return &machinePoint, nil
}

// FindByTagName 根据标签名查找点位配置
func (r *MachinePointRepositoryImpl) FindByTagName(ctx context.Context, tagName string) (*entity.MachinePoint, error) {
	var machinePoint entity.MachinePoint

	err := r.db.WithContext(ctx).Where(
		"tag_name = ? AND disable_flag = 0",
		tagName,
	).First(&machinePoint).Error

	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, nil
		}
		return nil, fmt.Errorf("根据标签名查询PLC点位配置失败: %w", err)
	}

	return &machinePoint, nil
}

// FindAll 查找所有点位配置
func (r *MachinePointRepositoryImpl) FindAll(ctx context.Context) ([]*entity.MachinePoint, error) {
	var machinePoints []*entity.MachinePoint

	err := r.db.WithContext(ctx).Order("plc_address, addr_offset").Find(&machinePoints).Error
	if err != nil {
		return nil, fmt.Errorf("查询所有PLC点位配置失败: %w", err)
	}

	return machinePoints, nil
}

// FindByCategory 根据类别查找点位配置
func (r *MachinePointRepositoryImpl) FindByCategory(ctx context.Context, category string) ([]*entity.MachinePoint, error) {
	var machinePoints []*entity.MachinePoint

	// 根据tag_name前缀分类
	var whereClause string
	switch category {
	case "system":
		whereClause = "tag_name LIKE 'HMI_b%' OR tag_name LIKE 'machineState_%'"
	case "control":
		whereClause = "tag_name LIKE 'HMI_rMove%' OR tag_name LIKE 'operatorCtrl_%'"
	case "status":
		whereClause = "tag_name LIKE 'HMI_rActPos%' OR tag_name LIKE 'HMI_rActVelo%'"
	case "tray":
		whereClause = "tag_name LIKE 'tray%' OR tag_name LIKE 'storageConfig_%'"
	case "error":
		whereClause = "tag_name LIKE 'error_%' OR tag_name LIKE 'HMI_bError%'"
	default:
		whereClause = "1=1"
	}

	err := r.db.WithContext(ctx).Where(
		whereClause+" AND disable_flag = 0",
	).Order("plc_address, addr_offset").Find(&machinePoints).Error

	if err != nil {
		return nil, fmt.Errorf("根据类别查询PLC点位配置失败: %w", err)
	}

	return machinePoints, nil
}

// FindEnabledPoints 查找所有启用的点位配置
func (r *MachinePointRepositoryImpl) FindEnabledPoints(ctx context.Context) ([]*entity.MachinePoint, error) {
	var machinePoints []*entity.MachinePoint

	err := r.db.WithContext(ctx).Where("disable_flag = 0").Order("plc_address, addr_offset").Find(&machinePoints).Error
	if err != nil {
		return nil, fmt.Errorf("查询启用的PLC点位配置失败: %w", err)
	}

	return machinePoints, nil
}

// GetRegisterDescription 获取寄存器描述信息
func (r *MachinePointRepositoryImpl) GetRegisterDescription(ctx context.Context, plcDataArea string, address uint16) (string, error) {
	var machinePoint entity.MachinePoint

	addressStr := strconv.FormatUint(uint64(address), 10)

	err := r.db.WithContext(ctx).Where(
		"plc_data_area = ? AND plc_address = ? AND disable_flag = 0",
		plcDataArea, addressStr,
	).First(&machinePoint).Error

	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return fmt.Sprintf("%s%d - 未定义", plcDataArea, address), nil
		}
		return "", fmt.Errorf("查询寄存器描述失败: %w", err)
	}

	if machinePoint.Description != "" {
		return fmt.Sprintf("%s%d - %s (%s)", plcDataArea, address, machinePoint.Description, machinePoint.TagName), nil
	}

	return fmt.Sprintf("%s%d - %s", plcDataArea, address, machinePoint.TagName), nil
}