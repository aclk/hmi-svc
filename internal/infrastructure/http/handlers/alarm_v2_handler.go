package handlers

import (
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"

	"go-backend/internal/application/services"
	"go-backend/internal/domain/core/entity"
	"go-backend/internal/shared/types"
	"go-backend/pkg/response"
)

// AlarmV2Handler 告警管理处理器
type AlarmV2Handler struct {
	alarmService *services.AlarmManagementService
}

// NewAlarmV2Handler 创建告警管理处理器
func NewAlarmV2Handler(alarmService *services.AlarmManagementService) *AlarmV2Handler {
	return &AlarmV2Handler{
		alarmService: alarmService,
	}
}

// RegisterRoutes 注册路由
func (h *AlarmV2Handler) RegisterRoutes(router types.RouteGroup) {
	alarms := router.Group("/v2/alarms")
	{
		alarms.POST("", h.CreateAlarm)
		alarms.GET("", h.ListAlarms)
		alarms.GET("/active", h.GetActiveAlarms)
		alarms.GET("/unacknowledged", h.GetUnacknowledgedAlarms)
		alarms.GET("/stats", h.GetAlarmStatistics)
		alarms.GET("/:id", h.GetAlarm)
		alarms.POST("/:id/acknowledge", h.AcknowledgeAlarm)
		alarms.POST("/:id/clear", h.ClearAlarm)
		alarms.POST("/batch-acknowledge", h.BatchAcknowledge)
		alarms.POST("/batch-clear", h.BatchClear)
		alarms.DELETE("/cleanup", h.CleanupOldAlarms)
	}
}

// CreateAlarmRequest 创建告警请求
type CreateAlarmRequest struct {
	AlarmCode    string            `json:"alarm_code" binding:"required"`
	AlarmLevel   entity.AlarmLevel `json:"alarm_level" binding:"required"`
	AlarmMessage string            `json:"alarm_message" binding:"required"`
	AlarmSource  string            `json:"alarm_source"`
	TrayCode     string            `json:"tray_code"`
	TagName      string            `json:"tag_name"`
	TagValue     string            `json:"tag_value"`
}

// CreateAlarm 创建告警
// @Summary 创建告警
// @Description 创建新的系统告警
// @Tags 告警管理
// @Accept json
// @Produce json
// @Param request body CreateAlarmRequest true "创建告警请求"
// @Success 200 {object} response.Response{data=entity.SystemAlarm}
// @Failure 400 {object} response.Response
// @Router /v2/alarms [post]
func (h *AlarmV2Handler) CreateAlarm(c *gin.Context) {
	var req CreateAlarmRequest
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

	cmd := &services.CreateAlarmCommand{
		AlarmCode:    req.AlarmCode,
		AlarmLevel:   req.AlarmLevel,
		AlarmMessage: req.AlarmMessage,
		AlarmSource:  req.AlarmSource,
		TrayCode:     req.TrayCode,
		TagName:      req.TagName,
		TagValue:     req.TagValue,
		CreatedBy:    createdByUsername,
	}

	alarm, err := h.alarmService.CreateAlarm(c.Request.Context(), cmd)
	if err != nil {
		response.NewBuilder(c).
			WithCode(http.StatusBadRequest).
			WithMessage("Create alarm failed").
			WithError(err).
			Build()
		return
	}

	response.NewBuilder(c).
		WithData(alarm).
		WithMessage("Alarm created successfully").
		Build()
}

// ListAlarmsRequest 告警列表请求
type ListAlarmsRequest struct {
	Status     *entity.AlarmStatus `form:"status"`
	AlarmLevel *entity.AlarmLevel  `form:"alarm_level"`
	StartTime  *time.Time          `form:"start_time" time_format:"2006-01-02"`
	EndTime    *time.Time          `form:"end_time" time_format:"2006-01-02"`
	Page       int                 `form:"page" binding:"min=1"`
	PageSize   int                 `form:"page_size" binding:"min=1,max=100"`
}

// ListAlarms 查询告警列表
// @Summary 查询告警列表
// @Description 查询告警列表（支持状态、级别、时间过滤和分页）
// @Tags 告警管理
// @Accept json
// @Produce json
// @Param status query string false "告警状态"
// @Param alarm_level query string false "告警级别"
// @Param start_time query string false "开始时间"
// @Param end_time query string false "结束时间"
// @Param page query int false "页码" default(1)
// @Param page_size query int false "每页数量" default(20)
// @Success 200 {object} response.Response{data=services.ListAlarmsResult}
// @Failure 400 {object} response.Response
// @Router /v2/alarms [get]
func (h *AlarmV2Handler) ListAlarms(c *gin.Context) {
	var req ListAlarmsRequest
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

	query := &services.ListAlarmsQuery{
		Status:     req.Status,
		AlarmLevel: req.AlarmLevel,
		StartTime:  req.StartTime,
		EndTime:    req.EndTime,
		Page:       req.Page,
		PageSize:   req.PageSize,
	}

	result, err := h.alarmService.ListAlarms(c.Request.Context(), query)
	if err != nil {
		response.NewBuilder(c).
			WithCode(http.StatusInternalServerError).
			WithMessage("Query alarms failed").
			WithError(err).
			Build()
		return
	}

	response.NewBuilder(c).
		WithData(result).
		Build()
}

// GetAlarm 获取告警详情
// @Summary 获取告警详情
// @Description 获取告警详情
// @Tags 告警管理
// @Accept json
// @Produce json
// @Param id path int true "告警ID"
// @Success 200 {object} response.Response{data=entity.SystemAlarm}
// @Failure 404 {object} response.Response
// @Router /v2/alarms/{id} [get]
func (h *AlarmV2Handler) GetAlarm(c *gin.Context) {
	idStr := c.Param("id")
	alarmID, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		response.NewBuilder(c).
			WithCode(http.StatusBadRequest).
			WithMessage("Invalid alarm ID").
			WithError(err).
			Build()
		return
	}

	cmd := &services.GetAlarmCommand{
		AlarmID: uint(alarmID),
	}

	alarm, err := h.alarmService.GetAlarm(c.Request.Context(), cmd)
	if err != nil {
		response.NewBuilder(c).
			WithCode(http.StatusNotFound).
			WithMessage("Alarm not found").
			WithError(err).
			Build()
		return
	}

	response.NewBuilder(c).
		WithData(alarm).
		Build()
}

// AcknowledgeAlarmV2Request 确认告警请求
type AcknowledgeAlarmV2Request struct {
	AckNotes string `json:"ack_notes"`
}

// AcknowledgeAlarm 确认告警
// @Summary 确认告警
// @Description 确认告警
// @Tags 告警管理
// @Accept json
// @Produce json
// @Param id path int true "告警ID"
// @Param request body AcknowledgeAlarmV2Request true "确认请求"
// @Success 200 {object} response.Response{data=entity.SystemAlarm}
// @Failure 400 {object} response.Response
// @Router /v2/alarms/{id}/acknowledge [post]
func (h *AlarmV2Handler) AcknowledgeAlarm(c *gin.Context) {
	idStr := c.Param("id")
	alarmID, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		response.NewBuilder(c).
			WithCode(http.StatusBadRequest).
			WithMessage("Invalid alarm ID").
			WithError(err).
			Build()
		return
	}

	var req AcknowledgeAlarmV2Request
	if err := c.ShouldBindJSON(&req); err != nil {
		// 允许空body
		req.AckNotes = ""
	}

	acknowledgedBy, _ := c.Get("username")
	acknowledgedByUsername, ok := acknowledgedBy.(string)
	if !ok {
		acknowledgedByUsername = "system"
	}

	cmd := &services.AcknowledgeAlarmCommand{
		AlarmID:        uint(alarmID),
		AcknowledgedBy: acknowledgedByUsername,
		AckNotes:       req.AckNotes,
	}

	alarm, err := h.alarmService.AcknowledgeAlarm(c.Request.Context(), cmd)
	if err != nil {
		response.NewBuilder(c).
			WithCode(http.StatusBadRequest).
			WithMessage("Acknowledge alarm failed").
			WithError(err).
			Build()
		return
	}

	response.NewBuilder(c).
		WithData(alarm).
		WithMessage("Alarm acknowledged successfully").
		Build()
}

// ClearAlarmRequest 清除告警请求
type ClearAlarmRequest struct {
	ClearNotes string `json:"clear_notes"`
}

// ClearAlarm 清除告警
// @Summary 清除告警
// @Description 清除告警
// @Tags 告警管理
// @Accept json
// @Produce json
// @Param id path int true "告警ID"
// @Param request body ClearAlarmRequest true "清除请求"
// @Success 200 {object} response.Response{data=entity.SystemAlarm}
// @Failure 400 {object} response.Response
// @Router /v2/alarms/{id}/clear [post]
func (h *AlarmV2Handler) ClearAlarm(c *gin.Context) {
	idStr := c.Param("id")
	alarmID, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		response.NewBuilder(c).
			WithCode(http.StatusBadRequest).
			WithMessage("Invalid alarm ID").
			WithError(err).
			Build()
		return
	}

	var req ClearAlarmRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		// 允许空body
		req.ClearNotes = ""
	}

	clearedBy, _ := c.Get("username")
	clearedByUsername, ok := clearedBy.(string)
	if !ok {
		clearedByUsername = "system"
	}

	cmd := &services.ClearAlarmCommand{
		AlarmID:    uint(alarmID),
		ClearedBy:  clearedByUsername,
		ClearNotes: req.ClearNotes,
	}

	alarm, err := h.alarmService.ClearAlarm(c.Request.Context(), cmd)
	if err != nil {
		response.NewBuilder(c).
			WithCode(http.StatusBadRequest).
			WithMessage("Clear alarm failed").
			WithError(err).
			Build()
		return
	}

	response.NewBuilder(c).
		WithData(alarm).
		WithMessage("Alarm cleared successfully").
		Build()
}

// BatchAcknowledgeRequest 批量确认请求
type BatchAcknowledgeRequest struct {
	AlarmIDs []uint `json:"alarm_ids" binding:"required"`
	AckNotes string `json:"ack_notes"`
}

// BatchAcknowledge 批量确认告警
// @Summary 批量确认告警
// @Description 批量确认多个告警
// @Tags 告警管理
// @Accept json
// @Produce json
// @Param request body BatchAcknowledgeRequest true "批量确认请求"
// @Success 200 {object} response.Response
// @Failure 400 {object} response.Response
// @Router /v2/alarms/batch-acknowledge [post]
func (h *AlarmV2Handler) BatchAcknowledge(c *gin.Context) {
	var req BatchAcknowledgeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.NewBuilder(c).
			WithCode(http.StatusBadRequest).
			WithMessage("Invalid request parameters").
			WithError(err).
			Build()
		return
	}

	acknowledgedBy, _ := c.Get("username")
	acknowledgedByUsername, ok := acknowledgedBy.(string)
	if !ok {
		acknowledgedByUsername = "system"
	}

	cmd := &services.BatchAcknowledgeCommand{
		AlarmIDs:       req.AlarmIDs,
		AcknowledgedBy: acknowledgedByUsername,
		AckNotes:       req.AckNotes,
	}

	if err := h.alarmService.BatchAcknowledge(c.Request.Context(), cmd); err != nil {
		response.NewBuilder(c).
			WithCode(http.StatusBadRequest).
			WithMessage("Batch acknowledge failed").
			WithError(err).
			Build()
		return
	}

	response.NewBuilder(c).
		WithMessage("Alarms acknowledged successfully").
		Build()
}

// BatchClearRequest 批量清除请求
type BatchClearRequest struct {
	AlarmIDs   []uint `json:"alarm_ids" binding:"required"`
	ClearNotes string `json:"clear_notes"`
}

// BatchClear 批量清除告警
// @Summary 批量清除告警
// @Description 批量清除多个告警
// @Tags 告警管理
// @Accept json
// @Produce json
// @Param request body BatchClearRequest true "批量清除请求"
// @Success 200 {object} response.Response
// @Failure 400 {object} response.Response
// @Router /v2/alarms/batch-clear [post]
func (h *AlarmV2Handler) BatchClear(c *gin.Context) {
	var req BatchClearRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.NewBuilder(c).
			WithCode(http.StatusBadRequest).
			WithMessage("Invalid request parameters").
			WithError(err).
			Build()
		return
	}

	clearedBy, _ := c.Get("username")
	clearedByUsername, ok := clearedBy.(string)
	if !ok {
		clearedByUsername = "system"
	}

	cmd := &services.BatchClearCommand{
		AlarmIDs:   req.AlarmIDs,
		ClearedBy:  clearedByUsername,
		ClearNotes: req.ClearNotes,
	}

	if err := h.alarmService.BatchClear(c.Request.Context(), cmd); err != nil {
		response.NewBuilder(c).
			WithCode(http.StatusBadRequest).
			WithMessage("Batch clear failed").
			WithError(err).
			Build()
		return
	}

	response.NewBuilder(c).
		WithMessage("Alarms cleared successfully").
		Build()
}

// GetActiveAlarms 获取活跃告警
// @Summary 获取活跃告警
// @Description 获取所有活跃状态的告警
// @Tags 告警管理
// @Accept json
// @Produce json
// @Success 200 {object} response.Response{data=[]entity.SystemAlarm}
// @Failure 400 {object} response.Response
// @Router /v2/alarms/active [get]
func (h *AlarmV2Handler) GetActiveAlarms(c *gin.Context) {
	alarms, err := h.alarmService.GetActiveAlarms(c.Request.Context())
	if err != nil {
		response.NewBuilder(c).
			WithCode(http.StatusInternalServerError).
			WithMessage("Query active alarms failed").
			WithError(err).
			Build()
		return
	}

	response.NewBuilder(c).
		WithData(alarms).
		Build()
}

// GetUnacknowledgedAlarms 获取未确认告警
// @Summary 获取未确认告警
// @Description 获取所有未确认的告警
// @Tags 告警管理
// @Accept json
// @Produce json
// @Success 200 {object} response.Response{data=[]entity.SystemAlarm}
// @Failure 400 {object} response.Response
// @Router /v2/alarms/unacknowledged [get]
func (h *AlarmV2Handler) GetUnacknowledgedAlarms(c *gin.Context) {
	alarms, err := h.alarmService.GetUnacknowledgedAlarms(c.Request.Context())
	if err != nil {
		response.NewBuilder(c).
			WithCode(http.StatusInternalServerError).
			WithMessage("Query unacknowledged alarms failed").
			WithError(err).
			Build()
		return
	}

	response.NewBuilder(c).
		WithData(alarms).
		Build()
}

// GetAlarmStatistics 获取告警统计
// @Summary 获取告警统计
// @Description 获取告警统计信息
// @Tags 告警管理
// @Accept json
// @Produce json
// @Success 200 {object} response.Response{data=map[string]interface{}}
// @Failure 400 {object} response.Response
// @Router /v2/alarms/stats [get]
func (h *AlarmV2Handler) GetAlarmStatistics(c *gin.Context) {
	stats, err := h.alarmService.GetAlarmStatistics(c.Request.Context())
	if err != nil {
		response.NewBuilder(c).
			WithCode(http.StatusInternalServerError).
			WithMessage("Query statistics failed").
			WithError(err).
			Build()
		return
	}

	response.NewBuilder(c).
		WithData(stats).
		Build()
}

// CleanupOldAlarmsRequest 清理旧告警请求
type CleanupOldAlarmsRequest struct {
	DaysToKeep int `form:"days_to_keep" binding:"required,min=1"`
}

// CleanupOldAlarms 清理旧告警
// @Summary 清理旧告警
// @Description 清理超过指定天数的已清除告警
// @Tags 告警管理
// @Accept json
// @Produce json
// @Param days_to_keep query int true "保留天数" default(30)
// @Success 200 {object} response.Response{data=map[string]int}
// @Failure 400 {object} response.Response
// @Router /v2/alarms/cleanup [delete]
func (h *AlarmV2Handler) CleanupOldAlarms(c *gin.Context) {
	var req CleanupOldAlarmsRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		response.NewBuilder(c).
			WithCode(http.StatusBadRequest).
			WithMessage("Invalid request parameters").
			WithError(err).
			Build()
		return
	}

	deletedBy, _ := c.Get("username")
	deletedByUsername, ok := deletedBy.(string)
	if !ok {
		deletedByUsername = "system"
	}

	cmd := &services.CleanupOldAlarmsCommand{
		DaysToKeep: req.DaysToKeep,
		DeletedBy:  deletedByUsername,
	}

	deletedCount, err := h.alarmService.CleanupOldAlarms(c.Request.Context(), cmd)
	if err != nil {
		response.NewBuilder(c).
			WithCode(http.StatusInternalServerError).
			WithMessage("Cleanup alarms failed").
			WithError(err).
			Build()
		return
	}

	response.NewBuilder(c).
		WithData(map[string]int{
			"deleted_count": deletedCount,
		}).
		WithMessage("Old alarms cleaned up successfully").
		Build()
}
