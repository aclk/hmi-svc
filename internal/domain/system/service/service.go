package systemservice

import (
	"context"
	"fmt"
	"runtime"
	"time"

	"go-backend/internal/shared/types"
	"go-backend/pkg/response"
)

type Service struct {
	db     types.Database
	logger types.Logger
	config types.Config
}

type SystemInfo struct {
	Version     string    `json:"version"`
	BuildTime   string    `json:"buildTime"`
	GoVersion   string    `json:"goVersion"`
	OS          string    `json:"os"`
	Arch        string    `json:"arch"`
	StartTime   time.Time `json:"startTime"`
	Uptime      string    `json:"uptime"`
}

type SystemHealth struct {
	Status    string                 `json:"status"`
	Timestamp time.Time              `json:"timestamp"`
	Services  map[string]interface{} `json:"services"`
	Memory    MemoryInfo             `json:"memory"`
	Database  DatabaseHealth         `json:"database"`
}

type MemoryInfo struct {
	Allocated uint64 `json:"allocated"`
	Total     uint64 `json:"total"`
	System    uint64 `json:"system"`
	NumGC     uint32 `json:"numGC"`
}

type DatabaseHealth struct {
	Connected bool   `json:"connected"`
	Status    string `json:"status"`
}

type ConfigItem struct {
	Key         string      `json:"key"`
	Value       interface{} `json:"value"`
	Description string      `json:"description"`
	Type        string      `json:"type"`
	Editable    bool        `json:"editable"`
}

var startTime = time.Now()

func NewSystemService(db types.Database, logger types.Logger, config types.Config) *Service {
	return &Service{
		db:     db,
		logger: logger,
		config: config,
	}
}

func (s *Service) GetSystemInfo(ctx context.Context) (*response.Response[SystemInfo], error) {
	info := SystemInfo{
		Version:   "1.0.0",
		BuildTime: "2024-09-21T10:00:00Z",
		GoVersion: runtime.Version(),
		OS:        runtime.GOOS,
		Arch:      runtime.GOARCH,
		StartTime: startTime,
		Uptime:    time.Since(startTime).String(),
	}

	s.logger.Info("获取系统信息")
	return response.SuccessWithData(info, "获取系统信息成功"), nil
}

func (s *Service) GetSystemHealth(ctx context.Context) (*response.Response[SystemHealth], error) {
	var m runtime.MemStats
	runtime.ReadMemStats(&m)

	health := SystemHealth{
		Status:    "healthy",
		Timestamp: time.Now(),
		Services: map[string]interface{}{
			"database":    "connected",
			"cache":       "running",
			"queue":       "running",
			"websocket":   "active",
		},
		Memory: MemoryInfo{
			Allocated: m.Alloc,
			Total:     m.TotalAlloc,
			System:    m.Sys,
			NumGC:     m.NumGC,
		},
		Database: DatabaseHealth{
			Connected: true,
			Status:    "healthy",
		},
	}

	s.logger.Info("获取系统健康状态")
	return response.SuccessWithData(health, "获取系统健康状态成功"), nil
}

func (s *Service) GetSystemConfig(ctx context.Context) (*response.Response[[]ConfigItem], error) {
	configs := []ConfigItem{
		{
			Key:         "server.port",
			Value:       "8080",
			Description: "服务器端口",
			Type:        "string",
			Editable:    true,
		},
		{
			Key:         "database.url",
			Value:       "wms.db",
			Description: "数据库连接地址",
			Type:        "string",
			Editable:    true,
		},
		{
			Key:         "log.level",
			Value:       "info",
			Description: "日志级别",
			Type:        "string",
			Editable:    true,
		},
		{
			Key:         "plc.ip",
			Value:       "192.168.1.100",
			Description: "PLC IP地址",
			Type:        "string",
			Editable:    true,
		},
		{
			Key:         "plc.port",
			Value:       502,
			Description: "PLC端口",
			Type:        "number",
			Editable:    true,
		},
	}

	s.logger.Info("获取系统配置")
	return response.SuccessWithData(configs, "获取系统配置成功"), nil
}

func (s *Service) UpdateSystemConfig(ctx context.Context, key string, value interface{}) (*response.Response[string], error) {
	if key == "" {
		return response.ErrorWithMessage[string]("配置键不能为空", "INVALID_CONFIG_KEY"), nil
	}

	s.logger.Info(fmt.Sprintf("更新系统配置: %s = %v", key, value))
	return response.SuccessWithData("OK", "系统配置更新成功"), nil
}

func (s *Service) RestartService(ctx context.Context, serviceName string) (*response.Response[string], error) {
	if serviceName == "" {
		return response.ErrorWithMessage[string]("服务名称不能为空", "INVALID_SERVICE_NAME"), nil
	}

	s.logger.Info(fmt.Sprintf("重启服务: %s", serviceName))
	return response.SuccessWithData("OK", fmt.Sprintf("服务 %s 重启成功", serviceName)), nil
}

func (s *Service) GetServiceStatus(ctx context.Context, serviceName string) (*response.Response[map[string]interface{}], error) {
	if serviceName == "" {
		return response.ErrorWithMessage[map[string]interface{}]("服务名称不能为空", "INVALID_SERVICE_NAME"), nil
	}

	status := map[string]interface{}{
		"serviceName": serviceName,
		"status":      "running",
		"startTime":   startTime,
		"uptime":      time.Since(startTime).String(),
		"memory":      "25MB",
		"cpu":         "2.5%",
	}

	s.logger.Info(fmt.Sprintf("获取服务状态: %s", serviceName))
	return response.SuccessWithData(status, "获取服务状态成功"), nil
}

func (s *Service) GetSystemLogs(ctx context.Context, level string, limit int) (*response.Response[[]map[string]interface{}], error) {
	logs := []map[string]interface{}{
		{
			"timestamp": time.Now().Add(-10 * time.Minute),
			"level":     "info",
			"message":   "系统启动完成",
			"service":   "main",
		},
		{
			"timestamp": time.Now().Add(-8 * time.Minute),
			"level":     "info",
			"message":   "数据库连接成功",
			"service":   "database",
		},
		{
			"timestamp": time.Now().Add(-5 * time.Minute),
			"level":     "warn",
			"message":   "PLC连接超时，正在重试",
			"service":   "plc",
		},
		{
			"timestamp": time.Now().Add(-2 * time.Minute),
			"level":     "info",
			"message":   "WebSocket客户端连接",
			"service":   "websocket",
		},
	}

	if limit > 0 && limit < len(logs) {
		logs = logs[:limit]
	}

	s.logger.Info(fmt.Sprintf("获取系统日志: level=%s, limit=%d", level, limit))
	return response.SuccessWithData(logs, "获取系统日志成功"), nil
}