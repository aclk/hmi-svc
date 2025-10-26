//go:build integration
// +build integration

package integration

import (
	"testing"
	"time"
)

func TestHealthService_CheckHealth(t *testing.T) {
	suite := SetupTestSuite(t)
	defer suite.TeardownTestSuite(t)

	ctx := suite.createTestContext("TestHealthService_CheckHealth")

	result, err := suite.HealthService.CheckHealth(ctx)
	if err != nil {
		t.Errorf("CheckHealth() unexpected error: %v", err)
		return
	}

	if result == nil {
		t.Errorf("CheckHealth() result is nil")
		return
	}

	// 验证基本信息
	if result.Status == "" {
		t.Errorf("CheckHealth() status is empty")
	}

	if result.Timestamp.IsZero() {
		t.Errorf("CheckHealth() timestamp is zero")
	}

	if result.Version == "" {
		t.Errorf("CheckHealth() version is empty")
	}

	// 验证服务状态
	if len(result.Services) == 0 {
		t.Errorf("CheckHealth() services is empty")
	}

	for serviceName, service := range result.Services {
		if service.Status == "" {
			t.Errorf("CheckHealth() service %s status is empty", serviceName)
		}
		if service.LastChecked.IsZero() {
			t.Errorf("CheckHealth() service %s last checked is zero", serviceName)
		}
		if service.ResponseTime < 0 {
			t.Errorf("CheckHealth() service %s response time = %v, want >= 0", serviceName, service.ResponseTime)
		}
	}

	// 验证依赖状态
	for depName, dep := range result.Dependencies {
		if dep.Status == "" {
			t.Errorf("CheckHealth() dependency %s status is empty", depName)
		}
		if dep.LastChecked.IsZero() {
			t.Errorf("CheckHealth() dependency %s last checked is zero", depName)
		}
		if dep.ResponseTime < 0 {
			t.Errorf("CheckHealth() dependency %s response time = %v, want >= 0", depName, dep.ResponseTime)
		}
	}

	// 验证系统指标
	if result.System.CPUUsage < 0 || result.System.CPUUsage > 100 {
		t.Errorf("CheckHealth() CPU usage = %v, want 0-100", result.System.CPUUsage)
	}

	if result.System.MemoryUsage < 0 || result.System.MemoryUsage > 100 {
		t.Errorf("CheckHealth() memory usage = %v, want 0-100", result.System.MemoryUsage)
	}

	if result.System.DiskUsage < 0 || result.System.DiskUsage > 100 {
		t.Errorf("CheckHealth() disk usage = %v, want 0-100", result.System.DiskUsage)
	}

	if result.System.Goroutines <= 0 {
		t.Errorf("CheckHealth() goroutines = %v, want > 0", result.System.Goroutines)
	}
}

func TestHealthService_GetDetailedHealth(t *testing.T) {
	suite := SetupTestSuite(t)
	defer suite.TeardownTestSuite(t)

	ctx := suite.createTestContext("TestHealthService_GetDetailedHealth")

	result, err := suite.HealthService.GetDetailedHealth(ctx)
	if err != nil {
		t.Errorf("GetDetailedHealth() unexpected error: %v", err)
		return
	}

	if result == nil {
		t.Errorf("GetDetailedHealth() result is nil")
		return
	}

	// 验证包含健康信息
	if health, ok := result["health"]; !ok {
		t.Errorf("GetDetailedHealth() should contain health information")
	} else if health == nil {
		t.Errorf("GetDetailedHealth() health information is nil")
	}

	// 验证数据库统计
	if dbStats, ok := result["database_stats"]; ok && dbStats != nil {
		t.Logf("GetDetailedHealth() database stats: %+v", dbStats)
	}

	// 验证缓存统计
	if cacheStats, ok := result["cache_stats"]; ok && cacheStats != nil {
		t.Logf("GetDetailedHealth() cache stats: %+v", cacheStats)
	}
}

func TestHealthService_IsHealthy(t *testing.T) {
	suite := SetupTestSuite(t)
	defer suite.TeardownTestSuite(t)

	ctx := suite.createTestContext("TestHealthService_IsHealthy")

	result := suite.HealthService.IsHealthy(ctx)

	// 基本的健康检查应该通过
	if !result {
		t.Errorf("IsHealthy() = false, want true for basic setup")
	}
}

func TestHealthService_GetReadiness(t *testing.T) {
	suite := SetupTestSuite(t)
	defer suite.TeardownTestSuite(t)

	ctx := suite.createTestContext("TestHealthService_GetReadiness")

	result, err := suite.HealthService.GetReadiness(ctx)
	if err != nil {
		t.Errorf("GetReadiness() unexpected error: %v", err)
		return
	}

	if result == nil {
		t.Errorf("GetReadiness() result is nil")
		return
	}

	// 验证就绪状态
	if result.Status == "" {
		t.Errorf("GetReadiness() status is empty")
	}

	if result.LastChecked.IsZero() {
		t.Errorf("GetReadiness() last checked is zero")
	}

	if result.ResponseTime < 0 {
		t.Errorf("GetReadiness() response time = %v, want >= 0", result.ResponseTime)
	}

	// 对于基本设置，应该是就绪的
	if result.Status != "ready" {
		t.Errorf("GetReadiness() status = %v, want ready for basic setup", result.Status)
	}
}

func TestHealthService_GetLiveness(t *testing.T) {
	suite := SetupTestSuite(t)
	defer suite.TeardownTestSuite(t)

	ctx := suite.createTestContext("TestHealthService_GetLiveness")

	result, err := suite.HealthService.GetLiveness(ctx)
	if err != nil {
		t.Errorf("GetLiveness() unexpected error: %v", err)
		return
	}

	if result == nil {
		t.Errorf("GetLiveness() result is nil")
		return
	}

	// 验证存活状态
	if result.Status != "alive" {
		t.Errorf("GetLiveness() status = %v, want alive", result.Status)
	}

	if result.LastChecked.IsZero() {
		t.Errorf("GetLiveness() last checked is zero")
	}

	if result.ResponseTime < 0 {
		t.Errorf("GetLiveness() response time = %v, want >= 0", result.ResponseTime)
	}
}

func TestHealthService_ConcurrentHealthChecks(t *testing.T) {
	suite := SetupTestSuite(t)
	defer suite.TeardownTestSuite(t)

	ctx := suite.createTestContext("TestHealthService_ConcurrentHealthChecks")

	// 并发执行多个健康检查
	const numGoroutines = 10
	results := make(chan error, numGoroutines)

	for i := 0; i < numGoroutines; i++ {
		go func(id int) {
			_, err := suite.HealthService.CheckHealth(ctx)
			results <- err
		}(i)
	}

	// 收集结果
	for i := 0; i < numGoroutines; i++ {
		if err := <-results; err != nil {
			t.Errorf("Concurrent health check %d failed: %v", i, err)
		}
	}

	// 等待所有操作完成
	suite.waitForEvents(500 * time.Millisecond)
}
