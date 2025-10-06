package service

import (
	"context"
	"errors"
	"fmt"

	"go-backend/internal/domain/plc/entity"
	"go-backend/internal/infrastructure/database"
	"go-backend/internal/shared/types"

	"gorm.io/gorm"
)

// PLCService PLC服务
type PLCService struct {
	db     types.Database
	logger types.Logger
}

// NewPLCService 创建PLC服务
func NewPLCService(db types.Database, logger types.Logger) *PLCService {
	return &PLCService{
		db:     db,
		logger: logger,
	}
}

// GetMachinePoints 获取所有PLC点位配置
func (s *PLCService) GetMachinePoints(ctx context.Context) ([]*entity.MachinePoint, error) {
	var points []*entity.MachinePoint

	// Get GORM DB from adapter
	gormDB := s.db.(*database.GormAdapter).GetGormDB()
	if err := gormDB.WithContext(ctx).Find(&points).Error; err != nil {
		s.logger.Error("获取PLC点位配置失败", "error", err)
		return nil, fmt.Errorf("failed to get machine points: %w", err)
	}

	s.logger.Info("获取PLC点位配置成功", "count", len(points))
	return points, nil
}

// GetMachinePointsByPage 根据页面获取PLC点位配置
func (s *PLCService) GetMachinePointsByPage(ctx context.Context, page string) ([]*entity.MachinePoint, error) {
	var points []*entity.MachinePoint

	// Get GORM DB from adapter
	gormDB := s.db.(*database.GormAdapter).GetGormDB()
	query := gormDB.WithContext(ctx)
	if page != "" {
		query = query.Where("page = ?", page)
	}

	if err := query.Find(&points).Error; err != nil {
		s.logger.Error("根据页面获取PLC点位配置失败", "error", err, "page", page)
		return nil, fmt.Errorf("failed to get machine points by page: %w", err)
	}

	s.logger.Info("根据页面获取PLC点位配置成功", "page", page, "count", len(points))
	return points, nil
}

// GetMachinePointByTagName 根据标签名获取PLC点位配置
func (s *PLCService) GetMachinePointByTagName(ctx context.Context, tagName string) (*entity.MachinePoint, error) {
	var point entity.MachinePoint

	// Get GORM DB from adapter
	gormDB := s.db.(*database.GormAdapter).GetGormDB()
	if err := gormDB.WithContext(ctx).Where("tag_name = ?", tagName).First(&point).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, fmt.Errorf("machine point not found: %s", tagName)
		}
		s.logger.Error("根据标签名获取PLC点位配置失败", "error", err, "tagName", tagName)
		return nil, fmt.Errorf("failed to get machine point by tag name: %w", err)
	}

	s.logger.Info("根据标签名获取PLC点位配置成功", "tagName", tagName)
	return &point, nil
}

// GetEnabledMachinePoints 获取所有启用的PLC点位配置
func (s *PLCService) GetEnabledMachinePoints(ctx context.Context) ([]*entity.MachinePoint, error) {
	var points []*entity.MachinePoint

	// Get GORM DB from adapter
	gormDB := s.db.(*database.GormAdapter).GetGormDB()
	if err := gormDB.WithContext(ctx).Where("disable_flag = ?", 0).Find(&points).Error; err != nil {
		s.logger.Error("获取启用的PLC点位配置失败", "error", err)
		return nil, fmt.Errorf("failed to get enabled machine points: %w", err)
	}

	s.logger.Info("获取启用的PLC点位配置成功", "count", len(points))
	return points, nil
}

// GetLaserConfig 获取激光配置
func (s *PLCService) GetLaserConfig(ctx context.Context) (*entity.Laser, error) {
	var laser entity.Laser

	// Get GORM DB from adapter
	gormDB := s.db.(*database.GormAdapter).GetGormDB()
	if err := gormDB.WithContext(ctx).First(&laser).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, fmt.Errorf("laser config not found")
		}
		s.logger.Error("获取激光配置失败", "error", err)
		return nil, fmt.Errorf("failed to get laser config: %w", err)
	}

	s.logger.Info("获取激光配置成功", "laserIP", laser.LaserIP)
	return &laser, nil
}

// UpdateLaserConfig 更新激光配置
func (s *PLCService) UpdateLaserConfig(ctx context.Context, laser *entity.Laser) error {
	// Get GORM DB from adapter
	gormDB := s.db.(*database.GormAdapter).GetGormDB()

	// 先删除现有记录
	if err := gormDB.WithContext(ctx).Where("1 = 1").Delete(&entity.Laser{}).Error; err != nil {
		s.logger.Error("删除现有激光配置失败", "error", err)
		return fmt.Errorf("failed to delete existing laser config: %w", err)
	}

	// 插入新记录
	if err := gormDB.WithContext(ctx).Create(laser).Error; err != nil {
		s.logger.Error("更新激光配置失败", "error", err)
		return fmt.Errorf("failed to update laser config: %w", err)
	}

	s.logger.Info("更新激光配置成功", "laserIP", laser.LaserIP)
	return nil
}

// GetMachinePointsByPLC 根据PLC IP获取点位配置
func (s *PLCService) GetMachinePointsByPLC(ctx context.Context, plcIP string) ([]*entity.MachinePoint, error) {
	var points []*entity.MachinePoint

	// Get GORM DB from adapter
	gormDB := s.db.(*database.GormAdapter).GetGormDB()
	if err := gormDB.WithContext(ctx).Where("plc_ip = ?", plcIP).Find(&points).Error; err != nil {
		s.logger.Error("根据PLC IP获取点位配置失败", "error", err, "plcIP", plcIP)
		return nil, fmt.Errorf("failed to get machine points by PLC IP: %w", err)
	}

	s.logger.Info("根据PLC IP获取点位配置成功", "plcIP", plcIP, "count", len(points))
	return points, nil
}