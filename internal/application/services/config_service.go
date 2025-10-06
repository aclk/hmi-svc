package services

import (
	"context"

	"go-backend/internal/infrastructure/config"
)

// ModeSummary represents a mode and the capabilities available within it.
type ModeSummary struct {
	ID           string                     `json:"modeId"`
	Name         string                     `json:"name"`
	Description  string                     `json:"description,omitempty"`
	Active       bool                       `json:"active"`
	Capabilities map[string]CapabilityState `json:"capabilities"`
}

// CapabilityState provides capability availability information for a mode.
type CapabilityState struct {
	Enabled bool                   `json:"enabled"`
	Config  map[string]interface{} `json:"config,omitempty"`
}

// CapabilitySummary describes a capability definition and its active state.
type CapabilitySummary struct {
	ID             string                 `json:"capabilityId"`
	Description    string                 `json:"description,omitempty"`
	SupportedModes []string               `json:"supportedModes,omitempty"`
	Enabled        bool                   `json:"enabled"`
	Config         map[string]interface{} `json:"config,omitempty"`
}

// ConfigService exposes configuration driven capability information.
type ConfigService struct {
	config *config.AppConfig
}

// NewConfigService creates a new configuration service.
func NewConfigService(appConfig *config.AppConfig) *ConfigService {
	return &ConfigService{config: appConfig}
}

// ListModes returns mode summaries along with capability enablement for each mode.
func (s *ConfigService) ListModes(ctx context.Context) []ModeSummary {
	_ = ctx
	active := s.config.ActiveMode()
	modes := s.config.ModeProfiles()
	result := make([]ModeSummary, 0, len(modes))
	for _, mode := range modes {
		summary := ModeSummary{
			ID:           mode.ID,
			Name:         mode.Name,
			Description:  mode.Description,
			Active:       mode.ID == active,
			Capabilities: make(map[string]CapabilityState),
		}
		for capabilityID, override := range mode.Capabilities {
			summary.Capabilities[capabilityID] = CapabilityState{
				Enabled: override.Enabled,
				Config:  cloneConfig(override.Config),
			}
		}
		result = append(result, summary)
	}
	return result
}

// ListCapabilities returns capability definitions enriched with the active mode status.
func (s *ConfigService) ListCapabilities(ctx context.Context, customerID string) []CapabilitySummary {
	_ = ctx
	definitions := s.config.CapabilityDefinitions()
	activeMode := s.config.ActiveMode()

	modeOverride := make(map[string]config.CapabilityOverride)
	if mode, ok := s.config.ModeByID(activeMode); ok {
		modeOverride = mode.Capabilities
	}

	customerOverrides := s.config.CustomerOverrides()[customerID]

	result := make([]CapabilitySummary, 0, len(definitions))
	for capabilityID, definition := range definitions {
		enabled := false
		var overrideConfig map[string]interface{}

		if modeOverride != nil {
			if m, ok := modeOverride[capabilityID]; ok {
				enabled = m.Enabled
				overrideConfig = cloneConfig(m.Config)
			}
		}

		if customerOverrides != nil {
			if c, ok := customerOverrides[capabilityID]; ok {
				enabled = c.Enabled
				if len(c.Config) > 0 {
					overrideConfig = cloneConfig(c.Config)
				}
			}
		}

		summary := CapabilitySummary{
			ID:             capabilityID,
			Description:    definition.Description,
			SupportedModes: definition.SupportedModes,
			Enabled:        enabled,
			Config:         mergeConfig(definition.Config, overrideConfig),
		}
		result = append(result, summary)
	}

	return result
}

func cloneConfig(src map[string]interface{}) map[string]interface{} {
	if src == nil {
		return nil
	}
	clone := make(map[string]interface{}, len(src))
	for k, v := range src {
		clone[k] = v
	}
	return clone
}

func (s *ConfigService) CapabilityState(ctx context.Context, capabilityID, customerID string) CapabilityState {
	_ = ctx
	definitions := s.config.CapabilityDefinitions()
	def, hasDef := definitions[capabilityID]
	baseConfig := cloneConfig(def.Config)
	override := s.config.CapabilityOverrideFor(s.config.ActiveMode(), capabilityID, customerID)
	enabled := false
	if hasDef {
		enabled = override.Enabled
	}
	merged := mergeConfig(baseConfig, override.Config)
	return CapabilityState{Enabled: enabled, Config: merged}
}

func mergeConfig(base, override map[string]interface{}) map[string]interface{} {
	if base == nil && override == nil {
		return nil
	}

	merged := make(map[string]interface{})
	for k, v := range base {
		merged[k] = v
	}
	for k, v := range override {
		merged[k] = v
	}
	return merged
}

// ActivateMode switches the active mode when the target mode exists.
func (s *ConfigService) ActivateMode(ctx context.Context, modeID string) error {
	_ = ctx
	return s.config.SetActiveMode(modeID)
}

// CapabilityOverrideRequest describes a request to upsert or remove a customer capability override.
type CapabilityOverrideRequest struct {
	CustomerID string                 `json:"customerId"`
	Enabled    bool                   `json:"enabled"`
	Config     map[string]interface{} `json:"config"`
	Remove     bool                   `json:"remove"`
}

// UpsertCustomerCapability applies a customer-specific capability override and returns the refreshed summary.
func (s *ConfigService) UpsertCustomerCapability(ctx context.Context, capabilityID string, req CapabilityOverrideRequest) (CapabilitySummary, error) {
	if req.Remove {
		s.config.RemoveCustomerCapabilityOverride(req.CustomerID, capabilityID)
	} else {
		override := config.CapabilityOverride{Enabled: req.Enabled, Config: cloneConfig(req.Config)}
		if err := s.config.UpsertCustomerCapabilityOverride(req.CustomerID, capabilityID, override); err != nil {
			return CapabilitySummary{}, err
		}
	}

	// 使用传入的context而不是创建新的Background context
	summaries := s.ListCapabilities(ctx, req.CustomerID)
	for _, summary := range summaries {
		if summary.ID == capabilityID {
			return summary, nil
		}
	}
	return CapabilitySummary{}, nil
}
