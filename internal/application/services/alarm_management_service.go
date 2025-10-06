package services

import (
	"context"
	"fmt"
	"time"

	"go-backend/internal/domain/core/entity"
	corerepository "go-backend/internal/domain/core/repository"
	plcrepository "go-backend/internal/domain/plc/repository"
	"go-backend/internal/infrastructure/events"
	"go-backend/internal/infrastructure/logging"
)

// AlarmManagementService 告警管理服务
type AlarmManagementService struct {
	logger           logging.Logger
	eventPublisher   events.EventPublisher
	alarmRepo        plcrepository.SystemAlarmRepository
	operationLogRepo corerepository.OperationLogRepository
}

// NewAlarmManagementService 创建告警管理服务
func NewAlarmManagementService(
	logger logging.Logger,
	eventPublisher events.EventPublisher,
	alarmRepo plcrepository.SystemAlarmRepository,
	operationLogRepo corerepository.OperationLogRepository,
) *AlarmManagementService {
	return &AlarmManagementService{
		logger:           logger,
		eventPublisher:   eventPublisher,
		alarmRepo:        alarmRepo,
		operationLogRepo: operationLogRepo,
	}
}

// CreateAlarmCommand 创建告警命令
type CreateAlarmCommand struct {
	AlarmCode    string            `json:"alarm_code" validate:"required"`
	AlarmLevel   entity.AlarmLevel `json:"alarm_level" validate:"required"`
	AlarmMessage string            `json:"alarm_message" validate:"required"`
	AlarmSource  string            `json:"alarm_source"`
	TrayCode     string            `json:"tray_code"`
	TagName      string            `json:"tag_name"`
	TagValue     string            `json:"tag_value"`
	CreatedBy    string            `json:"created_by"`
}

// CreateAlarm 创建告警
func (s *AlarmManagementService) CreateAlarm(ctx context.Context, cmd *CreateAlarmCommand) (*entity.SystemAlarm, error) {
	s.logger.Info(ctx, "创建系统告警",
		"alarm_code", cmd.AlarmCode,
		"alarm_level", cmd.AlarmLevel,
		"alarm_source", cmd.AlarmSource)

	// 创建告警实体
	alarm := &entity.SystemAlarm{
		AlarmCode:    cmd.AlarmCode,
		AlarmLevel:   cmd.AlarmLevel,
		AlarmMessage: cmd.AlarmMessage,
		AlarmSource:  cmd.AlarmSource,
		TrayCode:     cmd.TrayCode,
		TagName:      cmd.TagName,
		TagValue:     cmd.TagValue,
		Status:       entity.AlarmStatusActive,
		CreatedBy:    cmd.CreatedBy,
	}

	if err := s.alarmRepo.Save(ctx, alarm); err != nil {
		return nil, fmt.Errorf("保存告警失败: %w", err)
	}

	s.logger.Info(ctx, "系统告警创建成功",
		"alarm_id", alarm.ID,
		"alarm_code", cmd.AlarmCode,
		"alarm_level", cmd.AlarmLevel)

	// 发布告警事件
	// s.eventPublisher.Publish(ctx, &AlarmCreatedEvent{...})

	return alarm, nil
}

// AcknowledgeAlarmCommand 确认告警命令
type AcknowledgeAlarmCommand struct {
	AlarmID       uint   `json:"alarm_id" validate:"required"`
	AcknowledgedBy string `json:"acknowledged_by" validate:"required"`
	AckNotes       string `json:"ack_notes"`
}

// AcknowledgeAlarm 确认告警
func (s *AlarmManagementService) AcknowledgeAlarm(ctx context.Context, cmd *AcknowledgeAlarmCommand) (*entity.SystemAlarm, error) {
	s.logger.Info(ctx, "确认告警",
		"alarm_id", cmd.AlarmID,
		"acknowledged_by", cmd.AcknowledgedBy)

	// 查找告警
	alarm, err := s.alarmRepo.FindByID(ctx, cmd.AlarmID)
	if err != nil {
		return nil, fmt.Errorf("查询告警失败: %w", err)
	}

	if alarm == nil {
		return nil, fmt.Errorf("告警不存在")
	}

	// 确认告警
	alarm.Acknowledge(cmd.AcknowledgedBy)
	if cmd.AckNotes != "" {
		alarm.AcknowledgeNotes = cmd.AckNotes
	}

	if err := s.alarmRepo.Update(ctx, alarm); err != nil {
		return nil, fmt.Errorf("更新告警失败: %w", err)
	}

	s.logger.Info(ctx, "告警确认成功",
		"alarm_id", cmd.AlarmID,
		"alarm_code", alarm.AlarmCode)

	return alarm, nil
}

// ClearAlarmCommand 清除告警命令
type ClearAlarmCommand struct {
	AlarmID   uint   `json:"alarm_id" validate:"required"`
	ClearedBy string `json:"cleared_by" validate:"required"`
	ClearNotes string `json:"clear_notes"`
}

// ClearAlarm 清除告警
func (s *AlarmManagementService) ClearAlarm(ctx context.Context, cmd *ClearAlarmCommand) (*entity.SystemAlarm, error) {
	s.logger.Info(ctx, "清除告警",
		"alarm_id", cmd.AlarmID,
		"cleared_by", cmd.ClearedBy)

	// 查找告警
	alarm, err := s.alarmRepo.FindByID(ctx, cmd.AlarmID)
	if err != nil {
		return nil, fmt.Errorf("查询告警失败: %w", err)
	}

	if alarm == nil {
		return nil, fmt.Errorf("告警不存在")
	}

	// 清除告警
	alarm.Clear(cmd.ClearedBy, cmd.ClearNotes)

	if err := s.alarmRepo.Update(ctx, alarm); err != nil {
		return nil, fmt.Errorf("更新告警失败: %w", err)
	}

	s.logger.Info(ctx, "告警清除成功",
		"alarm_id", cmd.AlarmID,
		"alarm_code", alarm.AlarmCode)

	return alarm, nil
}

// GetAlarmCommand 获取告警命令
type GetAlarmCommand struct {
	AlarmID uint `json:"alarm_id" validate:"required"`
}

// GetAlarm 获取告警详情
func (s *AlarmManagementService) GetAlarm(ctx context.Context, cmd *GetAlarmCommand) (*entity.SystemAlarm, error) {
	alarm, err := s.alarmRepo.FindByID(ctx, cmd.AlarmID)
	if err != nil {
		return nil, fmt.Errorf("查询告警失败: %w", err)
	}

	if alarm == nil {
		return nil, fmt.Errorf("告警不存在")
	}

	return alarm, nil
}

// ListAlarmsQuery 告警列表查询
type ListAlarmsQuery struct {
	Status     *entity.AlarmStatus `json:"status"`
	AlarmLevel *entity.AlarmLevel  `json:"alarm_level"`
	StartTime  *time.Time          `json:"start_time"`
	EndTime    *time.Time          `json:"end_time"`
	Page       int                 `json:"page" validate:"min=1"`
	PageSize   int                 `json:"page_size" validate:"min=1,max=100"`
}

// ListAlarmsResult 告警列表结果
type ListAlarmsResult struct {
	Alarms     []*entity.SystemAlarm `json:"alarms"`
	Total      int64                 `json:"total"`
	Page       int                   `json:"page"`
	PageSize   int                   `json:"page_size"`
	TotalPages int                   `json:"total_pages"`
}

// ListAlarms 查询告警列表
func (s *AlarmManagementService) ListAlarms(ctx context.Context, query *ListAlarmsQuery) (*ListAlarmsResult, error) {
	var alarms []*entity.SystemAlarm
	var err error

	// 根据状态查询
	if query.Status != nil {
		alarms, err = s.alarmRepo.FindByStatus(ctx, *query.Status)
	} else {
		alarms, err = s.alarmRepo.List(ctx)
	}

	if err != nil {
		return nil, fmt.Errorf("查询告警列表失败: %w", err)
	}

	// 过滤告警级别
	if query.AlarmLevel != nil {
		filteredAlarms := make([]*entity.SystemAlarm, 0)
		for _, alarm := range alarms {
			if alarm.AlarmLevel == *query.AlarmLevel {
				filteredAlarms = append(filteredAlarms, alarm)
			}
		}
		alarms = filteredAlarms
	}

	// 过滤时间范围
	if query.StartTime != nil || query.EndTime != nil {
		filteredAlarms := make([]*entity.SystemAlarm, 0)
		for _, alarm := range alarms {
			if query.StartTime != nil && alarm.CreatedAt.Before(*query.StartTime) {
				continue
			}
			if query.EndTime != nil && alarm.CreatedAt.After(*query.EndTime) {
				continue
			}
			filteredAlarms = append(filteredAlarms, alarm)
		}
		alarms = filteredAlarms
	}

	total := int64(len(alarms))

	// 手动分页
	offset := (query.Page - 1) * query.PageSize
	start := offset
	end := offset + query.PageSize

	if start > len(alarms) {
		alarms = []*entity.SystemAlarm{}
	} else {
		if end > len(alarms) {
			end = len(alarms)
		}
		alarms = alarms[start:end]
	}

	totalPages := int(total) / query.PageSize
	if int(total)%query.PageSize > 0 {
		totalPages++
	}

	return &ListAlarmsResult{
		Alarms:     alarms,
		Total:      total,
		Page:       query.Page,
		PageSize:   query.PageSize,
		TotalPages: totalPages,
	}, nil
}

// GetActiveAlarms 获取活跃告警
func (s *AlarmManagementService) GetActiveAlarms(ctx context.Context) ([]*entity.SystemAlarm, error) {
	alarms, err := s.alarmRepo.FindByStatus(ctx, entity.AlarmStatusActive)
	if err != nil {
		return nil, fmt.Errorf("查询活跃告警失败: %w", err)
	}

	return alarms, nil
}

// GetUnacknowledgedAlarms 获取未确认告警
func (s *AlarmManagementService) GetUnacknowledgedAlarms(ctx context.Context) ([]*entity.SystemAlarm, error) {
	alarms, err := s.alarmRepo.FindUnacknowledged(ctx)
	if err != nil {
		return nil, fmt.Errorf("查询未确认告警失败: %w", err)
	}

	return alarms, nil
}

// GetAlarmsByLevel 按级别获取告警
func (s *AlarmManagementService) GetAlarmsByLevel(ctx context.Context, level entity.AlarmLevel) ([]*entity.SystemAlarm, error) {
	alarms, err := s.alarmRepo.FindByLevel(ctx, level)
	if err != nil {
		return nil, fmt.Errorf("查询告警失败: %w", err)
	}

	return alarms, nil
}

// GetAlarmStatistics 获取告警统计
func (s *AlarmManagementService) GetAlarmStatistics(ctx context.Context) (map[string]interface{}, error) {
	alarms, err := s.alarmRepo.List(ctx)
	if err != nil {
		return nil, fmt.Errorf("查询告警列表失败: %w", err)
	}

	stats := map[string]interface{}{
		"total":          len(alarms),
		"active":         0,
		"acknowledged":   0,
		"cleared":        0,
		"by_level": map[string]int{
			"critical": 0,
			"error":    0,
			"warning":  0,
			"info":     0,
		},
	}

	byLevel := stats["by_level"].(map[string]int)

	for _, alarm := range alarms {
		switch alarm.Status {
		case entity.AlarmStatusActive:
			stats["active"] = stats["active"].(int) + 1
		case entity.AlarmStatusAcknowledged:
			stats["acknowledged"] = stats["acknowledged"].(int) + 1
		case entity.AlarmStatusCleared:
			stats["cleared"] = stats["cleared"].(int) + 1
		}

		levelKey := fmt.Sprintf("%d", alarm.AlarmLevel)
		byLevel[levelKey]++
	}

	return stats, nil
}

// BatchAcknowledgeCommand 批量确认告警命令
type BatchAcknowledgeCommand struct {
	AlarmIDs       []uint `json:"alarm_ids" validate:"required"`
	AcknowledgedBy string `json:"acknowledged_by" validate:"required"`
	AckNotes       string `json:"ack_notes"`
}

// BatchAcknowledge 批量确认告警
func (s *AlarmManagementService) BatchAcknowledge(ctx context.Context, cmd *BatchAcknowledgeCommand) error {
	s.logger.Info(ctx, "批量确认告警",
		"count", len(cmd.AlarmIDs),
		"acknowledged_by", cmd.AcknowledgedBy)

	for _, alarmID := range cmd.AlarmIDs {
		ackCmd := &AcknowledgeAlarmCommand{
			AlarmID:        alarmID,
			AcknowledgedBy: cmd.AcknowledgedBy,
			AckNotes:       cmd.AckNotes,
		}

		if _, err := s.AcknowledgeAlarm(ctx, ackCmd); err != nil {
			s.logger.Warn(ctx, "批量确认告警失败", "alarm_id", alarmID, "error", err)
			// 继续处理其他告警
		}
	}

	s.logger.Info(ctx, "批量确认告警成功", "count", len(cmd.AlarmIDs))

	return nil
}

// BatchClearCommand 批量清除告警命令
type BatchClearCommand struct {
	AlarmIDs   []uint `json:"alarm_ids" validate:"required"`
	ClearedBy  string `json:"cleared_by" validate:"required"`
	ClearNotes string `json:"clear_notes"`
}

// BatchClear 批量清除告警
func (s *AlarmManagementService) BatchClear(ctx context.Context, cmd *BatchClearCommand) error {
	s.logger.Info(ctx, "批量清除告警",
		"count", len(cmd.AlarmIDs),
		"cleared_by", cmd.ClearedBy)

	for _, alarmID := range cmd.AlarmIDs {
		clearCmd := &ClearAlarmCommand{
			AlarmID:    alarmID,
			ClearedBy:  cmd.ClearedBy,
			ClearNotes: cmd.ClearNotes,
		}

		if _, err := s.ClearAlarm(ctx, clearCmd); err != nil {
			s.logger.Warn(ctx, "批量清除告警失败", "alarm_id", alarmID, "error", err)
			// 继续处理其他告警
		}
	}

	s.logger.Info(ctx, "批量清除告警成功", "count", len(cmd.AlarmIDs))

	return nil
}

// CleanupOldAlarmsCommand 清理旧告警命令
type CleanupOldAlarmsCommand struct {
	DaysToKeep int    `json:"days_to_keep" validate:"required,min=1"`
	DeletedBy  string `json:"deleted_by"`
}

// CleanupOldAlarms 清理旧告警
func (s *AlarmManagementService) CleanupOldAlarms(ctx context.Context, cmd *CleanupOldAlarmsCommand) (int, error) {
	s.logger.Info(ctx, "清理旧告警", "days_to_keep", cmd.DaysToKeep)

	cutoffTime := time.Now().AddDate(0, 0, -cmd.DaysToKeep)

	// 只清理已清除的告警
	alarms, err := s.alarmRepo.FindByStatus(ctx, entity.AlarmStatusCleared)
	if err != nil {
		return 0, fmt.Errorf("查询已清除告警失败: %w", err)
	}

	deletedCount := 0
	for _, alarm := range alarms {
		if alarm.CreatedAt.Before(cutoffTime) {
			if err := s.alarmRepo.Delete(ctx, alarm.ID); err != nil {
				s.logger.Warn(ctx, "删除旧告警失败", "alarm_id", alarm.ID, "error", err)
				continue
			}
			deletedCount++
		}
	}

	s.logger.Info(ctx, "旧告警清理完成", "deleted_count", deletedCount)

	return deletedCount, nil
}

// AutoClearAlarmsByCode 自动清除指定代码的告警
func (s *AlarmManagementService) AutoClearAlarmsByCode(ctx context.Context, alarmCode string) error {
	s.logger.Info(ctx, "自动清除告警", "alarm_code", alarmCode)

	alarms, err := s.alarmRepo.FindByCode(ctx, alarmCode)
	if err != nil {
		return fmt.Errorf("查询告警失败: %w", err)
	}

	for _, alarm := range alarms {
		if alarm.Status == entity.AlarmStatusActive || alarm.Status == entity.AlarmStatusAcknowledged {
			alarm.Clear("SYSTEM_AUTO", "Auto-cleared by system cleanup")
			if err := s.alarmRepo.Update(ctx, alarm); err != nil {
				s.logger.Warn(ctx, "自动清除告警失败", "alarm_id", alarm.ID, "error", err)
			}
		}
	}

	return nil
}
