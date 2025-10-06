package services

import (
	"context"
	"fmt"
	"strconv"

	"go-backend/internal/domain/core/entity"
	"go-backend/internal/domain/core/repository"
	"go-backend/internal/infrastructure/events"
	"go-backend/internal/infrastructure/logging"
)

// SystemConfigService 系统配置服务
type SystemConfigService struct {
	logger           logging.Logger
	eventPublisher   events.EventPublisher
	settingRepo      repository.SystemSettingRepository
	operationLogRepo repository.OperationLogRepository
}

// NewSystemConfigService 创建系统配置服务
func NewSystemConfigService(
	logger logging.Logger,
	eventPublisher events.EventPublisher,
	settingRepo repository.SystemSettingRepository,
	operationLogRepo repository.OperationLogRepository,
) *SystemConfigService {
	return &SystemConfigService{
		logger:           logger,
		eventPublisher:   eventPublisher,
		settingRepo:      settingRepo,
		operationLogRepo: operationLogRepo,
	}
}

// GetSettingCommand 获取配置命令
type GetSettingCommand struct {
	SettingKey string `json:"setting_key" validate:"required"`
}

// GetSetting 获取配置
func (s *SystemConfigService) GetSetting(ctx context.Context, cmd *GetSettingCommand) (*entity.SystemSetting, error) {
	setting, err := s.settingRepo.FindByKey(ctx, cmd.SettingKey)
	if err != nil {
		return nil, fmt.Errorf("查询配置失败: %w", err)
	}

	if setting == nil {
		return nil, fmt.Errorf("配置项不存在")
	}

	return setting, nil
}

// GetSettingValue 获取配置值（字符串）
func (s *SystemConfigService) GetSettingValue(ctx context.Context, settingKey string) (string, error) {
	setting, err := s.settingRepo.FindByKey(ctx, settingKey)
	if err != nil {
		return "", fmt.Errorf("查询配置失败: %w", err)
	}

	if setting == nil {
		return "", fmt.Errorf("配置项不存在")
	}

	return setting.SettingValue, nil
}

// GetSettingInt 获取配置值（整数）
func (s *SystemConfigService) GetSettingInt(ctx context.Context, settingKey string) (int, error) {
	valueStr, err := s.GetSettingValue(ctx, settingKey)
	if err != nil {
		return 0, err
	}

	value, err := strconv.Atoi(valueStr)
	if err != nil {
		return 0, fmt.Errorf("配置值不是有效的整数: %w", err)
	}

	return value, nil
}

// GetSettingBool 获取配置值（布尔）
func (s *SystemConfigService) GetSettingBool(ctx context.Context, settingKey string) (bool, error) {
	valueStr, err := s.GetSettingValue(ctx, settingKey)
	if err != nil {
		return false, err
	}

	value, err := strconv.ParseBool(valueStr)
	if err != nil {
		return false, fmt.Errorf("配置值不是有效的布尔值: %w", err)
	}

	return value, nil
}

// UpdateSettingCommand 更新配置命令
type UpdateSettingCommand struct {
	SettingKey   string `json:"setting_key" validate:"required"`
	SettingValue string `json:"setting_value" validate:"required"`
	UpdatedBy    string `json:"updated_by"`
}

// UpdateSetting 更新配置
func (s *SystemConfigService) UpdateSetting(ctx context.Context, cmd *UpdateSettingCommand) (*entity.SystemSetting, error) {
	s.logger.Info(ctx, "更新系统配置", "key", cmd.SettingKey, "value", cmd.SettingValue)

	// 查找配置
	setting, err := s.settingRepo.FindByKey(ctx, cmd.SettingKey)
	if err != nil {
		return nil, fmt.Errorf("查询配置失败: %w", err)
	}

	if setting == nil {
		return nil, fmt.Errorf("配置项不存在")
	}

	// 更新配置值
	oldValue := setting.SettingValue
	setting.SettingValue = cmd.SettingValue
	setting.UpdatedBy = cmd.UpdatedBy

	if err := s.settingRepo.Update(ctx, setting); err != nil {
		return nil, fmt.Errorf("更新配置失败: %w", err)
	}

	s.logger.Info(ctx, "系统配置更新成功",
		"key", cmd.SettingKey,
		"old_value", oldValue,
		"new_value", cmd.SettingValue)

	return setting, nil
}

// CreateSettingCommand 创建配置命令
type CreateSettingCommand struct {
	SettingKey   string `json:"setting_key" validate:"required"`
	SettingValue string `json:"setting_value" validate:"required"`
	DisplayName  string `json:"display_name"`
	Description  string `json:"description"`
	Category     string `json:"category"`
	DataType     string `json:"data_type"`
	CreatedBy    string `json:"created_by"`
}

// CreateSetting 创建配置
func (s *SystemConfigService) CreateSetting(ctx context.Context, cmd *CreateSettingCommand) (*entity.SystemSetting, error) {
	s.logger.Info(ctx, "创建系统配置", "key", cmd.SettingKey)

	// 检查配置是否已存在
	existing, err := s.settingRepo.FindByKey(ctx, cmd.SettingKey)
	if err != nil {
		return nil, fmt.Errorf("查询配置失败: %w", err)
	}

	if existing != nil {
		return nil, fmt.Errorf("配置项已存在")
	}

	// 创建配置
	setting := &entity.SystemSetting{
		SettingKey:   cmd.SettingKey,
		SettingValue: cmd.SettingValue,
		DisplayName:  cmd.DisplayName,
		Description:  cmd.Description,
		Category:     entity.SettingCategory(cmd.Category),
		SettingType:  entity.SettingType(cmd.DataType),
	}

	if err := s.settingRepo.Save(ctx, setting); err != nil {
		return nil, fmt.Errorf("保存配置失败: %w", err)
	}

	s.logger.Info(ctx, "系统配置创建成功", "key", cmd.SettingKey)

	return setting, nil
}

// DeleteSetting 删除配置
func (s *SystemConfigService) DeleteSetting(ctx context.Context, settingKey string, deletedBy string) error {
	s.logger.Info(ctx, "删除系统配置", "key", settingKey, "deleted_by", deletedBy)

	// 检查配置是否存在
	setting, err := s.settingRepo.FindByKey(ctx, settingKey)
	if err != nil {
		return fmt.Errorf("查询配置失败: %w", err)
	}

	if setting == nil {
		return fmt.Errorf("配置项不存在")
	}

	// 删除配置
	if err := s.settingRepo.Delete(ctx, settingKey); err != nil {
		return fmt.Errorf("删除配置失败: %w", err)
	}

	s.logger.Info(ctx, "系统配置删除成功", "key", settingKey)

	return nil
}

// ListSettingsQuery 配置列表查询
type ListSettingsQuery struct {
	Category string `json:"category"`
}

// ListSettings 查询配置列表
func (s *SystemConfigService) ListSettings(ctx context.Context, query *ListSettingsQuery) ([]*entity.SystemSetting, error) {
	var settings []*entity.SystemSetting
	var err error

	if query.Category != "" {
		settings, err = s.settingRepo.FindByCategory(ctx, query.Category)
	} else {
		settings, err = s.settingRepo.List(ctx)
	}

	if err != nil {
		return nil, fmt.Errorf("查询配置列表失败: %w", err)
	}

	return settings, nil
}

// GetAllCategories 获取所有配置类别
func (s *SystemConfigService) GetAllCategories(ctx context.Context) ([]string, error) {
	settings, err := s.settingRepo.List(ctx)
	if err != nil {
		return nil, fmt.Errorf("查询配置列表失败: %w", err)
	}

	// 提取唯一的类别
	categoryMap := make(map[string]bool)
	for _, setting := range settings {
		if setting.Category != "" {
			categoryMap[string(setting.Category)] = true
		}
	}

	categories := make([]string, 0, len(categoryMap))
	for category := range categoryMap {
		categories = append(categories, category)
	}

	return categories, nil
}

// ResetToDefault 重置配置为默认值
func (s *SystemConfigService) ResetToDefault(ctx context.Context, settingKey string, resetBy string) error {
	s.logger.Info(ctx, "重置系统配置", "key", settingKey, "reset_by", resetBy)

	setting, err := s.settingRepo.FindByKey(ctx, settingKey)
	if err != nil {
		return fmt.Errorf("查询配置失败: %w", err)
	}

	if setting == nil {
		return fmt.Errorf("配置项不存在")
	}

	// 重置为默认值
	setting.SettingValue = setting.DefaultValue
	setting.UpdatedBy = resetBy

	if err := s.settingRepo.Update(ctx, setting); err != nil {
		return fmt.Errorf("重置配置失败: %w", err)
	}

	s.logger.Info(ctx, "系统配置重置成功", "key", settingKey, "default_value", setting.DefaultValue)

	return nil
}

// BatchUpdateCommand 批量更新配置命令
type BatchUpdateCommand struct {
	Settings  map[string]string `json:"settings" validate:"required"`
	UpdatedBy string            `json:"updated_by"`
}

// BatchUpdate 批量更新配置
func (s *SystemConfigService) BatchUpdate(ctx context.Context, cmd *BatchUpdateCommand) error {
	s.logger.Info(ctx, "批量更新系统配置", "count", len(cmd.Settings))

	for key, value := range cmd.Settings {
		updateCmd := &UpdateSettingCommand{
			SettingKey:   key,
			SettingValue: value,
			UpdatedBy:    cmd.UpdatedBy,
		}

		if _, err := s.UpdateSetting(ctx, updateCmd); err != nil {
			s.logger.Warn(ctx, "批量更新配置失败", "key", key, "error", err)
			return fmt.Errorf("更新配置 %s 失败: %w", key, err)
		}
	}

	s.logger.Info(ctx, "批量更新系统配置成功", "count", len(cmd.Settings))

	return nil
}

// ExportSettings 导出所有配置
func (s *SystemConfigService) ExportSettings(ctx context.Context) (map[string]string, error) {
	settings, err := s.settingRepo.List(ctx)
	if err != nil {
		return nil, fmt.Errorf("查询配置列表失败: %w", err)
	}

	exported := make(map[string]string, len(settings))
	for _, setting := range settings {
		exported[setting.SettingKey] = setting.SettingValue
	}

	return exported, nil
}
