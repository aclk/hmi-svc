package service

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"

	taskentity "go-backend/internal/domain/task/entity"
	taskservice "go-backend/internal/domain/task/service"
	"go-backend/internal/domain/workflow/entity"
	"go-backend/internal/shared/types"
	"go-backend/pkg/errors"
)

// WorkflowService 工作流服务接口
type WorkflowService interface {
	// 拣货工作流
	CreatePickWorkflow(ctx context.Context, req *CreatePickWorkflowRequest) (*entity.PickWorkflow, error)
	GetPickWorkflow(ctx context.Context, workflowID string) (*entity.PickWorkflow, error)
	StartPickWorkflow(ctx context.Context, workflowID, operatorID string) error
	CompletePickStep(ctx context.Context, workflowID, stepID string, req *CompletePickStepRequest) error
	SkipPickStep(ctx context.Context, workflowID, stepID, reason string) error
	PausePickWorkflow(ctx context.Context, workflowID, reason string) error
	ResumePickWorkflow(ctx context.Context, workflowID, operatorID string) error

	// 上架工作流
	CreatePutWorkflow(ctx context.Context, req *CreatePutWorkflowRequest) (*entity.PutWorkflow, error)
	GetPutWorkflow(ctx context.Context, workflowID string) (*entity.PutWorkflow, error)
	StartPutWorkflow(ctx context.Context, workflowID, operatorID string) error
	CompletePutStep(ctx context.Context, workflowID, stepID string, req *CompletePutStepRequest) error
	OptimizePutLocation(ctx context.Context, workflowID, stepID string) (*taskentity.TaskLocation, error)
	ValidatePutLocation(ctx context.Context, workflowID, stepID string, location *taskentity.TaskLocation) error
	PausePutWorkflow(ctx context.Context, workflowID, reason string) error
	ResumePutWorkflow(ctx context.Context, workflowID, operatorID string) error

	// 工作流管理
	ListActiveWorkflows(ctx context.Context, workStation string) ([]WorkflowInfo, error)
	GetWorkflowsByOperator(ctx context.Context, operatorID string) ([]WorkflowInfo, error)
	AssignWorkflow(ctx context.Context, workflowID, operatorID string) error

	// LED指引控制
	ActivateLEDGuidance(ctx context.Context, workflowID string) error
	DeactivateLEDGuidance(ctx context.Context, workflowID string) error

	// 异常处理
	ReportException(ctx context.Context, workflowID string, req *ReportExceptionRequest) error
	ResolveException(ctx context.Context, workflowID, exceptionID, resolution, resolvedBy string) error
	GetWorkflowExceptions(ctx context.Context, workflowID string) ([]entity.WorkflowException, error)

	// 统计和报告
	GetWorkflowStatistics(ctx context.Context, filter WorkflowStatisticsFilter) (*WorkflowStatistics, error)
	GetOperatorPerformance(ctx context.Context, operatorID string, startTime, endTime time.Time) (*OperatorWorkflowPerformance, error)
}

// workflowServiceImpl 工作流服务实现
type workflowServiceImpl struct {
	pickRepo    PickWorkflowRepository
	putRepo     PutWorkflowRepository
	taskService taskservice.TaskService
	logger      types.Logger
	eventBus    types.EventBus
}

// NewWorkflowService 创建工作流服务实例 (Mock)
func NewWorkflowService() WorkflowService {
	return &workflowServiceImpl{
		// Mock implementation
	}
}

// 拣货工作流实现

func (s *workflowServiceImpl) CreatePickWorkflow(ctx context.Context, req *CreatePickWorkflowRequest) (*entity.PickWorkflow, error) {
	if err := req.Validate(); err != nil {
		return nil, errors.ValidationError("", err.Error())
	}

	workflowID := uuid.New().String()
	workflowNumber := s.generateWorkflowNumber("PICK")

	// 创建拣货步骤
	pickSteps := make([]entity.PickStep, 0, len(req.PickItems))
	totalQty := 0

	for i, item := range req.PickItems {
		stepID := uuid.New().String()

		// 创建关联的任务
		taskReq := &taskservice.CreateTaskRequest{
			TaskType:        taskentity.TaskTypePick,
			Priority:        taskentity.PriorityNormal,
			ItemCode:        item.ItemCode,
			ItemName:        item.ItemName,
			ItemBarcode:     item.ItemBarcode,
			RequestedQty:    item.RequestedQty,
			UnitOfMeasure:   item.UnitOfMeasure,
			SourceLocation:  item.SourceLocation,
			WorkStation:     req.WorkStation,
			Instructions:    item.Instructions,
			EstimatedTime:   item.EstimatedTime,
			Verification:    taskentity.TaskVerification{
				Required:        true,
				BarcodeRequired: true,
				PhotoRequired:   false,
			},
			LEDGuidance:     item.LEDGuidance,
			CreatedBy:       req.CreatedBy,
		}

		task, err := s.taskService.CreateTask(ctx, taskReq)
		if err != nil {
			s.logger.Error("Failed to create task for pick step", "error", err)
			return nil, errors.InternalError("Failed to create pick workflow")
		}

		pickStep := entity.PickStep{
			StepID:           stepID,
			TaskID:           task.ID,
			Sequence:         i + 1,
			Status:           entity.StepStatusPending,
			ItemCode:         item.ItemCode,
			ItemName:         item.ItemName,
			ItemBarcode:      item.ItemBarcode,
			RequestedQty:     item.RequestedQty,
			UnitOfMeasure:    item.UnitOfMeasure,
			SourceLocation:   item.SourceLocation,
			TargetContainer:  item.TargetContainer,
			LEDGuidance:      item.LEDGuidance,
			Verification:     item.Verification,
		}

		pickSteps = append(pickSteps, pickStep)
		totalQty += item.RequestedQty
	}

	workflow := &entity.PickWorkflow{
		ID:                  workflowID,
		WorkflowNumber:      workflowNumber,
		OrderID:             req.OrderID,
		WaveID:              req.WaveID,
		Priority:            req.Priority,
		Status:              entity.WorkflowStatusCreated,
		WorkStation:         req.WorkStation,
		PickSteps:           pickSteps,
		CurrentStepIndex:    -1, // 未开始
		TotalSteps:          len(pickSteps),
		TotalItems:          len(pickSteps),
		TotalQty:            totalQty,
		CreatedAt:           time.Now(),
		EstimatedDuration:   req.EstimatedDuration,
		RequireVerification: req.RequireVerification,
		QualityCheckPoints:  req.QualityCheckPoints,
		CreatedBy:           req.CreatedBy,
		UpdatedAt:           time.Now(),
		Version:             1,
		Metadata:            req.Metadata,
	}

	if err := workflow.Validate(); err != nil {
		return nil, errors.ValidationError("", err.Error())
	}

	if err := s.pickRepo.Create(ctx, workflow); err != nil {
		s.logger.Error("Failed to create pick workflow", "error", err)
		return nil, errors.InternalError("Failed to create pick workflow")
	}

	s.publishWorkflowEvent(ctx, "pick_workflow.created", workflow.ID)
	s.logger.Info("Pick workflow created", "workflow_id", workflowID, "order_id", req.OrderID)

	return workflow, nil
}

func (s *workflowServiceImpl) GetPickWorkflow(ctx context.Context, workflowID string) (*entity.PickWorkflow, error) {
	workflow, err := s.pickRepo.GetByID(ctx, workflowID)
	if err != nil {
		if err.Error() == "record not found" {
			return nil, errors.NotFound("Pick workflow")
		}
		return nil, errors.InternalError("Failed to get pick workflow")
	}
	return workflow, nil
}

func (s *workflowServiceImpl) StartPickWorkflow(ctx context.Context, workflowID, operatorID string) error {
	workflow, err := s.GetPickWorkflow(ctx, workflowID)
	if err != nil {
		return err
	}

	if err := workflow.Start(operatorID); err != nil {
		return errors.ValidationError("", err.Error())
	}

	if err := s.pickRepo.Update(ctx, workflow); err != nil {
		return errors.InternalError("Failed to start pick workflow")
	}

	// 启动第一个任务
	if len(workflow.PickSteps) > 0 {
		firstStep := workflow.PickSteps[0]
		if err := s.taskService.StartTask(ctx, firstStep.TaskID, operatorID); err != nil {
			s.logger.Warn("Failed to start first task", "task_id", firstStep.TaskID, "error", err)
		}
	}

	s.publishWorkflowEvent(ctx, "pick_workflow.started", workflowID)
	s.logger.Info("Pick workflow started", "workflow_id", workflowID, "operator_id", operatorID)

	return nil
}

func (s *workflowServiceImpl) CompletePickStep(ctx context.Context, workflowID, stepID string, req *CompletePickStepRequest) error {
	workflow, err := s.GetPickWorkflow(ctx, workflowID)
	if err != nil {
		return err
	}

	if err := workflow.CompleteStep(stepID, req.PickedQty, req.Verification); err != nil {
		return errors.ValidationError("", err.Error())
	}

	// 完成关联的任务
	var taskID string
	for _, step := range workflow.PickSteps {
		if step.StepID == stepID {
			taskID = step.TaskID
			break
		}
	}

	if taskID != "" {
		completeTaskReq := &taskservice.CompleteTaskRequest{
			ActualQty:        req.PickedQty,
			Notes:            req.Notes,
			OperatorID:       *workflow.OperatorID,
			VerificationData: req.VerificationData,
		}
		if err := s.taskService.CompleteTask(ctx, taskID, completeTaskReq); err != nil {
			s.logger.Warn("Failed to complete task", "task_id", taskID, "error", err)
		}
	}

	if err := s.pickRepo.Update(ctx, workflow); err != nil {
		return errors.InternalError("Failed to update pick workflow")
	}

	// 启动下一个任务（如果有）
	if workflow.CurrentStepIndex < len(workflow.PickSteps) && workflow.Status == entity.WorkflowStatusInProgress {
		nextStep := workflow.PickSteps[workflow.CurrentStepIndex]
		if err := s.taskService.StartTask(ctx, nextStep.TaskID, *workflow.OperatorID); err != nil {
			s.logger.Warn("Failed to start next task", "task_id", nextStep.TaskID, "error", err)
		}
	}

	s.publishWorkflowEvent(ctx, "pick_workflow.step_completed", workflowID)
	if workflow.Status == entity.WorkflowStatusCompleted {
		s.publishWorkflowEvent(ctx, "pick_workflow.completed", workflowID)
	}

	return nil
}

func (s *workflowServiceImpl) SkipPickStep(ctx context.Context, workflowID, stepID, reason string) error {
	workflow, err := s.GetPickWorkflow(ctx, workflowID)
	if err != nil {
		return err
	}

	if err := workflow.SkipStep(stepID, reason); err != nil {
		return errors.ValidationError("", err.Error())
	}

	if err := s.pickRepo.Update(ctx, workflow); err != nil {
		return errors.InternalError("Failed to update pick workflow")
	}

	s.publishWorkflowEvent(ctx, "pick_workflow.step_skipped", workflowID)
	return nil
}

func (s *workflowServiceImpl) PausePickWorkflow(ctx context.Context, workflowID, reason string) error {
	workflow, err := s.GetPickWorkflow(ctx, workflowID)
	if err != nil {
		return err
	}

	if err := workflow.Pause(reason); err != nil {
		return errors.ValidationError("", err.Error())
	}

	if err := s.pickRepo.Update(ctx, workflow); err != nil {
		return errors.InternalError("Failed to pause pick workflow")
	}

	s.publishWorkflowEvent(ctx, "pick_workflow.paused", workflowID)
	return nil
}

func (s *workflowServiceImpl) ResumePickWorkflow(ctx context.Context, workflowID, operatorID string) error {
	workflow, err := s.GetPickWorkflow(ctx, workflowID)
	if err != nil {
		return err
	}

	if err := workflow.Resume(operatorID); err != nil {
		return errors.ValidationError("", err.Error())
	}

	if err := s.pickRepo.Update(ctx, workflow); err != nil {
		return errors.InternalError("Failed to resume pick workflow")
	}

	s.publishWorkflowEvent(ctx, "pick_workflow.resumed", workflowID)
	return nil
}

// 上架工作流实现

func (s *workflowServiceImpl) CreatePutWorkflow(ctx context.Context, req *CreatePutWorkflowRequest) (*entity.PutWorkflow, error) {
	if err := req.Validate(); err != nil {
		return nil, errors.ValidationError("", err.Error())
	}

	workflowID := uuid.New().String()
	workflowNumber := s.generateWorkflowNumber("PUT")

	// 创建上架步骤
	putSteps := make([]entity.PutStep, 0, len(req.PutItems))
	totalQty := 0

	for i, item := range req.PutItems {
		stepID := uuid.New().String()

		// 创建关联的任务
		taskReq := &taskservice.CreateTaskRequest{
			TaskType:        taskentity.TaskTypePut,
			Priority:        taskentity.PriorityNormal,
			ItemCode:        item.ItemCode,
			ItemName:        item.ItemName,
			ItemBarcode:     item.ItemBarcode,
			RequestedQty:    item.RequestedQty,
			UnitOfMeasure:   item.UnitOfMeasure,
			TargetLocation:  &item.TargetLocation,
			WorkStation:     req.WorkStation,
			Instructions:    item.Instructions,
			EstimatedTime:   item.EstimatedTime,
			Verification:    taskentity.TaskVerification{
				Required:        true,
				BarcodeRequired: true,
				PhotoRequired:   false,
			},
			LEDGuidance:     item.LEDGuidance,
			CreatedBy:       req.CreatedBy,
		}

		task, err := s.taskService.CreateTask(ctx, taskReq)
		if err != nil {
			s.logger.Error("Failed to create task for put step", "error", err)
			return nil, errors.InternalError("Failed to create put workflow")
		}

		putStep := entity.PutStep{
			StepID:          stepID,
			TaskID:          task.ID,
			Sequence:        i + 1,
			Status:          entity.StepStatusPending,
			ItemCode:        item.ItemCode,
			ItemName:        item.ItemName,
			ItemBarcode:     item.ItemBarcode,
			RequestedQty:    item.RequestedQty,
			UnitOfMeasure:   item.UnitOfMeasure,
			SourceContainer: item.SourceContainer,
			TargetLocation:  item.TargetLocation,
			StorageStrategy: item.StorageStrategy,
			PlacementRules:  item.PlacementRules,
			LEDGuidance:     item.LEDGuidance,
			Verification:    entity.PutVerification{
				LocationRequired: true,
				BarcodeRequired:  true,
				PhotoRequired:    false,
			},
		}

		putSteps = append(putSteps, putStep)
		totalQty += item.RequestedQty
	}

	workflow := &entity.PutWorkflow{
		ID:                  workflowID,
		WorkflowNumber:      workflowNumber,
		ReceiptID:           req.ReceiptID,
		WaveID:              req.WaveID,
		Priority:            req.Priority,
		Status:              entity.WorkflowStatusCreated,
		WorkStation:         req.WorkStation,
		PutSteps:            putSteps,
		CurrentStepIndex:    -1, // 未开始
		TotalSteps:          len(putSteps),
		TotalItems:          len(putSteps),
		TotalQty:            totalQty,
		CreatedAt:           time.Now(),
		EstimatedDuration:   req.EstimatedDuration,
		RequireVerification: req.RequireVerification,
		QualityCheckPoints:  req.QualityCheckPoints,
		CreatedBy:           req.CreatedBy,
		UpdatedAt:           time.Now(),
		Version:             1,
		Metadata:            req.Metadata,
	}

	if err := workflow.Validate(); err != nil {
		return nil, errors.ValidationError("", err.Error())
	}

	if err := s.putRepo.Create(ctx, workflow); err != nil {
		s.logger.Error("Failed to create put workflow", "error", err)
		return nil, errors.InternalError("Failed to create put workflow")
	}

	s.publishWorkflowEvent(ctx, "put_workflow.created", workflow.ID)
	s.logger.Info("Put workflow created", "workflow_id", workflowID, "receipt_id", req.ReceiptID)

	return workflow, nil
}

func (s *workflowServiceImpl) GetPutWorkflow(ctx context.Context, workflowID string) (*entity.PutWorkflow, error) {
	workflow, err := s.putRepo.GetByID(ctx, workflowID)
	if err != nil {
		if err.Error() == "record not found" {
			return nil, errors.NotFound("Put workflow")
		}
		return nil, errors.InternalError("Failed to get put workflow")
	}
	return workflow, nil
}

func (s *workflowServiceImpl) StartPutWorkflow(ctx context.Context, workflowID, operatorID string) error {
	workflow, err := s.GetPutWorkflow(ctx, workflowID)
	if err != nil {
		return err
	}

	if err := workflow.Start(operatorID); err != nil {
		return errors.ValidationError("", err.Error())
	}

	if err := s.putRepo.Update(ctx, workflow); err != nil {
		return errors.InternalError("Failed to start put workflow")
	}

	// 启动第一个任务
	if len(workflow.PutSteps) > 0 {
		firstStep := workflow.PutSteps[0]
		if err := s.taskService.StartTask(ctx, firstStep.TaskID, operatorID); err != nil {
			s.logger.Warn("Failed to start first task", "task_id", firstStep.TaskID, "error", err)
		}
	}

	s.publishWorkflowEvent(ctx, "put_workflow.started", workflowID)
	s.logger.Info("Put workflow started", "workflow_id", workflowID, "operator_id", operatorID)

	return nil
}

func (s *workflowServiceImpl) CompletePutStep(ctx context.Context, workflowID, stepID string, req *CompletePutStepRequest) error {
	workflow, err := s.GetPutWorkflow(ctx, workflowID)
	if err != nil {
		return err
	}

	if err := workflow.CompleteStep(stepID, req.PutQty, req.ActualLocation, req.Verification); err != nil {
		return errors.ValidationError("", err.Error())
	}

	// 完成关联的任务
	var taskID string
	for _, step := range workflow.PutSteps {
		if step.StepID == stepID {
			taskID = step.TaskID
			break
		}
	}

	if taskID != "" {
		completeTaskReq := &taskservice.CompleteTaskRequest{
			ActualQty:        req.PutQty,
			Notes:            req.Notes,
			OperatorID:       *workflow.OperatorID,
			VerificationData: req.VerificationData,
		}
		if err := s.taskService.CompleteTask(ctx, taskID, completeTaskReq); err != nil {
			s.logger.Warn("Failed to complete task", "task_id", taskID, "error", err)
		}
	}

	if err := s.putRepo.Update(ctx, workflow); err != nil {
		return errors.InternalError("Failed to update put workflow")
	}

	// 启动下一个任务（如果有）
	if workflow.CurrentStepIndex < len(workflow.PutSteps) && workflow.Status == entity.WorkflowStatusInProgress {
		nextStep := workflow.PutSteps[workflow.CurrentStepIndex]
		if err := s.taskService.StartTask(ctx, nextStep.TaskID, *workflow.OperatorID); err != nil {
			s.logger.Warn("Failed to start next task", "task_id", nextStep.TaskID, "error", err)
		}
	}

	s.publishWorkflowEvent(ctx, "put_workflow.step_completed", workflowID)
	if workflow.Status == entity.WorkflowStatusCompleted {
		s.publishWorkflowEvent(ctx, "put_workflow.completed", workflowID)
	}

	return nil
}

func (s *workflowServiceImpl) OptimizePutLocation(ctx context.Context, workflowID, stepID string) (*taskentity.TaskLocation, error) {
	workflow, err := s.GetPutWorkflow(ctx, workflowID)
	if err != nil {
		return nil, err
	}

	location, err := workflow.OptimizeStorageLocation(stepID)
	if err != nil {
		return nil, errors.ValidationError("", err.Error())
	}

	return location, nil
}

func (s *workflowServiceImpl) ValidatePutLocation(ctx context.Context, workflowID, stepID string, location *taskentity.TaskLocation) error {
	workflow, err := s.GetPutWorkflow(ctx, workflowID)
	if err != nil {
		return err
	}

	if err := workflow.ValidateStorageLocation(stepID, location); err != nil {
		return errors.ValidationError("", err.Error())
	}

	return nil
}

func (s *workflowServiceImpl) PausePutWorkflow(ctx context.Context, workflowID, reason string) error {
	workflow, err := s.GetPutWorkflow(ctx, workflowID)
	if err != nil {
		return err
	}

	if err := workflow.Pause(reason); err != nil {
		return errors.ValidationError("", err.Error())
	}

	if err := s.putRepo.Update(ctx, workflow); err != nil {
		return errors.InternalError("Failed to pause put workflow")
	}

	s.publishWorkflowEvent(ctx, "put_workflow.paused", workflowID)
	return nil
}

func (s *workflowServiceImpl) ResumePutWorkflow(ctx context.Context, workflowID, operatorID string) error {
	workflow, err := s.GetPutWorkflow(ctx, workflowID)
	if err != nil {
		return err
	}

	if err := workflow.Resume(operatorID); err != nil {
		return errors.ValidationError("", err.Error())
	}

	if err := s.putRepo.Update(ctx, workflow); err != nil {
		return errors.InternalError("Failed to resume put workflow")
	}

	s.publishWorkflowEvent(ctx, "put_workflow.resumed", workflowID)
	return nil
}

// 通用工作流管理

func (s *workflowServiceImpl) ListActiveWorkflows(ctx context.Context, workStation string) ([]WorkflowInfo, error) {
	var workflows []WorkflowInfo

	// 获取活跃的拣货工作流
	pickWorkflows, err := s.pickRepo.GetActiveByWorkStation(ctx, workStation)
	if err != nil {
		return nil, errors.InternalError("Failed to get active pick workflows")
	}

	for _, workflow := range pickWorkflows {
		workflows = append(workflows, WorkflowInfo{
			ID:               workflow.ID,
			WorkflowNumber:   workflow.WorkflowNumber,
			Type:             "pick",
			Status:           string(workflow.Status),
			Priority:         int(workflow.Priority),
			OperatorID:       workflow.OperatorID,
			Progress:         workflow.GetProgress(),
			EstimatedDuration: workflow.EstimatedDuration,
			CreatedAt:        workflow.CreatedAt,
		})
	}

	// 获取活跃的上架工作流
	putWorkflows, err := s.putRepo.GetActiveByWorkStation(ctx, workStation)
	if err != nil {
		return nil, errors.InternalError("Failed to get active put workflows")
	}

	for _, workflow := range putWorkflows {
		workflows = append(workflows, WorkflowInfo{
			ID:               workflow.ID,
			WorkflowNumber:   workflow.WorkflowNumber,
			Type:             "put",
			Status:           string(workflow.Status),
			Priority:         int(workflow.Priority),
			OperatorID:       workflow.OperatorID,
			Progress:         workflow.GetProgress(),
			EstimatedDuration: workflow.EstimatedDuration,
			CreatedAt:        workflow.CreatedAt,
		})
	}

	return workflows, nil
}

func (s *workflowServiceImpl) GetWorkflowsByOperator(ctx context.Context, operatorID string) ([]WorkflowInfo, error) {
	var workflows []WorkflowInfo

	// 获取操作员的拣货工作流
	pickWorkflows, err := s.pickRepo.GetByOperator(ctx, operatorID)
	if err != nil {
		return nil, errors.InternalError("Failed to get operator pick workflows")
	}

	for _, workflow := range pickWorkflows {
		workflows = append(workflows, WorkflowInfo{
			ID:               workflow.ID,
			WorkflowNumber:   workflow.WorkflowNumber,
			Type:             "pick",
			Status:           string(workflow.Status),
			Priority:         int(workflow.Priority),
			OperatorID:       workflow.OperatorID,
			Progress:         workflow.GetProgress(),
			EstimatedDuration: workflow.EstimatedDuration,
			CreatedAt:        workflow.CreatedAt,
		})
	}

	// 获取操作员的上架工作流
	putWorkflows, err := s.putRepo.GetByOperator(ctx, operatorID)
	if err != nil {
		return nil, errors.InternalError("Failed to get operator put workflows")
	}

	for _, workflow := range putWorkflows {
		workflows = append(workflows, WorkflowInfo{
			ID:               workflow.ID,
			WorkflowNumber:   workflow.WorkflowNumber,
			Type:             "put",
			Status:           string(workflow.Status),
			Priority:         int(workflow.Priority),
			OperatorID:       workflow.OperatorID,
			Progress:         workflow.GetProgress(),
			EstimatedDuration: workflow.EstimatedDuration,
			CreatedAt:        workflow.CreatedAt,
		})
	}

	return workflows, nil
}

func (s *workflowServiceImpl) AssignWorkflow(ctx context.Context, workflowID, operatorID string) error {
	// 尝试分配拣货工作流
	if pickWorkflow, err := s.pickRepo.GetByID(ctx, workflowID); err == nil {
		if pickWorkflow.Status != entity.WorkflowStatusCreated {
			return errors.ValidationError("", "Pick workflow cannot be assigned in current status")
		}

		pickWorkflow.Status = entity.WorkflowStatusAssigned
		pickWorkflow.OperatorID = &operatorID
		pickWorkflow.UpdatedAt = time.Now()
		pickWorkflow.Version++

		if err := s.pickRepo.Update(ctx, pickWorkflow); err != nil {
			return errors.InternalError("Failed to assign pick workflow")
		}

		s.publishWorkflowEvent(ctx, "pick_workflow.assigned", workflowID)
		return nil
	}

	// 尝试分配上架工作流
	if putWorkflow, err := s.putRepo.GetByID(ctx, workflowID); err == nil {
		if putWorkflow.Status != entity.WorkflowStatusCreated {
			return errors.ValidationError("", "Put workflow cannot be assigned in current status")
		}

		putWorkflow.Status = entity.WorkflowStatusAssigned
		putWorkflow.OperatorID = &operatorID
		putWorkflow.UpdatedAt = time.Now()
		putWorkflow.Version++

		if err := s.putRepo.Update(ctx, putWorkflow); err != nil {
			return errors.InternalError("Failed to assign put workflow")
		}

		s.publishWorkflowEvent(ctx, "put_workflow.assigned", workflowID)
		return nil
	}

	return errors.NotFound("Workflow")
}

// LED指引控制

func (s *workflowServiceImpl) ActivateLEDGuidance(ctx context.Context, workflowID string) error {
	// 尝试激活拣货工作流LED
	if pickWorkflow, err := s.pickRepo.GetByID(ctx, workflowID); err == nil {
		if err := pickWorkflow.ActivateLEDGuidance(); err != nil {
			return errors.ValidationError("", err.Error())
		}

		if err := s.pickRepo.Update(ctx, pickWorkflow); err != nil {
			return errors.InternalError("Failed to activate LED guidance")
		}
		return nil
	}

	// 尝试激活上架工作流LED
	if putWorkflow, err := s.putRepo.GetByID(ctx, workflowID); err == nil {
		if err := putWorkflow.ActivateLEDGuidance(); err != nil {
			return errors.ValidationError("", err.Error())
		}

		if err := s.putRepo.Update(ctx, putWorkflow); err != nil {
			return errors.InternalError("Failed to activate LED guidance")
		}
		return nil
	}

	return errors.NotFound("Workflow")
}

func (s *workflowServiceImpl) DeactivateLEDGuidance(ctx context.Context, workflowID string) error {
	// 工作流LED指引会在步骤完成时自动关闭
	// 这里可以实现手动关闭逻辑
	return nil
}

// 异常处理

func (s *workflowServiceImpl) ReportException(ctx context.Context, workflowID string, req *ReportExceptionRequest) error {
	// 尝试在拣货工作流中报告异常
	if pickWorkflow, err := s.pickRepo.GetByID(ctx, workflowID); err == nil {
		if err := pickWorkflow.AddException(req.Type, req.Severity, req.Message, req.StepID); err != nil {
			return errors.ValidationError("", err.Error())
		}

		if err := s.pickRepo.Update(ctx, pickWorkflow); err != nil {
			return errors.InternalError("Failed to report exception")
		}

		s.publishWorkflowEvent(ctx, "workflow.exception_reported", workflowID)
		return nil
	}

	// 尝试在上架工作流中报告异常
	if putWorkflow, err := s.putRepo.GetByID(ctx, workflowID); err == nil {
		exception := entity.WorkflowException{
			ExceptionID: fmt.Sprintf("exc-%d", time.Now().UnixNano()),
			Type:        req.Type,
			Severity:    req.Severity,
			Message:     req.Message,
			StepID:      req.StepID,
			Status:      entity.ExceptionStatusOpen,
			OccurredAt:  time.Now(),
			ReportedBy:  req.ReportedBy,
		}

		putWorkflow.Exceptions = append(putWorkflow.Exceptions, exception)
		putWorkflow.UpdatedAt = time.Now()
		putWorkflow.Version++

		if err := s.putRepo.Update(ctx, putWorkflow); err != nil {
			return errors.InternalError("Failed to report exception")
		}

		s.publishWorkflowEvent(ctx, "workflow.exception_reported", workflowID)
		return nil
	}

	return errors.NotFound("Workflow")
}

func (s *workflowServiceImpl) ResolveException(ctx context.Context, workflowID, exceptionID, resolution, resolvedBy string) error {
	// 尝试在拣货工作流中解决异常
	if pickWorkflow, err := s.pickRepo.GetByID(ctx, workflowID); err == nil {
		if err := pickWorkflow.ResolveException(exceptionID, resolution, resolvedBy); err != nil {
			return errors.ValidationError("", err.Error())
		}

		if err := s.pickRepo.Update(ctx, pickWorkflow); err != nil {
			return errors.InternalError("Failed to resolve exception")
		}

		s.publishWorkflowEvent(ctx, "workflow.exception_resolved", workflowID)
		return nil
	}

	// 尝试在上架工作流中解决异常
	if putWorkflow, err := s.putRepo.GetByID(ctx, workflowID); err == nil {
		for i := range putWorkflow.Exceptions {
			if putWorkflow.Exceptions[i].ExceptionID == exceptionID {
				putWorkflow.Exceptions[i].Status = entity.ExceptionStatusResolved
				putWorkflow.Exceptions[i].Resolution = resolution
				putWorkflow.Exceptions[i].ResolvedBy = &resolvedBy
				now := time.Now()
				putWorkflow.Exceptions[i].ResolvedAt = &now
				putWorkflow.UpdatedAt = now
				putWorkflow.Version++

				if err := s.putRepo.Update(ctx, putWorkflow); err != nil {
					return errors.InternalError("Failed to resolve exception")
				}

				s.publishWorkflowEvent(ctx, "workflow.exception_resolved", workflowID)
				return nil
			}
		}
		return errors.NotFound("Exception")
	}

	return errors.NotFound("Workflow")
}

func (s *workflowServiceImpl) GetWorkflowExceptions(ctx context.Context, workflowID string) ([]entity.WorkflowException, error) {
	// 尝试获取拣货工作流异常
	if pickWorkflow, err := s.pickRepo.GetByID(ctx, workflowID); err == nil {
		return pickWorkflow.Exceptions, nil
	}

	// 尝试获取上架工作流异常
	if putWorkflow, err := s.putRepo.GetByID(ctx, workflowID); err == nil {
		return putWorkflow.Exceptions, nil
	}

	return nil, errors.NotFound("Workflow")
}

// 统计和报告

func (s *workflowServiceImpl) GetWorkflowStatistics(ctx context.Context, filter WorkflowStatisticsFilter) (*WorkflowStatistics, error) {
	// 这里应该实现统计逻辑
	// 简化实现
	return &WorkflowStatistics{
		TotalWorkflows:    0,
		CompletedWorkflows: 0,
		InProgressWorkflows: 0,
		FailedWorkflows:   0,
		AverageCompletionTime: 0,
		CreatedAt:         time.Now(),
	}, nil
}

func (s *workflowServiceImpl) GetOperatorPerformance(ctx context.Context, operatorID string, startTime, endTime time.Time) (*OperatorWorkflowPerformance, error) {
	// 这里应该实现操作员绩效分析逻辑
	// 简化实现
	return &OperatorWorkflowPerformance{
		OperatorID:        operatorID,
		TimePeriod:        fmt.Sprintf("%s - %s", startTime.Format("2006-01-02"), endTime.Format("2006-01-02")),
		TotalWorkflows:    0,
		CompletedWorkflows: 0,
		AverageTime:       0,
		EfficiencyScore:   0,
		CreatedAt:         time.Now(),
	}, nil
}

// 辅助方法

func (s *workflowServiceImpl) generateWorkflowNumber(workflowType string) string {
	timestamp := time.Now().Format("20060102150405")
	return fmt.Sprintf("%s-%s", workflowType, timestamp)
}

func (s *workflowServiceImpl) publishWorkflowEvent(ctx context.Context, eventType, workflowID string) {
	if s.eventBus != nil {
		event := map[string]interface{}{
			"type":        eventType,
			"workflow_id": workflowID,
			"timestamp":   time.Now(),
		}
		s.eventBus.Publish(ctx, eventType, event)
	}
}