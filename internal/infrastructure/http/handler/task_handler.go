package handler

import (
	"strconv"
	"time"

	"github.com/gin-gonic/gin"

	"go-backend/internal/domain/task/entity"
	"go-backend/internal/domain/task/repository"
	"go-backend/internal/domain/task/service"
	"go-backend/internal/shared/types"
	"go-backend/pkg/response"
)

// TaskHandler 任务处理器
type TaskHandler struct {
	taskService service.TaskService
	logger      types.Logger
}

// NewTaskHandler 创建任务处理器
func NewTaskHandler(taskService service.TaskService, logger types.Logger) *TaskHandler {
	return &TaskHandler{
		taskService: taskService,
		logger:      logger,
	}
}

// RegisterRoutes 注册路由
func (h *TaskHandler) RegisterRoutes(router types.RouteGroup) {
	taskGroup := router.Group("/tasks")
	{
		// 任务 CRUD
		taskGroup.POST("", h.CreateTask)
		taskGroup.GET("", h.ListTasks)
		taskGroup.GET("/:id", h.GetTask)
		taskGroup.PUT("/:id", h.UpdateTask)
		taskGroup.DELETE("/:id", h.DeleteTask)

		// 任务状态管理
		taskGroup.POST("/:id/start", h.StartTask)
		taskGroup.POST("/:id/pause", h.PauseTask)
		taskGroup.POST("/:id/resume", h.ResumeTask)
		taskGroup.POST("/:id/complete", h.CompleteTask)
		taskGroup.POST("/:id/fail", h.FailTask)
		taskGroup.POST("/:id/cancel", h.CancelTask)

		// 任务分配
		taskGroup.POST("/:id/assign", h.AssignTask)
		taskGroup.POST("/assign-batch", h.AssignTasksBatch)
		taskGroup.POST("/:id/reassign", h.ReassignTask)

		// LED指引
		taskGroup.POST("/:id/led/activate", h.ActivateLEDGuidance)
		taskGroup.POST("/:id/led/deactivate", h.DeactivateLEDGuidance)
		taskGroup.PUT("/:id/led", h.UpdateLEDGuidance)

		// 批量操作
		taskGroup.POST("/batch", h.CreateTasksBatch)
		taskGroup.POST("/batch-action", h.BulkTaskAction)

		// 查询接口
		taskGroup.GET("/by-operator/:operator_id", h.GetTasksByOperator)
		taskGroup.GET("/by-workstation/:work_station", h.GetTasksByWorkStation)
		taskGroup.GET("/overdue", h.GetOverdueTasks)
		taskGroup.GET("/next/:work_station", h.GetNextTask)

		// 统计和性能
		taskGroup.GET("/statistics", h.GetTaskStatistics)
		taskGroup.GET("/performance", h.GetPerformanceMetrics)
		taskGroup.GET("/operator-performance/:operator_id", h.GetOperatorPerformance)

		// 执行记录
		taskGroup.POST("/:id/executions", h.StartExecution)
		taskGroup.GET("/:id/executions", h.GetExecutionsByTask)
		taskGroup.PUT("/executions/:execution_id", h.UpdateExecution)
		taskGroup.POST("/executions/:execution_id/complete", h.CompleteExecution)
	}

	// 队列管理
	queueGroup := router.Group("/task-queues")
	{
		queueGroup.POST("", h.CreateQueue)
		queueGroup.GET("", h.ListQueues)
		queueGroup.GET("/:id", h.GetQueue)
		queueGroup.PUT("/:id", h.UpdateQueue)
		queueGroup.DELETE("/:id", h.DeleteQueue)
		queueGroup.GET("/by-workstation/:work_station", h.GetQueuesByWorkStation)
	}
}

// 任务 CRUD 操作

// CreateTask 创建任务
func (h *TaskHandler) CreateTask(c *gin.Context) {
	var req service.CreateTaskRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid request body", err.Error())
		return
	}

	task, err := h.taskService.CreateTask(c.Request.Context(), &req)
	if err != nil {
		h.handleError(c, err, "Failed to create task")
		return
	}

	response.Created(c, task)
}

// ListTasks 获取任务列表
func (h *TaskHandler) ListTasks(c *gin.Context) {
	var req service.TaskQueryRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		response.BadRequest(c, "Invalid query parameters", err.Error())
		return
	}

	req.SetDefaults()

	// 构建过滤器
	filter := h.buildTaskFilter(c, &req)

	if req.Size > 0 {
		// 分页查询
		tasks, total, err := h.taskService.ListTasksWithPagination(c.Request.Context(), filter, req.Page, req.Size)
		if err != nil {
			h.handleError(c, err, "Failed to list tasks")
			return
		}

		response.SuccessList(c, tasks, req.Page, req.Size, total)
	} else {
		// 普通查询
		tasks, err := h.taskService.ListTasks(c.Request.Context(), filter)
		if err != nil {
			h.handleError(c, err, "Failed to list tasks")
			return
		}

		response.Success(c, tasks)
	}
}

// GetTask 获取单个任务
func (h *TaskHandler) GetTask(c *gin.Context) {
	taskID := c.Param("id")
	if taskID == "" {
		response.BadRequest(c, "Task ID is required")
		return
	}

	task, err := h.taskService.GetTask(c.Request.Context(), taskID)
	if err != nil {
		h.handleError(c, err, "Failed to get task")
		return
	}

	response.Success(c, task)
}

// UpdateTask 更新任务
func (h *TaskHandler) UpdateTask(c *gin.Context) {
	taskID := c.Param("id")
	if taskID == "" {
		response.BadRequest(c, "Task ID is required")
		return
	}

	var req service.UpdateTaskRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid request body", err.Error())
		return
	}

	task, err := h.taskService.UpdateTask(c.Request.Context(), taskID, &req)
	if err != nil {
		h.handleError(c, err, "Failed to update task")
		return
	}

	response.Success(c, task)
}

// DeleteTask 删除任务
func (h *TaskHandler) DeleteTask(c *gin.Context) {
	taskID := c.Param("id")
	if taskID == "" {
		response.BadRequest(c, "Task ID is required")
		return
	}

	if err := h.taskService.DeleteTask(c.Request.Context(), taskID); err != nil {
		h.handleError(c, err, "Failed to delete task")
		return
	}

	response.NoContent(c)
}

// 任务状态管理

// StartTask 开始任务
func (h *TaskHandler) StartTask(c *gin.Context) {
	taskID := c.Param("id")
	if taskID == "" {
		response.BadRequest(c, "Task ID is required")
		return
	}

	var req service.TaskActionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid request body", err.Error())
		return
	}

	if err := h.taskService.StartTask(c.Request.Context(), taskID, req.OperatorID); err != nil {
		h.handleError(c, err, "Failed to start task")
		return
	}

	response.Success(c, gin.H{"message": "Task started successfully"})
}

// PauseTask 暂停任务
func (h *TaskHandler) PauseTask(c *gin.Context) {
	taskID := c.Param("id")
	if taskID == "" {
		response.BadRequest(c, "Task ID is required")
		return
	}

	var req service.TaskActionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid request body", err.Error())
		return
	}

	if err := h.taskService.PauseTask(c.Request.Context(), taskID, req.Reason); err != nil {
		h.handleError(c, err, "Failed to pause task")
		return
	}

	response.Success(c, gin.H{"message": "Task paused successfully"})
}

// ResumeTask 恢复任务
func (h *TaskHandler) ResumeTask(c *gin.Context) {
	taskID := c.Param("id")
	if taskID == "" {
		response.BadRequest(c, "Task ID is required")
		return
	}

	var req service.TaskActionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid request body", err.Error())
		return
	}

	if err := h.taskService.ResumeTask(c.Request.Context(), taskID, req.OperatorID); err != nil {
		h.handleError(c, err, "Failed to resume task")
		return
	}

	response.Success(c, gin.H{"message": "Task resumed successfully"})
}

// CompleteTask 完成任务
func (h *TaskHandler) CompleteTask(c *gin.Context) {
	taskID := c.Param("id")
	if taskID == "" {
		response.BadRequest(c, "Task ID is required")
		return
	}

	var req service.CompleteTaskRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid request body", err.Error())
		return
	}

	if err := h.taskService.CompleteTask(c.Request.Context(), taskID, &req); err != nil {
		h.handleError(c, err, "Failed to complete task")
		return
	}

	response.Success(c, gin.H{"message": "Task completed successfully"})
}

// FailTask 任务失败
func (h *TaskHandler) FailTask(c *gin.Context) {
	taskID := c.Param("id")
	if taskID == "" {
		response.BadRequest(c, "Task ID is required")
		return
	}

	var req service.TaskActionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid request body", err.Error())
		return
	}

	if err := h.taskService.FailTask(c.Request.Context(), taskID, req.Reason); err != nil {
		h.handleError(c, err, "Failed to fail task")
		return
	}

	response.Success(c, gin.H{"message": "Task marked as failed"})
}

// CancelTask 取消任务
func (h *TaskHandler) CancelTask(c *gin.Context) {
	taskID := c.Param("id")
	if taskID == "" {
		response.BadRequest(c, "Task ID is required")
		return
	}

	var req service.TaskActionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid request body", err.Error())
		return
	}

	if err := h.taskService.CancelTask(c.Request.Context(), taskID, req.Reason); err != nil {
		h.handleError(c, err, "Failed to cancel task")
		return
	}

	response.Success(c, gin.H{"message": "Task cancelled successfully"})
}

// 任务分配

// AssignTask 分配任务
func (h *TaskHandler) AssignTask(c *gin.Context) {
	taskID := c.Param("id")
	if taskID == "" {
		response.BadRequest(c, "Task ID is required")
		return
	}

	var req struct {
		OperatorID string `json:"operator_id" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid request body", err.Error())
		return
	}

	if err := h.taskService.AssignTask(c.Request.Context(), taskID, req.OperatorID); err != nil {
		h.handleError(c, err, "Failed to assign task")
		return
	}

	response.Success(c, gin.H{"message": "Task assigned successfully"})
}

// AssignTasksBatch 批量分配任务
func (h *TaskHandler) AssignTasksBatch(c *gin.Context) {
	var req service.AssignTasksRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid request body", err.Error())
		return
	}

	tasks, err := h.taskService.AssignTasksToOperator(c.Request.Context(), req.OperatorID, req.MaxTasks)
	if err != nil {
		h.handleError(c, err, "Failed to assign tasks")
		return
	}

	response.Success(c, gin.H{
		"message":        "Tasks assigned successfully",
		"assigned_tasks": tasks,
		"count":          len(tasks),
	})
}

// ReassignTask 重新分配任务
func (h *TaskHandler) ReassignTask(c *gin.Context) {
	taskID := c.Param("id")
	if taskID == "" {
		response.BadRequest(c, "Task ID is required")
		return
	}

	var req struct {
		NewOperatorID string `json:"new_operator_id" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid request body", err.Error())
		return
	}

	if err := h.taskService.ReassignTask(c.Request.Context(), taskID, req.NewOperatorID); err != nil {
		h.handleError(c, err, "Failed to reassign task")
		return
	}

	response.Success(c, gin.H{"message": "Task reassigned successfully"})
}

// LED指引管理

// ActivateLEDGuidance 激活LED指引
func (h *TaskHandler) ActivateLEDGuidance(c *gin.Context) {
	taskID := c.Param("id")
	if taskID == "" {
		response.BadRequest(c, "Task ID is required")
		return
	}

	if err := h.taskService.ActivateLEDGuidance(c.Request.Context(), taskID); err != nil {
		h.handleError(c, err, "Failed to activate LED guidance")
		return
	}

	response.Success(c, gin.H{"message": "LED guidance activated"})
}

// DeactivateLEDGuidance 关闭LED指引
func (h *TaskHandler) DeactivateLEDGuidance(c *gin.Context) {
	taskID := c.Param("id")
	if taskID == "" {
		response.BadRequest(c, "Task ID is required")
		return
	}

	if err := h.taskService.DeactivateLEDGuidance(c.Request.Context(), taskID); err != nil {
		h.handleError(c, err, "Failed to deactivate LED guidance")
		return
	}

	response.Success(c, gin.H{"message": "LED guidance deactivated"})
}

// UpdateLEDGuidance 更新LED指引
func (h *TaskHandler) UpdateLEDGuidance(c *gin.Context) {
	taskID := c.Param("id")
	if taskID == "" {
		response.BadRequest(c, "Task ID is required")
		return
	}

	var req service.LEDGuidanceRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid request body", err.Error())
		return
	}

	guidance := entity.LEDGuidance{
		Enabled:      req.Enabled,
		LEDColor:     req.LEDColor,
		BlinkPattern: req.BlinkPattern,
		DisplayText:  req.DisplayText,
		AudioSignal:  req.AudioSignal,
		Duration:     req.Duration,
	}

	if err := h.taskService.UpdateLEDGuidance(c.Request.Context(), taskID, guidance); err != nil {
		h.handleError(c, err, "Failed to update LED guidance")
		return
	}

	response.Success(c, gin.H{"message": "LED guidance updated"})
}

// 批量操作

// CreateTasksBatch 批量创建任务
func (h *TaskHandler) CreateTasksBatch(c *gin.Context) {
	var req service.BatchCreateTasksRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid request body", err.Error())
		return
	}

	var requests []*service.CreateTaskRequest
	for i := range req.Tasks {
		requests = append(requests, &req.Tasks[i])
	}

	tasks, err := h.taskService.CreateTasksBatch(c.Request.Context(), requests)
	if err != nil {
		h.handleError(c, err, "Failed to create tasks batch")
		return
	}

	response.Success(c, gin.H{
		"message":       "Tasks created successfully",
		"created_tasks": tasks,
		"count":         len(tasks),
	})
}

// BulkTaskAction 批量任务操作
func (h *TaskHandler) BulkTaskAction(c *gin.Context) {
	var req service.BulkTaskActionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid request body", err.Error())
		return
	}

	successCount := 0
	var errors []string

	for _, taskID := range req.TaskIDs {
		var err error
		switch req.Action {
		case "cancel":
			err = h.taskService.CancelTask(c.Request.Context(), taskID, req.Reason)
		case "fail":
			err = h.taskService.FailTask(c.Request.Context(), taskID, req.Reason)
		default:
			errors = append(errors, "Unsupported action: "+req.Action)
			continue
		}

		if err != nil {
			errors = append(errors, "Task "+taskID+": "+err.Error())
		} else {
			successCount++
		}
	}

	response.Success(c, gin.H{
		"message":       "Bulk action completed",
		"success_count": successCount,
		"total_count":   len(req.TaskIDs),
		"errors":        errors,
	})
}

// 查询接口

// GetTasksByOperator 获取操作员任务
func (h *TaskHandler) GetTasksByOperator(c *gin.Context) {
	operatorID := c.Param("operator_id")
	if operatorID == "" {
		response.BadRequest(c, "Operator ID is required")
		return
	}

	tasks, err := h.taskService.GetTasksByOperator(c.Request.Context(), operatorID)
	if err != nil {
		h.handleError(c, err, "Failed to get tasks by operator")
		return
	}

	response.Success(c, tasks)
}

// GetTasksByWorkStation 获取工作站任务
func (h *TaskHandler) GetTasksByWorkStation(c *gin.Context) {
	workStation := c.Param("work_station")
	if workStation == "" {
		response.BadRequest(c, "Work station is required")
		return
	}

	tasks, err := h.taskService.GetActiveTasksByWorkStation(c.Request.Context(), workStation)
	if err != nil {
		h.handleError(c, err, "Failed to get tasks by work station")
		return
	}

	response.Success(c, tasks)
}

// GetOverdueTasks 获取超期任务
func (h *TaskHandler) GetOverdueTasks(c *gin.Context) {
	tasks, err := h.taskService.GetOverdueTasks(c.Request.Context())
	if err != nil {
		h.handleError(c, err, "Failed to get overdue tasks")
		return
	}

	response.Success(c, tasks)
}

// GetNextTask 获取下一个任务
func (h *TaskHandler) GetNextTask(c *gin.Context) {
	workStation := c.Param("work_station")
	if workStation == "" {
		response.BadRequest(c, "Work station is required")
		return
	}

	task, err := h.taskService.GetNextTask(c.Request.Context(), workStation)
	if err != nil {
		h.handleError(c, err, "Failed to get next task")
		return
	}

	response.Success(c, task)
}

// 统计和性能

// GetTaskStatistics 获取任务统计
func (h *TaskHandler) GetTaskStatistics(c *gin.Context) {
	var req service.StatisticsRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		response.BadRequest(c, "Invalid query parameters", err.Error())
		return
	}

	filter := repository.TaskFilter{}
	if req.WorkStation != nil {
		filter.WorkStation = req.WorkStation
	}
	if req.OperatorID != nil {
		filter.OperatorID = req.OperatorID
	}
	if req.StartTime != nil {
		filter.CreatedAfter = req.StartTime
	}
	if req.EndTime != nil {
		filter.CreatedBefore = req.EndTime
	}

	stats, err := h.taskService.GetTaskStatistics(c.Request.Context(), filter)
	if err != nil {
		h.handleError(c, err, "Failed to get task statistics")
		return
	}

	response.Success(c, stats)
}

// GetPerformanceMetrics 获取性能指标
func (h *TaskHandler) GetPerformanceMetrics(c *gin.Context) {
	var req service.PerformanceQueryRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		response.BadRequest(c, "Invalid query parameters", err.Error())
		return
	}

	req.SetDefaults()

	metrics, err := h.taskService.GetPerformanceMetrics(c.Request.Context(), req.StartTime, req.EndTime)
	if err != nil {
		h.handleError(c, err, "Failed to get performance metrics")
		return
	}

	response.Success(c, metrics)
}

// GetOperatorPerformance 获取操作员性能
func (h *TaskHandler) GetOperatorPerformance(c *gin.Context) {
	operatorID := c.Param("operator_id")
	if operatorID == "" {
		response.BadRequest(c, "Operator ID is required")
		return
	}

	var req service.PerformanceQueryRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		response.BadRequest(c, "Invalid query parameters", err.Error())
		return
	}

	req.SetDefaults()

	perf, err := h.taskService.GetOperatorPerformance(c.Request.Context(), operatorID, req.StartTime, req.EndTime)
	if err != nil {
		h.handleError(c, err, "Failed to get operator performance")
		return
	}

	response.Success(c, perf)
}

// 执行记录管理

// StartExecution 开始执行步骤
func (h *TaskHandler) StartExecution(c *gin.Context) {
	taskID := c.Param("id")
	if taskID == "" {
		response.BadRequest(c, "Task ID is required")
		return
	}

	var req service.StartExecutionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid request body", err.Error())
		return
	}

	execution, err := h.taskService.StartExecution(c.Request.Context(), taskID, &req)
	if err != nil {
		h.handleError(c, err, "Failed to start execution")
		return
	}

	response.Created(c, execution)
}

// GetExecutionsByTask 获取任务执行记录
func (h *TaskHandler) GetExecutionsByTask(c *gin.Context) {
	taskID := c.Param("id")
	if taskID == "" {
		response.BadRequest(c, "Task ID is required")
		return
	}

	executions, err := h.taskService.GetExecutionsByTask(c.Request.Context(), taskID)
	if err != nil {
		h.handleError(c, err, "Failed to get executions")
		return
	}

	response.Success(c, executions)
}

// UpdateExecution 更新执行记录
func (h *TaskHandler) UpdateExecution(c *gin.Context) {
	executionID := c.Param("execution_id")
	if executionID == "" {
		response.BadRequest(c, "Execution ID is required")
		return
	}

	var req service.UpdateExecutionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid request body", err.Error())
		return
	}

	execution, err := h.taskService.UpdateExecution(c.Request.Context(), executionID, &req)
	if err != nil {
		h.handleError(c, err, "Failed to update execution")
		return
	}

	response.Success(c, execution)
}

// CompleteExecution 完成执行步骤
func (h *TaskHandler) CompleteExecution(c *gin.Context) {
	executionID := c.Param("execution_id")
	if executionID == "" {
		response.BadRequest(c, "Execution ID is required")
		return
	}

	var req struct {
		Result entity.ExecutionResult `json:"result" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid request body", err.Error())
		return
	}

	if err := h.taskService.CompleteExecution(c.Request.Context(), executionID, req.Result); err != nil {
		h.handleError(c, err, "Failed to complete execution")
		return
	}

	response.Success(c, gin.H{"message": "Execution completed successfully"})
}

// 队列管理

// CreateQueue 创建队列
func (h *TaskHandler) CreateQueue(c *gin.Context) {
	var req service.CreateQueueRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid request body", err.Error())
		return
	}

	queue, err := h.taskService.CreateQueue(c.Request.Context(), &req)
	if err != nil {
		h.handleError(c, err, "Failed to create queue")
		return
	}

	response.Created(c, queue)
}

// ListQueues 获取队列列表
func (h *TaskHandler) ListQueues(c *gin.Context) {
	workStation := c.Query("work_station")

	if workStation != "" {
		queues, err := h.taskService.GetQueuesByWorkStation(c.Request.Context(), workStation)
		if err != nil {
			h.handleError(c, err, "Failed to get queues by work station")
			return
		}
		response.Success(c, queues)
	} else {
		// 这里需要实现获取所有队列的方法
		response.BadRequest(c, "Work station parameter is required")
	}
}

// GetQueue 获取单个队列
func (h *TaskHandler) GetQueue(c *gin.Context) {
	queueID := c.Param("id")
	if queueID == "" {
		response.BadRequest(c, "Queue ID is required")
		return
	}

	queue, err := h.taskService.GetQueue(c.Request.Context(), queueID)
	if err != nil {
		h.handleError(c, err, "Failed to get queue")
		return
	}

	response.Success(c, queue)
}

// UpdateQueue 更新队列
func (h *TaskHandler) UpdateQueue(c *gin.Context) {
	queueID := c.Param("id")
	if queueID == "" {
		response.BadRequest(c, "Queue ID is required")
		return
	}

	var req service.UpdateQueueRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid request body", err.Error())
		return
	}

	queue, err := h.taskService.UpdateQueue(c.Request.Context(), queueID, &req)
	if err != nil {
		h.handleError(c, err, "Failed to update queue")
		return
	}

	response.Success(c, queue)
}

// DeleteQueue 删除队列
func (h *TaskHandler) DeleteQueue(c *gin.Context) {
	queueID := c.Param("id")
	if queueID == "" {
		response.BadRequest(c, "Queue ID is required")
		return
	}

	if err := h.taskService.DeleteQueue(c.Request.Context(), queueID); err != nil {
		h.handleError(c, err, "Failed to delete queue")
		return
	}

	response.NoContent(c)
}

// GetQueuesByWorkStation 获取工作站队列
func (h *TaskHandler) GetQueuesByWorkStation(c *gin.Context) {
	workStation := c.Param("work_station")
	if workStation == "" {
		response.BadRequest(c, "Work station is required")
		return
	}

	queues, err := h.taskService.GetQueuesByWorkStation(c.Request.Context(), workStation)
	if err != nil {
		h.handleError(c, err, "Failed to get queues by work station")
		return
	}

	response.Success(c, queues)
}

// 辅助方法

// buildTaskFilter 构建任务过滤器
func (h *TaskHandler) buildTaskFilter(c *gin.Context, req *service.TaskQueryRequest) repository.TaskFilter {
	filter := repository.TaskFilter{
		SortBy:    req.SortBy,
		SortOrder: req.SortOrder,
	}

	if req.TaskType != nil {
		filter.TaskType = req.TaskType
	}
	if req.Status != nil {
		filter.Status = req.Status
	}
	if req.Priority != nil {
		filter.Priority = req.Priority
	}
	if req.WorkStation != nil {
		filter.WorkStation = req.WorkStation
	}
	if req.OperatorID != nil {
		filter.OperatorID = req.OperatorID
	}
	if req.OrderID != nil {
		filter.OrderID = req.OrderID
	}
	if req.WaveID != nil {
		filter.WaveID = req.WaveID
	}
	if req.ItemCode != nil {
		filter.ItemCode = req.ItemCode
	}
	if req.CreatedAfter != nil {
		filter.CreatedAfter = req.CreatedAfter
	}
	if req.CreatedBefore != nil {
		filter.CreatedBefore = req.CreatedBefore
	}
	if req.DueBefore != nil {
		filter.DueBefore = req.DueBefore
	}
	if req.IsOverdue != nil {
		filter.IsOverdue = req.IsOverdue
	}
	if req.IsAssigned != nil {
		filter.IsAssigned = req.IsAssigned
	}

	return filter
}

// handleError 处理错误响应
func (h *TaskHandler) handleError(c *gin.Context, err error, message string) {
	h.logger.Error(message, "error", err)

	switch {
	case err.Error() == "record not found":
		response.NotFound(c, "Resource not found")
	case err.Error() == "validation error":
		response.BadRequest(c, err.Error())
	default:
		response.InternalError(c, message)
	}
}

// parseIntParam 解析整数参数
func (h *TaskHandler) parseIntParam(c *gin.Context, param string, defaultValue int) int {
	if value := c.Query(param); value != "" {
		if parsed, err := strconv.Atoi(value); err == nil {
			return parsed
		}
	}
	return defaultValue
}

// parseTimeParam 解析时间参数
func (h *TaskHandler) parseTimeParam(c *gin.Context, param string) *time.Time {
	if value := c.Query(param); value != "" {
		if parsed, err := time.Parse(time.RFC3339, value); err == nil {
			return &parsed
		}
	}
	return nil
}