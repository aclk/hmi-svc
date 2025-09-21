package service

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"

	"go-backend/internal/domain/task/entity"
	"go-backend/internal/domain/task/repository"
	"go-backend/internal/shared/types"
	"go-backend/pkg/errors"
)

// TaskService 任务服务接口
type TaskService interface {
	// 任务生命周期管理
	CreateTask(ctx context.Context, req *CreateTaskRequest) (*entity.Task, error)
	GetTask(ctx context.Context, taskID string) (*entity.Task, error)
	GetTaskByNumber(ctx context.Context, taskNumber string) (*entity.Task, error)
	UpdateTask(ctx context.Context, taskID string, req *UpdateTaskRequest) (*entity.Task, error)
	DeleteTask(ctx context.Context, taskID string) error

	// 任务状态管理
	StartTask(ctx context.Context, taskID, operatorID string) error
	PauseTask(ctx context.Context, taskID, reason string) error
	ResumeTask(ctx context.Context, taskID, operatorID string) error
	CompleteTask(ctx context.Context, taskID string, req *CompleteTaskRequest) error
	FailTask(ctx context.Context, taskID, reason string) error
	CancelTask(ctx context.Context, taskID, reason string) error

	// 任务分配和调度
	AssignTask(ctx context.Context, taskID, operatorID string) error
	AssignTasksToOperator(ctx context.Context, operatorID string, maxTasks int) ([]*entity.Task, error)
	GetNextTask(ctx context.Context, workStation string) (*entity.Task, error)
	ReassignTask(ctx context.Context, taskID, newOperatorID string) error

	// 任务查询
	ListTasks(ctx context.Context, filter repository.TaskFilter) ([]*entity.Task, error)
	ListTasksWithPagination(ctx context.Context, filter repository.TaskFilter, page, size int) ([]*entity.Task, int64, error)
	GetTasksByOperator(ctx context.Context, operatorID string) ([]*entity.Task, error)
	GetActiveTasksByWorkStation(ctx context.Context, workStation string) ([]*entity.Task, error)
	GetOverdueTasks(ctx context.Context) ([]*entity.Task, error)

	// LED指引管理
	ActivateLEDGuidance(ctx context.Context, taskID string) error
	DeactivateLEDGuidance(ctx context.Context, taskID string) error
	UpdateLEDGuidance(ctx context.Context, taskID string, guidance entity.LEDGuidance) error

	// 批量操作
	CreateTasksBatch(ctx context.Context, requests []*CreateTaskRequest) ([]*entity.Task, error)
	CancelTasksByOrder(ctx context.Context, orderID, reason string) (int, error)
	CancelTasksByWave(ctx context.Context, waveID, reason string) (int, error)

	// 统计和性能
	GetTaskStatistics(ctx context.Context, filter repository.TaskFilter) (*repository.TaskStatistics, error)
	GetPerformanceMetrics(ctx context.Context, startTime, endTime time.Time) (*repository.PerformanceMetrics, error)
	GetOperatorPerformance(ctx context.Context, operatorID string, startTime, endTime time.Time) (*repository.OperatorPerformance, error)

	// 队列管理
	CreateQueue(ctx context.Context, req *CreateQueueRequest) (*entity.TaskQueue, error)
	GetQueue(ctx context.Context, queueID string) (*entity.TaskQueue, error)
	UpdateQueue(ctx context.Context, queueID string, req *UpdateQueueRequest) (*entity.TaskQueue, error)
	DeleteQueue(ctx context.Context, queueID string) error
	GetQueuesByWorkStation(ctx context.Context, workStation string) ([]*entity.TaskQueue, error)

	// 执行记录管理
	StartExecution(ctx context.Context, taskID string, req *StartExecutionRequest) (*entity.TaskExecution, error)
	UpdateExecution(ctx context.Context, executionID string, req *UpdateExecutionRequest) (*entity.TaskExecution, error)
	CompleteExecution(ctx context.Context, executionID string, result entity.ExecutionResult) error
	GetExecutionsByTask(ctx context.Context, taskID string) ([]*entity.TaskExecution, error)
}

// taskServiceImpl 任务服务实现
type taskServiceImpl struct {
	taskRepo repository.TaskRepository
	logger   types.Logger
	eventBus types.EventBus
}

// NewTaskService 创建任务服务实例
func NewTaskService(
	taskRepo repository.TaskRepository,
	logger types.Logger,
	eventBus types.EventBus,
) TaskService {
	return &taskServiceImpl{
		taskRepo: taskRepo,
		logger:   logger,
		eventBus: eventBus,
	}
}

// 任务生命周期管理

func (s *taskServiceImpl) CreateTask(ctx context.Context, req *CreateTaskRequest) (*entity.Task, error) {
	// 验证请求
	if err := req.Validate(); err != nil {
		return nil, errors.ValidationError("", err.Error())
	}

	// 生成任务ID和编号
	taskID := uuid.New().String()
	taskNumber := s.generateTaskNumber(req.TaskType)

	// 创建任务实体
	task := &entity.Task{
		ID:              taskID,
		TaskNumber:      taskNumber,
		TaskType:        req.TaskType,
		Priority:        req.Priority,
		Status:          entity.TaskStatusCreated,
		OrderID:         req.OrderID,
		OrderLineID:     req.OrderLineID,
		WaveID:          req.WaveID,
		ItemCode:        req.ItemCode,
		ItemName:        req.ItemName,
		ItemBarcode:     req.ItemBarcode,
		RequestedQty:    req.RequestedQty,
		UnitOfMeasure:   req.UnitOfMeasure,
		SourceLocation:  req.SourceLocation,
		TargetLocation:  req.TargetLocation,
		WorkStation:     req.WorkStation,
		Instructions:    req.Instructions,
		EstimatedTime:   req.EstimatedTime,
		DueDate:         req.DueDate,
		Verification:    req.Verification,
		LEDGuidance:     req.LEDGuidance,
		CreatedAt:       time.Now(),
		CreatedBy:       req.CreatedBy,
		UpdatedAt:       time.Now(),
		Version:         1,
		Metadata:        req.Metadata,
	}

	// 验证任务数据
	if err := task.Validate(); err != nil {
		return nil, errors.ValidationError("", err.Error())
	}

	// 保存任务
	if err := s.taskRepo.Create(ctx, task); err != nil {
		s.logger.Error("Failed to create task", "error", err, "task_id", taskID)
		return nil, errors.InternalError("Failed to create task")
	}

	// 发布任务创建事件
	s.publishTaskEvent(ctx, "task.created", task)

	s.logger.Info("Task created successfully", "task_id", taskID, "task_number", taskNumber)
	return task, nil
}

func (s *taskServiceImpl) GetTask(ctx context.Context, taskID string) (*entity.Task, error) {
	task, err := s.taskRepo.GetByID(ctx, taskID)
	if err != nil {
		if err.Error() == "record not found" {
			return nil, errors.NotFound("Task")
		}
		return nil, errors.InternalError("Failed to get task")
	}
	return task, nil
}

func (s *taskServiceImpl) GetTaskByNumber(ctx context.Context, taskNumber string) (*entity.Task, error) {
	task, err := s.taskRepo.GetByTaskNumber(ctx, taskNumber)
	if err != nil {
		if err.Error() == "record not found" {
			return nil, errors.NotFound("Task")
		}
		return nil, errors.InternalError("Failed to get task")
	}
	return task, nil
}

func (s *taskServiceImpl) UpdateTask(ctx context.Context, taskID string, req *UpdateTaskRequest) (*entity.Task, error) {
	// 获取现有任务
	task, err := s.GetTask(ctx, taskID)
	if err != nil {
		return nil, err
	}

	// 检查任务是否可以更新
	if !s.canUpdateTask(task) {
		return nil, errors.ValidationError("", "Task cannot be updated in current status")
	}

	// 应用更新
	s.applyTaskUpdates(task, req)

	// 验证更新后的任务
	if err := task.Validate(); err != nil {
		return nil, errors.ValidationError("", err.Error())
	}

	// 保存更新
	if err := s.taskRepo.Update(ctx, task); err != nil {
		s.logger.Error("Failed to update task", "error", err, "task_id", taskID)
		return nil, errors.InternalError("Failed to update task")
	}

	// 发布任务更新事件
	s.publishTaskEvent(ctx, "task.updated", task)

	s.logger.Info("Task updated successfully", "task_id", taskID)
	return task, nil
}

func (s *taskServiceImpl) DeleteTask(ctx context.Context, taskID string) error {
	// 获取任务
	task, err := s.GetTask(ctx, taskID)
	if err != nil {
		return err
	}

	// 检查任务是否可以删除
	if !s.canDeleteTask(task) {
		return errors.ValidationError("", "Task cannot be deleted in current status")
	}

	// 删除任务
	if err := s.taskRepo.Delete(ctx, taskID); err != nil {
		s.logger.Error("Failed to delete task", "error", err, "task_id", taskID)
		return errors.InternalError("Failed to delete task")
	}

	// 发布任务删除事件
	s.publishTaskEvent(ctx, "task.deleted", task)

	s.logger.Info("Task deleted successfully", "task_id", taskID)
	return nil
}

// 任务状态管理

func (s *taskServiceImpl) StartTask(ctx context.Context, taskID, operatorID string) error {
	task, err := s.GetTask(ctx, taskID)
	if err != nil {
		return err
	}

	if err := task.Start(operatorID); err != nil {
		return errors.ValidationError("", err.Error())
	}

	if err := s.taskRepo.Update(ctx, task); err != nil {
		return errors.InternalError("Failed to start task")
	}

	s.publishTaskEvent(ctx, "task.started", task)
	s.logger.Info("Task started", "task_id", taskID, "operator_id", operatorID)
	return nil
}

func (s *taskServiceImpl) PauseTask(ctx context.Context, taskID, reason string) error {
	task, err := s.GetTask(ctx, taskID)
	if err != nil {
		return err
	}

	if err := task.Pause(reason); err != nil {
		return errors.ValidationError("", err.Error())
	}

	if err := s.taskRepo.Update(ctx, task); err != nil {
		return errors.InternalError("Failed to pause task")
	}

	s.publishTaskEvent(ctx, "task.paused", task)
	s.logger.Info("Task paused", "task_id", taskID, "reason", reason)
	return nil
}

func (s *taskServiceImpl) ResumeTask(ctx context.Context, taskID, operatorID string) error {
	task, err := s.GetTask(ctx, taskID)
	if err != nil {
		return err
	}

	if err := task.Resume(operatorID); err != nil {
		return errors.ValidationError("", err.Error())
	}

	if err := s.taskRepo.Update(ctx, task); err != nil {
		return errors.InternalError("Failed to resume task")
	}

	s.publishTaskEvent(ctx, "task.resumed", task)
	s.logger.Info("Task resumed", "task_id", taskID, "operator_id", operatorID)
	return nil
}

func (s *taskServiceImpl) CompleteTask(ctx context.Context, taskID string, req *CompleteTaskRequest) error {
	task, err := s.GetTask(ctx, taskID)
	if err != nil {
		return err
	}

	if err := task.Complete(req.ActualQty, req.Notes); err != nil {
		return errors.ValidationError("", err.Error())
	}

	// 更新验证信息
	if req.VerificationData != nil {
		task.Verification.VerificationData = req.VerificationData
		task.Verification.VerifiedBy = &req.OperatorID
		now := time.Now()
		task.Verification.VerifiedAt = &now
	}

	if err := s.taskRepo.Update(ctx, task); err != nil {
		return errors.InternalError("Failed to complete task")
	}

	s.publishTaskEvent(ctx, "task.completed", task)
	s.logger.Info("Task completed", "task_id", taskID, "actual_qty", req.ActualQty)
	return nil
}

func (s *taskServiceImpl) FailTask(ctx context.Context, taskID, reason string) error {
	task, err := s.GetTask(ctx, taskID)
	if err != nil {
		return err
	}

	if err := task.Fail(reason); err != nil {
		return errors.ValidationError("", err.Error())
	}

	if err := s.taskRepo.Update(ctx, task); err != nil {
		return errors.InternalError("Failed to fail task")
	}

	s.publishTaskEvent(ctx, "task.failed", task)
	s.logger.Info("Task failed", "task_id", taskID, "reason", reason)
	return nil
}

func (s *taskServiceImpl) CancelTask(ctx context.Context, taskID, reason string) error {
	task, err := s.GetTask(ctx, taskID)
	if err != nil {
		return err
	}

	if err := task.Cancel(reason); err != nil {
		return errors.ValidationError("", err.Error())
	}

	if err := s.taskRepo.Update(ctx, task); err != nil {
		return errors.InternalError("Failed to cancel task")
	}

	s.publishTaskEvent(ctx, "task.cancelled", task)
	s.logger.Info("Task cancelled", "task_id", taskID, "reason", reason)
	return nil
}

// 任务分配和调度

func (s *taskServiceImpl) AssignTask(ctx context.Context, taskID, operatorID string) error {
	task, err := s.GetTask(ctx, taskID)
	if err != nil {
		return err
	}

	if task.Status != entity.TaskStatusQueued && task.Status != entity.TaskStatusCreated {
		return errors.ValidationError("", "Task cannot be assigned in current status")
	}

	task.Status = entity.TaskStatusAssigned
	task.AssignedTo = &operatorID
	task.UpdatedAt = time.Now()
	task.Version++

	if err := s.taskRepo.Update(ctx, task); err != nil {
		return errors.InternalError("Failed to assign task")
	}

	s.publishTaskEvent(ctx, "task.assigned", task)
	s.logger.Info("Task assigned", "task_id", taskID, "operator_id", operatorID)
	return nil
}

func (s *taskServiceImpl) AssignTasksToOperator(ctx context.Context, operatorID string, maxTasks int) ([]*entity.Task, error) {
	// 获取待分配的任务（按优先级排序）
	filter := repository.TaskFilter{
		Status: &[]entity.TaskStatus{entity.TaskStatusQueued, entity.TaskStatusCreated}[0],
	}

	tasks, _, err := s.taskRepo.ListWithPagination(ctx, filter, 0, maxTasks)
	if err != nil {
		return nil, errors.InternalError("Failed to get tasks for assignment")
	}

	var assignedTasks []*entity.Task
	for _, task := range tasks {
		if err := s.AssignTask(ctx, task.ID, operatorID); err != nil {
			s.logger.Warn("Failed to assign task", "task_id", task.ID, "error", err)
			continue
		}
		assignedTasks = append(assignedTasks, task)
	}

	return assignedTasks, nil
}

func (s *taskServiceImpl) GetNextTask(ctx context.Context, workStation string) (*entity.Task, error) {
	tasks, err := s.taskRepo.GetPendingTasksByPriority(ctx, workStation)
	if err != nil {
		return nil, errors.InternalError("Failed to get next task")
	}

	if len(tasks) == 0 {
		return nil, errors.NotFound("No pending tasks available")
	}

	return tasks[0], nil
}

func (s *taskServiceImpl) ReassignTask(ctx context.Context, taskID, newOperatorID string) error {
	task, err := s.GetTask(ctx, taskID)
	if err != nil {
		return err
	}

	if task.Status != entity.TaskStatusAssigned {
		return errors.ValidationError("", "Only assigned tasks can be reassigned")
	}

	oldOperatorID := ""
	if task.AssignedTo != nil {
		oldOperatorID = *task.AssignedTo
	}

	task.AssignedTo = &newOperatorID
	task.UpdatedAt = time.Now()
	task.Version++

	if err := s.taskRepo.Update(ctx, task); err != nil {
		return errors.InternalError("Failed to reassign task")
	}

	s.publishTaskEvent(ctx, "task.reassigned", task)
	s.logger.Info("Task reassigned", "task_id", taskID, "old_operator", oldOperatorID, "new_operator", newOperatorID)
	return nil
}

// 任务查询

func (s *taskServiceImpl) ListTasks(ctx context.Context, filter repository.TaskFilter) ([]*entity.Task, error) {
	tasks, err := s.taskRepo.List(ctx, filter)
	if err != nil {
		return nil, errors.InternalError("Failed to list tasks")
	}
	return tasks, nil
}

func (s *taskServiceImpl) ListTasksWithPagination(ctx context.Context, filter repository.TaskFilter, page, size int) ([]*entity.Task, int64, error) {
	offset := (page - 1) * size
	tasks, total, err := s.taskRepo.ListWithPagination(ctx, filter, offset, size)
	if err != nil {
		return nil, 0, errors.InternalError("Failed to list tasks with pagination")
	}
	return tasks, total, nil
}

func (s *taskServiceImpl) GetTasksByOperator(ctx context.Context, operatorID string) ([]*entity.Task, error) {
	tasks, err := s.taskRepo.GetByOperator(ctx, operatorID)
	if err != nil {
		return nil, errors.InternalError("Failed to get tasks by operator")
	}
	return tasks, nil
}

func (s *taskServiceImpl) GetActiveTasksByWorkStation(ctx context.Context, workStation string) ([]*entity.Task, error) {
	tasks, err := s.taskRepo.GetActiveTasksByWorkStation(ctx, workStation)
	if err != nil {
		return nil, errors.InternalError("Failed to get active tasks by work station")
	}
	return tasks, nil
}

func (s *taskServiceImpl) GetOverdueTasks(ctx context.Context) ([]*entity.Task, error) {
	tasks, err := s.taskRepo.GetOverdueTasks(ctx)
	if err != nil {
		return nil, errors.InternalError("Failed to get overdue tasks")
	}
	return tasks, nil
}

// LED指引管理

func (s *taskServiceImpl) ActivateLEDGuidance(ctx context.Context, taskID string) error {
	task, err := s.GetTask(ctx, taskID)
	if err != nil {
		return err
	}

	if err := task.ActivateLEDGuidance(); err != nil {
		return errors.ValidationError("", err.Error())
	}

	if err := s.taskRepo.Update(ctx, task); err != nil {
		return errors.InternalError("Failed to activate LED guidance")
	}

	s.logger.Info("LED guidance activated", "task_id", taskID)
	return nil
}

func (s *taskServiceImpl) DeactivateLEDGuidance(ctx context.Context, taskID string) error {
	task, err := s.GetTask(ctx, taskID)
	if err != nil {
		return err
	}

	if err := task.DeactivateLEDGuidance(); err != nil {
		return errors.ValidationError("", err.Error())
	}

	if err := s.taskRepo.Update(ctx, task); err != nil {
		return errors.InternalError("Failed to deactivate LED guidance")
	}

	s.logger.Info("LED guidance deactivated", "task_id", taskID)
	return nil
}

func (s *taskServiceImpl) UpdateLEDGuidance(ctx context.Context, taskID string, guidance entity.LEDGuidance) error {
	task, err := s.GetTask(ctx, taskID)
	if err != nil {
		return err
	}

	task.LEDGuidance = guidance
	task.UpdatedAt = time.Now()
	task.Version++

	if err := s.taskRepo.Update(ctx, task); err != nil {
		return errors.InternalError("Failed to update LED guidance")
	}

	s.logger.Info("LED guidance updated", "task_id", taskID)
	return nil
}

// 批量操作

func (s *taskServiceImpl) CreateTasksBatch(ctx context.Context, requests []*CreateTaskRequest) ([]*entity.Task, error) {
	var tasks []*entity.Task

	for _, req := range requests {
		task, err := s.CreateTask(ctx, req)
		if err != nil {
			s.logger.Error("Failed to create task in batch", "error", err, "item_code", req.ItemCode)
			continue
		}
		tasks = append(tasks, task)
	}

	return tasks, nil
}

func (s *taskServiceImpl) CancelTasksByOrder(ctx context.Context, orderID, reason string) (int, error) {
	tasks, err := s.taskRepo.GetByOrderID(ctx, orderID)
	if err != nil {
		return 0, errors.InternalError("Failed to get tasks by order ID")
	}

	count := 0
	for _, task := range tasks {
		if task.Status == entity.TaskStatusCompleted || task.Status == entity.TaskStatusCancelled {
			continue
		}

		if err := s.CancelTask(ctx, task.ID, reason); err != nil {
			s.logger.Error("Failed to cancel task", "task_id", task.ID, "error", err)
			continue
		}
		count++
	}

	return count, nil
}

func (s *taskServiceImpl) CancelTasksByWave(ctx context.Context, waveID, reason string) (int, error) {
	tasks, err := s.taskRepo.GetByWaveID(ctx, waveID)
	if err != nil {
		return 0, errors.InternalError("Failed to get tasks by wave ID")
	}

	count := 0
	for _, task := range tasks {
		if task.Status == entity.TaskStatusCompleted || task.Status == entity.TaskStatusCancelled {
			continue
		}

		if err := s.CancelTask(ctx, task.ID, reason); err != nil {
			s.logger.Error("Failed to cancel task", "task_id", task.ID, "error", err)
			continue
		}
		count++
	}

	return count, nil
}

// 统计和性能

func (s *taskServiceImpl) GetTaskStatistics(ctx context.Context, filter repository.TaskFilter) (*repository.TaskStatistics, error) {
	stats, err := s.taskRepo.GetTaskStatistics(ctx, filter)
	if err != nil {
		return nil, errors.InternalError("Failed to get task statistics")
	}
	return stats, nil
}

func (s *taskServiceImpl) GetPerformanceMetrics(ctx context.Context, startTime, endTime time.Time) (*repository.PerformanceMetrics, error) {
	metrics, err := s.taskRepo.GetPerformanceMetrics(ctx, startTime, endTime)
	if err != nil {
		return nil, errors.InternalError("Failed to get performance metrics")
	}
	return metrics, nil
}

func (s *taskServiceImpl) GetOperatorPerformance(ctx context.Context, operatorID string, startTime, endTime time.Time) (*repository.OperatorPerformance, error) {
	perf, err := s.taskRepo.GetOperatorPerformance(ctx, operatorID, startTime, endTime)
	if err != nil {
		return nil, errors.InternalError("Failed to get operator performance")
	}
	return perf, nil
}

// 队列管理

func (s *taskServiceImpl) CreateQueue(ctx context.Context, req *CreateQueueRequest) (*entity.TaskQueue, error) {
	queue := &entity.TaskQueue{
		ID:             uuid.New().String(),
		Name:           req.Name,
		QueueType:      req.QueueType,
		Priority:       req.Priority,
		MaxConcurrency: req.MaxConcurrency,
		WorkStation:    req.WorkStation,
		Status:         entity.QueueStatusActive,
		CreatedAt:      time.Now(),
		UpdatedAt:      time.Now(),
	}

	if err := s.taskRepo.CreateQueue(ctx, queue); err != nil {
		return nil, errors.InternalError("Failed to create queue")
	}

	return queue, nil
}

func (s *taskServiceImpl) GetQueue(ctx context.Context, queueID string) (*entity.TaskQueue, error) {
	queue, err := s.taskRepo.GetQueueByID(ctx, queueID)
	if err != nil {
		if err.Error() == "record not found" {
			return nil, errors.NotFound("Queue")
		}
		return nil, errors.InternalError("Failed to get queue")
	}
	return queue, nil
}

func (s *taskServiceImpl) UpdateQueue(ctx context.Context, queueID string, req *UpdateQueueRequest) (*entity.TaskQueue, error) {
	queue, err := s.GetQueue(ctx, queueID)
	if err != nil {
		return nil, err
	}

	// 应用更新
	if req.Name != nil {
		queue.Name = *req.Name
	}
	if req.Priority != nil {
		queue.Priority = *req.Priority
	}
	if req.MaxConcurrency != nil {
		queue.MaxConcurrency = *req.MaxConcurrency
	}
	if req.Status != nil {
		queue.Status = *req.Status
	}

	queue.UpdatedAt = time.Now()

	if err := s.taskRepo.UpdateQueue(ctx, queue); err != nil {
		return nil, errors.InternalError("Failed to update queue")
	}

	return queue, nil
}

func (s *taskServiceImpl) DeleteQueue(ctx context.Context, queueID string) error {
	if err := s.taskRepo.DeleteQueue(ctx, queueID); err != nil {
		return errors.InternalError("Failed to delete queue")
	}
	return nil
}

func (s *taskServiceImpl) GetQueuesByWorkStation(ctx context.Context, workStation string) ([]*entity.TaskQueue, error) {
	queues, err := s.taskRepo.GetQueuesByWorkStation(ctx, workStation)
	if err != nil {
		return nil, errors.InternalError("Failed to get queues by work station")
	}
	return queues, nil
}

// 执行记录管理

func (s *taskServiceImpl) StartExecution(ctx context.Context, taskID string, req *StartExecutionRequest) (*entity.TaskExecution, error) {
	execution := &entity.TaskExecution{
		ID:            uuid.New().String(),
		TaskID:        taskID,
		ExecutionStep: req.ExecutionStep,
		StepName:      req.StepName,
		StepType:      req.StepType,
		Status:        entity.ExecStatusExecuting,
		StartedAt:     time.Now(),
		OperatorID:    req.OperatorID,
		UpdatedAt:     time.Now(),
	}

	if err := s.taskRepo.CreateExecution(ctx, execution); err != nil {
		return nil, errors.InternalError("Failed to start execution")
	}

	return execution, nil
}

func (s *taskServiceImpl) UpdateExecution(ctx context.Context, executionID string, req *UpdateExecutionRequest) (*entity.TaskExecution, error) {
	// 这里需要先实现 GetExecutionByID 方法
	// 为了简化，暂时返回 nil
	return nil, errors.InternalError("Not implemented")
}

func (s *taskServiceImpl) CompleteExecution(ctx context.Context, executionID string, result entity.ExecutionResult) error {
	// 这里需要先实现 GetExecutionByID 方法
	// 为了简化，暂时返回错误
	return errors.InternalError("Not implemented")
}

func (s *taskServiceImpl) GetExecutionsByTask(ctx context.Context, taskID string) ([]*entity.TaskExecution, error) {
	executions, err := s.taskRepo.GetExecutionsByTaskID(ctx, taskID)
	if err != nil {
		return nil, errors.InternalError("Failed to get executions by task")
	}
	return executions, nil
}

// 辅助方法

func (s *taskServiceImpl) generateTaskNumber(taskType entity.TaskType) string {
	timestamp := time.Now().Format("20060102150405")
	return fmt.Sprintf("%s-%s", strings.ToUpper(string(taskType)), timestamp)
}

func (s *taskServiceImpl) canUpdateTask(task *entity.Task) bool {
	// 已完成、已取消、失败的任务不能更新
	return task.Status != entity.TaskStatusCompleted &&
		task.Status != entity.TaskStatusCancelled &&
		task.Status != entity.TaskStatusFailed
}

func (s *taskServiceImpl) canDeleteTask(task *entity.Task) bool {
	// 只有创建状态和排队状态的任务可以删除
	return task.Status == entity.TaskStatusCreated ||
		task.Status == entity.TaskStatusQueued
}

func (s *taskServiceImpl) applyTaskUpdates(task *entity.Task, req *UpdateTaskRequest) {
	if req.Priority != nil {
		task.Priority = *req.Priority
	}
	if req.Instructions != nil {
		task.Instructions = *req.Instructions
	}
	if req.DueDate != nil {
		task.DueDate = req.DueDate
	}
	if req.EstimatedTime != nil {
		task.EstimatedTime = *req.EstimatedTime
	}
	if req.Metadata != nil {
		task.Metadata = req.Metadata
	}

	task.UpdatedAt = time.Now()
	task.Version++
}

func (s *taskServiceImpl) publishTaskEvent(ctx context.Context, eventType string, task *entity.Task) {
	if s.eventBus != nil {
		event := map[string]interface{}{
			"type":        eventType,
			"task_id":     task.ID,
			"task_number": task.TaskNumber,
			"status":      task.Status,
			"timestamp":   time.Now(),
		}
		s.eventBus.Publish(ctx, eventType, event)
	}
}