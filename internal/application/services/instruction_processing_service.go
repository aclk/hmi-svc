package services

import (
	"context"
	"fmt"

	"go-backend/internal/domain/warehouse/service"
	"go-backend/internal/domain/wms/entity"
	"go-backend/internal/domain/wms/repository"
	"go-backend/internal/infrastructure/events"
	"go-backend/internal/infrastructure/logging"
)

// InstructionProcessingService 指令处理服务
type InstructionProcessingService struct {
	logger          logging.Logger
	eventPublisher  events.EventPublisher
	instructionRepo repository.HostInstructionRepository
	plcService      service.PLCService
}

var allowedStatusTransitions = map[entity.InstructionStatus]map[entity.InstructionStatus]bool{
	entity.InstructionStatusPending: {
		entity.InstructionStatusPending:   true,
		entity.InstructionStatusQueued:    true,
		entity.InstructionStatusCancelled: true,
	},
	entity.InstructionStatusQueued: {
		entity.InstructionStatusPending:   true,
		entity.InstructionStatusQueued:    true,
		entity.InstructionStatusExecuting: true,
		entity.InstructionStatusCancelled: true,
	},
	entity.InstructionStatusExecuting: {
		entity.InstructionStatusCancelled: true,
	},
	entity.InstructionStatusFailed: {
		entity.InstructionStatusPending:   true,
		entity.InstructionStatusQueued:    true,
		entity.InstructionStatusCancelled: true,
	},
	entity.InstructionStatusCancelled: {},
	entity.InstructionStatusCompleted: {},
}

// NewInstructionProcessingService 创建指令处理服务
func NewInstructionProcessingService(
	logger logging.Logger,
	eventPublisher events.EventPublisher,
	instructionRepo repository.HostInstructionRepository,
	plcService service.PLCService,
) *InstructionProcessingService {
	return &InstructionProcessingService{
		logger:          logger,
		eventPublisher:  eventPublisher,
		instructionRepo: instructionRepo,
		plcService:      plcService,
	}
}

// CreateInstructionCommand 创建指令命令
type CreateInstructionCommand struct {
	InstructionID     string                 `json:"instruction_id"`
	InstructionType   entity.InstructionType `json:"instruction_type" validate:"required"`
	InstructionName   string                 `json:"instruction_name"`
	Priority          int                    `json:"priority"`
	TrayCode          string                 `json:"tray_code"`
	GridID            int                    `json:"grid_id"`
	ItemCode          string                 `json:"item_code"`
	ItemName          string                 `json:"item_name"`
	SkuCode           string                 `json:"sku_code"`
	RequestedQuantity float64                `json:"requested_quantity"`
	ExportID          int                    `json:"export_id"`
	ExportCode        string                 `json:"export_code"`
	SourceLocation    string                 `json:"source_location"`
	TargetLocation    string                 `json:"target_location"`
	IsSimulation      bool                   `json:"is_simulation"`
	IsUrgent          bool                   `json:"is_urgent"`
	CreatedBy         string                 `json:"created_by"`
}

// CreateInstruction 保存一条来自 WMS/手动请求的新指令
// 1. 按请求构造 HostInstruction（默认状态 pending）
// 2. 立即持久化，随后将状态切换为 queued（兼容 Java 行为）
// 3. 返回最终入库后的实体
func (s *InstructionProcessingService) CreateInstruction(ctx context.Context, cmd *CreateInstructionCommand) (*entity.HostInstruction, error) {
	s.logger.Info(ctx, "创建指令", "type", cmd.InstructionType, "instruction_id", cmd.InstructionID)

	// 创建指令实体
	instruction := &entity.HostInstruction{
		InstructionID:     cmd.InstructionID,
		InstructionType:   cmd.InstructionType,
		InstructionName:   cmd.InstructionName,
		Priority:          cmd.Priority,
		TrayCode:          cmd.TrayCode,
		GridID:            cmd.GridID,
		ItemCode:          cmd.ItemCode,
		ItemName:          cmd.ItemName,
		SkuCode:           cmd.SkuCode,
		RequestedQuantity: cmd.RequestedQuantity,
		ExportID:          cmd.ExportID,
		ExportCode:        cmd.ExportCode,
		SourceLocation:    cmd.SourceLocation,
		TargetLocation:    cmd.TargetLocation,
		Status:            entity.InstructionStatusPending,
		IsSimulation:      cmd.IsSimulation,
		IsUrgent:          cmd.IsUrgent,
		CreatedBy:         cmd.CreatedBy,
		Source:            "api",
	}

	// 保存指令
	if err := s.instructionRepo.Save(ctx, instruction); err != nil {
		return nil, fmt.Errorf("保存指令失败: %w", err)
	}

	// 自动入队
	instruction.MarkAsQueued()
	if err := s.instructionRepo.Update(ctx, instruction); err != nil {
		s.logger.Warn(ctx, "更新指令状态失败", "error", err)
	}

	s.logger.Info(ctx, "指令创建成功", "id", instruction.ID, "instruction_id", instruction.InstructionID)

	// 发布指令创建事件
	// s.eventPublisher.Publish(ctx, &InstructionCreatedEvent{...})

	return instruction, nil
}

// ExecuteInstructionCommand 执行指令命令
type ExecuteInstructionCommand struct {
	InstructionID string `json:"instruction_id" validate:"required"`
	Operator      string `json:"operator"`
}

// ExecuteInstruction 将 pending/queued 指令切换为执行中
// - 用于手工派发或自动调度前状态变更
// - TODO: 后续接入 PLC 任务派发
func (s *InstructionProcessingService) ExecuteInstruction(ctx context.Context, cmd *ExecuteInstructionCommand) error {
	s.logger.Info(ctx, "执行指令", "instruction_id", cmd.InstructionID, "operator", cmd.Operator)

	// 查找指令
	instruction, err := s.instructionRepo.FindByInstructionID(ctx, cmd.InstructionID)
	if err != nil {
		return fmt.Errorf("查询指令失败: %w", err)
	}

	if instruction == nil {
		return fmt.Errorf("指令不存在")
	}

	// 检查指令状态
	if !instruction.IsPending() {
		return fmt.Errorf("指令状态不允许执行: %s", instruction.Status)
	}

	// 标记为执行中
	instruction.MarkAsExecuting()
	instruction.ExecutedOperator = cmd.Operator

	if err := s.instructionRepo.Update(ctx, instruction); err != nil {
		return fmt.Errorf("更新指令状态失败: %w", err)
	}

	// TODO: 提交到PLC服务执行
	// if s.plcService != nil {
	//     plcTask := convertInstructionToPLCTask(instruction)
	//     s.plcService.SubmitTask(ctx, plcTask)
	// }

	s.logger.Info(ctx, "指令开始执行", "instruction_id", cmd.InstructionID)

	return nil
}

// CompleteInstructionCommand 完成指令命令
type CompleteInstructionCommand struct {
	InstructionID  string  `json:"instruction_id" validate:"required"`
	ActualQuantity float64 `json:"actual_quantity"`
	Operator       string  `json:"operator"`
}

// UpdateInstructionCommand 更新指令命令
type UpdateInstructionCommand struct {
	InstructionID    string                    `json:"instruction_id" validate:"required"`
	Status           *entity.InstructionStatus `json:"status,omitempty"`
	Priority         *int                      `json:"priority,omitempty"`
	AssignedOperator *string                   `json:"assigned_operator,omitempty"`
	Notes            *string                   `json:"notes,omitempty"`
	UpdatedBy        string                    `json:"updated_by"`
}

// CompleteInstruction 标记指令执行完成并写入实际数量
func (s *InstructionProcessingService) CompleteInstruction(ctx context.Context, cmd *CompleteInstructionCommand) error {
	s.logger.Info(ctx, "完成指令", "instruction_id", cmd.InstructionID)

	// 查找指令
	instruction, err := s.instructionRepo.FindByInstructionID(ctx, cmd.InstructionID)
	if err != nil {
		return fmt.Errorf("查询指令失败: %w", err)
	}

	if instruction == nil {
		return fmt.Errorf("指令不存在")
	}

	// 标记为完成
	instruction.MarkAsCompleted()
	instruction.ActualQuantity = cmd.ActualQuantity
	instruction.ExecutedOperator = cmd.Operator

	if err := s.instructionRepo.Update(ctx, instruction); err != nil {
		return fmt.Errorf("更新指令状态失败: %w", err)
	}

	s.logger.Info(ctx, "指令完成", "instruction_id", cmd.InstructionID, "actual_quantity", cmd.ActualQuantity)

	// 发布指令完成事件
	// s.eventPublisher.Publish(ctx, &InstructionCompletedEvent{...})

	return nil
}

// FailInstructionCommand 指令失败命令
type FailInstructionCommand struct {
	InstructionID string `json:"instruction_id" validate:"required"`
	ErrorCode     string `json:"error_code" validate:"required"`
	ErrorMessage  string `json:"error_message" validate:"required"`
}

// FailInstruction 填写失败原因并记录失败时间
func (s *InstructionProcessingService) FailInstruction(ctx context.Context, cmd *FailInstructionCommand) error {
	s.logger.Info(ctx, "指令失败", "instruction_id", cmd.InstructionID, "error", cmd.ErrorMessage)

	// 查找指令
	instruction, err := s.instructionRepo.FindByInstructionID(ctx, cmd.InstructionID)
	if err != nil {
		return fmt.Errorf("查询指令失败: %w", err)
	}

	if instruction == nil {
		return fmt.Errorf("指令不存在")
	}

	// 标记为失败
	instruction.MarkAsFailed(cmd.ErrorCode, cmd.ErrorMessage)

	if err := s.instructionRepo.Update(ctx, instruction); err != nil {
		return fmt.Errorf("更新指令状态失败: %w", err)
	}

	s.logger.Warn(ctx, "指令失败", "instruction_id", cmd.InstructionID, "error_code", cmd.ErrorCode)

	return nil
}

// CancelInstruction 取消仍处于待执行阶段的指令
// 返回错误条件：未找到 / 状态不可取消
func (s *InstructionProcessingService) CancelInstruction(ctx context.Context, instructionID, operator string) error {
	s.logger.Info(ctx, "取消指令", "instruction_id", instructionID, "operator", operator)

	// 查找指令
	instruction, err := s.instructionRepo.FindByInstructionID(ctx, instructionID)
	if err != nil {
		return fmt.Errorf("查询指令失败: %w", err)
	}

	if instruction == nil {
		return fmt.Errorf("指令不存在")
	}

	// 只有待执行的指令可以取消
	if !instruction.IsPending() {
		return fmt.Errorf("指令状态不允许取消: %s", instruction.Status)
	}

	// 标记为取消
	instruction.MarkAsCancelled()
	instruction.UpdatedBy = operator

	if err := s.instructionRepo.Update(ctx, instruction); err != nil {
		return fmt.Errorf("更新指令状态失败: %w", err)
	}

	s.logger.Info(ctx, "指令已取消", "instruction_id", instructionID)

	return nil
}

// UpdateInstruction 更新队列指令的状态/优先级/指派人等字段
// - 针对后台配置面板上的编辑场景
// - 仅允许合法状态流转，持久化后返回最新实体
func (s *InstructionProcessingService) UpdateInstruction(ctx context.Context, cmd *UpdateInstructionCommand) (*entity.HostInstruction, error) {
	if cmd == nil {
		return nil, fmt.Errorf("无效的更新请求")
	}

	instruction, err := s.instructionRepo.FindByInstructionID(ctx, cmd.InstructionID)
	if err != nil {
		return nil, fmt.Errorf("查询指令失败: %w", err)
	}
	if instruction == nil {
		return nil, fmt.Errorf("指令不存在")
	}

	// 状态更新
	if cmd.Status != nil {
		target := *cmd.Status
		if !isStatusTransitionAllowed(instruction.Status, target) {
			return nil, fmt.Errorf("指令状态不允许从 %s 变更为 %s", instruction.Status, target)
		}
		if err := applyStatusChange(instruction, target); err != nil {
			return nil, err
		}
	}

	if cmd.Priority != nil {
		instruction.Priority = *cmd.Priority
	}
	if cmd.AssignedOperator != nil {
		instruction.AssignedOperator = *cmd.AssignedOperator
	}
	if cmd.Notes != nil {
		instruction.Notes = *cmd.Notes
	}
	if cmd.UpdatedBy != "" {
		instruction.UpdatedBy = cmd.UpdatedBy
	}

	if err := s.instructionRepo.Update(ctx, instruction); err != nil {
		return nil, fmt.Errorf("更新指令失败: %w", err)
	}

	s.logger.Info(ctx, "指令已更新",
		"instruction_id", instruction.InstructionID,
		"status", instruction.Status,
		"priority", instruction.Priority)

	return instruction, nil
}

// GetInstruction 获取指令详情
func (s *InstructionProcessingService) GetInstruction(ctx context.Context, instructionID string) (*entity.HostInstruction, error) {
	instruction, err := s.instructionRepo.FindByInstructionID(ctx, instructionID)
	if err != nil {
		return nil, fmt.Errorf("查询指令失败: %w", err)
	}

	if instruction == nil {
		return nil, fmt.Errorf("指令不存在")
	}

	return instruction, nil
}

// ListInstructionsQuery 指令列表查询
type ListInstructionsQuery struct {
	Type     *entity.InstructionType   `json:"type"`
	Status   *entity.InstructionStatus `json:"status"`
	TrayCode string                    `json:"tray_code"`
	ExportID *int                      `json:"export_id"`
	Page     int                       `json:"page" validate:"min=1"`
	PageSize int                       `json:"page_size" validate:"min=1,max=100"`
}

// ListInstructionsResult 指令列表结果
type ListInstructionsResult struct {
	Instructions []*entity.HostInstruction `json:"instructions"`
	Total        int64                     `json:"total"`
	Page         int                       `json:"page"`
	PageSize     int                       `json:"page_size"`
	TotalPages   int                       `json:"total_pages"`
}

// ListInstructions 分页/条件查询队列，保持与 Java 接口一致
func (s *InstructionProcessingService) ListInstructions(ctx context.Context, query *ListInstructionsQuery) (*ListInstructionsResult, error) {
	var instructions []*entity.HostInstruction
	var total int64
	var err error

	offset := (query.Page - 1) * query.PageSize

	// 根据查询条件过滤
	if query.Status != nil {
		// 按状态查询
		instructions, err = s.instructionRepo.FindByStatus(ctx, *query.Status)
		if err != nil {
			return nil, fmt.Errorf("查询指令列表失败: %w", err)
		}
		total = int64(len(instructions))

		// 手动分页
		start := offset
		end := offset + query.PageSize
		if start > len(instructions) {
			instructions = []*entity.HostInstruction{}
		} else {
			if end > len(instructions) {
				end = len(instructions)
			}
			instructions = instructions[start:end]
		}
	} else if query.TrayCode != "" {
		// 按托盘查询
		instructions, err = s.instructionRepo.FindByTrayCode(ctx, query.TrayCode)
		if err != nil {
			return nil, fmt.Errorf("查询指令列表失败: %w", err)
		}
		total = int64(len(instructions))

		// 手动分页
		start := offset
		end := offset + query.PageSize
		if start > len(instructions) {
			instructions = []*entity.HostInstruction{}
		} else {
			if end > len(instructions) {
				end = len(instructions)
			}
			instructions = instructions[start:end]
		}
	} else if query.ExportID != nil {
		// 按出口查询
		instructions, err = s.instructionRepo.FindByExportID(ctx, *query.ExportID)
		if err != nil {
			return nil, fmt.Errorf("查询指令列表失败: %w", err)
		}
		total = int64(len(instructions))

		// 手动分页
		start := offset
		end := offset + query.PageSize
		if start > len(instructions) {
			instructions = []*entity.HostInstruction{}
		} else {
			if end > len(instructions) {
				end = len(instructions)
			}
			instructions = instructions[start:end]
		}
	} else if query.Type != nil {
		// 按类型查询
		instructions, total, err = s.instructionRepo.ListByType(ctx, *query.Type, offset, query.PageSize)
		if err != nil {
			return nil, fmt.Errorf("查询指令列表失败: %w", err)
		}
	} else {
		// 查询所有
		instructions, total, err = s.instructionRepo.List(ctx, offset, query.PageSize)
		if err != nil {
			return nil, fmt.Errorf("查询指令列表失败: %w", err)
		}
	}

	totalPages := int(total) / query.PageSize
	if int(total)%query.PageSize > 0 {
		totalPages++
	}

	return &ListInstructionsResult{
		Instructions: instructions,
		Total:        total,
		Page:         query.Page,
		PageSize:     query.PageSize,
		TotalPages:   totalPages,
	}, nil
}

// GetPendingInstructions 获取待执行指令
func (s *InstructionProcessingService) GetPendingInstructions(ctx context.Context, limit int) ([]*entity.HostInstruction, error) {
	instructions, err := s.instructionRepo.FindPending(ctx, limit)
	if err != nil {
		return nil, fmt.Errorf("查询待执行指令失败: %w", err)
	}

	return instructions, nil
}

// GetInstructionStats 获取指令统计
type InstructionStats struct {
	PendingCount   int64 `json:"pending_count"`
	ExecutingCount int64 `json:"executing_count"`
	CompletedCount int64 `json:"completed_count"`
	FailedCount    int64 `json:"failed_count"`
}

// GetInstructionStats 汇总不同状态下的指令数量
func (s *InstructionProcessingService) GetInstructionStats(ctx context.Context) (*InstructionStats, error) {
	stats := &InstructionStats{}

	// 统计各状态数量
	pendingCount, err := s.instructionRepo.CountByStatus(ctx, entity.InstructionStatusPending)
	if err != nil {
		return nil, err
	}
	stats.PendingCount = pendingCount

	executingCount, err := s.instructionRepo.CountByStatus(ctx, entity.InstructionStatusExecuting)
	if err != nil {
		return nil, err
	}
	stats.ExecutingCount = executingCount

	completedCount, err := s.instructionRepo.CountByStatus(ctx, entity.InstructionStatusCompleted)
	if err != nil {
		return nil, err
	}
	stats.CompletedCount = completedCount

	failedCount, err := s.instructionRepo.CountByStatus(ctx, entity.InstructionStatusFailed)
	if err != nil {
		return nil, err
	}
	stats.FailedCount = failedCount

	return stats, nil
}

// CleanupOldInstructions 清理超过 daysOld 的历史指令以减小表数据量
func (s *InstructionProcessingService) CleanupOldInstructions(ctx context.Context, daysOld int) error {
	s.logger.Info(ctx, "清理旧指令", "days_old", daysOld)

	if err := s.instructionRepo.CleanupOldInstructions(ctx, daysOld); err != nil {
		return fmt.Errorf("清理旧指令失败: %w", err)
	}

	s.logger.Info(ctx, "旧指令清理完成")
	return nil
}

// RetryInstruction 重试失败的指令
func (s *InstructionProcessingService) RetryInstruction(ctx context.Context, instructionID, operator string) error {
	s.logger.Info(ctx, "重试指令", "instruction_id", instructionID)

	// 查找指令
	instruction, err := s.instructionRepo.FindByInstructionID(ctx, instructionID)
	if err != nil {
		return fmt.Errorf("查询指令失败: %w", err)
	}

	if instruction == nil {
		return fmt.Errorf("指令不存在")
	}

	// 检查是否可以重试
	if !instruction.CanRetry() {
		return fmt.Errorf("指令不可重试: 状态=%s, 重试次数=%d/%d",
			instruction.Status, instruction.RetryCount, instruction.MaxRetries)
	}

	// 增加重试次数并重新入队
	instruction.IncrementRetry()
	instruction.MarkAsQueued()
	instruction.UpdatedBy = operator

	if err := s.instructionRepo.Update(ctx, instruction); err != nil {
		return fmt.Errorf("更新指令失败: %w", err)
	}

	s.logger.Info(ctx, "指令已重试", "instruction_id", instructionID, "retry_count", instruction.RetryCount)

	return nil
}

// DeleteInstruction 彻底移除一条失败/已取消的指令
// - 用于运维清理或重新导入
func (s *InstructionProcessingService) DeleteInstruction(ctx context.Context, instructionID string) error {
	instruction, err := s.instructionRepo.FindByInstructionID(ctx, instructionID)
	if err != nil {
		return fmt.Errorf("查询指令失败: %w", err)
	}
	if instruction == nil {
		return fmt.Errorf("指令不存在")
	}

	if err := s.instructionRepo.Delete(ctx, instruction.ID); err != nil {
		return fmt.Errorf("删除指令失败: %w", err)
	}

	s.logger.Info(ctx, "指令已删除", "instruction_id", instructionID)
	return nil
}

func isStatusTransitionAllowed(from, to entity.InstructionStatus) bool {
	if from == to {
		return true
	}
	alloweds, ok := allowedStatusTransitions[from]
	if !ok {
		return false
	}
	return alloweds[to]
}

func applyStatusChange(instruction *entity.HostInstruction, target entity.InstructionStatus) error {
	switch target {
	case entity.InstructionStatusPending:
		instruction.ResetToPending()
	case entity.InstructionStatusQueued:
		instruction.MarkAsQueued()
	case entity.InstructionStatusExecuting:
		if !instruction.IsPending() {
			return fmt.Errorf("仅待执行状态的指令可以标记为执行中")
		}
		instruction.MarkAsExecuting()
	case entity.InstructionStatusCancelled:
		instruction.MarkAsCancelled()
	default:
		return fmt.Errorf("暂不支持的状态更新: %s", target)
	}
	return nil
}
