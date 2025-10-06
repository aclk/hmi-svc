package services

import (
	"context"
	"fmt"
	"sync"
	"time"

	"go-backend/internal/infrastructure/cache"
	"go-backend/internal/infrastructure/database"
	"go-backend/internal/infrastructure/external"
	"go-backend/internal/infrastructure/logging"
)

// HealthService 健康检查服务
type HealthService struct {
	db          *database.Database
	cacheManager *cache.CacheManager
	plcManager  *external.PLCManager
	wmsManager  *external.WMSManager
	logger      logging.Logger
}

// HealthStatus 健康状态
type HealthStatus struct {
	Status       string                    `json:"status"`
	Timestamp    time.Time                 `json:"timestamp"`
	Version      string                    `json:"version"`
	Uptime       time.Duration             `json:"uptime"`
	Services     map[string]ServiceHealth  `json:"services"`
	Dependencies map[string]ServiceHealth  `json:"dependencies"`
	System       SystemHealth              `json:"system"`
}

// ServiceHealth 服务健康状态
type ServiceHealth struct {
	Status      string        `json:"status"`
	Message     string        `json:"message,omitempty"`
	LastChecked time.Time     `json:"last_checked"`
	ResponseTime time.Duration `json:"response_time"`
	Details     interface{}   `json:"details,omitempty"`
}

// SystemHealth 系统健康状态
type SystemHealth struct {
	CPUUsage    float64 `json:"cpu_usage"`
	MemoryUsage float64 `json:"memory_usage"`
	DiskUsage   float64 `json:"disk_usage"`
	Goroutines  int     `json:"goroutines"`
}

// NewHealthService 创建健康检查服务
func NewHealthService(
	db *database.Database,
	cacheManager *cache.CacheManager,
	plcManager *external.PLCManager,
	wmsManager *external.WMSManager,
	logger logging.Logger,
) *HealthService {
	return &HealthService{
		db:           db,
		cacheManager: cacheManager,
		plcManager:   plcManager,
		wmsManager:   wmsManager,
		logger:       logger,
	}
}

// CheckHealth 执行健康检查
func (s *HealthService) CheckHealth(ctx context.Context) (*HealthStatus, error) {
	startTime := time.Now()

	status := &HealthStatus{
		Status:       "healthy",
		Timestamp:    startTime,
		Version:      "2.0.0",
		Uptime:       time.Since(startTime), // 这里应该从应用启动时间计算
		Services:     make(map[string]ServiceHealth),
		Dependencies: make(map[string]ServiceHealth),
		System:       SystemHealth{},
	}

	var wg sync.WaitGroup
	var mu sync.Mutex

	// 并行检查各个组件
	checks := []func(){
		func() {
			defer wg.Done()
			health := s.checkDatabase(ctx)
			mu.Lock()
			status.Services["database"] = health
			mu.Unlock()
		},
		func() {
			defer wg.Done()
			health := s.checkCache(ctx)
			mu.Lock()
			status.Services["cache"] = health
			mu.Unlock()
		},
		func() {
			defer wg.Done()
			health := s.checkPLC(ctx)
			mu.Lock()
			status.Dependencies["plc"] = health
			mu.Unlock()
		},
		func() {
			defer wg.Done()
			health := s.checkWMS(ctx)
			mu.Lock()
			status.Dependencies["wms"] = health
			mu.Unlock()
		},
		func() {
			defer wg.Done()
			health := s.checkSystem()
			mu.Lock()
			status.System = health
			mu.Unlock()
		},
	}

	for _, check := range checks {
		wg.Add(1)
		go check()
	}

	wg.Wait()

	// 确定整体状态
	overallStatus := s.determineOverallStatus(status)
	status.Status = overallStatus

	if s.logger != nil {
		s.logger.Info(ctx, "Health check completed",
			"status", overallStatus,
			"duration", time.Since(startTime),
		)
	}

	return status, nil
}

// checkDatabase 检查数据库健康状态
func (s *HealthService) checkDatabase(ctx context.Context) ServiceHealth {
	start := time.Now()
	health := ServiceHealth{
		LastChecked: start,
		Status:      "healthy",
	}

	if s.db == nil {
		health.Status = "unhealthy"
		health.Message = "Database not initialized"
		return health
	}

	err := s.db.Health(ctx)
	health.ResponseTime = time.Since(start)

	if err != nil {
		health.Status = "unhealthy"
		health.Message = err.Error()
	} else {
		// 获取数据库统计信息
		if stats, err := s.db.GetStats(); err == nil {
			health.Details = stats
		}
	}

	return health
}

// checkCache 检查缓存健康状态
func (s *HealthService) checkCache(ctx context.Context) ServiceHealth {
	start := time.Now()
	health := ServiceHealth{
		LastChecked: start,
		Status:      "healthy",
	}

	if s.cacheManager == nil {
		health.Status = "unhealthy"
		health.Message = "Cache manager not initialized"
		return health
	}

	// 获取缓存统计信息
	stats := s.cacheManager.GetStats(ctx)
	health.ResponseTime = time.Since(start)
	health.Details = stats

	// 检查是否有不健康的缓存
	for name, stat := range stats {
		if stat.Health != "healthy" {
			health.Status = "degraded"
			health.Message = fmt.Sprintf("Cache %s is unhealthy", name)
			break
		}
	}

	return health
}

// checkPLC 检查PLC健康状态
func (s *HealthService) checkPLC(ctx context.Context) ServiceHealth {
	start := time.Now()
	health := ServiceHealth{
		LastChecked: start,
		Status:      "healthy",
	}

	if s.plcManager == nil {
		health.Status = "unknown"
		health.Message = "PLC manager not initialized"
		return health
	}

	results := s.plcManager.HealthCheck(ctx)
	health.ResponseTime = time.Since(start)
	health.Details = results

	// 检查是否有PLC连接失败
	hasErrors := false
	for name, err := range results {
		if err != nil {
			hasErrors = true
			health.Message = fmt.Sprintf("PLC %s failed: %v", name, err)
			break
		}
	}

	if hasErrors {
		if len(results) == 1 {
			health.Status = "unhealthy"
		} else {
			health.Status = "degraded"
		}
	}

	return health
}

// checkWMS 检查WMS健康状态
func (s *HealthService) checkWMS(ctx context.Context) ServiceHealth {
	start := time.Now()
	health := ServiceHealth{
		LastChecked: start,
		Status:      "healthy",
	}

	if s.wmsManager == nil {
		health.Status = "unknown"
		health.Message = "WMS manager not initialized"
		return health
	}

	results := s.wmsManager.HealthCheck(ctx)
	health.ResponseTime = time.Since(start)
	health.Details = results

	// 检查是否有WMS连接失败
	hasErrors := false
	for name, err := range results {
		if err != nil {
			hasErrors = true
			health.Message = fmt.Sprintf("WMS %s failed: %v", name, err)
			break
		}
	}

	if hasErrors {
		if len(results) == 1 {
			health.Status = "unhealthy"
		} else {
			health.Status = "degraded"
		}
	}

	return health
}

// checkSystem 检查系统健康状态
func (s *HealthService) checkSystem() SystemHealth {
	// 这里应该实际收集系统指标
	// 为简化示例，返回模拟数据
	return SystemHealth{
		CPUUsage:    25.5,
		MemoryUsage: 45.2,
		DiskUsage:   60.1,
		Goroutines:  125,
	}
}

// determineOverallStatus 确定整体状态
func (s *HealthService) determineOverallStatus(status *HealthStatus) string {
	// 检查核心服务
	for _, service := range status.Services {
		if service.Status == "unhealthy" {
			return "unhealthy"
		}
	}

	// 检查是否有降级服务
	for _, service := range status.Services {
		if service.Status == "degraded" {
			return "degraded"
		}
	}

	for _, dep := range status.Dependencies {
		if dep.Status == "degraded" {
			return "degraded"
		}
	}

	return "healthy"
}

// GetDetailedHealth 获取详细健康信息
func (s *HealthService) GetDetailedHealth(ctx context.Context) (map[string]interface{}, error) {
	health, err := s.CheckHealth(ctx)
	if err != nil {
		return nil, err
	}

	details := make(map[string]interface{})
	details["health"] = health

	// 添加更多详细信息
	if s.db != nil {
		if stats, err := s.db.GetStats(); err == nil {
			details["database_stats"] = stats
		}
	}

	if s.cacheManager != nil {
		details["cache_stats"] = s.cacheManager.GetStats(ctx)
	}

	if s.plcManager != nil {
		details["plc_status"] = s.plcManager.GetAllStatus()
	}

	if s.wmsManager != nil {
		details["wms_status"] = s.wmsManager.GetAllStatus()
	}

	return details, nil
}

// IsHealthy 检查是否健康
func (s *HealthService) IsHealthy(ctx context.Context) bool {
	health, err := s.CheckHealth(ctx)
	if err != nil {
		return false
	}

	return health.Status == "healthy"
}

// GetReadiness 获取就绪状态
func (s *HealthService) GetReadiness(ctx context.Context) (*ServiceHealth, error) {
	start := time.Now()

	// 检查关键依赖是否就绪
	ready := true
	message := ""

	// 检查数据库
	if s.db != nil {
		if err := s.db.Health(ctx); err != nil {
			ready = false
			message = "Database not ready"
		}
	}

	status := "ready"
	if !ready {
		status = "not_ready"
	}

	return &ServiceHealth{
		Status:       status,
		Message:      message,
		LastChecked:  start,
		ResponseTime: time.Since(start),
	}, nil
}

// GetLiveness 获取存活状态
func (s *HealthService) GetLiveness(ctx context.Context) (*ServiceHealth, error) {
	start := time.Now()

	// 简单的存活检查
	return &ServiceHealth{
		Status:       "alive",
		LastChecked:  start,
		ResponseTime: time.Since(start),
	}, nil
}