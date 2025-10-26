package config

import (
	"fmt"
	"strings"
	"time"

	"github.com/spf13/viper"
)

// Config 应用配置结构
type Config struct {
	Server               ServerConfig                             `mapstructure:"server"`
	Database             DatabaseConfig                           `mapstructure:"database"`
	JWT                  JWTConfig                                `mapstructure:"jwt"`
	PLC                  PLCConfig                                `mapstructure:"plc"`
	WMS                  WMSConfig                                `mapstructure:"wms"`
	Logger               LoggerConfig                             `mapstructure:"logger"`
	Redis                RedisConfig                              `mapstructure:"redis"`
	Cache                CacheConfig                              `mapstructure:"cache"`
	ActiveMode           string                                   `mapstructure:"active_mode"`
	Modes                []ModeProfile                            `mapstructure:"modes"`
	Capabilities         map[string]CapabilityDefinition          `mapstructure:"capabilities"`
	CustomerCapabilities map[string]map[string]CapabilityOverride `mapstructure:"customer_capabilities"`
}

// ModeProfile describes capability toggles for a given operational mode.
type ModeProfile struct {
	ID           string                        `mapstructure:"id" json:"id"`
	Name         string                        `mapstructure:"name" json:"name"`
	Description  string                        `mapstructure:"description" json:"description,omitempty"`
	Capabilities map[string]CapabilityOverride `mapstructure:"capabilities" json:"capabilities"`
}

// CapabilityDefinition describes a capability's defaults and supported modes.
type CapabilityDefinition struct {
	Description    string                 `mapstructure:"description" json:"description,omitempty"`
	SupportedModes []string               `mapstructure:"supported_modes" json:"supportedModes,omitempty"`
	Config         map[string]interface{} `mapstructure:"config" json:"config,omitempty"`
}

// CapabilityOverride captures enablement and configuration overrides.
type CapabilityOverride struct {
	Enabled bool                   `mapstructure:"enabled" json:"enabled"`
	Config  map[string]interface{} `mapstructure:"config" json:"config,omitempty"`
}

// ServerConfig 服务器配置
type ServerConfig struct {
	Port         int           `mapstructure:"port"`
	Mode         string        `mapstructure:"mode"`
	ReadTimeout  time.Duration `mapstructure:"read_timeout"`
	WriteTimeout time.Duration `mapstructure:"write_timeout"`
	IdleTimeout  time.Duration `mapstructure:"idle_timeout"`
	CORS         CORSConfig    `mapstructure:"cors"`
}

// CORSConfig CORS配置
type CORSConfig struct {
	AllowOrigins []string `mapstructure:"allow_origins"`
	AllowMethods []string `mapstructure:"allow_methods"`
	AllowHeaders []string `mapstructure:"allow_headers"`
}

// DatabaseConfig 数据库配置
type DatabaseConfig struct {
	Driver          string        `mapstructure:"driver"`
	URL             string        `mapstructure:"url"`
	MaxOpenConns    int           `mapstructure:"max_open_conns"`
	MaxIdleConns    int           `mapstructure:"max_idle_conns"`
	ConnMaxLifetime time.Duration `mapstructure:"conn_max_lifetime"`
	LogLevel        string        `mapstructure:"log_level"`
}

// JWTConfig JWT配置
type JWTConfig struct {
	Secret            string        `mapstructure:"secret"`
	Expiration        time.Duration `mapstructure:"expiration"`
	RefreshSecret     string        `mapstructure:"refresh_secret"`
	RefreshExpiration time.Duration `mapstructure:"refresh_expiration"`
	Issuer            string        `mapstructure:"issuer"`
}

// PLCConfig PLC配置
type PLCConfig struct {
	IP      string        `mapstructure:"ip"`
	Port    int           `mapstructure:"port"`
	SlaveID int           `mapstructure:"slave_id"`
	Timeout time.Duration `mapstructure:"timeout"`
}

// WMSConfig WMS配置
type WMSConfig struct {
	Host    string        `mapstructure:"host"`
	Port    int           `mapstructure:"port"`
	APIKey  string        `mapstructure:"api_key"`
	Timeout time.Duration `mapstructure:"timeout"`
}

// LoggerConfig 日志配置
type LoggerConfig struct {
	Level      string `mapstructure:"level"`
	Format     string `mapstructure:"format"`
	Output     string `mapstructure:"output"`
	MaxSize    int    `mapstructure:"max_size"`
	MaxBackups int    `mapstructure:"max_backups"`
	MaxAge     int    `mapstructure:"max_age"`
	Compress   bool   `mapstructure:"compress"`
}

// RedisConfig Redis配置
type RedisConfig struct {
	Host         string        `mapstructure:"host"`
	Port         int           `mapstructure:"port"`
	Password     string        `mapstructure:"password"`
	DB           int           `mapstructure:"db"`
	PoolSize     int           `mapstructure:"pool_size"`
	MinIdleConns int           `mapstructure:"min_idle_conns"`
	MaxRetries   int           `mapstructure:"max_retries"`
	DialTimeout  int           `mapstructure:"dial_timeout"`
	ReadTimeout  int           `mapstructure:"read_timeout"`
	WriteTimeout int           `mapstructure:"write_timeout"`
	PoolTimeout  int           `mapstructure:"pool_timeout"`
	IdleTimeout  int           `mapstructure:"idle_timeout"`
	KeyPrefix    string        `mapstructure:"key_prefix"`
	DefaultTTL   int           `mapstructure:"default_ttl"`
	Enabled      bool          `mapstructure:"enabled"`
	Cluster      bool          `mapstructure:"cluster"`
	Nodes        []string      `mapstructure:"nodes"`
}

// CacheConfig 缓存配置
type CacheConfig struct {
	Redis      RedisConfig `mapstructure:"redis"`
	Strategy   string      `mapstructure:"strategy"`
	DefaultTTL int         `mapstructure:"default_ttl"`
	LRUCapacity int        `mapstructure:"lru_capacity"`
	Replicas   int         `mapstructure:"replicas"`
	Nodes      []string    `mapstructure:"nodes"`
}

// Load 加载配置
func Load() (*Config, error) {
	viper.SetConfigName("config")
	viper.SetConfigType("yaml")
	viper.AddConfigPath(".")
	viper.AddConfigPath("./config")
	viper.AddConfigPath("/etc/vlm-hmi")

	// 设置环境变量前缀
	viper.SetEnvPrefix("VLM")
	viper.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))
	viper.AutomaticEnv()

	// 设置默认值
	setDefaults()

	// 读取配置文件
	if err := viper.ReadInConfig(); err != nil {
		if _, ok := err.(viper.ConfigFileNotFoundError); !ok {
			return nil, fmt.Errorf("failed to read config file: %w", err)
		}
		// 配置文件不存在，使用默认值和环境变量
	}

	var config Config
	if err := viper.Unmarshal(&config); err != nil {
		return nil, fmt.Errorf("failed to unmarshal config: %w", err)
	}

	// 验证配置
	if err := validateConfig(&config); err != nil {
		return nil, fmt.Errorf("invalid config: %w", err)
	}

	applyRuntimeDefaults(&config)

	return &config, nil
}

// setDefaults 设置默认配置值
func setDefaults() {
	// Server defaults
	viper.SetDefault("server.port", 8080)
	viper.SetDefault("server.mode", "release")
	viper.SetDefault("server.read_timeout", "10s")
	viper.SetDefault("server.write_timeout", "10s")
	viper.SetDefault("server.idle_timeout", "60s")
	viper.SetDefault("server.cors.allow_origins", []string{"*"})
	viper.SetDefault("server.cors.allow_methods", []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"})
	viper.SetDefault("server.cors.allow_headers", []string{"Origin", "Content-Type", "Authorization"})

	// Database defaults
	viper.SetDefault("database.driver", "sqlite")
	viper.SetDefault("database.url", "wms.db")
	viper.SetDefault("database.max_open_conns", 25)
	viper.SetDefault("database.max_idle_conns", 5)
	viper.SetDefault("database.conn_max_lifetime", "300s")
	viper.SetDefault("database.log_level", "warn")

	// JWT defaults
	// 注意: JWT secrets 不设置默认值,必须通过环境变量或配置文件提供
	viper.SetDefault("jwt.expiration", "24h")
	viper.SetDefault("jwt.refresh_expiration", "168h") // 7 days
	viper.SetDefault("jwt.issuer", "vlm-hmi")

	// PLC defaults
	viper.SetDefault("plc.ip", "192.168.1.100")
	viper.SetDefault("plc.port", 502)
	viper.SetDefault("plc.slave_id", 1)
	viper.SetDefault("plc.timeout", "5s")

	// WMS defaults
	viper.SetDefault("wms.host", "192.168.118.16")
	viper.SetDefault("wms.port", 8089)
	viper.SetDefault("wms.timeout", "30s")

	// Logger defaults
	viper.SetDefault("logger.level", "info")
	viper.SetDefault("logger.format", "text")
	viper.SetDefault("logger.output", "stdout")
	viper.SetDefault("logger.max_size", 100)
	viper.SetDefault("logger.max_backups", 3)
	viper.SetDefault("logger.max_age", 7)
	viper.SetDefault("logger.compress", true)

	// Redis defaults
	viper.SetDefault("redis.host", "localhost")
	viper.SetDefault("redis.port", 6379)
	viper.SetDefault("redis.db", 0)
	viper.SetDefault("redis.pool_size", 10)

	// Operational defaults
	viper.SetDefault("active_mode", "remote")
}

// validateConfig 验证配置
func validateConfig(config *Config) error {
	// 服务器端口验证
	if config.Server.Port <= 0 || config.Server.Port > 65535 {
		return fmt.Errorf("invalid server port: %d", config.Server.Port)
	}

	// 服务器模式验证
	validModes := map[string]bool{"debug": true, "release": true, "test": true}
	if !validModes[config.Server.Mode] {
		return fmt.Errorf("invalid server mode: %s", config.Server.Mode)
	}

	// 生产环境必须使用release模式
	if config.IsProduction() && config.Server.Mode != "release" {
		return fmt.Errorf("production environment must use 'release' mode, got '%s'", config.Server.Mode)
	}

	// JWT Secret验证
	if config.JWT.Secret == "" {
		return fmt.Errorf("JWT secret is required (set VLM_JWT_SECRET environment variable)")
	}

	// 检查是否使用了不安全的默认值
	unsafeDefaults := []string{
		"your-secret-key",
		"your-super-secret-jwt-key",
		"your-super-secret-jwt-key-minimum-32-characters",
	}
	for _, unsafe := range unsafeDefaults {
		if config.JWT.Secret == unsafe {
			return fmt.Errorf("JWT secret cannot use default value '%s'. Generate secure key with: openssl rand -base64 32", unsafe)
		}
	}

	// JWT Secret强度验证 - 开发环境警告,生产环境强制
	if len(config.JWT.Secret) < 32 {
		if config.IsProduction() {
			return fmt.Errorf("JWT secret must be at least 32 characters in production (current: %d chars)", len(config.JWT.Secret))
		}
		fmt.Printf("[WARNING] JWT secret should be at least 32 characters (current: %d chars). Generate with: openssl rand -base64 32\n", len(config.JWT.Secret))
	}

	// JWT Refresh Secret验证
	if config.JWT.RefreshSecret == "" {
		return fmt.Errorf("JWT refresh secret is required (set VLM_JWT_REFRESH_SECRET environment variable)")
	}

	// 检查refresh secret是否使用了不安全的默认值
	unsafeRefreshDefaults := []string{
		"your-refresh-secret",
		"your-super-secret-refresh-key",
		"your-super-secret-refresh-key-minimum-32-characters",
	}
	for _, unsafe := range unsafeRefreshDefaults {
		if config.JWT.RefreshSecret == unsafe {
			return fmt.Errorf("JWT refresh secret cannot use default value '%s'. Generate secure key with: openssl rand -base64 32", unsafe)
		}
	}

	// JWT Refresh Secret强度验证
	if len(config.JWT.RefreshSecret) < 32 {
		if config.IsProduction() {
			return fmt.Errorf("JWT refresh secret must be at least 32 characters in production (current: %d chars)", len(config.JWT.RefreshSecret))
		}
		fmt.Printf("[WARNING] JWT refresh secret should be at least 32 characters (current: %d chars). Generate with: openssl rand -base64 32\n", len(config.JWT.RefreshSecret))
	}

	// 确保access token和refresh token使用不同的密钥
	if config.JWT.Secret == config.JWT.RefreshSecret {
		return fmt.Errorf("JWT secret and refresh secret must be different for security reasons")
	}

	// 数据库配置验证
	if config.Database.URL == "" {
		return fmt.Errorf("database URL must be configured")
	}

	// 生产环境WMS API密钥验证
	if config.IsProduction() && config.WMS.APIKey == "" {
		return fmt.Errorf("WMS API key is required in production environment (set VLM_WMS_API_KEY)")
	}

	// 日志级别验证
	validLogLevels := map[string]bool{"debug": true, "info": true, "warn": true, "error": true}
	if !validLogLevels[config.Logger.Level] {
		return fmt.Errorf("invalid log level: %s", config.Logger.Level)
	}

	return nil
}

// applyRuntimeDefaults ensures optional sections have sensible defaults when
// they are not provided via configuration files or environment variables.
func applyRuntimeDefaults(cfg *Config) {
	if cfg.Capabilities == nil {
		cfg.Capabilities = map[string]CapabilityDefinition{
			"trayQueue": {
				Description:    "Handle tray queue ingestion and PLC operations",
				SupportedModes: []string{"remote", "debug"},
				Config:         map[string]interface{}{"simulation": false},
			},
			"inventory": {
				Description:    "Synchronize instructions with WMS host",
				SupportedModes: []string{"remote"},
			},
			"diagnostics": {
				Description:    "Text display and laser diagnostics",
				SupportedModes: []string{"remote", "debug"},
				Config:         map[string]interface{}{"simulation": false, "heartbeatIntervalMs": 5000.0},
			},
			"vlmControl": {
				Description:    "VLM operations, assembly, and device orchestration",
				SupportedModes: []string{"remote", "debug"},
				Config:         map[string]interface{}{"simulation": false},
			},
		}
	}

	if len(cfg.Modes) == 0 {
		cfg.Modes = []ModeProfile{
			{
				ID:          "remote",
				Name:        "Remote Production",
				Description: "Full integration with physical hardware",
				Capabilities: map[string]CapabilityOverride{
					"trayQueue":   {Enabled: true},
					"inventory":   {Enabled: true},
					"diagnostics": {Enabled: true},
					"vlmControl":  {Enabled: true},
				},
			},
			{
				ID:          "debug",
				Name:        "Local Debug",
				Description: "Use simulators for PLC and peripherals",
				Capabilities: map[string]CapabilityOverride{
					"trayQueue": {
						Enabled: true,
						Config:  map[string]interface{}{"simulation": true},
					},
					"inventory": {Enabled: false},
					"diagnostics": {
						Enabled: true,
						Config:  map[string]interface{}{"simulation": true},
					},
					"vlmControl": {
						Enabled: true,
						Config:  map[string]interface{}{"simulation": true},
					},
				},
			},
		}
	}

	if cfg.ActiveMode == "" {
		cfg.ActiveMode = "remote"
	}

	if cfg.CustomerCapabilities == nil {
		cfg.CustomerCapabilities = make(map[string]map[string]CapabilityOverride)
	}
}

// GetConfigFile 获取配置文件路径
func GetConfigFile() string {
	return viper.ConfigFileUsed()
}

// IsDevelopment 是否为开发环境
func (c *Config) IsDevelopment() bool {
	return c.Server.Mode == "debug"
}

// IsProduction 是否为生产环境
func (c *Config) IsProduction() bool {
	return c.Server.Mode == "release"
}

// GetServerAddress 获取服务器地址
func (c *Config) GetServerAddress() string {
	return fmt.Sprintf(":%d", c.Server.Port)
}

// GetDatabaseDSN 获取数据库DSN
func (c *Config) GetDatabaseDSN() string {
	return c.Database.URL
}

// GetPLCAddress 获取PLC地址
func (c *Config) GetPLCAddress() string {
	return fmt.Sprintf("%s:%d", c.PLC.IP, c.PLC.Port)
}

// GetWMSAddress 获取WMS地址
func (c *Config) GetWMSAddress() string {
	return fmt.Sprintf("http://%s:%d", c.WMS.Host, c.WMS.Port)
}

// GetRedisAddress 获取Redis地址
func (c *Config) GetRedisAddress() string {
	return fmt.Sprintf("%s:%d", c.Redis.Host, c.Redis.Port)
}
