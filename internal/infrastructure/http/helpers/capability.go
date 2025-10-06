package helpers

import (
	"github.com/gin-gonic/gin"

	"go-backend/internal/application/services"
	"go-backend/internal/shared/types"
	"go-backend/pkg/response"
)

// RequireCapability ensures a capability is enabled for the current mode/customer.
// It returns the capability configuration map and a boolean indicating access.
func RequireCapability(c *gin.Context, logger types.Logger, configService *services.ConfigService, capabilityID string) (map[string]interface{}, bool) {
	if configService == nil {
		return nil, true
	}

	state := configService.CapabilityState(c.Request.Context(), capabilityID, CustomerID(c))
	if !state.Enabled {
		if logger != nil {
			logger.Warn("capability disabled", map[string]interface{}{"capability": capabilityID})
		}
		response.ForbiddenError(c, capabilityID+" capability is disabled for current mode")
		return nil, false
	}

	return state.Config, true
}

// CustomerID extracts the customer identifier from context/header/query.
func CustomerID(c *gin.Context) string {
	if id := c.GetString("customer_id"); id != "" {
		return id
	}
	if id := c.GetHeader("X-Customer-ID"); id != "" {
		return id
	}
	if id := c.Query("customerId"); id != "" {
		return id
	}
	return ""
}

// SimulationEnabled inspects a capability configuration for the simulation flag.
func SimulationEnabled(config map[string]interface{}) bool {
	if config == nil {
		return false
	}
	if v, ok := config["simulation"].(bool); ok {
		return v
	}
	return false
}
