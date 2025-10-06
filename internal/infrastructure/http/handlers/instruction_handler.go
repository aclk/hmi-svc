package handlers

import (
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"

	"go-backend/internal/application/services"
	"go-backend/internal/domain/wms/entity"
	"go-backend/internal/shared/types"
	"go-backend/pkg/response"
)

// InstructionHandler 指令处理器
type InstructionHandler struct {
	instructionService *services.InstructionProcessingService
}

// NewInstructionHandler 创建指令处理器
func NewInstructionHandler(instructionService *services.InstructionProcessingService) *InstructionHandler {
	return &InstructionHandler{
		instructionService: instructionService,
	}
}

// RegisterRoutes 注册路由
func (h *InstructionHandler) RegisterRoutes(router types.RouteGroup) {
	instructions := router.Group("/v2/instructions")
	{
		instructions.POST("", h.CreateInstruction)
		instructions.GET("", h.ListInstructions)
		instructions.GET("/pending", h.GetPendingInstructions)
		instructions.GET("/stats", h.GetInstructionStats)
		instructions.GET("/:id", h.GetInstruction)
		instructions.POST("/:id/execute", h.ExecuteInstruction)
		instructions.POST("/:id/complete", h.CompleteInstruction)
		instructions.POST("/:id/fail", h.FailInstruction)
		instructions.POST("/:id/cancel", h.CancelInstruction)
		instructions.POST("/:id/retry", h.RetryInstruction)
	}
}

// CreateInstructionRequest 创建指令请求
type CreateInstructionRequest struct {
	InstructionID     string                 `json:"instruction_id"`
	InstructionType   entity.InstructionType `json:"instruction_type" binding:"required"`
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
}

// CreateInstruction 创建指令
// @Summary 创建指令
// @Description 创建新的仓库指令
// @Tags 指令管理
// @Accept json
// @Produce json
// @Param request body CreateInstructionRequest true "创建指令请求"
// @Success 200 {object} response.Response{data=entity.HostInstruction}
// @Failure 400 {object} response.Response
// @Router /v2/instructions [post]
func (h *InstructionHandler) CreateInstruction(c *gin.Context) {
	var req CreateInstructionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.NewBuilder(c).
			WithCode(http.StatusBadRequest).
			WithMessage("Invalid request parameters").
			WithError(err).
			Build()
		return
	}

	createdBy, _ := c.Get("username")
	createdByUsername, ok := createdBy.(string)
	if !ok {
		createdByUsername = "system"
	}

	cmd := &services.CreateInstructionCommand{
		InstructionID:     req.InstructionID,
		InstructionType:   req.InstructionType,
		InstructionName:   req.InstructionName,
		Priority:          req.Priority,
		TrayCode:          req.TrayCode,
		GridID:            req.GridID,
		ItemCode:          req.ItemCode,
		ItemName:          req.ItemName,
		SkuCode:           req.SkuCode,
		RequestedQuantity: req.RequestedQuantity,
		ExportID:          req.ExportID,
		ExportCode:        req.ExportCode,
		SourceLocation:    req.SourceLocation,
		TargetLocation:    req.TargetLocation,
		IsSimulation:      req.IsSimulation,
		IsUrgent:          req.IsUrgent,
		CreatedBy:         createdByUsername,
	}

	instruction, err := h.instructionService.CreateInstruction(c.Request.Context(), cmd)
	if err != nil {
		response.NewBuilder(c).
			WithCode(http.StatusBadRequest).
			WithMessage("Create instruction failed").
			WithError(err).
			Build()
		return
	}

	response.NewBuilder(c).
		WithData(instruction).
		WithMessage("Instruction created successfully").
		Build()
}

// ListInstructionsRequest 指令列表请求
type ListInstructionsRequest struct {
	Status    *entity.InstructionStatus `form:"status"`
	Type      *entity.InstructionType   `form:"type"`
	StartTime *time.Time                `form:"start_time" time_format:"2006-01-02"`
	EndTime   *time.Time                `form:"end_time" time_format:"2006-01-02"`
	Page      int                       `form:"page" binding:"min=1"`
	PageSize  int                       `form:"page_size" binding:"min=1,max=100"`
}

// ListInstructions 查询指令列表
// @Summary 查询指令列表
// @Description 查询指令列表（支持过滤和分页）
// @Tags 指令管理
// @Accept json
// @Produce json
// @Param status query string false "指令状态"
// @Param type query string false "指令类型"
// @Param start_time query string false "开始时间"
// @Param end_time query string false "结束时间"
// @Param page query int false "页码" default(1)
// @Param page_size query int false "每页数量" default(20)
// @Success 200 {object} response.Response{data=services.ListInstructionsResult}
// @Failure 400 {object} response.Response
// @Router /v2/instructions [get]
func (h *InstructionHandler) ListInstructions(c *gin.Context) {
	var req ListInstructionsRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		response.NewBuilder(c).
			WithCode(http.StatusBadRequest).
			WithMessage("Invalid request parameters").
			WithError(err).
			Build()
		return
	}

	if req.Page == 0 {
		req.Page = 1
	}
	if req.PageSize == 0 {
		req.PageSize = 20
	}

	query := &services.ListInstructionsQuery{
		Status:   req.Status,
		Type:     req.Type,
		Page:     req.Page,
		PageSize: req.PageSize,
	}

	result, err := h.instructionService.ListInstructions(c.Request.Context(), query)
	if err != nil {
		response.NewBuilder(c).
			WithCode(http.StatusInternalServerError).
			WithMessage("Query instructions failed").
			WithError(err).
			Build()
		return
	}

	response.NewBuilder(c).
		WithData(result).
		Build()
}

// GetInstruction 获取指令详情
// @Summary 获取指令详情
// @Description 获取指令详情
// @Tags 指令管理
// @Accept json
// @Produce json
// @Param id path string true "指令ID（instruction_id）"
// @Success 200 {object} response.Response{data=entity.HostInstruction}
// @Failure 404 {object} response.Response
// @Router /v2/instructions/{id} [get]
func (h *InstructionHandler) GetInstruction(c *gin.Context) {
	instructionID := c.Param("id")
	if instructionID == "" {
		response.NewBuilder(c).
			WithCode(http.StatusBadRequest).
			WithMessage("Instruction ID is required").
			Build()
		return
	}

	instruction, err := h.instructionService.GetInstruction(c.Request.Context(), instructionID)
	if err != nil {
		response.NewBuilder(c).
			WithCode(http.StatusNotFound).
			WithMessage("Instruction not found").
			WithError(err).
			Build()
		return
	}

	response.NewBuilder(c).
		WithData(instruction).
		Build()
}

// ExecuteInstructionRequest 执行指令请求
type ExecuteInstructionRequest struct {
	Operator string `json:"operator"`
}

// ExecuteInstruction 执行指令
// @Summary 执行指令
// @Description 开始执行指令
// @Tags 指令管理
// @Accept json
// @Produce json
// @Param id path string true "指令ID"
// @Param request body ExecuteInstructionRequest true "执行请求"
// @Success 200 {object} response.Response
// @Failure 400 {object} response.Response
// @Router /v2/instructions/{id}/execute [post]
func (h *InstructionHandler) ExecuteInstruction(c *gin.Context) {
	instructionID := c.Param("id")
	if instructionID == "" {
		response.NewBuilder(c).
			WithCode(http.StatusBadRequest).
			WithMessage("Instruction ID is required").
			Build()
		return
	}

	var req ExecuteInstructionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		// 允许空body，使用context中的用户
		req.Operator = ""
	}

	if req.Operator == "" {
		operator, _ := c.Get("username")
		if op, ok := operator.(string); ok {
			req.Operator = op
		} else {
			req.Operator = "system"
		}
	}

	cmd := &services.ExecuteInstructionCommand{
		InstructionID: instructionID,
		Operator:      req.Operator,
	}

	if err := h.instructionService.ExecuteInstruction(c.Request.Context(), cmd); err != nil {
		response.NewBuilder(c).
			WithCode(http.StatusBadRequest).
			WithMessage("Execute instruction failed").
			WithError(err).
			Build()
		return
	}

	response.NewBuilder(c).
		WithMessage("Instruction execution started").
		Build()
}

// CompleteInstructionRequest 完成指令请求
type CompleteInstructionRequest struct {
	ActualQuantity float64 `json:"actual_quantity"`
	Operator       string  `json:"operator"`
}

// CompleteInstruction 完成指令
// @Summary 完成指令
// @Description 标记指令为完成
// @Tags 指令管理
// @Accept json
// @Produce json
// @Param id path string true "指令ID"
// @Param request body CompleteInstructionRequest true "完成请求"
// @Success 200 {object} response.Response
// @Failure 400 {object} response.Response
// @Router /v2/instructions/{id}/complete [post]
func (h *InstructionHandler) CompleteInstruction(c *gin.Context) {
	instructionID := c.Param("id")
	if instructionID == "" {
		response.NewBuilder(c).
			WithCode(http.StatusBadRequest).
			WithMessage("Instruction ID is required").
			Build()
		return
	}

	var req CompleteInstructionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		req.ActualQuantity = 0
		req.Operator = ""
	}

	if req.Operator == "" {
		operator, _ := c.Get("username")
		if op, ok := operator.(string); ok {
			req.Operator = op
		} else {
			req.Operator = "system"
		}
	}

	cmd := &services.CompleteInstructionCommand{
		InstructionID:  instructionID,
		ActualQuantity: req.ActualQuantity,
		Operator:       req.Operator,
	}

	if err := h.instructionService.CompleteInstruction(c.Request.Context(), cmd); err != nil {
		response.NewBuilder(c).
			WithCode(http.StatusBadRequest).
			WithMessage("Complete instruction failed").
			WithError(err).
			Build()
		return
	}

	response.NewBuilder(c).
		WithMessage("Instruction completed successfully").
		Build()
}

// FailInstructionRequest 指令失败请求
type FailInstructionRequest struct {
	ErrorCode    string `json:"error_code" binding:"required"`
	ErrorMessage string `json:"error_message" binding:"required"`
}

// FailInstruction 标记指令失败
// @Summary 标记指令失败
// @Description 标记指令执行失败
// @Tags 指令管理
// @Accept json
// @Produce json
// @Param id path string true "指令ID"
// @Param request body FailInstructionRequest true "失败请求"
// @Success 200 {object} response.Response
// @Failure 400 {object} response.Response
// @Router /v2/instructions/{id}/fail [post]
func (h *InstructionHandler) FailInstruction(c *gin.Context) {
	instructionID := c.Param("id")
	if instructionID == "" {
		response.NewBuilder(c).
			WithCode(http.StatusBadRequest).
			WithMessage("Instruction ID is required").
			Build()
		return
	}

	var req FailInstructionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.NewBuilder(c).
			WithCode(http.StatusBadRequest).
			WithMessage("Invalid request parameters").
			WithError(err).
			Build()
		return
	}

	cmd := &services.FailInstructionCommand{
		InstructionID: instructionID,
		ErrorCode:     req.ErrorCode,
		ErrorMessage:  req.ErrorMessage,
	}

	if err := h.instructionService.FailInstruction(c.Request.Context(), cmd); err != nil {
		response.NewBuilder(c).
			WithCode(http.StatusBadRequest).
			WithMessage("Fail instruction failed").
			WithError(err).
			Build()
		return
	}

	response.NewBuilder(c).
		WithMessage("Instruction marked as failed").
		Build()
}

// CancelInstruction 取消指令
// @Summary 取消指令
// @Description 取消待执行的指令
// @Tags 指令管理
// @Accept json
// @Produce json
// @Param id path string true "指令ID"
// @Success 200 {object} response.Response
// @Failure 400 {object} response.Response
// @Router /v2/instructions/{id}/cancel [post]
func (h *InstructionHandler) CancelInstruction(c *gin.Context) {
	instructionID := c.Param("id")
	if instructionID == "" {
		response.NewBuilder(c).
			WithCode(http.StatusBadRequest).
			WithMessage("Instruction ID is required").
			Build()
		return
	}

	operator, _ := c.Get("username")
	operatorUsername, ok := operator.(string)
	if !ok {
		operatorUsername = "system"
	}

	if err := h.instructionService.CancelInstruction(c.Request.Context(), instructionID, operatorUsername); err != nil {
		response.NewBuilder(c).
			WithCode(http.StatusBadRequest).
			WithMessage("Cancel instruction failed").
			WithError(err).
			Build()
		return
	}

	response.NewBuilder(c).
		WithMessage("Instruction cancelled successfully").
		Build()
}

// RetryInstruction 重试指令
// @Summary 重试指令
// @Description 重试失败的指令
// @Tags 指令管理
// @Accept json
// @Produce json
// @Param id path string true "指令ID"
// @Success 200 {object} response.Response
// @Failure 400 {object} response.Response
// @Router /v2/instructions/{id}/retry [post]
func (h *InstructionHandler) RetryInstruction(c *gin.Context) {
	instructionID := c.Param("id")
	if instructionID == "" {
		response.NewBuilder(c).
			WithCode(http.StatusBadRequest).
			WithMessage("Instruction ID is required").
			Build()
		return
	}

	operator, _ := c.Get("username")
	operatorUsername, ok := operator.(string)
	if !ok {
		operatorUsername = "system"
	}

	if err := h.instructionService.RetryInstruction(c.Request.Context(), instructionID, operatorUsername); err != nil {
		response.NewBuilder(c).
			WithCode(http.StatusBadRequest).
			WithMessage("Retry instruction failed").
			WithError(err).
			Build()
		return
	}

	response.NewBuilder(c).
		WithMessage("Instruction retry initiated").
		Build()
}

// GetPendingInstructions 获取待处理指令
// @Summary 获取待处理指令
// @Description 获取按优先级排序的待处理指令
// @Tags 指令管理
// @Accept json
// @Produce json
// @Param limit query int false "数量限制" default(10)
// @Success 200 {object} response.Response{data=[]entity.HostInstruction}
// @Failure 400 {object} response.Response
// @Router /v2/instructions/pending [get]
func (h *InstructionHandler) GetPendingInstructions(c *gin.Context) {
	limitStr := c.DefaultQuery("limit", "10")
	limit, err := strconv.Atoi(limitStr)
	if err != nil || limit <= 0 {
		limit = 10
	}

	instructions, err := h.instructionService.GetPendingInstructions(c.Request.Context(), limit)
	if err != nil {
		response.NewBuilder(c).
			WithCode(http.StatusInternalServerError).
			WithMessage("Query pending instructions failed").
			WithError(err).
			Build()
		return
	}

	response.NewBuilder(c).
		WithData(instructions).
		Build()
}

// GetInstructionStats 获取指令统计
// @Summary 获取指令统计
// @Description 获取各状态指令的统计信息
// @Tags 指令管理
// @Accept json
// @Produce json
// @Success 200 {object} response.Response{data=map[string]int}
// @Failure 400 {object} response.Response
// @Router /v2/instructions/stats [get]
func (h *InstructionHandler) GetInstructionStats(c *gin.Context) {
	stats, err := h.instructionService.GetInstructionStats(c.Request.Context())
	if err != nil {
		response.NewBuilder(c).
			WithCode(http.StatusInternalServerError).
			WithMessage("Query instruction stats failed").
			WithError(err).
			Build()
		return
	}

	response.NewBuilder(c).
		WithData(stats).
		Build()
}
