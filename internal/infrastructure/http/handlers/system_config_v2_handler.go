package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"go-backend/internal/application/services"
	"go-backend/internal/shared/types"
	"go-backend/pkg/response"
)

// SystemConfigV2Handler 系统配置处理器
type SystemConfigV2Handler struct {
	configService *services.SystemConfigService
}

// NewSystemConfigV2Handler 创建系统配置处理器
func NewSystemConfigV2Handler(configService *services.SystemConfigService) *SystemConfigV2Handler {
	return &SystemConfigV2Handler{
		configService: configService,
	}
}

// RegisterRoutes 注册路由
func (h *SystemConfigV2Handler) RegisterRoutes(router types.RouteGroup) {
	config := router.Group("/v2/system/config")
	{
		config.GET("", h.ListSettings)
		config.GET("/categories", h.GetCategories)
		config.GET("/export", h.ExportSettings)
		config.GET("/:key", h.GetSetting)
		config.PUT("/:key", h.UpdateSetting)
		config.POST("", h.CreateSetting)
		config.DELETE("/:key", h.DeleteSetting)
		config.POST("/:key/reset", h.ResetToDefault)
		config.POST("/batch-update", h.BatchUpdate)
	}
}

// ListSettingsRequest 配置列表请求
type ListSettingsRequest struct {
	Category string `form:"category"`
}

// ListSettings 查询配置列表
// @Summary 查询配置列表
// @Description 查询系统配置列表（可按类别过滤）
// @Tags 系统配置
// @Accept json
// @Produce json
// @Param category query string false "类别"
// @Success 200 {object} response.Response{data=[]entity.SystemSetting}
// @Failure 400 {object} response.Response
// @Router /v2/system/config [get]
func (h *SystemConfigV2Handler) ListSettings(c *gin.Context) {
	var req ListSettingsRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		response.NewBuilder(c).
			WithCode(http.StatusBadRequest).
			WithMessage("Invalid request parameters").
			WithError(err).
			Build()
		return
	}

	query := &services.ListSettingsQuery{
		Category: req.Category,
	}

	settings, err := h.configService.ListSettings(c.Request.Context(), query)
	if err != nil {
		response.NewBuilder(c).
			WithCode(http.StatusInternalServerError).
			WithMessage("Query settings failed").
			WithError(err).
			Build()
		return
	}

	response.NewBuilder(c).
		WithData(settings).
		Build()
}

// GetSetting 获取配置
// @Summary 获取配置
// @Description 获取单个配置项
// @Tags 系统配置
// @Accept json
// @Produce json
// @Param key path string true "配置键"
// @Success 200 {object} response.Response{data=entity.SystemSetting}
// @Failure 404 {object} response.Response
// @Router /v2/system/config/{key} [get]
func (h *SystemConfigV2Handler) GetSetting(c *gin.Context) {
	key := c.Param("key")
	if key == "" {
		response.NewBuilder(c).
			WithCode(http.StatusBadRequest).
			WithMessage("Setting key is required").
			Build()
		return
	}

	cmd := &services.GetSettingCommand{
		SettingKey: key,
	}

	setting, err := h.configService.GetSetting(c.Request.Context(), cmd)
	if err != nil {
		response.NewBuilder(c).
			WithCode(http.StatusNotFound).
			WithMessage("Setting not found").
			WithError(err).
			Build()
		return
	}

	response.NewBuilder(c).
		WithData(setting).
		Build()
}

// UpdateSettingRequest 更新配置请求
type UpdateSettingRequest struct {
	SettingValue string `json:"setting_value" binding:"required"`
}

// UpdateSetting 更新配置
// @Summary 更新配置
// @Description 更新配置值
// @Tags 系统配置
// @Accept json
// @Produce json
// @Param key path string true "配置键"
// @Param request body UpdateSettingRequest true "更新请求"
// @Success 200 {object} response.Response{data=entity.SystemSetting}
// @Failure 400 {object} response.Response
// @Router /v2/system/config/{key} [put]
func (h *SystemConfigV2Handler) UpdateSetting(c *gin.Context) {
	key := c.Param("key")
	if key == "" {
		response.NewBuilder(c).
			WithCode(http.StatusBadRequest).
			WithMessage("Setting key is required").
			Build()
		return
	}

	var req UpdateSettingRequest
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

	cmd := &services.UpdateSettingCommand{
		SettingKey:   key,
		SettingValue: req.SettingValue,
		UpdatedBy:    updatedByUsername,
	}

	setting, err := h.configService.UpdateSetting(c.Request.Context(), cmd)
	if err != nil {
		response.NewBuilder(c).
			WithCode(http.StatusBadRequest).
			WithMessage("Update setting failed").
			WithError(err).
			Build()
		return
	}

	response.NewBuilder(c).
		WithData(setting).
		WithMessage("Setting updated successfully").
		Build()
}

// CreateSettingRequest 创建配置请求
type CreateSettingRequest struct {
	SettingKey   string `json:"setting_key" binding:"required"`
	SettingValue string `json:"setting_value" binding:"required"`
	DisplayName  string `json:"display_name"`
	Description  string `json:"description"`
	Category     string `json:"category"`
	DataType     string `json:"data_type"`
}

// CreateSetting 创建配置
// @Summary 创建配置
// @Description 创建新的配置项
// @Tags 系统配置
// @Accept json
// @Produce json
// @Param request body CreateSettingRequest true "创建请求"
// @Success 200 {object} response.Response{data=entity.SystemSetting}
// @Failure 400 {object} response.Response
// @Router /v2/system/config [post]
func (h *SystemConfigV2Handler) CreateSetting(c *gin.Context) {
	var req CreateSettingRequest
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

	cmd := &services.CreateSettingCommand{
		SettingKey:   req.SettingKey,
		SettingValue: req.SettingValue,
		DisplayName:  req.DisplayName,
		Description:  req.Description,
		Category:     req.Category,
		DataType:     req.DataType,
		CreatedBy:    createdByUsername,
	}

	setting, err := h.configService.CreateSetting(c.Request.Context(), cmd)
	if err != nil {
		response.NewBuilder(c).
			WithCode(http.StatusBadRequest).
			WithMessage("Create setting failed").
			WithError(err).
			Build()
		return
	}

	response.NewBuilder(c).
		WithData(setting).
		WithMessage("Setting created successfully").
		Build()
}

// DeleteSetting 删除配置
// @Summary 删除配置
// @Description 删除配置项
// @Tags 系统配置
// @Accept json
// @Produce json
// @Param key path string true "配置键"
// @Success 200 {object} response.Response
// @Failure 400 {object} response.Response
// @Router /v2/system/config/{key} [delete]
func (h *SystemConfigV2Handler) DeleteSetting(c *gin.Context) {
	key := c.Param("key")
	if key == "" {
		response.NewBuilder(c).
			WithCode(http.StatusBadRequest).
			WithMessage("Setting key is required").
			Build()
		return
	}

	deletedBy, _ := c.Get("username")
	deletedByUsername, ok := deletedBy.(string)
	if !ok {
		deletedByUsername = "system"
	}

	if err := h.configService.DeleteSetting(c.Request.Context(), key, deletedByUsername); err != nil {
		response.NewBuilder(c).
			WithCode(http.StatusBadRequest).
			WithMessage("Delete setting failed").
			WithError(err).
			Build()
		return
	}

	response.NewBuilder(c).
		WithMessage("Setting deleted successfully").
		Build()
}

// ResetToDefault 重置为默认值
// @Summary 重置为默认值
// @Description 重置配置为默认值
// @Tags 系统配置
// @Accept json
// @Produce json
// @Param key path string true "配置键"
// @Success 200 {object} response.Response
// @Failure 400 {object} response.Response
// @Router /v2/system/config/{key}/reset [post]
func (h *SystemConfigV2Handler) ResetToDefault(c *gin.Context) {
	key := c.Param("key")
	if key == "" {
		response.NewBuilder(c).
			WithCode(http.StatusBadRequest).
			WithMessage("Setting key is required").
			Build()
		return
	}

	resetBy, _ := c.Get("username")
	resetByUsername, ok := resetBy.(string)
	if !ok {
		resetByUsername = "system"
	}

	if err := h.configService.ResetToDefault(c.Request.Context(), key, resetByUsername); err != nil {
		response.NewBuilder(c).
			WithCode(http.StatusBadRequest).
			WithMessage("Reset setting failed").
			WithError(err).
			Build()
		return
	}

	response.NewBuilder(c).
		WithMessage("Setting reset to default successfully").
		Build()
}

// BatchUpdateRequest 批量更新请求
type BatchUpdateRequest struct {
	Settings map[string]string `json:"settings" binding:"required"`
}

// BatchUpdate 批量更新配置
// @Summary 批量更新配置
// @Description 批量更新多个配置项
// @Tags 系统配置
// @Accept json
// @Produce json
// @Param request body BatchUpdateRequest true "批量更新请求"
// @Success 200 {object} response.Response
// @Failure 400 {object} response.Response
// @Router /v2/system/config/batch-update [post]
func (h *SystemConfigV2Handler) BatchUpdate(c *gin.Context) {
	var req BatchUpdateRequest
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

	cmd := &services.BatchUpdateCommand{
		Settings:  req.Settings,
		UpdatedBy: updatedByUsername,
	}

	if err := h.configService.BatchUpdate(c.Request.Context(), cmd); err != nil {
		response.NewBuilder(c).
			WithCode(http.StatusBadRequest).
			WithMessage("Batch update failed").
			WithError(err).
			Build()
		return
	}

	response.NewBuilder(c).
		WithMessage("Settings updated successfully").
		Build()
}

// ExportSettings 导出所有配置
// @Summary 导出所有配置
// @Description 导出所有配置项为键值对
// @Tags 系统配置
// @Accept json
// @Produce json
// @Success 200 {object} response.Response{data=map[string]string}
// @Failure 400 {object} response.Response
// @Router /v2/system/config/export [get]
func (h *SystemConfigV2Handler) ExportSettings(c *gin.Context) {
	settings, err := h.configService.ExportSettings(c.Request.Context())
	if err != nil {
		response.NewBuilder(c).
			WithCode(http.StatusInternalServerError).
			WithMessage("Export settings failed").
			WithError(err).
			Build()
		return
	}

	response.NewBuilder(c).
		WithData(settings).
		Build()
}

// GetCategories 获取所有类别
// @Summary 获取所有类别
// @Description 获取所有配置类别
// @Tags 系统配置
// @Accept json
// @Produce json
// @Success 200 {object} response.Response{data=[]string}
// @Failure 400 {object} response.Response
// @Router /v2/system/config/categories [get]
func (h *SystemConfigV2Handler) GetCategories(c *gin.Context) {
	categories, err := h.configService.GetAllCategories(c.Request.Context())
	if err != nil {
		response.NewBuilder(c).
			WithCode(http.StatusInternalServerError).
			WithMessage("Query categories failed").
			WithError(err).
			Build()
		return
	}

	response.NewBuilder(c).
		WithData(categories).
		Build()
}
