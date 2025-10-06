package services

import (
	"testing"

	"go-backend/internal/testing/helpers"

	"github.com/stretchr/testify/assert"
)

// ==================== NewHealthService Tests ====================

func TestNewHealthService_Success(t *testing.T) {
	// When
	service := NewHealthService(nil, nil, nil, nil, nil)

	// Then
	helpers.AssertNotNil(t, service)
	assert.Nil(t, service.db)
	assert.Nil(t, service.cacheManager)
	assert.Nil(t, service.plcManager)
	assert.Nil(t, service.wmsManager)
	assert.Nil(t, service.logger)
}

// ==================== CheckHealth Tests ====================

func TestHealthService_CheckHealth_NilDependencies(t *testing.T) {
	// Given - service with nil dependencies
	service := &HealthService{
		db:           nil,
		cacheManager: nil,
		plcManager:   nil,
		wmsManager:   nil,
		logger:       nil,
	}

	ctx := helpers.TestContext(t)

	// When
	result, err := service.CheckHealth(ctx)

	// Then
	helpers.AssertNoError(t, err)
	helpers.AssertNotNil(t, result)

	// Database should be unhealthy (nil)
	dbHealth, exists := result.Services["database"]
	assert.True(t, exists)
	assert.Equal(t, "unhealthy", dbHealth.Status)
	assert.Equal(t, "Database not initialized", dbHealth.Message)

	// Cache should be unhealthy (nil)
	cacheHealth, exists := result.Services["cache"]
	assert.True(t, exists)
	assert.Equal(t, "unhealthy", cacheHealth.Status)
	assert.Equal(t, "Cache manager not initialized", cacheHealth.Message)

	// PLC should be unknown (nil)
	plcHealth, exists := result.Dependencies["plc"]
	assert.True(t, exists)
	assert.Equal(t, "unknown", plcHealth.Status)
	assert.Equal(t, "PLC manager not initialized", plcHealth.Message)

	// WMS should be unknown (nil)
	wmsHealth, exists := result.Dependencies["wms"]
	assert.True(t, exists)
	assert.Equal(t, "unknown", wmsHealth.Status)
	assert.Equal(t, "WMS manager not initialized", wmsHealth.Message)

	// Overall status should be unhealthy due to database
	assert.Equal(t, "unhealthy", result.Status)

	// System health should be populated
	assert.NotNil(t, result.System)
	assert.True(t, result.System.CPUUsage >= 0)
	assert.True(t, result.System.MemoryUsage >= 0)
	assert.True(t, result.System.DiskUsage >= 0)
	assert.True(t, result.System.Goroutines >= 0)
}

func TestHealthService_CheckHealth_Version(t *testing.T) {
	service := &HealthService{}
	ctx := helpers.TestContext(t)

	// When
	result, err := service.CheckHealth(ctx)

	// Then
	helpers.AssertNoError(t, err)
	assert.Equal(t, "2.0.0", result.Version)
}

func TestHealthService_CheckHealth_Timestamp(t *testing.T) {
	service := &HealthService{}
	ctx := helpers.TestContext(t)

	// When
	result, err := service.CheckHealth(ctx)

	// Then
	helpers.AssertNoError(t, err)
	assert.False(t, result.Timestamp.IsZero())
}

// ==================== GetDetailedHealth Tests ====================

func TestHealthService_GetDetailedHealth_Success(t *testing.T) {
	service := &HealthService{
		db:           nil,
		cacheManager: nil,
		plcManager:   nil,
		wmsManager:   nil,
		logger:       nil,
	}

	ctx := helpers.TestContext(t)

	// When
	result, err := service.GetDetailedHealth(ctx)

	// Then
	helpers.AssertNoError(t, err)
	helpers.AssertNotNil(t, result)

	// Should contain health key
	health, exists := result["health"]
	assert.True(t, exists)
	helpers.AssertNotNil(t, health)
}

func TestHealthService_GetDetailedHealth_WithNilDependencies(t *testing.T) {
	service := &HealthService{}
	ctx := helpers.TestContext(t)

	// When
	result, err := service.GetDetailedHealth(ctx)

	// Then
	helpers.AssertNoError(t, err)

	// With nil dependencies, should only have health key
	_, healthExists := result["health"]
	assert.True(t, healthExists)

	// Other stats keys should not exist when dependencies are nil
	_, dbStatsExists := result["database_stats"]
	assert.False(t, dbStatsExists)

	_, cacheStatsExists := result["cache_stats"]
	assert.False(t, cacheStatsExists)

	_, plcStatsExists := result["plc_status"]
	assert.False(t, plcStatsExists)

	_, wmsStatsExists := result["wms_status"]
	assert.False(t, wmsStatsExists)
}

// ==================== IsHealthy Tests ====================

func TestHealthService_IsHealthy_False_WithNilDB(t *testing.T) {
	service := &HealthService{
		db: nil,
	}

	ctx := helpers.TestContext(t)

	// When
	result := service.IsHealthy(ctx)

	// Then - with nil database, should be unhealthy
	assert.False(t, result)
}

func TestHealthService_IsHealthy_False_WithNilCache(t *testing.T) {
	service := &HealthService{
		cacheManager: nil,
	}

	ctx := helpers.TestContext(t)

	// When
	result := service.IsHealthy(ctx)

	// Then
	assert.False(t, result)
}

// ==================== GetReadiness Tests ====================

func TestHealthService_GetReadiness_Ready_WithNilDB(t *testing.T) {
	service := &HealthService{
		db: nil,
	}

	ctx := helpers.TestContext(t)

	// When
	result, err := service.GetReadiness(ctx)

	// Then
	helpers.AssertNoError(t, err)
	helpers.AssertNotNil(t, result)
	assert.Equal(t, "ready", result.Status)
	assert.Equal(t, "", result.Message)
	assert.True(t, result.ResponseTime >= 0)
}

// ==================== GetLiveness Tests ====================

func TestHealthService_GetLiveness_AlwaysAlive(t *testing.T) {
	service := &HealthService{}
	ctx := helpers.TestContext(t)

	// When
	result, err := service.GetLiveness(ctx)

	// Then
	helpers.AssertNoError(t, err)
	helpers.AssertNotNil(t, result)
	assert.Equal(t, "alive", result.Status)
	assert.True(t, result.ResponseTime >= 0)
	assert.False(t, result.LastChecked.IsZero())
}

func TestHealthService_GetLiveness_NoError(t *testing.T) {
	service := &HealthService{
		db:           nil,
		cacheManager: nil,
		plcManager:   nil,
		wmsManager:   nil,
	}

	ctx := helpers.TestContext(t)

	// When
	result, err := service.GetLiveness(ctx)

	// Then
	helpers.AssertNoError(t, err)
	assert.Equal(t, "alive", result.Status)
}

// ==================== checkSystem Tests ====================

func TestHealthService_checkSystem_ReturnsMetrics(t *testing.T) {
	service := &HealthService{}

	// When
	result := service.checkSystem()

	// Then - should return system metrics
	assert.True(t, result.CPUUsage >= 0)
	assert.True(t, result.MemoryUsage >= 0)
	assert.True(t, result.DiskUsage >= 0)
	assert.True(t, result.Goroutines >= 0)
}

// ==================== determineOverallStatus Tests ====================

func TestHealthService_determineOverallStatus_Healthy(t *testing.T) {
	service := &HealthService{}

	status := &HealthStatus{
		Services: map[string]ServiceHealth{
			"database": {Status: "healthy"},
			"cache":    {Status: "healthy"},
		},
		Dependencies: map[string]ServiceHealth{
			"plc": {Status: "healthy"},
			"wms": {Status: "healthy"},
		},
	}

	// When
	result := service.determineOverallStatus(status)

	// Then
	assert.Equal(t, "healthy", result)
}

func TestHealthService_determineOverallStatus_UnhealthyService(t *testing.T) {
	service := &HealthService{}

	status := &HealthStatus{
		Services: map[string]ServiceHealth{
			"database": {Status: "unhealthy"},
			"cache":    {Status: "healthy"},
		},
		Dependencies: map[string]ServiceHealth{},
	}

	// When
	result := service.determineOverallStatus(status)

	// Then
	assert.Equal(t, "unhealthy", result)
}

func TestHealthService_determineOverallStatus_DegradedService(t *testing.T) {
	service := &HealthService{}

	status := &HealthStatus{
		Services: map[string]ServiceHealth{
			"database": {Status: "healthy"},
			"cache":    {Status: "degraded"},
		},
		Dependencies: map[string]ServiceHealth{},
	}

	// When
	result := service.determineOverallStatus(status)

	// Then
	assert.Equal(t, "degraded", result)
}

func TestHealthService_determineOverallStatus_DegradedDependency(t *testing.T) {
	service := &HealthService{}

	status := &HealthStatus{
		Services: map[string]ServiceHealth{
			"database": {Status: "healthy"},
		},
		Dependencies: map[string]ServiceHealth{
			"plc": {Status: "degraded"},
		},
	}

	// When
	result := service.determineOverallStatus(status)

	// Then
	assert.Equal(t, "degraded", result)
}
