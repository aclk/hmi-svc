package handlers

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"go-backend/internal/application/services"
	"go-backend/internal/domain/wms/entity"
	"go-backend/internal/shared/types"
	"go-backend/pkg/response"
)

// QueueHandler 队列管理处理器
type QueueHandler struct {
	instructionService *services.InstructionProcessingService
	logger             types.Logger
}

// NewQueueHandler 创建队列管理处理器
func NewQueueHandler(
	instructionService *services.InstructionProcessingService,
	logger types.Logger,
) *QueueHandler {
	return &QueueHandler{
		instructionService: instructionService,
		logger:             logger,
	}
}

// RegisterRoutes 注册路由
func (h *QueueHandler) RegisterRoutes(router types.RouteGroup) {
	queues := router.Group("/queues")
	{
		queues.GET("", h.ListQueues)                  // 查询队列列表
		queues.GET("/:id", h.GetQueue)                // 队列详情
		queues.PUT("/:id", h.UpdateQueue)             // 更新队列状态
		queues.DELETE("/:id", h.DeleteQueue)          // 删除队列
		queues.POST("/:id/retry", h.RetryQueue)       // 重试失败队列
		queues.POST("/:id/dispatch", h.DispatchQueue) // 调度队列（现有功能）
		queues.POST("/import", h.ImportQueue)         // 导入队列（现有功能）
	}
}

// ListQueuesRequest 队列列表请求
type ListQueuesRequest struct {
	Status   string `form:"status"`                                       // 状态过滤
	Type     string `form:"type"`                                         // 类型过滤
	Priority *int   `form:"priority"`                                     // 优先级过滤
	Page     int    `form:"page,default=1" binding:"min=1"`               // 页码
	PageSize int    `form:"page_size,default=20" binding:"min=1,max=100"` // 每页数量
}

// ListQueues 查询队列列表
// @Summary 查询队列列表
// @Description 查询队列指令列表（支持过滤和分页）
// @Tags 队列管理
// @Accept json
// @Produce json
// @Param status query string false "队列状态" Enums(pending, queued, executing, completed, failed, cancelled)
// @Param type query string false "指令类型" Enums(inbound, outbound, move, inventory)
// @Param priority query int false "优先级"
// @Param page query int false "页码" default(1)
// @Param page_size query int false "每页数量" default(20)
// @Success 200 {object} response.Response{data=services.ListInstructionsResult}
// @Failure 400 {object} response.Response
// @Router /api/v1/queues [get]
func (h *QueueHandler) ListQueues(c *gin.Context) {
	var req ListQueuesRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		response.NewBuilder(c).
			WithCode(http.StatusBadRequest).
			WithMessage("Invalid request parameters").
			WithError(err).
			Build()
		return
	}

	// 默认值处理
	if req.Page == 0 {
		req.Page = 1
	}
	if req.PageSize == 0 {
		req.PageSize = 20
	}

	// 转换状态和类型为枚举
	var status *entity.InstructionStatus
	if req.Status != "" {
		s := entity.InstructionStatus(req.Status)
		status = &s
	}

	var instructionType *entity.InstructionType
	if req.Type != "" {
		t := entity.InstructionType(req.Type)
		instructionType = &t
	}

	query := &services.ListInstructionsQuery{
		Status:   status,
		Type:     instructionType,
		Page:     req.Page,
		PageSize: req.PageSize,
	}

	result, err := h.instructionService.ListInstructions(c.Request.Context(), query)
	if err != nil {
		response.NewBuilder(c).
			WithCode(http.StatusInternalServerError).
			WithMessage("Failed to list queues").
			WithError(err).
			Build()
		return
	}

	response.NewBuilder(c).WithData(result).Build()
}

// GetQueue 获取队列详情
// @Summary 获取队列详情
// @Description 根据ID获取队列指令的详细信息
// @Tags 队列管理
// @Accept json
// @Produce json
// @Param id path string true "队列指令ID"
// @Success 200 {object} response.Response{data=entity.HostInstruction}
// @Failure 404 {object} response.Response
// @Router /api/v1/queues/{id} [get]
func (h *QueueHandler) GetQueue(c *gin.Context) {
	queueID := c.Param("id")
	if queueID == "" {
		response.NewBuilder(c).
			WithCode(http.StatusBadRequest).
			WithMessage("Queue ID is required").
			Build()
		return
	}

	instruction, err := h.instructionService.GetInstruction(c.Request.Context(), queueID)
	if err != nil {
		response.NewBuilder(c).
			WithCode(http.StatusNotFound).
			WithMessage("Queue not found").
			WithError(err).
			Build()
		return
	}

	response.NewBuilder(c).WithData(instruction).Build()
}

// UpdateQueueRequest 更新队列请求
type UpdateQueueRequest struct {
	Status           *string `json:"status" binding:"omitempty,oneof=pending queued executing completed failed cancelled"`
	Priority         *int    `json:"priority"`
	AssignedOperator *string `json:"assigned_operator"`
	Notes            *string `json:"notes"`
}

// UpdateQueue 更新队列状态
// @Summary 更新队列状态
// @Description 更新队列指令的状态、优先级等信息
// @Tags 队列管理
// @Accept json
// @Produce json
// @Param id path string true "队列指令ID"
// @Param request body UpdateQueueRequest true "更新队列请求"
// @Success 200 {object} response.Response{data=entity.HostInstruction}
// @Failure 400 {object} response.Response
// @Router /api/v1/queues/{id} [put]
func (h *QueueHandler) UpdateQueue(c *gin.Context) {
	queueID := c.Param("id")
	if queueID == "" {
		response.NewBuilder(c).
			WithCode(http.StatusBadRequest).
			WithMessage("Queue ID is required").
			Build()
		return
	}

	var req UpdateQueueRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.NewBuilder(c).
			WithCode(http.StatusBadRequest).
			WithMessage("Invalid request parameters").
			WithError(err).
			Build()
		return
	}

	// 获取当前指令
	instruction, err := h.instructionService.GetInstruction(c.Request.Context(), queueID)
	if err != nil {
		response.NewBuilder(c).
			WithCode(http.StatusNotFound).
			WithMessage("Queue not found").
			WithError(err).
			Build()
		return
	}

	// 更新字段
	updatedBy := h.getUsernameFromContext(c)
	if req.Status != nil {
		status := entity.InstructionStatus(*req.Status)
		instruction.Status = status
	}
	if req.Priority != nil {
		instruction.Priority = *req.Priority
	}
	if req.AssignedOperator != nil {
		instruction.AssignedOperator = *req.AssignedOperator
	}
	if req.Notes != nil {
		instruction.Notes = *req.Notes
	}
	updateCmd := &services.UpdateInstructionCommand{
		InstructionID: queueID,
		UpdatedBy:     updatedBy,
	}

	if req.Status != nil {
		status := entity.InstructionStatus(*req.Status)
		updateCmd.Status = &status
	}
	if req.Priority != nil {
		updateCmd.Priority = req.Priority
	}
	if req.AssignedOperator != nil {
		updateCmd.AssignedOperator = req.AssignedOperator
	}
	if req.Notes != nil {
		updateCmd.Notes = req.Notes
	}

	updated, err := h.instructionService.UpdateInstruction(c.Request.Context(), updateCmd)
	if err != nil {
		response.NewBuilder(c).
			WithCode(http.StatusBadRequest).
			WithMessage("Failed to update queue").
			WithError(err).
			Build()
		return
	}

	response.NewBuilder(c).
		WithData(updated).
		WithMessage("Queue updated successfully").
		Build()
}

// DeleteQueue 删除队列
// @Summary 删除队列
// @Description 删除指定的队列指令（仅允许删除未执行的队列）
// @Tags 队列管理
// @Accept json
// @Produce json
// @Param id path string true "队列指令ID"
// @Success 200 {object} response.Response
// @Failure 400 {object} response.Response
// @Router /api/v1/queues/{id} [delete]
func (h *QueueHandler) DeleteQueue(c *gin.Context) {
	queueID := c.Param("id")
	if queueID == "" {
		response.NewBuilder(c).
			WithCode(http.StatusBadRequest).
			WithMessage("Queue ID is required").
			Build()
		return
	}

	// 获取指令检查状态
	instruction, err := h.instructionService.GetInstruction(c.Request.Context(), queueID)
	if err != nil {
		response.NewBuilder(c).
			WithCode(http.StatusNotFound).
			WithMessage("Queue not found").
			WithError(err).
			Build()
		return
	}

	// 只允许删除pending或failed状态的指令
	if instruction.Status != entity.InstructionStatusPending &&
		instruction.Status != entity.InstructionStatusFailed &&
		instruction.Status != entity.InstructionStatusCancelled {
		response.NewBuilder(c).
			WithCode(http.StatusBadRequest).
			WithMessage("Cannot delete queue in current status. Only pending, failed or cancelled queues can be deleted").
			Build()
		return
	}

	ctx := c.Request.Context()
	operator := h.getUsernameFromContext(c)

	switch instruction.Status {
	case entity.InstructionStatusPending, entity.InstructionStatusQueued:
		if err := h.instructionService.CancelInstruction(ctx, queueID, operator); err != nil {
			response.NewBuilder(c).
				WithCode(http.StatusBadRequest).
				WithMessage("Failed to cancel queue").
				WithError(err).
				Build()
			return
		}
	case entity.InstructionStatusFailed, entity.InstructionStatusCancelled:
		if err := h.instructionService.DeleteInstruction(ctx, queueID); err != nil {
			response.NewBuilder(c).
				WithCode(http.StatusBadRequest).
				WithMessage("Failed to delete queue").
				WithError(err).
				Build()
			return
		}
	default:
		response.NewBuilder(c).
			WithCode(http.StatusBadRequest).
			WithMessage("Cannot delete queue in current status. Only pending, queued, failed or cancelled queues can be removed").
			Build()
		return
	}

	response.NewBuilder(c).WithMessage("Queue deleted successfully").Build()
}

// RetryQueue 重试失败队列
// @Summary 重试失败队列
// @Description 重试执行失败的队列指令
// @Tags 队列管理
// @Accept json
// @Produce json
// @Param id path string true "队列指令ID"
// @Success 200 {object} response.Response
// @Failure 400 {object} response.Response
// @Router /api/v1/queues/{id}/retry [post]
func (h *QueueHandler) RetryQueue(c *gin.Context) {
	queueID := c.Param("id")
	if queueID == "" {
		response.NewBuilder(c).
			WithCode(http.StatusBadRequest).
			WithMessage("Queue ID is required").
			Build()
		return
	}

	operator := h.getUsernameFromContext(c)

	if err := h.instructionService.RetryInstruction(c.Request.Context(), queueID, operator); err != nil {
		response.NewBuilder(c).
			WithCode(http.StatusBadRequest).
			WithMessage("Failed to retry queue").
			WithError(err).
			Build()
		return
	}

	if updated, getErr := h.instructionService.GetInstruction(c.Request.Context(), queueID); getErr == nil && updated != nil {
		response.NewBuilder(c).
			WithData(updated).
			WithMessage("Queue retry initiated successfully").Build()
	} else {
		response.NewBuilder(c).
			WithMessage("Queue retry initiated successfully").Build()
	}
}

// DispatchQueueRequest 调度队列请求
type DispatchQueueRequest struct {
	Force bool `json:"force"` // 强制调度
}

// DispatchQueue 调度队列
// @Summary 调度队列
// @Description 手动调度队列指令到PLC执行
// @Tags 队列管理
// @Accept json
// @Produce json
// @Param id path string true "队列指令ID"
// @Param request body DispatchQueueRequest false "调度请求"
// @Success 200 {object} response.Response
// @Failure 400 {object} response.Response
// @Router /api/v1/queues/{id}/dispatch [post]
func (h *QueueHandler) DispatchQueue(c *gin.Context) {
	queueID := c.Param("id")
	if queueID == "" {
		response.NewBuilder(c).
			WithCode(http.StatusBadRequest).
			WithMessage("Queue ID is required").
			Build()
		return
	}

	var req DispatchQueueRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		// 允许空body
		req.Force = false
	}

	// 执行指令
	executeCmd := &services.ExecuteInstructionCommand{
		InstructionID: queueID,
		Operator:      h.getUsernameFromContext(c),
	}

	if err := h.instructionService.ExecuteInstruction(c.Request.Context(), executeCmd); err != nil {
		response.NewBuilder(c).
			WithCode(http.StatusBadRequest).
			WithMessage("Failed to dispatch queue").
			WithError(err).
			Build()
		return
	}

	response.NewBuilder(c).WithMessage("Queue dispatched successfully").Build()
}

// ImportQueueRequest 导入队列请求
type ImportQueueRequest struct {
	Instructions []CreateQueueInstructionRequest `json:"instructions" binding:"required,min=1,dive"`
}

// CreateQueueInstructionRequest 创建队列指令请求
type CreateQueueInstructionRequest struct {
	InstructionID     string  `json:"instruction_id"`
	InstructionType   string  `json:"instruction_type" binding:"required,oneof=inbound outbound move inventory"`
	InstructionName   string  `json:"instruction_name"`
	Priority          int     `json:"priority"`
	TrayCode          string  `json:"tray_code"`
	GridID            int     `json:"grid_id"`
	ItemCode          string  `json:"item_code"`
	ItemName          string  `json:"item_name"`
	SkuCode           string  `json:"sku_code"`
	RequestedQuantity float64 `json:"requested_quantity"`
	ExportID          int     `json:"export_id"`
	ExportCode        string  `json:"export_code"`
	SourceLocation    string  `json:"source_location"`
	TargetLocation    string  `json:"target_location"`
	IsSimulation      bool    `json:"is_simulation"`
	IsUrgent          bool    `json:"is_urgent"`
}

// ImportQueue 批量导入队列
// @Summary 批量导入队列
// @Description 批量导入队列指令
// @Tags 队列管理
// @Accept json
// @Produce json
// @Param request body ImportQueueRequest true "导入队列请求"
// @Success 200 {object} response.Response
// @Failure 400 {object} response.Response
// @Router /api/v1/queues/import [post]
func (h *QueueHandler) ImportQueue(c *gin.Context) {
	var req ImportQueueRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.NewBuilder(c).
			WithCode(http.StatusBadRequest).
			WithMessage("Invalid request parameters").
			WithError(err).
			Build()
		return
	}

	createdBy := h.getUsernameFromContext(c)
	successCount := 0
	failedCount := 0
	errors := []string{}

	// 批量创建指令
	for _, instReq := range req.Instructions {
		cmd := &services.CreateInstructionCommand{
			InstructionID:     instReq.InstructionID,
			InstructionType:   entity.InstructionType(instReq.InstructionType),
			InstructionName:   instReq.InstructionName,
			Priority:          instReq.Priority,
			TrayCode:          instReq.TrayCode,
			GridID:            instReq.GridID,
			ItemCode:          instReq.ItemCode,
			ItemName:          instReq.ItemName,
			SkuCode:           instReq.SkuCode,
			RequestedQuantity: instReq.RequestedQuantity,
			ExportID:          instReq.ExportID,
			ExportCode:        instReq.ExportCode,
			SourceLocation:    instReq.SourceLocation,
			TargetLocation:    instReq.TargetLocation,
			IsSimulation:      instReq.IsSimulation,
			IsUrgent:          instReq.IsUrgent,
			CreatedBy:         createdBy,
		}

		_, err := h.instructionService.CreateInstruction(c.Request.Context(), cmd)
		if err != nil {
			failedCount++
			errors = append(errors, err.Error())
			h.logger.Error("Failed to import queue instruction", "error", err, "instructionID", instReq.InstructionID)
		} else {
			successCount++
		}
	}

	result := map[string]interface{}{
		"total":   len(req.Instructions),
		"success": successCount,
		"failed":  failedCount,
	}

	if failedCount > 0 {
		result["errors"] = errors
	}

	response.NewBuilder(c).
		WithData(result).
		WithMessage("Queue import completed").
		Build()
}

// Helper methods

func (h *QueueHandler) getUsernameFromContext(c *gin.Context) string {
	username, exists := c.Get("username")
	if !exists {
		return "system"
	}
	if usernameStr, ok := username.(string); ok {
		return usernameStr
	}
	return "system"
}

func (h *QueueHandler) getIDFromPath(c *gin.Context, param string) (uint, error) {
	idStr := c.Param(param)
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		return 0, err
	}
	return uint(id), nil
}
