package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"go-backend/internal/application/services"
	"go-backend/internal/shared/types"
	"go-backend/pkg/response"
)

// PLCMonitoringHandler PLC监控处理器
type PLCMonitoringHandler struct {
	plcService *services.PLCMonitoringService
}

// NewPLCMonitoringHandler 创建PLC监控处理器
func NewPLCMonitoringHandler(plcService *services.PLCMonitoringService) *PLCMonitoringHandler {
	return &PLCMonitoringHandler{
		plcService: plcService,
	}
}

// RegisterRoutes 注册路由
func (h *PLCMonitoringHandler) RegisterRoutes(router types.RouteGroup) {
	plc := router.Group("/v2/plc")
	{
		plc.GET("/tags", h.ListTags)
		plc.GET("/tags/category/:category", h.GetTagsByCategory)
		plc.GET("/tags/:name", h.GetTag)
		plc.POST("/tags", h.CreateTag)
		plc.PUT("/tags/:name", h.UpdateTag)
		plc.DELETE("/tags/:name", h.DeleteTag)
		plc.PUT("/tags/:name/value", h.UpdateTagValue)
		plc.POST("/tags/batch-update", h.BatchUpdateTags)
		plc.GET("/stats", h.GetTagStatistics)
	}
}

// ListTagsRequest 标签列表请求
type ListTagsRequest struct {
	Category string `form:"category"`
	IsActive *bool  `form:"is_active"`
}

// ListTags 查询标签列表
// @Summary 查询标签列表
// @Description 查询PLC标签列表（可按类别和活跃状态过滤）
// @Tags PLC监控
// @Accept json
// @Produce json
// @Param category query string false "类别"
// @Param is_active query bool false "是否活跃"
// @Success 200 {object} response.Response{data=[]entity.PLCTag}
// @Failure 400 {object} response.Response
// @Router /v2/plc/tags [get]
func (h *PLCMonitoringHandler) ListTags(c *gin.Context) {
	var req ListTagsRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		response.NewBuilder(c).
			WithCode(http.StatusBadRequest).
			WithMessage("Invalid request parameters").
			WithError(err).
			Build()
		return
	}

	query := &services.ListTagsQuery{
		Category: req.Category,
		IsActive: req.IsActive,
	}

	tags, err := h.plcService.ListTags(c.Request.Context(), query)
	if err != nil {
		response.NewBuilder(c).
			WithCode(http.StatusInternalServerError).
			WithMessage("Query tags failed").
			WithError(err).
			Build()
		return
	}

	response.NewBuilder(c).
		WithData(tags).
		Build()
}

// GetTag 获取标签详情
// @Summary 获取标签详情
// @Description 获取PLC标签详情
// @Tags PLC监控
// @Accept json
// @Produce json
// @Param name path string true "标签名称"
// @Success 200 {object} response.Response{data=entity.PLCTag}
// @Failure 404 {object} response.Response
// @Router /v2/plc/tags/{name} [get]
func (h *PLCMonitoringHandler) GetTag(c *gin.Context) {
	name := c.Param("name")
	if name == "" {
		response.NewBuilder(c).
			WithCode(http.StatusBadRequest).
			WithMessage("Tag name is required").
			Build()
		return
	}

	cmd := &services.GetTagCommand{
		TagName: name,
	}

	tag, err := h.plcService.GetTag(c.Request.Context(), cmd)
	if err != nil {
		response.NewBuilder(c).
			WithCode(http.StatusNotFound).
			WithMessage("Tag not found").
			WithError(err).
			Build()
		return
	}

	response.NewBuilder(c).
		WithData(tag).
		Build()
}

// CreateTagRequest 创建标签请求
type CreateTagRequest struct {
	TagName     string `json:"tag_name" binding:"required"`
	TagAddress  string `json:"tag_address" binding:"required"`
	DataType    string `json:"data_type" binding:"required"`
	Description string `json:"description"`
	Category    string `json:"category"`
	Unit        string `json:"unit"`
	MinValue    string `json:"min_value"`
	MaxValue    string `json:"max_value"`
}

// CreateTag 创建标签
// @Summary 创建标签
// @Description 创建新的PLC标签
// @Tags PLC监控
// @Accept json
// @Produce json
// @Param request body CreateTagRequest true "创建请求"
// @Success 200 {object} response.Response{data=entity.PLCTag}
// @Failure 400 {object} response.Response
// @Router /v2/plc/tags [post]
func (h *PLCMonitoringHandler) CreateTag(c *gin.Context) {
	var req CreateTagRequest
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

	cmd := &services.CreateTagCommand{
		TagName:     req.TagName,
		TagAddress:  req.TagAddress,
		DataType:    req.DataType,
		Description: req.Description,
		Category:    req.Category,
		Unit:        req.Unit,
		MinValue:    &req.MinValue,
		MaxValue:    &req.MaxValue,
		CreatedBy:   createdByUsername,
	}

	tag, err := h.plcService.CreateTag(c.Request.Context(), cmd)
	if err != nil {
		response.NewBuilder(c).
			WithCode(http.StatusBadRequest).
			WithMessage("Create tag failed").
			WithError(err).
			Build()
		return
	}

	response.NewBuilder(c).
		WithData(tag).
		WithMessage("Tag created successfully").
		Build()
}

// UpdateTagRequest 更新标签请求
type UpdateTagRequest struct {
	Description *string `json:"description"`
	Category    *string `json:"category"`
	Unit        *string `json:"unit"`
	MinValue    *string `json:"min_value"`
	MaxValue    *string `json:"max_value"`
	IsActive    *bool   `json:"is_active"`
}

// UpdateTag 更新标签配置
// @Summary 更新标签配置
// @Description 更新PLC标签配置信息
// @Tags PLC监控
// @Accept json
// @Produce json
// @Param name path string true "标签名称"
// @Param request body UpdateTagRequest true "更新请求"
// @Success 200 {object} response.Response{data=entity.PLCTag}
// @Failure 400 {object} response.Response
// @Router /v2/plc/tags/{name} [put]
func (h *PLCMonitoringHandler) UpdateTag(c *gin.Context) {
	name := c.Param("name")
	if name == "" {
		response.NewBuilder(c).
			WithCode(http.StatusBadRequest).
			WithMessage("Tag name is required").
			Build()
		return
	}

	var req UpdateTagRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.NewBuilder(c).
			WithCode(http.StatusBadRequest).
			WithMessage("Invalid request parameters").
			WithError(err).
			Build()
		return
	}

	updatedBy, _ := c.Get("username")
	updatedByUsername, ok := updatedBy.(string)
	if !ok {
		updatedByUsername = "system"
	}

	cmd := &services.UpdateTagCommand{
		TagName:     name,
		Description: req.Description,
		Category:    req.Category,
		Unit:        req.Unit,
		MinValue:    req.MinValue,
		MaxValue:    req.MaxValue,
		IsActive:    req.IsActive,
		UpdatedBy:   updatedByUsername,
	}

	tag, err := h.plcService.UpdateTag(c.Request.Context(), cmd)
	if err != nil {
		response.NewBuilder(c).
			WithCode(http.StatusBadRequest).
			WithMessage("Update tag failed").
			WithError(err).
			Build()
		return
	}

	response.NewBuilder(c).
		WithData(tag).
		WithMessage("Tag updated successfully").
		Build()
}

// DeleteTag 删除标签
// @Summary 删除标签
// @Description 删除PLC标签
// @Tags PLC监控
// @Accept json
// @Produce json
// @Param name path string true "标签名称"
// @Success 200 {object} response.Response
// @Failure 400 {object} response.Response
// @Router /v2/plc/tags/{name} [delete]
func (h *PLCMonitoringHandler) DeleteTag(c *gin.Context) {
	name := c.Param("name")
	if name == "" {
		response.NewBuilder(c).
			WithCode(http.StatusBadRequest).
			WithMessage("Tag name is required").
			Build()
		return
	}

	deletedBy, _ := c.Get("username")
	deletedByUsername, ok := deletedBy.(string)
	if !ok {
		deletedByUsername = "system"
	}

	if err := h.plcService.DeleteTag(c.Request.Context(), name, deletedByUsername); err != nil {
		response.NewBuilder(c).
			WithCode(http.StatusBadRequest).
			WithMessage("Delete tag failed").
			WithError(err).
			Build()
		return
	}

	response.NewBuilder(c).
		WithMessage("Tag deleted successfully").
		Build()
}

// UpdateTagValueRequest 更新标签值请求
type UpdateTagValueRequest struct {
	Value   interface{} `json:"value" binding:"required"`
	Quality string      `json:"quality"`
}

// UpdateTagValue 更新标签值
// @Summary 更新标签值
// @Description 更新PLC标签的当前值
// @Tags PLC监控
// @Accept json
// @Produce json
// @Param name path string true "标签名称"
// @Param request body UpdateTagValueRequest true "更新值请求"
// @Success 200 {object} response.Response{data=entity.PLCTag}
// @Failure 400 {object} response.Response
// @Router /v2/plc/tags/{name}/value [put]
func (h *PLCMonitoringHandler) UpdateTagValue(c *gin.Context) {
	name := c.Param("name")
	if name == "" {
		response.NewBuilder(c).
			WithCode(http.StatusBadRequest).
			WithMessage("Tag name is required").
			Build()
		return
	}

	var req UpdateTagValueRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.NewBuilder(c).
			WithCode(http.StatusBadRequest).
			WithMessage("Invalid request parameters").
			WithError(err).
			Build()
		return
	}

	updateBy, _ := c.Get("username")
	updateByUsername, ok := updateBy.(string)
	if !ok {
		updateByUsername = "system"
	}

	cmd := &services.UpdateTagValueCommand{
		TagName:  name,
		Value:    req.Value,
		Quality:  req.Quality,
		UpdateBy: updateByUsername,
	}

	tag, err := h.plcService.UpdateTagValue(c.Request.Context(), cmd)
	if err != nil {
		response.NewBuilder(c).
			WithCode(http.StatusBadRequest).
			WithMessage("Update tag value failed").
			WithError(err).
			Build()
		return
	}

	response.NewBuilder(c).
		WithData(tag).
		WithMessage("Tag value updated successfully").
		Build()
}

// BatchUpdateTagsRequest 批量更新标签值请求
type BatchUpdateTagsRequest struct {
	Tags map[string]interface{} `json:"tags" binding:"required"`
}

// BatchUpdateTags 批量更新标签值
// @Summary 批量更新标签值
// @Description 批量更新多个PLC标签的值
// @Tags PLC监控
// @Accept json
// @Produce json
// @Param request body BatchUpdateTagsRequest true "批量更新请求"
// @Success 200 {object} response.Response
// @Failure 400 {object} response.Response
// @Router /v2/plc/tags/batch-update [post]
func (h *PLCMonitoringHandler) BatchUpdateTags(c *gin.Context) {
	var req BatchUpdateTagsRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.NewBuilder(c).
			WithCode(http.StatusBadRequest).
			WithMessage("Invalid request parameters").
			WithError(err).
			Build()
		return
	}

	updateBy, _ := c.Get("username")
	updateByUsername, ok := updateBy.(string)
	if !ok {
		updateByUsername = "system"
	}

	cmd := &services.BatchUpdateTagsCommand{
		Tags:     req.Tags,
		UpdateBy: updateByUsername,
	}

	if err := h.plcService.BatchUpdateTags(c.Request.Context(), cmd); err != nil {
		response.NewBuilder(c).
			WithCode(http.StatusBadRequest).
			WithMessage("Batch update tags failed").
			WithError(err).
			Build()
		return
	}

	response.NewBuilder(c).
		WithMessage("Tags updated successfully").
		Build()
}

// GetTagsByCategory 按类别获取标签
// @Summary 按类别获取标签
// @Description 获取指定类别的所有标签
// @Tags PLC监控
// @Accept json
// @Produce json
// @Param category path string true "类别"
// @Success 200 {object} response.Response{data=[]entity.PLCTag}
// @Failure 400 {object} response.Response
// @Router /v2/plc/tags/category/{category} [get]
func (h *PLCMonitoringHandler) GetTagsByCategory(c *gin.Context) {
	category := c.Param("category")
	if category == "" {
		response.NewBuilder(c).
			WithCode(http.StatusBadRequest).
			WithMessage("Category is required").
			Build()
		return
	}

	tags, err := h.plcService.GetTagsByCategory(c.Request.Context(), category)
	if err != nil {
		response.NewBuilder(c).
			WithCode(http.StatusInternalServerError).
			WithMessage("Query tags failed").
			WithError(err).
			Build()
		return
	}

	response.NewBuilder(c).
		WithData(tags).
		Build()
}

// GetTagStatistics 获取标签统计
// @Summary 获取标签统计
// @Description 获取PLC标签统计信息
// @Tags PLC监控
// @Accept json
// @Produce json
// @Success 200 {object} response.Response{data=map[string]interface{}}
// @Failure 400 {object} response.Response
// @Router /v2/plc/stats [get]
func (h *PLCMonitoringHandler) GetTagStatistics(c *gin.Context) {
	stats, err := h.plcService.GetTagStatistics(c.Request.Context())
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
