package config

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"gopkg.in/yaml.v3"
)

// Config 配置结构
type Config struct {
	data map[string]interface{}
}

// LoadConfig 加载配置文件
func LoadConfig(filename string) (*Config, error) {
	// 如果文件不存在，返回默认配置
	if _, err := os.Stat(filename); os.IsNotExist(err) {
		return NewDefaultConfig(), nil
	}

	data, err := os.ReadFile(filename)
	if err != nil {
		return nil, fmt.Errorf("failed to read config file: %w", err)
	}

	var configData map[string]interface{}
	if err := yaml.Unmarshal(data, &configData); err != nil {
		return nil, fmt.Errorf("failed to parse config file: %w", err)
	}

	return &Config{data: configData}, nil
}

// NewDefaultConfig 创建默认配置
func NewDefaultConfig() *Config {
	return &Config{
		data: map[string]interface{}{
			"server": map[string]interface{}{
				"port": "8080",
				"mode": "debug",
			},
			"database": map[string]interface{}{
				"url": "wms.db",
			},
			"jwt": map[string]interface{}{
				"secret":     "default-secret-key",
				"expiration": 3600,
			},
			"plc": map[string]interface{}{
				"ip":   "192.168.1.100",
				"port": 502,
			},
			"wms": map[string]interface{}{
				"host": "192.168.118.16",
				"port": 8089,
			},
		},
	}
}

// GetString 获取字符串配置
func (c *Config) GetString(key string) string {
	val := c.getValue(key)
	if val == nil {
		return ""
	}

	if str, ok := val.(string); ok {
		return str
	}

	return fmt.Sprintf("%v", val)
}

// GetInt 获取整数配置
func (c *Config) GetInt(key string) int {
	val := c.getValue(key)
	if val == nil {
		return 0
	}

	if i, ok := val.(int); ok {
		return i
	}

	if str, ok := val.(string); ok {
		if i, err := strconv.Atoi(str); err == nil {
			return i
		}
	}

	return 0
}

// GetBool 获取布尔配置
func (c *Config) GetBool(key string) bool {
	val := c.getValue(key)
	if val == nil {
		return false
	}

	if b, ok := val.(bool); ok {
		return b
	}

	if str, ok := val.(string); ok {
		return strings.ToLower(str) == "true"
	}

	return false
}

// getValue 获取配置值，支持点分割路径
func (c *Config) getValue(key string) interface{} {
	if c.data == nil {
		return nil
	}

	keys := strings.Split(key, ".")
	current := c.data

	for i, k := range keys {
		if i == len(keys)-1 {
			return current[k]
		}

		if next, ok := current[k].(map[string]interface{}); ok {
			current = next
		} else {
			return nil
		}
	}

	return nil
}

// Set 设置配置值
func (c *Config) Set(key string, value interface{}) {
	if c.data == nil {
		c.data = make(map[string]interface{})
	}

	keys := strings.Split(key, ".")
	current := c.data

	for i, k := range keys {
		if i == len(keys)-1 {
			current[k] = value
			return
		}

		if _, ok := current[k]; !ok {
			current[k] = make(map[string]interface{})
		}

		if next, ok := current[k].(map[string]interface{}); ok {
			current = next
		} else {
			current[k] = make(map[string]interface{})
			current = current[k].(map[string]interface{})
		}
	}
}

// SaveToFile 保存配置到文件
func (c *Config) SaveToFile(filename string) error {
	// 确保目录存在
	dir := filepath.Dir(filename)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return fmt.Errorf("failed to create directory: %w", err)
	}

	data, err := yaml.Marshal(c.data)
	if err != nil {
		return fmt.Errorf("failed to marshal config: %w", err)
	}

	if err := os.WriteFile(filename, data, 0644); err != nil {
		return fmt.Errorf("failed to write config file: %w", err)
	}

	return nil
}

// GetAll 获取所有配置
func (c *Config) GetAll() map[string]interface{} {
	return c.data
}