package handler

import (
	"strconv"
	"time"

	"github.com/gin-gonic/gin"

	"go-backend/internal/domain/task/entity"
	// workflowentity "go-backend/internal/domain/workflow/entity" // 未使用
	"go-backend/internal/domain/workflow/service"
	"go-backend/internal/shared/types"
	"go-backend/pkg/response"
)

// WorkflowHandler 工作流处理器
type WorkflowHandler struct {
	workflowService service.WorkflowService
	logger          types.Logger
}

// NewWorkflowHandler 创建工作流处理器
func NewWorkflowHandler(workflowService service.WorkflowService, logger types.Logger) *WorkflowHandler {
	return &WorkflowHandler{
		workflowService: workflowService,
		logger:          logger,
	}
}

// RegisterRoutes 注册路由
func (h *WorkflowHandler) RegisterRoutes(router types.RouteGroup) {
	workflowGroup := router.Group("/workflows")
	{
		// 拣货工作流
		pickGroup := workflowGroup.Group("/pick")
		{
			pickGroup.POST("", h.CreatePickWorkflow)
			pickGroup.GET("/:id", h.GetPickWorkflow)
			pickGroup.POST("/:id/start", h.StartPickWorkflow)
			pickGroup.POST("/:id/steps/:stepId/complete", h.CompletePickStep)
			pickGroup.POST("/:id/steps/:stepId/skip", h.SkipPickStep)
			pickGroup.POST("/:id/pause", h.PausePickWorkflow)
			pickGroup.POST("/:id/resume", h.ResumePickWorkflow)
		}

		// 上架工作流
		putGroup := workflowGroup.Group("/put")
		{
			putGroup.POST("", h.CreatePutWorkflow)
			putGroup.GET("/:id", h.GetPutWorkflow)
			putGroup.POST("/:id/start", h.StartPutWorkflow)
			putGroup.POST("/:id/steps/:stepId/complete", h.CompletePutStep)
			putGroup.GET("/:id/steps/:stepId/optimize-location", h.OptimizePutLocation)
			putGroup.POST("/:id/steps/:stepId/validate-location", h.ValidatePutLocation)
			putGroup.POST("/:id/pause", h.PausePutWorkflow)
			putGroup.POST("/:id/resume", h.ResumePutWorkflow)
		}

		// 通用工作流管理
		workflowGroup.GET("", h.ListWorkflows)
		workflowGroup.GET("/active/:workStation", h.ListActiveWorkflows)
		workflowGroup.GET("/operator/:operatorId", h.GetWorkflowsByOperator)
		workflowGroup.POST("/:id/assign", h.AssignWorkflow)

		// LED指引控制
		workflowGroup.POST("/:id/led/activate", h.ActivateLEDGuidance)
		workflowGroup.POST("/:id/led/deactivate", h.DeactivateLEDGuidance)

		// 异常处理
		workflowGroup.POST("/:id/exceptions", h.ReportException)
		workflowGroup.GET("/:id/exceptions", h.GetWorkflowExceptions)
		workflowGroup.POST("/:id/exceptions/:exceptionId/resolve", h.ResolveException)

		// 统计和报告
		workflowGroup.GET("/statistics", h.GetWorkflowStatistics)
		workflowGroup.GET("/performance/operator/:operatorId", h.GetOperatorPerformance)
	}
}

// 拣货工作流处理器

// CreatePickWorkflow 创建拣货工作流
func (h *WorkflowHandler) CreatePickWorkflow(c *gin.Context) {
	var req service.CreatePickWorkflowRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid request body", err.Error())
		return
	}

	workflow, err := h.workflowService.CreatePickWorkflow(c.Request.Context(), &req)
	if err != nil {
		h.handleError(c, err, "Failed to create pick workflow")
		return
	}

	response.Created(c, workflow)
}

// GetPickWorkflow 获取拣货工作流
func (h *WorkflowHandler) GetPickWorkflow(c *gin.Context) {
	workflowID := c.Param("id")
	if workflowID == "" {
		response.BadRequest(c, "Workflow ID is required")
		return
	}

	workflow, err := h.workflowService.GetPickWorkflow(c.Request.Context(), workflowID)
	if err != nil {
		h.handleError(c, err, "Failed to get pick workflow")
		return
	}

	response.Success(c, workflow)
}

// StartPickWorkflow 开始拣货工作流
func (h *WorkflowHandler) StartPickWorkflow(c *gin.Context) {
	workflowID := c.Param("id")
	if workflowID == "" {
		response.BadRequest(c, "Workflow ID is required")
		return
	}

	var req struct {
		OperatorID string `json:"operator_id" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid request body", err.Error())
		return
	}

	if err := h.workflowService.StartPickWorkflow(c.Request.Context(), workflowID, req.OperatorID); err != nil {
		h.handleError(c, err, "Failed to start pick workflow")
		return
	}

	response.Success(c, gin.H{"message": "Pick workflow started successfully"})
}

// CompletePickStep 完成拣货步骤
func (h *WorkflowHandler) CompletePickStep(c *gin.Context) {
	workflowID := c.Param("id")
	stepID := c.Param("stepId")
	if workflowID == "" || stepID == "" {
		response.BadRequest(c, "Workflow ID and Step ID are required")
		return
	}

	var req service.CompletePickStepRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid request body", err.Error())
		return
	}

	if err := h.workflowService.CompletePickStep(c.Request.Context(), workflowID, stepID, &req); err != nil {
		h.handleError(c, err, "Failed to complete pick step")
		return
	}

	response.Success(c, gin.H{"message": "Pick step completed successfully"})
}

// SkipPickStep 跳过拣货步骤
func (h *WorkflowHandler) SkipPickStep(c *gin.Context) {
	workflowID := c.Param("id")
	stepID := c.Param("stepId")
	if workflowID == "" || stepID == "" {
		response.BadRequest(c, "Workflow ID and Step ID are required")
		return
	}

	var req struct {
		Reason string `json:"reason" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid request body", err.Error())
		return
	}

	if err := h.workflowService.SkipPickStep(c.Request.Context(), workflowID, stepID, req.Reason); err != nil {
		h.handleError(c, err, "Failed to skip pick step")
		return
	}

	response.Success(c, gin.H{"message": "Pick step skipped successfully"})
}

// PausePickWorkflow 暂停拣货工作流
func (h *WorkflowHandler) PausePickWorkflow(c *gin.Context) {
	workflowID := c.Param("id")
	if workflowID == "" {
		response.BadRequest(c, "Workflow ID is required")
		return
	}

	var req struct {
		Reason string `json:"reason" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid request body", err.Error())
		return
	}

	if err := h.workflowService.PausePickWorkflow(c.Request.Context(), workflowID, req.Reason); err != nil {
		h.handleError(c, err, "Failed to pause pick workflow")
		return
	}

	response.Success(c, gin.H{"message": "Pick workflow paused successfully"})
}

// ResumePickWorkflow 恢复拣货工作流
func (h *WorkflowHandler) ResumePickWorkflow(c *gin.Context) {
	workflowID := c.Param("id")
	if workflowID == "" {
		response.BadRequest(c, "Workflow ID is required")
		return
	}

	var req struct {
		OperatorID string `json:"operator_id" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid request body", err.Error())
		return
	}

	if err := h.workflowService.ResumePickWorkflow(c.Request.Context(), workflowID, req.OperatorID); err != nil {
		h.handleError(c, err, "Failed to resume pick workflow")
		return
	}

	response.Success(c, gin.H{"message": "Pick workflow resumed successfully"})
}

// 上架工作流处理器

// CreatePutWorkflow 创建上架工作流
func (h *WorkflowHandler) CreatePutWorkflow(c *gin.Context) {
	var req service.CreatePutWorkflowRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid request body", err.Error())
		return
	}

	workflow, err := h.workflowService.CreatePutWorkflow(c.Request.Context(), &req)
	if err != nil {
		h.handleError(c, err, "Failed to create put workflow")
		return
	}

	response.Created(c, workflow)
}

// GetPutWorkflow 获取上架工作流
func (h *WorkflowHandler) GetPutWorkflow(c *gin.Context) {
	workflowID := c.Param("id")
	if workflowID == "" {
		response.BadRequest(c, "Workflow ID is required")
		return
	}

	workflow, err := h.workflowService.GetPutWorkflow(c.Request.Context(), workflowID)
	if err != nil {
		h.handleError(c, err, "Failed to get put workflow")
		return
	}

	response.Success(c, workflow)
}

// StartPutWorkflow 开始上架工作流
func (h *WorkflowHandler) StartPutWorkflow(c *gin.Context) {
	workflowID := c.Param("id")
	if workflowID == "" {
		response.BadRequest(c, "Workflow ID is required")
		return
	}

	var req struct {
		OperatorID string `json:"operator_id" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid request body", err.Error())
		return
	}

	if err := h.workflowService.StartPutWorkflow(c.Request.Context(), workflowID, req.OperatorID); err != nil {
		h.handleError(c, err, "Failed to start put workflow")
		return
	}

	response.Success(c, gin.H{"message": "Put workflow started successfully"})
}

// CompletePutStep 完成上架步骤
func (h *WorkflowHandler) CompletePutStep(c *gin.Context) {
	workflowID := c.Param("id")
	stepID := c.Param("stepId")
	if workflowID == "" || stepID == "" {
		response.BadRequest(c, "Workflow ID and Step ID are required")
		return
	}

	var req service.CompletePutStepRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid request body", err.Error())
		return
	}

	if err := h.workflowService.CompletePutStep(c.Request.Context(), workflowID, stepID, &req); err != nil {
		h.handleError(c, err, "Failed to complete put step")
		return
	}

	response.Success(c, gin.H{"message": "Put step completed successfully"})
}

// OptimizePutLocation 优化上架位置
func (h *WorkflowHandler) OptimizePutLocation(c *gin.Context) {
	workflowID := c.Param("id")
	stepID := c.Param("stepId")
	if workflowID == "" || stepID == "" {
		response.BadRequest(c, "Workflow ID and Step ID are required")
		return
	}

	location, err := h.workflowService.OptimizePutLocation(c.Request.Context(), workflowID, stepID)
	if err != nil {
		h.handleError(c, err, "Failed to optimize put location")
		return
	}

	response.Success(c, gin.H{
		"optimized_location": location,
		"message":           "Location optimized successfully",
	})
}

// ValidatePutLocation 验证上架位置
func (h *WorkflowHandler) ValidatePutLocation(c *gin.Context) {
	workflowID := c.Param("id")
	stepID := c.Param("stepId")
	if workflowID == "" || stepID == "" {
		response.BadRequest(c, "Workflow ID and Step ID are required")
		return
	}

	var req struct {
		Location entity.TaskLocation `json:"location" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid request body", err.Error())
		return
	}

	if err := h.workflowService.ValidatePutLocation(c.Request.Context(), workflowID, stepID, &req.Location); err != nil {
		h.handleError(c, err, "Location validation failed")
		return
	}

	response.Success(c, gin.H{"message": "Location is valid"})
}

// PausePutWorkflow 暂停上架工作流
func (h *WorkflowHandler) PausePutWorkflow(c *gin.Context) {
	workflowID := c.Param("id")
	if workflowID == "" {
		response.BadRequest(c, "Workflow ID is required")
		return
	}

	var req struct {
		Reason string `json:"reason" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid request body", err.Error())
		return
	}

	if err := h.workflowService.PausePutWorkflow(c.Request.Context(), workflowID, req.Reason); err != nil {
		h.handleError(c, err, "Failed to pause put workflow")
		return
	}

	response.Success(c, gin.H{"message": "Put workflow paused successfully"})
}

// ResumePutWorkflow 恢复上架工作流
func (h *WorkflowHandler) ResumePutWorkflow(c *gin.Context) {
	workflowID := c.Param("id")
	if workflowID == "" {
		response.BadRequest(c, "Workflow ID is required")
		return
	}

	var req struct {
		OperatorID string `json:"operator_id" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid request body", err.Error())
		return
	}

	if err := h.workflowService.ResumePutWorkflow(c.Request.Context(), workflowID, req.OperatorID); err != nil {
		h.handleError(c, err, "Failed to resume put workflow")
		return
	}

	response.Success(c, gin.H{"message": "Put workflow resumed successfully"})
}

// 通用工作流管理

// ListWorkflows 获取工作流列表
func (h *WorkflowHandler) ListWorkflows(c *gin.Context) {
	workStation := c.Query("work_station")
	operatorID := c.Query("operator_id")

	if workStation != "" {
		workflows, err := h.workflowService.ListActiveWorkflows(c.Request.Context(), workStation)
		if err != nil {
			h.handleError(c, err, "Failed to list active workflows")
			return
		}
		response.Success(c, workflows)
		return
	}

	if operatorID != "" {
		workflows, err := h.workflowService.GetWorkflowsByOperator(c.Request.Context(), operatorID)
		if err != nil {
			h.handleError(c, err, "Failed to get workflows by operator")
			return
		}
		response.Success(c, workflows)
		return
	}

	response.BadRequest(c, "Either work_station or operator_id parameter is required")
}

// ListActiveWorkflows 获取活跃工作流列表
func (h *WorkflowHandler) ListActiveWorkflows(c *gin.Context) {
	workStation := c.Param("workStation")
	if workStation == "" {
		response.BadRequest(c, "Work station is required")
		return
	}

	workflows, err := h.workflowService.ListActiveWorkflows(c.Request.Context(), workStation)
	if err != nil {
		h.handleError(c, err, "Failed to list active workflows")
		return
	}

	response.Success(c, workflows)
}

// GetWorkflowsByOperator 获取操作员工作流
func (h *WorkflowHandler) GetWorkflowsByOperator(c *gin.Context) {
	operatorID := c.Param("operatorId")
	if operatorID == "" {
		response.BadRequest(c, "Operator ID is required")
		return
	}

	workflows, err := h.workflowService.GetWorkflowsByOperator(c.Request.Context(), operatorID)
	if err != nil {
		h.handleError(c, err, "Failed to get workflows by operator")
		return
	}

	response.Success(c, workflows)
}

// AssignWorkflow 分配工作流
func (h *WorkflowHandler) AssignWorkflow(c *gin.Context) {
	workflowID := c.Param("id")
	if workflowID == "" {
		response.BadRequest(c, "Workflow ID is required")
		return
	}

	var req struct {
		OperatorID string `json:"operator_id" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid request body", err.Error())
		return
	}

	if err := h.workflowService.AssignWorkflow(c.Request.Context(), workflowID, req.OperatorID); err != nil {
		h.handleError(c, err, "Failed to assign workflow")
		return
	}

	response.Success(c, gin.H{"message": "Workflow assigned successfully"})
}

// LED指引控制

// ActivateLEDGuidance 激活LED指引
func (h *WorkflowHandler) ActivateLEDGuidance(c *gin.Context) {
	workflowID := c.Param("id")
	if workflowID == "" {
		response.BadRequest(c, "Workflow ID is required")
		return
	}

	if err := h.workflowService.ActivateLEDGuidance(c.Request.Context(), workflowID); err != nil {
		h.handleError(c, err, "Failed to activate LED guidance")
		return
	}

	response.Success(c, gin.H{"message": "LED guidance activated"})
}

// DeactivateLEDGuidance 关闭LED指引
func (h *WorkflowHandler) DeactivateLEDGuidance(c *gin.Context) {
	workflowID := c.Param("id")
	if workflowID == "" {
		response.BadRequest(c, "Workflow ID is required")
		return
	}

	if err := h.workflowService.DeactivateLEDGuidance(c.Request.Context(), workflowID); err != nil {
		h.handleError(c, err, "Failed to deactivate LED guidance")
		return
	}

	response.Success(c, gin.H{"message": "LED guidance deactivated"})
}

// 异常处理

// ReportException 报告异常
func (h *WorkflowHandler) ReportException(c *gin.Context) {
	workflowID := c.Param("id")
	if workflowID == "" {
		response.BadRequest(c, "Workflow ID is required")
		return
	}

	var req service.ReportExceptionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid request body", err.Error())
		return
	}

	if err := h.workflowService.ReportException(c.Request.Context(), workflowID, &req); err != nil {
		h.handleError(c, err, "Failed to report exception")
		return
	}

	response.Success(c, gin.H{"message": "Exception reported successfully"})
}

// GetWorkflowExceptions 获取工作流异常
func (h *WorkflowHandler) GetWorkflowExceptions(c *gin.Context) {
	workflowID := c.Param("id")
	if workflowID == "" {
		response.BadRequest(c, "Workflow ID is required")
		return
	}

	exceptions, err := h.workflowService.GetWorkflowExceptions(c.Request.Context(), workflowID)
	if err != nil {
		h.handleError(c, err, "Failed to get workflow exceptions")
		return
	}

	response.Success(c, exceptions)
}

// ResolveException 解决异常
func (h *WorkflowHandler) ResolveException(c *gin.Context) {
	workflowID := c.Param("id")
	exceptionID := c.Param("exceptionId")
	if workflowID == "" || exceptionID == "" {
		response.BadRequest(c, "Workflow ID and Exception ID are required")
		return
	}

	var req struct {
		Resolution string `json:"resolution" binding:"required"`
		ResolvedBy string `json:"resolved_by" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid request body", err.Error())
		return
	}

	if err := h.workflowService.ResolveException(c.Request.Context(), workflowID, exceptionID, req.Resolution, req.ResolvedBy); err != nil {
		h.handleError(c, err, "Failed to resolve exception")
		return
	}

	response.Success(c, gin.H{"message": "Exception resolved successfully"})
}

// 统计和报告

// GetWorkflowStatistics 获取工作流统计
func (h *WorkflowHandler) GetWorkflowStatistics(c *gin.Context) {
	var filter service.WorkflowStatisticsFilter

	if workflowType := c.Query("workflow_type"); workflowType != "" {
		filter.WorkflowType = &workflowType
	}
	if workStation := c.Query("work_station"); workStation != "" {
		filter.WorkStation = &workStation
	}
	if operatorID := c.Query("operator_id"); operatorID != "" {
		filter.OperatorID = &operatorID
	}
	if status := c.Query("status"); status != "" {
		filter.Status = &status
	}

	if startTimeStr := c.Query("start_time"); startTimeStr != "" {
		if startTime, err := time.Parse(time.RFC3339, startTimeStr); err == nil {
			filter.StartTime = &startTime
		}
	}
	if endTimeStr := c.Query("end_time"); endTimeStr != "" {
		if endTime, err := time.Parse(time.RFC3339, endTimeStr); err == nil {
			filter.EndTime = &endTime
		}
	}

	stats, err := h.workflowService.GetWorkflowStatistics(c.Request.Context(), filter)
	if err != nil {
		h.handleError(c, err, "Failed to get workflow statistics")
		return
	}

	response.Success(c, stats)
}

// GetOperatorPerformance 获取操作员绩效
func (h *WorkflowHandler) GetOperatorPerformance(c *gin.Context) {
	operatorID := c.Param("operatorId")
	if operatorID == "" {
		response.BadRequest(c, "Operator ID is required")
		return
	}

	startTimeStr := c.Query("start_time")
	endTimeStr := c.Query("end_time")

	var startTime, endTime time.Time
	var err error

	if startTimeStr != "" {
		startTime, err = time.Parse(time.RFC3339, startTimeStr)
		if err != nil {
			response.BadRequest(c, "Invalid start_time format", "Use RFC3339 format")
			return
		}
	} else {
		startTime = time.Now().AddDate(0, 0, -7) // 默认最近7天
	}

	if endTimeStr != "" {
		endTime, err = time.Parse(time.RFC3339, endTimeStr)
		if err != nil {
			response.BadRequest(c, "Invalid end_time format", "Use RFC3339 format")
			return
		}
	} else {
		endTime = time.Now()
	}

	performance, err := h.workflowService.GetOperatorPerformance(c.Request.Context(), operatorID, startTime, endTime)
	if err != nil {
		h.handleError(c, err, "Failed to get operator performance")
		return
	}

	response.Success(c, performance)
}

// 辅助方法

// handleError 处理错误响应
func (h *WorkflowHandler) handleError(c *gin.Context, err error, message string) {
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
func (h *WorkflowHandler) parseIntParam(c *gin.Context, param string, defaultValue int) int {
	if value := c.Query(param); value != "" {
		if parsed, err := strconv.Atoi(value); err == nil {
			return parsed
		}
	}
	return defaultValue
}