package config

import (
	"fmt"
	"sync"
	"time"

	"github.com/spf13/viper"
)

// AppConfig 实现 types.Config 接口
type AppConfig struct {
	mu     sync.RWMutex
	config *Config
}

// NewConfig 创建新的配置实例
func NewConfig() *AppConfig {
	cfg, err := Load()
	if err != nil {
		fmt.Printf("[WARN] Failed to load config: %v, using defaults\n", err)
		// 使用默认配置
		cfg = &Config{
			Server: ServerConfig{
				Port: 8080,
				Mode: "debug",
			},
			Database: DatabaseConfig{
				Driver:          "sqlite",
				URL:             "wms.db",
				MaxOpenConns:    25,
				MaxIdleConns:    5,
				ConnMaxLifetime: 300 * time.Second,
				LogLevel:        "warn",
			},
		}
	}
	return &AppConfig{config: cfg}
}

// Get 获取配置值
func (c *AppConfig) Get(key string) interface{} {
	c.mu.RLock()
	defer c.mu.RUnlock()

	// 优先使用viper获取配置(支持所有配置项)
	if viper.IsSet(key) {
		return viper.Get(key)
	}

	// 回退到结构化配置
	switch key {
	case "server.port":
		return c.config.Server.Port
	case "server.mode":
		return c.config.Server.Mode
	case "active_mode":
		return c.config.ActiveMode
	case "modes":
		return c.config.Modes
	case "capabilities":
		return c.config.Capabilities
	case "customer_capabilities":
		return c.config.CustomerCapabilities
	default:
		return nil
	}
}

// GetString 获取字符串配置
func (c *AppConfig) GetString(key string) string {
	if val := c.Get(key); val != nil {
		if str, ok := val.(string); ok {
			return str
		}
	}
	return ""
}

// GetInt 获取整数配置
func (c *AppConfig) GetInt(key string) int {
	if val := c.Get(key); val != nil {
		if i, ok := val.(int); ok {
			return i
		}
	}
	return 0
}

// GetBool 获取布尔配置
func (c *AppConfig) GetBool(key string) bool {
	if val := c.Get(key); val != nil {
		if b, ok := val.(bool); ok {
			return b
		}
	}
	return false
}

// GetDuration 获取时间间隔配置
func (c *AppConfig) GetDuration(key string) time.Duration {
	if val := c.Get(key); val != nil {
		if d, ok := val.(time.Duration); ok {
			return d
		}
	}
	return 0
}

// IsSet 检查配置是否设置
func (c *AppConfig) IsSet(key string) bool {
	return c.Get(key) != nil
}

// GetRawConfig 获取原始配置
func (c *AppConfig) GetRawConfig() *Config {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.config
}

// ActiveMode returns the currently active operational mode identifier.
func (c *AppConfig) ActiveMode() string {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.config.ActiveMode
}

// ModeProfiles returns available mode profiles.
func (c *AppConfig) ModeProfiles() []ModeProfile {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.config.Modes
}

// CapabilityDefinitions returns base capability definitions.
func (c *AppConfig) CapabilityDefinitions() map[string]CapabilityDefinition {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.config.Capabilities
}

// CustomerOverrides returns per-customer capability overrides.
func (c *AppConfig) CustomerOverrides() map[string]map[string]CapabilityOverride {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.config.CustomerCapabilities
}

// SetActiveMode updates the active mode identifier if the mode exists.
func (c *AppConfig) SetActiveMode(modeID string) error {
	c.mu.Lock()
	defer c.mu.Unlock()

	for _, mode := range c.config.Modes {
		if mode.ID == modeID {
			c.config.ActiveMode = modeID
			return nil
		}
	}
	return fmt.Errorf("mode %s not found", modeID)
}

// UpsertCustomerCapabilityOverride sets or updates a customer capability override.
func (c *AppConfig) UpsertCustomerCapabilityOverride(customerID, capabilityID string, override CapabilityOverride) error {
	if customerID == "" {
		return fmt.Errorf("customerID is required")
	}
	if capabilityID == "" {
		return fmt.Errorf("capabilityID is required")
	}

	c.mu.Lock()
	defer c.mu.Unlock()

	if _, exists := c.config.Capabilities[capabilityID]; !exists {
		return fmt.Errorf("capability %s not defined", capabilityID)
	}

	if c.config.CustomerCapabilities == nil {
		c.config.CustomerCapabilities = make(map[string]map[string]CapabilityOverride)
	}

	overrides := c.config.CustomerCapabilities[customerID]
	if overrides == nil {
		overrides = make(map[string]CapabilityOverride)
		c.config.CustomerCapabilities[customerID] = overrides
	}

	overrides[capabilityID] = override
	return nil
}

// RemoveCustomerCapabilityOverride clears the override for a customer capability pair.
func (c *AppConfig) RemoveCustomerCapabilityOverride(customerID, capabilityID string) {
	if customerID == "" || capabilityID == "" {
		return
	}

	c.mu.Lock()
	defer c.mu.Unlock()

	overrides := c.config.CustomerCapabilities[customerID]
	if overrides == nil {
		return
	}

	delete(overrides, capabilityID)
	if len(overrides) == 0 {
		delete(c.config.CustomerCapabilities, customerID)
	}
}

// ModeByID finds a mode profile by id.
func (c *AppConfig) ModeByID(id string) (ModeProfile, bool) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	for _, mode := range c.config.Modes {
		if mode.ID == id {
			return mode, true
		}
	}
	return ModeProfile{}, false
}

// CapabilityOverrideFor returns capability overrides for a mode and optional customer.
func (c *AppConfig) CapabilityOverrideFor(modeID, capabilityID, customerID string) CapabilityOverride {
	c.mu.RLock()
	defer c.mu.RUnlock()
	var result CapabilityOverride

	mode, ok := c.ModeByID(modeID)
	if ok {
		if override, exists := mode.Capabilities[capabilityID]; exists {
			result.Enabled = override.Enabled
			if override.Config != nil {
				result.Config = cloneMap(override.Config)
			}
		}
	}

	if customerID != "" {
		if customerOverrides, exists := c.config.CustomerCapabilities[customerID]; exists {
			if override, exists := customerOverrides[capabilityID]; exists {
				result.Enabled = override.Enabled
				if override.Config != nil {
					result.Config = cloneMap(override.Config)
				}
			}
		}
	}

	return result
}

func cloneMap(src map[string]interface{}) map[string]interface{} {
	if src == nil {
		return nil
	}
	clone := make(map[string]interface{}, len(src))
	for k, v := range src {
		clone[k] = v
	}
	return clone
}
