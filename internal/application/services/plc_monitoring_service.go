package services

import (
	"context"
	"fmt"
	"strconv"
	"time"

	"go-backend/internal/domain/plc/entity"
	corerepository "go-backend/internal/domain/core/repository"
	plcrepository "go-backend/internal/domain/plc/repository"
	"go-backend/internal/infrastructure/events"
	"go-backend/internal/infrastructure/logging"
)

// PLCMonitoringService PLC监控服务
type PLCMonitoringService struct {
	logger           logging.Logger
	eventPublisher   events.EventPublisher
	tagRepo          plcrepository.PLCTagRepository
	operationLogRepo corerepository.OperationLogRepository
}

// NewPLCMonitoringService 创建PLC监控服务
func NewPLCMonitoringService(
	logger logging.Logger,
	eventPublisher events.EventPublisher,
	tagRepo plcrepository.PLCTagRepository,
	operationLogRepo corerepository.OperationLogRepository,
) *PLCMonitoringService {
	return &PLCMonitoringService{
		logger:           logger,
		eventPublisher:   eventPublisher,
		tagRepo:          tagRepo,
		operationLogRepo: operationLogRepo,
	}
}

// parseFloat 将字符串转换为float64指针的辅助函数
func parseFloat(s *string) *float64 {
	if s == nil || *s == "" {
		return nil
	}
	f, err := strconv.ParseFloat(*s, 64)
	if err != nil {
		return nil
	}
	return &f
}

// UpdateTagValueCommand 更新标签值命令
type UpdateTagValueCommand struct {
	TagName  string      `json:"tag_name" validate:"required"`
	Value    interface{} `json:"value" validate:"required"`
	Quality  string      `json:"quality"`
	UpdateBy string      `json:"update_by"`
}

// UpdateTagValue 更新标签值
func (s *PLCMonitoringService) UpdateTagValue(ctx context.Context, cmd *UpdateTagValueCommand) (*entity.PLCTag, error) {
	// 查找标签
	tag, err := s.tagRepo.FindByTagName(ctx, cmd.TagName)
	if err != nil {
		return nil, fmt.Errorf("查询标签失败: %w", err)
	}

	if tag == nil {
		return nil, fmt.Errorf("标签不存在")
	}

	// 更新标签值
	tag.UpdateValue(cmd.Value)

	if cmd.Quality != "" {
		tag.Quality = cmd.Quality
	}

	if err := s.tagRepo.Update(ctx, tag); err != nil {
		return nil, fmt.Errorf("更新标签失败: %w", err)
	}

	s.logger.Debug(ctx, "PLC标签值更新",
		"tag_name", cmd.TagName,
		"value", cmd.Value,
		"quality", tag.Quality)

	return tag, nil
}

// BatchUpdateTagsCommand 批量更新标签命令
type BatchUpdateTagsCommand struct {
	Tags     map[string]interface{} `json:"tags" validate:"required"`
	UpdateBy string                 `json:"update_by"`
}

// BatchUpdateTags 批量更新标签值
func (s *PLCMonitoringService) BatchUpdateTags(ctx context.Context, cmd *BatchUpdateTagsCommand) error {
	s.logger.Debug(ctx, "批量更新PLC标签", "count", len(cmd.Tags))

	for tagName, value := range cmd.Tags {
		updateCmd := &UpdateTagValueCommand{
			TagName:  tagName,
			Value:    value,
			Quality:  "GOOD",
			UpdateBy: cmd.UpdateBy,
		}

		if _, err := s.UpdateTagValue(ctx, updateCmd); err != nil {
			s.logger.Warn(ctx, "批量更新标签失败", "tag_name", tagName, "error", err)
			// 继续处理其他标签
		}
	}

	return nil
}

// GetTagCommand 获取标签命令
type GetTagCommand struct {
	TagName string `json:"tag_name" validate:"required"`
}

// GetTag 获取标签
func (s *PLCMonitoringService) GetTag(ctx context.Context, cmd *GetTagCommand) (*entity.PLCTag, error) {
	tag, err := s.tagRepo.FindByTagName(ctx, cmd.TagName)
	if err != nil {
		return nil, fmt.Errorf("查询标签失败: %w", err)
	}

	if tag == nil {
		return nil, fmt.Errorf("标签不存在")
	}

	return tag, nil
}

// ListTagsQuery 标签列表查询
type ListTagsQuery struct {
	Category string `json:"category"`
	IsActive *bool  `json:"is_active"`
}

// ListTags 查询标签列表
func (s *PLCMonitoringService) ListTags(ctx context.Context, query *ListTagsQuery) ([]*entity.PLCTag, error) {
	var tags []*entity.PLCTag
	var err error

	// 查询所有标签（不分页）
	tags, _, err = s.tagRepo.List(ctx, 0, 10000)
	if err != nil {
		return nil, fmt.Errorf("查询标签列表失败: %w", err)
	}

	// 按类别过滤
	if query.Category != "" {
		filteredTags := make([]*entity.PLCTag, 0)
		for _, tag := range tags {
			if tag.Category == query.Category {
				filteredTags = append(filteredTags, tag)
			}
		}
		tags = filteredTags
	}

	// 过滤活跃状态
	if query.IsActive != nil {
		filteredTags := make([]*entity.PLCTag, 0)
		for _, tag := range tags {
			if tag.IsActive == *query.IsActive {
				filteredTags = append(filteredTags, tag)
			}
		}
		tags = filteredTags
	}

	return tags, nil
}

// CreateTagCommand 创建标签命令
type CreateTagCommand struct {
	TagName     string  `json:"tag_name" validate:"required"`
	TagAddress  string  `json:"tag_address" validate:"required"`
	DataType    string  `json:"data_type" validate:"required"`
	Description string  `json:"description"`
	Category    string  `json:"category"`
	Unit        string  `json:"unit"`
	MinValue    *string `json:"min_value"`
	MaxValue    *string `json:"max_value"`
	CreatedBy   string  `json:"created_by"`
}

// CreateTag 创建标签
func (s *PLCMonitoringService) CreateTag(ctx context.Context, cmd *CreateTagCommand) (*entity.PLCTag, error) {
	s.logger.Info(ctx, "创建PLC标签", "tag_name", cmd.TagName)

	// 检查标签是否已存在
	existing, err := s.tagRepo.FindByTagName(ctx, cmd.TagName)
	if err != nil {
		return nil, fmt.Errorf("查询标签失败: %w", err)
	}

	if existing != nil {
		return nil, fmt.Errorf("标签已存在")
	}

	// 创建标签
	tag := &entity.PLCTag{
		TagName:     cmd.TagName,
		TagAddress:  cmd.TagAddress,
		DataType:    cmd.DataType,
		Description: cmd.Description,
		Category:    cmd.Category,
		Unit:        cmd.Unit,
		MinValue:    parseFloat(cmd.MinValue),
		MaxValue:    parseFloat(cmd.MaxValue),
		IsActive:    true,
		Quality:     "UNKNOWN",
		CreatedBy:   cmd.CreatedBy,
	}

	if err := s.tagRepo.Save(ctx, tag); err != nil {
		return nil, fmt.Errorf("保存标签失败: %w", err)
	}

	s.logger.Info(ctx, "PLC标签创建成功", "tag_name", cmd.TagName)

	return tag, nil
}

// UpdateTagCommand 更新标签配置命令
type UpdateTagCommand struct {
	TagName     string  `json:"tag_name" validate:"required"`
	Description *string `json:"description"`
	Category    *string `json:"category"`
	Unit        *string `json:"unit"`
	MinValue    *string `json:"min_value"`
	MaxValue    *string `json:"max_value"`
	IsActive    *bool   `json:"is_active"`
	UpdatedBy   string  `json:"updated_by"`
}

// UpdateTag 更新标签配置
func (s *PLCMonitoringService) UpdateTag(ctx context.Context, cmd *UpdateTagCommand) (*entity.PLCTag, error) {
	s.logger.Info(ctx, "更新PLC标签配置", "tag_name", cmd.TagName)

	// 查找标签
	tag, err := s.tagRepo.FindByTagName(ctx, cmd.TagName)
	if err != nil {
		return nil, fmt.Errorf("查询标签失败: %w", err)
	}

	if tag == nil {
		return nil, fmt.Errorf("标签不存在")
	}

	// 更新字段
	if cmd.Description != nil {
		tag.Description = *cmd.Description
	}
	if cmd.Category != nil {
		tag.Category = *cmd.Category
	}
	if cmd.Unit != nil {
		tag.Unit = *cmd.Unit
	}
	if cmd.MinValue != nil {
		tag.MinValue = parseFloat(cmd.MinValue)
	}
	if cmd.MaxValue != nil {
		tag.MaxValue = parseFloat(cmd.MaxValue)
	}
	if cmd.IsActive != nil {
		tag.IsActive = *cmd.IsActive
	}

	tag.UpdatedBy = cmd.UpdatedBy

	if err := s.tagRepo.Update(ctx, tag); err != nil {
		return nil, fmt.Errorf("更新标签失败: %w", err)
	}

	s.logger.Info(ctx, "PLC标签配置更新成功", "tag_name", cmd.TagName)

	return tag, nil
}

// DeleteTag 删除标签
func (s *PLCMonitoringService) DeleteTag(ctx context.Context, tagName string, deletedBy string) error {
	s.logger.Info(ctx, "删除PLC标签", "tag_name", tagName, "deleted_by", deletedBy)

	// 检查标签是否存在
	tag, err := s.tagRepo.FindByTagName(ctx, tagName)
	if err != nil {
		return fmt.Errorf("查询标签失败: %w", err)
	}

	if tag == nil {
		return fmt.Errorf("标签不存在")
	}

	// 删除标签
	if err := s.tagRepo.Delete(ctx, tag.ID); err != nil {
		return fmt.Errorf("删除标签失败: %w", err)
	}

	s.logger.Info(ctx, "PLC标签删除成功", "tag_name", tagName)

	return nil
}

// GetTagHistory 获取标签历史值
func (s *PLCMonitoringService) GetTagHistory(ctx context.Context, tagName string, startTime, endTime time.Time) ([]*entity.PLCTag, error) {
	// 这是一个占位方法，实际实现需要标签历史表
	s.logger.Info(ctx, "查询标签历史",
		"tag_name", tagName,
		"start_time", startTime,
		"end_time", endTime)

	// TODO: 实现标签历史查询逻辑
	return nil, fmt.Errorf("标签历史查询功能尚未实现")
}

// MonitorTagsCommand 监控标签命令
type MonitorTagsCommand struct {
	TagNames []string      `json:"tag_names" validate:"required"`
	Interval time.Duration `json:"interval"`
}

// GetTagsByCategory 按类别获取标签
func (s *PLCMonitoringService) GetTagsByCategory(ctx context.Context, category string) ([]*entity.PLCTag, error) {
	tags, _, err := s.tagRepo.List(ctx, 0, 10000)
	if err != nil {
		return nil, fmt.Errorf("查询标签列表失败: %w", err)
	}

	// 按类别过滤
	filtered := make([]*entity.PLCTag, 0)
	for _, tag := range tags {
		if tag.Category == category {
			filtered = append(filtered, tag)
		}
	}

	return filtered, nil
}

// GetActiveTagsCount 获取活跃标签数量
func (s *PLCMonitoringService) GetActiveTagsCount(ctx context.Context) (int64, error) {
	tags, _, err := s.tagRepo.List(ctx, 0, 10000)
	if err != nil {
		return 0, fmt.Errorf("查询标签列表失败: %w", err)
	}

	count := int64(0)
	for _, tag := range tags {
		if tag.IsActive {
			count++
		}
	}

	return count, nil
}

// ValidateTagValue 验证标签值是否在范围内
func (s *PLCMonitoringService) ValidateTagValue(ctx context.Context, tagName string, value interface{}) (bool, error) {
	tag, err := s.tagRepo.FindByTagName(ctx, tagName)
	if err != nil {
		return false, fmt.Errorf("查询标签失败: %w", err)
	}

	if tag == nil {
		return false, fmt.Errorf("标签不存在")
	}

	// TODO: 实现值范围验证逻辑
	// 需要根据tag.MinValue和tag.MaxValue进行验证

	return true, nil
}

// GetTagStatistics 获取标签统计信息
func (s *PLCMonitoringService) GetTagStatistics(ctx context.Context) (map[string]interface{}, error) {
	tags, _, err := s.tagRepo.List(ctx, 0, 10000)
	if err != nil {
		return nil, fmt.Errorf("查询标签列表失败: %w", err)
	}

	stats := map[string]interface{}{
		"total_tags":  len(tags),
		"active_tags": 0,
		"categories":  make(map[string]int),
		"data_types":  make(map[string]int),
	}

	categories := stats["categories"].(map[string]int)
	dataTypes := stats["data_types"].(map[string]int)

	for _, tag := range tags {
		if tag.IsActive {
			stats["active_tags"] = stats["active_tags"].(int) + 1
		}
		categories[tag.Category]++
		dataTypes[tag.DataType]++
	}

	return stats, nil
}
