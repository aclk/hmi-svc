package service

import (
	"context"
	"fmt"
	"math/rand"
	"time"

	"go-backend/internal/domain/warehouse/entity"
	"go-backend/internal/domain/warehouse/repository"
)

// PLCService PLC服务接口
type PLCService interface {
	// SubmitTask 提交PLC任务
	SubmitTask(ctx context.Context, task *entity.PLCTask) error

	// GetTaskStatus 获取任务状态
	GetTaskStatus(ctx context.Context, taskID string) (*entity.PLCTask, error)

	// CancelTask 取消任务
	CancelTask(ctx context.Context, taskID string) error

	// ProcessPendingTasks 处理待执行任务（由后台调度器调用）
	ProcessPendingTasks(ctx context.Context, limit int) error
}

// PLCServiceImpl PLC服务实现
type PLCServiceImpl struct {
	taskRepo      repository.PLCTaskRepository
	simulationMode bool // 模拟模式标志
}

// NewPLCService 创建PLC服务
func NewPLCService(taskRepo repository.PLCTaskRepository, simulationMode bool) PLCService {
	return &PLCServiceImpl{
		taskRepo:      taskRepo,
		simulationMode: simulationMode,
	}
}

// SubmitTask 提交PLC任务
func (s *PLCServiceImpl) SubmitTask(ctx context.Context, task *entity.PLCTask) error {
	// 设置模拟模式标志
	task.Simulation = s.simulationMode

	// 保存任务到数据库
	if err := s.taskRepo.Save(ctx, task); err != nil {
		return fmt.Errorf("保存PLC任务失败: %w", err)
	}

	// 立即标记为已入队
	task.MarkAsQueued()
	if err := s.taskRepo.Update(ctx, task); err != nil {
		return fmt.Errorf("更新任务状态失败: %w", err)
	}

	return nil
}

// GetTaskStatus 获取任务状态
func (s *PLCServiceImpl) GetTaskStatus(ctx context.Context, taskID string) (*entity.PLCTask, error) {
	task, err := s.taskRepo.FindByTaskID(ctx, taskID)
	if err != nil {
		return nil, fmt.Errorf("查询任务失败: %w", err)
	}
	if task == nil {
		return nil, fmt.Errorf("任务不存在: %s", taskID)
	}
	return task, nil
}

// CancelTask 取消任务
func (s *PLCServiceImpl) CancelTask(ctx context.Context, taskID string) error {
	task, err := s.taskRepo.FindByTaskID(ctx, taskID)
	if err != nil {
		return fmt.Errorf("查询任务失败: %w", err)
	}
	if task == nil {
		return fmt.Errorf("任务不存在: %s", taskID)
	}

	// 只有待执行或已入队的任务可以取消
	if !task.IsPending() {
		return fmt.Errorf("任务状态不允许取消: %s", task.Status)
	}

	if err := s.taskRepo.UpdateStatus(ctx, taskID, entity.PLCTaskStatusCancelled); err != nil {
		return fmt.Errorf("取消任务失败: %w", err)
	}

	return nil
}

// ProcessPendingTasks 处理待执行任务（由后台调度器调用）
func (s *PLCServiceImpl) ProcessPendingTasks(ctx context.Context, limit int) error {
	// 获取待执行任务（按优先级排序）
	tasks, err := s.taskRepo.FindPending(ctx, limit)
	if err != nil {
		return fmt.Errorf("查询待执行任务失败: %w", err)
	}

	// 处理每个任务
	for _, task := range tasks {
		if err := s.executeTask(ctx, task); err != nil {
			// 记录错误但继续处理其他任务
			task.MarkAsFailed("EXEC_ERROR", err.Error())
			_ = s.taskRepo.Update(ctx, task)
		}
	}

	return nil
}

// executeTask 执行单个任务
func (s *PLCServiceImpl) executeTask(ctx context.Context, task *entity.PLCTask) error {
	// 标记为执行中
	task.MarkAsExecuting()
	if err := s.taskRepo.Update(ctx, task); err != nil {
		return fmt.Errorf("更新任务状态失败: %w", err)
	}

	// 根据模式选择执行方式
	if s.simulationMode || task.Simulation {
		return s.executeSimulatedTask(ctx, task)
	} else {
		return s.executeRealTask(ctx, task)
	}
}

// executeSimulatedTask 执行模拟任务
func (s *PLCServiceImpl) executeSimulatedTask(ctx context.Context, task *entity.PLCTask) error {
	// 模拟执行延迟
	duration := s.getSimulatedDuration(task.TaskType)
	task.EstimatedTime = int(duration.Seconds())

	// 模拟进度更新
	go func() {
		steps := 10
		for i := 1; i <= steps; i++ {
			time.Sleep(duration / time.Duration(steps))

			progress := i * 10
			task.UpdateProgress(progress)

			// 每次更新进度到数据库
			_ = s.taskRepo.UpdateProgress(context.Background(), task.TaskID, progress)

			if i == steps {
				// 模拟成功或失败（95%成功率）
				if rand.Float64() < 0.95 {
					task.MarkAsCompleted()
					task.PLCResponse = s.generateSimulatedResponse(task)
				} else {
					task.MarkAsFailed("SIM_ERROR", "模拟执行失败")
				}
				_ = s.taskRepo.Update(context.Background(), task)
			}
		}
	}()

	return nil
}

// executeRealTask 执行真实PLC任务
func (s *PLCServiceImpl) executeRealTask(ctx context.Context, task *entity.PLCTask) error {
	// TODO: 实现真实PLC通信逻辑
	// 1. 连接到PLC (Modbus TCP)
	// 2. 发送任务指令
	// 3. 监听PLC响应
	// 4. 更新任务状态和进度

	return fmt.Errorf("真实PLC执行尚未实现")
}

// getSimulatedDuration 获取模拟执行时长
func (s *PLCServiceImpl) getSimulatedDuration(taskType entity.PLCTaskType) time.Duration {
	baseDuration := map[entity.PLCTaskType]time.Duration{
		entity.PLCTaskTypeMoveTray:    10 * time.Second,
		entity.PLCTaskTypeInbound:     8 * time.Second,
		entity.PLCTaskTypeOutbound:    8 * time.Second,
		entity.PLCTaskTypePickup:      5 * time.Second,
		entity.PLCTaskTypePutdown:     5 * time.Second,
		entity.PLCTaskTypeEmergency:   1 * time.Second,
		entity.PLCTaskTypeMaintenance: 30 * time.Second,
	}

	base := baseDuration[taskType]
	if base == 0 {
		base = 10 * time.Second
	}

	// 添加随机波动 (±20%)
	variation := float64(base) * 0.2 * (rand.Float64() - 0.5)
	return base + time.Duration(variation)
}

// generateSimulatedResponse 生成模拟响应数据
func (s *PLCServiceImpl) generateSimulatedResponse(task *entity.PLCTask) string {
	responseTemplate := map[entity.PLCTaskType]string{
		entity.PLCTaskTypeMoveTray: fmt.Sprintf(
			`{"status":"success","tray_code":"%s","source":"%s","target":"%s","timestamp":"%s"}`,
			task.TrayCode, task.SourceLocation, task.TargetLocation, time.Now().Format(time.RFC3339),
		),
		entity.PLCTaskTypeInbound: fmt.Sprintf(
			`{"status":"success","grid_code":"%s","item_code":"%s","quantity":%d,"timestamp":"%s"}`,
			task.GridCode, task.ItemCode, task.Quantity, time.Now().Format(time.RFC3339),
		),
		entity.PLCTaskTypeOutbound: fmt.Sprintf(
			`{"status":"success","grid_code":"%s","export_id":%d,"quantity":%d,"timestamp":"%s"}`,
			task.GridCode, task.ExportID, task.Quantity, time.Now().Format(time.RFC3339),
		),
		entity.PLCTaskTypePickup: fmt.Sprintf(
			`{"status":"success","location":"%s","tray_code":"%s","timestamp":"%s"}`,
			task.SourceLocation, task.TrayCode, time.Now().Format(time.RFC3339),
		),
		entity.PLCTaskTypePutdown: fmt.Sprintf(
			`{"status":"success","location":"%s","tray_code":"%s","timestamp":"%s"}`,
			task.TargetLocation, task.TrayCode, time.Now().Format(time.RFC3339),
		),
	}

	response := responseTemplate[task.TaskType]
	if response == "" {
		response = fmt.Sprintf(`{"status":"success","task_id":"%s","timestamp":"%s"}`, task.TaskID, time.Now().Format(time.RFC3339))
	}

	return response
}
