package config

import (
	"time"
	"go-backend/internal/shared/types"
)

// AppConfig 实现 types.Config 接口
type AppConfig struct {
	config *Config
}

// NewConfig 创建新的配置实例
func NewConfig() types.Config {
	cfg, err := Load()
	if err != nil {
		// 使用默认配置
		cfg = &Config{
			Server: ServerConfig{
				Port: 8080,
				Mode: "debug",
			},
		}
	}
	return &AppConfig{config: cfg}
}

// Get 获取配置值
func (c *AppConfig) Get(key string) interface{} {
	switch key {
	case "server.port":
		return c.config.Server.Port
	case "server.mode":
		return c.config.Server.Mode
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