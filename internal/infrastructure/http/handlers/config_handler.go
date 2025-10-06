package handlers

import (
	"github.com/gin-gonic/gin"

	"go-backend/internal/application/services"
	"go-backend/internal/shared/types"
	"go-backend/pkg/response"
)

// ConfigHandler exposes configuration related endpoints.
type ConfigHandler struct {
	service *services.ConfigService
	logger  types.Logger
}

// NewConfigHandler creates a new configuration handler.
func NewConfigHandler(service *services.ConfigService, logger types.Logger) *ConfigHandler {
	return &ConfigHandler{service: service, logger: logger}
}

// RegisterRoutes registers configuration routes.
func (h *ConfigHandler) RegisterRoutes(group types.RouteGroup) {
	group.GET("/modes", h.listModes)
	group.GET("/capabilities", h.listCapabilities)
	group.POST("/modes/:modeId/activate", h.activateMode)
	group.PUT("/capabilities/:capabilityId/override", h.upsertCapabilityOverride)
	group.DELETE("/capabilities/:capabilityId/override", h.removeCapabilityOverride)
}

func (h *ConfigHandler) listModes(c *gin.Context) {
	h.logger.Info("config: list modes")
	modes := h.service.ListModes(c.Request.Context())
	response.Success(c, gin.H{"items": modes})
}

func (h *ConfigHandler) listCapabilities(c *gin.Context) {
	customerID := c.Query("customerId")
	h.logger.Info("config: list capabilities", map[string]interface{}{"customerId": customerID})
	capabilities := h.service.ListCapabilities(c.Request.Context(), customerID)
	response.Success(c, gin.H{"items": capabilities})
}

func (h *ConfigHandler) activateMode(c *gin.Context) {
	modeID := c.Param("modeId")
	h.logger.Info("config: activate mode", map[string]interface{}{"modeId": modeID})

	if err := h.service.ActivateMode(c.Request.Context(), modeID); err != nil {
		response.BadRequest(c, "failed to activate mode", err.Error())
		return
	}

	modes := h.service.ListModes(c.Request.Context())
	response.Success(c, gin.H{"items": modes})
}

type capabilityOverridePayload struct {
	CustomerID string                 `json:"customerId"`
	Enabled    bool                   `json:"enabled"`
	Config     map[string]interface{} `json:"config"`
}

func (h *ConfigHandler) upsertCapabilityOverride(c *gin.Context) {
	capabilityID := c.Param("capabilityId")
	var payload capabilityOverridePayload
	if err := c.ShouldBindJSON(&payload); err != nil {
		response.BadRequest(c, "invalid request payload", err.Error())
		return
	}

	h.logger.Info("config: upsert capability override", map[string]interface{}{
		"capabilityId": capabilityID,
		"customerId":   payload.CustomerID,
		"enabled":      payload.Enabled,
	})

	summary, err := h.service.UpsertCustomerCapability(c.Request.Context(), capabilityID, services.CapabilityOverrideRequest{
		CustomerID: payload.CustomerID,
		Enabled:    payload.Enabled,
		Config:     payload.Config,
	})
	if err != nil {
		response.BadRequest(c, "failed to upsert capability override", err.Error())
		return
	}

	response.Success(c, summary)
}

func (h *ConfigHandler) removeCapabilityOverride(c *gin.Context) {
	capabilityID := c.Param("capabilityId")
	customerID := c.Query("customerId")
	if customerID == "" {
		response.BadRequest(c, "customerId query parameter is required")
		return
	}

	h.logger.Info("config: remove capability override", map[string]interface{}{
		"capabilityId": capabilityID,
		"customerId":   customerID,
	})

	summary, err := h.service.UpsertCustomerCapability(c.Request.Context(), capabilityID, services.CapabilityOverrideRequest{
		CustomerID: customerID,
		Remove:     true,
	})
	if err != nil {
		response.BadRequest(c, "failed to remove capability override", err.Error())
		return
	}

	response.Success(c, summary)
}
