package config

import (
	"fmt"
	"os"
	"strconv"
	"time"
)

// TestConfig 测试配置
type TestConfig struct {
	// 通用配置
	Environment    string        `env:"TEST_ENV" default:"test"`
	LogLevel       string        `env:"TEST_LOG_LEVEL" default:"debug"`
	Timeout        time.Duration `env:"TEST_TIMEOUT" default:"30m"`
	Parallel       int           `env:"TEST_PARALLEL" default:"4"`

	// 数据库配置
	DatabaseURL    string        `env:"TEST_DATABASE_URL" default:"sqlite:///tmp/test.db"`
	DatabaseType   string        `env:"TEST_DATABASE_TYPE" default:"sqlite"`
	DatabasePath   string        `env:"TEST_DATABASE_PATH" default:"/tmp/test.db"`

	// Redis配置
	RedisURL       string        `env:"TEST_REDIS_URL" default:"redis://localhost:6379"`
	RedisDB        int           `env:"TEST_REDIS_DB" default:"1"`

	// HTTP服务配置
	ServerHost     string        `env:"TEST_SERVER_HOST" default:"localhost"`
	ServerPort     int           `env:"TEST_SERVER_PORT" default:"8080"`
	ServerURL      string        `env:"TEST_SERVER_URL" default:"http://localhost:8080"`

	// WebSocket配置
	WebSocketURL   string        `env:"TEST_WEBSOCKET_URL" default:"ws://localhost:8080/ws"`

	// 浏览器配置
	BrowserType    string        `env:"TEST_BROWSER_TYPE" default:"chrome"`
	BrowserHeadless bool         `env:"TEST_BROWSER_HEADLESS" default:"true"`
	BrowserTimeout time.Duration `env:"TEST_BROWSER_TIMEOUT" default:"30s"`

	// Mock配置
	EnableMocks    bool          `env:"TEST_ENABLE_MOCKS" default:"true"`
	MockDelay      time.Duration `env:"TEST_MOCK_DELAY" default:"10ms"`

	// 覆盖率配置
	CoverageEnabled bool         `env:"TEST_COVERAGE_ENABLED" default:"true"`
	CoverageProfile string       `env:"TEST_COVERAGE_PROFILE" default:"coverage.out"`
	CoverageHTML    string       `env:"TEST_COVERAGE_HTML" default:"coverage.html"`

	// 报告配置
	ReportDir      string        `env:"TEST_REPORT_DIR" default:"./reports"`
	JUnitEnabled   bool          `env:"TEST_JUNIT_ENABLED" default:"true"`
	JUnitFile      string        `env:"TEST_JUNIT_FILE" default:"junit.xml"

	// 截图配置
	ScreenshotDir  string        `env:"TEST_SCREENSHOT_DIR" default:"./screenshots"`
	ScreenshotOnFail bool        `env:"TEST_SCREENSHOT_ON_FAIL" default:"true"`

	// 性能测试配置
	LoadTestVUs    int           `env:"TEST_LOAD_TEST_VUS" default:"10"`
	LoadTestDuration time.Duration `env:"TEST_LOAD_TEST_DURATION" default:"1m"`
	StressTestVUs  int           `env:"TEST_STRESS_TEST_VUS" default:"100"`
	StressTestDuration time.Duration `env:"TEST_STRESS_TEST_DURATION" default:"2m"`

	// CI/CD特定配置
	CI             bool          `env:"CI" default:"false"`
	CIBuildID      string        `env:"CI_BUILD_ID" default:""`
	CIJobID        string        `env:"CI_JOB_ID" default:""`
	CIBranch       string        `env:"CI_BRANCH" default:""`

	// 工业自动化特定配置
	PLCEnabled     bool          `env:"TEST_PLC_ENABLED" default:"true"`
	PLCSimulator   bool          `env:"TEST_PLC_SIMULATOR" default:"true"`
	PLCHost        string        `env:"TEST_PLC_HOST" default:"localhost"`
	PLCPort        int           `env:"TEST_PLC_PORT" default:"1502"`
	PLCUnitID      byte          `env:"TEST_PLC_UNIT_ID" default:"1"`

	// 机器学习相关配置
	MLModelPath    string        `env:"TEST_ML_MODEL_PATH" default:"./models/test"`
	MLDataPath     string        `env:"TEST_ML_DATA_PATH" default:"./data/test"`

	// 安全配置
	JWTSecret      string        `env:"TEST_JWT_SECRET" default:"test-secret-key-for-testing-only"`
	EncryptionKey  string        `env:"TEST_ENCRYPTION_KEY" default:"test-encryption-key-32-bytes-long"

	// 特性开关
	FeatureFlags   map[string]bool
}

// LoadTestConfig 加载测试配置
func LoadTestConfig() *TestConfig {
	config := &TestConfig{
		FeatureFlags: make(map[string]bool),
	}

	// 加载环境变量
	config.loadFromEnv()

	// 设置默认值
	config.setDefaults()

	// 验证配置
	config.validate()

	return config
}

// loadFromEnv 从环境变量加载配置
func (c *TestConfig) loadFromEnv() {
	// 通用配置
	c.Environment = getEnv("TEST_ENV", "test")
	c.LogLevel = getEnv("TEST_LOG_LEVEL", "debug")
	if timeout := getEnv("TEST_TIMEOUT", ""); timeout != "" {
		if duration, err := time.ParseDuration(timeout); err == nil {
			c.Timeout = duration
		}
	}
	if parallel := getEnv("TEST_PARALLEL", ""); parallel != "" {
		if num, err := strconv.Atoi(parallel); err == nil {
			c.Parallel = num
		}
	}

	// 数据库配置
	c.DatabaseURL = getEnv("TEST_DATABASE_URL", "sqlite:///tmp/test.db")
	c.DatabaseType = getEnv("TEST_DATABASE_TYPE", "sqlite")
	c.DatabasePath = getEnv("TEST_DATABASE_PATH", "/tmp/test.db")

	// Redis配置
	c.RedisURL = getEnv("TEST_REDIS_URL", "redis://localhost:6379")
	if redisDB := getEnv("TEST_REDIS_DB", ""); redisDB != "" {
		if num, err := strconv.Atoi(redisDB); err == nil {
			c.RedisDB = num
		}
	}

	// HTTP服务配置
	c.ServerHost = getEnv("TEST_SERVER_HOST", "localhost")
	if port := getEnv("TEST_SERVER_PORT", ""); port != "" {
		if num, err := strconv.Atoi(port); err == nil {
			c.ServerPort = num
		}
	}
	c.ServerURL = fmt.Sprintf("http://%s:%d", c.ServerHost, c.ServerPort)

	// WebSocket配置
	c.WebSocketURL = getEnv("TEST_WEBSOCKET_URL", fmt.Sprintf("ws://%s:%d/ws", c.ServerHost, c.ServerPort))

	// 浏览器配置
	c.BrowserType = getEnv("TEST_BROWSER_TYPE", "chrome")
	c.BrowserHeadless = getEnvBool("TEST_BROWSER_HEADLESS", true)
	if timeout := getEnv("TEST_BROWSER_TIMEOUT", ""); timeout != "" {
		if duration, err := time.ParseDuration(timeout); err == nil {
			c.BrowserTimeout = duration
		}
	}

	// Mock配置
	c.EnableMocks = getEnvBool("TEST_ENABLE_MOCKS", true)
	if delay := getEnv("TEST_MOCK_DELAY", ""); delay != "" {
		if duration, err := time.ParseDuration(delay); err == nil {
			c.MockDelay = duration
		}
	}

	// 覆盖率配置
	c.CoverageEnabled = getEnvBool("TEST_COVERAGE_ENABLED", true)
	c.CoverageProfile = getEnv("TEST_COVERAGE_PROFILE", "coverage.out")
	c.CoverageHTML = getEnv("TEST_COVERAGE_HTML", "coverage.html")

	// 报告配置
	c.ReportDir = getEnv("TEST_REPORT_DIR", "./reports")
	c.JUnitEnabled = getEnvBool("TEST_JUNIT_ENABLED", true)
	c.JUnitFile = getEnv("TEST_JUNIT_FILE", "junit.xml")

	// 截图配置
	c.ScreenshotDir = getEnv("TEST_SCREENSHOT_DIR", "./screenshots")
	c.ScreenshotOnFail = getEnvBool("TEST_SCREENSHOT_ON_FAIL", true)

	// 性能测试配置
	if vus := getEnv("TEST_LOAD_TEST_VUS", ""); vus != "" {
		if num, err := strconv.Atoi(vus); err == nil {
			c.LoadTestVUs = num
		}
	}
	if duration := getEnv("TEST_LOAD_TEST_DURATION", ""); duration != "" {
		if d, err := time.ParseDuration(duration); err == nil {
			c.LoadTestDuration = d
		}
	}
	if vus := getEnv("TEST_STRESS_TEST_VUS", ""); vus != "" {
		if num, err := strconv.Atoi(vus); err == nil {
			c.StressTestVUs = num
		}
	}
	if duration := getEnv("TEST_STRESS_TEST_DURATION", ""); duration != "" {
		if d, err := time.ParseDuration(duration); err == nil {
			c.StressTestDuration = d
		}
	}

	// CI/CD配置
	c.CI = getEnvBool("CI", false)
	c.CIBuildID = getEnv("CI_BUILD_ID", "")
	c.CIJobID = getEnv("CI_JOB_ID", "")
	c.CIBranch = getEnv("CI_BRANCH", "")

	// 工业自动化配置
	c.PLCEnabled = getEnvBool("TEST_PLC_ENABLED", true)
	c.PLCSimulator = getEnvBool("TEST_PLC_SIMULATOR", true)
	c.PLCHost = getEnv("TEST_PLC_HOST", "localhost")
	if port := getEnv("TEST_PLC_PORT", ""); port != "" {
		if num, err := strconv.Atoi(port); err == nil {
			c.PLCPort = num
		}
	}
	if unitID := getEnv("TEST_PLC_UNIT_ID", ""); unitID != "" {
		if num, err := strconv.Atoi(unitID); err == nil && num >= 0 && num <= 255 {
			c.PLCUnitID = byte(num)
		}
	}

	// 机器学习配置
	c.MLModelPath = getEnv("TEST_ML_MODEL_PATH", "./models/test")
	c.MLDataPath = getEnv("TEST_ML_DATA_PATH", "./data/test")

	// 安全配置
	c.JWTSecret = getEnv("TEST_JWT_SECRET", "test-secret-key-for-testing-only")
	c.EncryptionKey = getEnv("TEST_ENCRYPTION_KEY", "test-encryption-key-32-bytes-long")

	// 加载特性开关
	c.loadFeatureFlags()
}

// setDefaults 设置默认值
func (c *TestConfig) setDefaults() {
	// 根据环境类型调整配置
	switch c.Environment {
	case "unit":
		c.Timeout = 5 * time.Minute
		c.Parallel = 8
		c.EnableMocks = true
		c.PLCEnabled = false
	case "integration":
		c.Timeout = 30 * time.Minute
		c.Parallel = 4
		c.EnableMocks = true
		c.PLCEnabled = true
	case "e2e":
		c.Timeout = 60 * time.Minute
		c.Parallel = 2
		c.EnableMocks = false
		c.PLCEnabled = true
	case "performance":
		c.Timeout = 120 * time.Minute
		c.Parallel = 1
		c.EnableMocks = false
	}

	// CI环境调整
	if c.CI {
		c.BrowserHeadless = true
		c.ScreenshotOnFail = true
		c.LogLevel = "info"
	}

	// 确保目录存在
	c.ensureDirectories()
}

// validate 验证配置
func (c *TestConfig) validate() {
	// 验证必需的配置
	if c.JWTSecret == "" {
		panic("TEST_JWT_SECRET is required")
	}

	if c.EncryptionKey == "" {
		panic("TEST_ENCRYPTION_KEY is required")
	}

	// 验证数值范围
	if c.ServerPort <= 0 || c.ServerPort > 65535 {
		panic("TEST_SERVER_PORT must be between 1 and 65535")
	}

	if c.PLCPort <= 0 || c.PLCPort > 65535 {
		panic("TEST_PLC_PORT must be between 1 and 65535")
	}

	if c.Parallel <= 0 {
		c.Parallel = 1
	}

	// 验证浏览器类型
	validBrowsers := []string{"chrome", "firefox", "safari", "edge"}
	browserValid := false
	for _, browser := range validBrowsers {
		if c.BrowserType == browser {
			browserValid = true
			break
		}
	}
	if !browserValid {
		panic(fmt.Sprintf("Invalid browser type: %s. Valid types: %v", c.BrowserType, validBrowsers))
	}
}

// loadFeatureFlags 加载特性开关
func (c *TestConfig) loadFeatureFlags() {
	flags := []string{
		"FEATURE_MOCK_DATABASE",
		"FEATURE_MOCK_REDIS",
		"FEATURE_MOCK_PLC",
		"FEATURE_PERFORMANCE_TESTING",
		"FEATURE_SECURITY_TESTING",
		"FEATURE_CHAOS_TESTING",
		"FEATURE_VISUAL_TESTING",
		"FEATURE_AI_TESTING",
	}

	for _, flag := range flags {
		c.FeatureFlags[flag] = getEnvBool(flag, false)
	}
}

// ensureDirectories 确保目录存在
func (c *TestConfig) ensureDirectories() {
	dirs := []string{
		c.ReportDir,
		c.ScreenshotDir,
		c.DatabasePath[:len(c.DatabasePath)-len("/test.db")], // 提取数据库目录
		c.MLModelPath,
		c.MLDataPath,
	}

	for _, dir := range dirs {
		if err := os.MkdirAll(dir, 0755); err != nil {
			fmt.Printf("Warning: Failed to create directory %s: %v\n", dir, err)
		}
	}
}

// IsFeatureEnabled 检查特性是否启用
func (c *TestConfig) IsFeatureEnabled(feature string) bool {
	enabled, exists := c.FeatureFlags[feature]
	if !exists {
		// 默认禁用未定义的特性
		return false
	}
	return enabled
}

// GetDatabaseURL 获取数据库URL
func (c *TestConfig) GetDatabaseURL() string {
	if c.DatabaseURL != "" {
		return c.DatabaseURL
	}
	return fmt.Sprintf("%s:///%s", c.DatabaseType, c.DatabasePath)
}

// GetRedisConfig 获取Redis配置
func (c *TestConfig) GetRedisConfig() (string, int) {
	return c.RedisURL, c.RedisDB
}

// GetServerAddress 获取服务器地址
func (c *TestConfig) GetServerAddress() string {
	return fmt.Sprintf("%s:%d", c.ServerHost, c.ServerPort)
}

// GetPLCAddress 获取PLC地址
func (c *TestConfig) GetPLCAddress() string {
	return fmt.Sprintf("%s:%d", c.PLCHost, c.PLCPort)
}

// IsCI 检查是否在CI环境中
func (c *TestConfig) IsCI() bool {
	return c.CI
}

// GetTestID 获取测试ID
func (c *TestConfig) GetTestID() string {
	if c.CIBuildID != "" && c.CIJobID != "" {
		return fmt.Sprintf("%s-%s", c.CIBuildID, c.CIJobID)
	}
	return fmt.Sprintf("local-%d", time.Now().Unix())
}

// GetReportPath 获取报告路径
func (c *TestConfig) GetReportPath(filename string) string {
	return fmt.Sprintf("%s/%s", c.ReportDir, filename)
}

// GetScreenshotPath 获取截图路径
func (c *TestConfig) GetScreenshotPath(filename string) string {
	return fmt.Sprintf("%s/%s", c.ScreenshotDir, filename)
}

// 辅助函数

// getEnv 获取环境变量，如果不存在则返回默认值
func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

// getEnvBool 获取布尔类型环境变量
func getEnvBool(key string, defaultValue bool) bool {
	if value := os.Getenv(key); value != "" {
		if parsed, err := strconv.ParseBool(value); err == nil {
			return parsed
		}
	}
	return defaultValue
}

// getEnvInt 获取整数类型环境变量
func getEnvInt(key string, defaultValue int) int {
	if value := os.Getenv(key); value != "" {
		if parsed, err := strconv.Atoi(value); err == nil {
			return parsed
		}
	}
	return defaultValue
}

// getEnvDuration 获取时间间隔类型环境变量
func getEnvDuration(key string, defaultValue time.Duration) time.Duration {
	if value := os.Getenv(key); value != "" {
		if parsed, err := time.ParseDuration(value); err == nil {
			return parsed
		}
	}
	return defaultValue
}

// 全局配置实例
var GlobalTestConfig *TestConfig

// InitGlobalTestConfig 初始化全局测试配置
func InitGlobalTestConfig() {
	GlobalTestConfig = LoadTestConfig()
}

// GetGlobalTestConfig 获取全局测试配置
func GetGlobalTestConfig() *TestConfig {
	if GlobalTestConfig == nil {
		InitGlobalTestConfig()
	}
	return GlobalTestConfig
}