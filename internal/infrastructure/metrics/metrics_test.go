package metrics

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	"github.com/stretchr/testify/assert"
)

func TestPrometheusMiddleware(t *testing.T) {
	gin.SetMode(gin.TestMode)

	// Create a test router with Prometheus middleware
	router := gin.New()
	router.Use(PrometheusMiddleware())

	// Add a test endpoint
	router.GET("/test", func(c *gin.Context) {
		time.Sleep(10 * time.Millisecond)
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})

	// Make a request
	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/test", nil)
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
}

func TestMetricsEndpoint(t *testing.T) {
	gin.SetMode(gin.TestMode)

	// Create a test router with metrics endpoint
	router := gin.New()
	router.GET("/metrics", gin.WrapH(promhttp.Handler()))

	// Make a request to metrics endpoint
	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/metrics", nil)
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
	assert.Contains(t, w.Body.String(), "go_goroutines")
}

func TestBusinessMetricsCollector(t *testing.T) {
	collector := NewBusinessMetricsCollector()

	t.Run("Device Metrics", func(t *testing.T) {
		collector.SetDevicesTotal(10)
		collector.SetDevicesOnline(8)
		collector.UpdateDeviceMetrics(10, 8)
	})

	t.Run("Tray Metrics", func(t *testing.T) {
		collector.SetTraysTotal("device-1", 100)
		collector.SetTraysTotal("device-2", 150)
	})

	t.Run("Instruction Metrics", func(t *testing.T) {
		collector.RecordInstruction("pending")
		collector.RecordInstruction("completed")
		collector.RecordInstructionDuration(100 * time.Millisecond)
	})

	t.Run("Instruction Timer", func(t *testing.T) {
		timer := collector.NewInstructionTimer()
		time.Sleep(10 * time.Millisecond)
		timer.Done("completed")
	})

	t.Run("PLC Metrics", func(t *testing.T) {
		collector.RecordPLCOperation("read_register")
		collector.RecordPLCOperation("write_register")
		collector.RecordPLCError()
	})

	t.Run("Cache Metrics", func(t *testing.T) {
		collector.RecordCacheHit("device_cache")
		collector.RecordCacheMiss("device_cache")
		collector.RecordCacheLookup("device_cache", true)
		collector.RecordCacheLookup("device_cache", false)
		collector.SetCacheSize("device_cache", 100)
	})
}

func TestGlobalCollectorFunctions(t *testing.T) {
	t.Run("RecordInstruction", func(t *testing.T) {
		RecordInstruction("pending")
	})

	t.Run("RecordInstructionDuration", func(t *testing.T) {
		RecordInstructionDuration(100 * time.Millisecond)
	})

	t.Run("RecordPLCOperation", func(t *testing.T) {
		RecordPLCOperation("read_register")
	})

	t.Run("RecordPLCError", func(t *testing.T) {
		RecordPLCError()
	})

	t.Run("RecordCacheHit", func(t *testing.T) {
		RecordCacheHit("test_cache")
	})

	t.Run("RecordCacheMiss", func(t *testing.T) {
		RecordCacheMiss("test_cache")
	})

	t.Run("SetCacheSize", func(t *testing.T) {
		SetCacheSize("test_cache", 50)
	})
}

func TestHTTPMetricsCollection(t *testing.T) {
	gin.SetMode(gin.TestMode)

	router := gin.New()
	router.Use(PrometheusMiddleware())

	router.GET("/api/devices", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"devices": []string{}})
	})

	router.POST("/api/devices", func(c *gin.Context) {
		c.JSON(http.StatusCreated, gin.H{"id": "123"})
	})

	router.GET("/api/error", func(c *gin.Context) {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "test error"})
	})

	// Test successful GET request
	t.Run("GET /api/devices - 200", func(t *testing.T) {
		w := httptest.NewRecorder()
		req, _ := http.NewRequest("GET", "/api/devices", nil)
		router.ServeHTTP(w, req)
		assert.Equal(t, http.StatusOK, w.Code)
	})

	// Test successful POST request
	t.Run("POST /api/devices - 201", func(t *testing.T) {
		w := httptest.NewRecorder()
		req, _ := http.NewRequest("POST", "/api/devices", strings.NewReader("{}"))
		router.ServeHTTP(w, req)
		assert.Equal(t, http.StatusCreated, w.Code)
	})

	// Test error request
	t.Run("GET /api/error - 500", func(t *testing.T) {
		w := httptest.NewRecorder()
		req, _ := http.NewRequest("GET", "/api/error", nil)
		router.ServeHTTP(w, req)
		assert.Equal(t, http.StatusInternalServerError, w.Code)
	})
}

func TestMetricsSkipSelf(t *testing.T) {
	gin.SetMode(gin.TestMode)

	router := gin.New()
	router.Use(PrometheusMiddleware())
	router.GET("/metrics", gin.WrapH(promhttp.Handler()))

	// Request to /metrics should not be counted in HTTP metrics
	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/metrics", nil)
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
	// The middleware should skip /metrics endpoint
}

func TestSystemCollector(t *testing.T) {
	t.Run("Create System Collector", func(t *testing.T) {
		collector := NewSystemCollector(1 * time.Second)
		assert.NotNil(t, collector)
	})

	t.Run("System Collector with Default Interval", func(t *testing.T) {
		collector := NewSystemCollector(0)
		assert.NotNil(t, collector)
		assert.Equal(t, 30*time.Second, collector.interval)
	})
}

func TestGetMetrics(t *testing.T) {
	metrics := GetMetrics()

	assert.NotNil(t, metrics.HTTPRequestsTotal)
	assert.NotNil(t, metrics.HTTPRequestDuration)
	assert.NotNil(t, metrics.HTTPRequestsInFlight)
	assert.NotNil(t, metrics.VLMDevicesTotal)
	assert.NotNil(t, metrics.VLMDevicesOnline)
	assert.NotNil(t, metrics.VLMTraysTotal)
	assert.NotNil(t, metrics.VLMInstructionsTotal)
	assert.NotNil(t, metrics.VLMInstructionDuration)
	assert.NotNil(t, metrics.VLMPLCOperationsTotal)
	assert.NotNil(t, metrics.VLMPLCErrorsTotal)
	assert.NotNil(t, metrics.VLMCacheHitsTotal)
	assert.NotNil(t, metrics.VLMCacheMissesTotal)
	assert.NotNil(t, metrics.VLMCacheSize)
}

func BenchmarkPrometheusMiddleware(b *testing.B) {
	gin.SetMode(gin.ReleaseMode)

	router := gin.New()
	router.Use(PrometheusMiddleware())
	router.GET("/test", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/test", nil)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		router.ServeHTTP(w, req)
	}
}

func BenchmarkBusinessMetrics(b *testing.B) {
	collector := NewBusinessMetricsCollector()

	b.Run("RecordInstruction", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			collector.RecordInstruction("completed")
		}
	})

	b.Run("RecordPLCOperation", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			collector.RecordPLCOperation("read")
		}
	})

	b.Run("RecordCacheLookup", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			collector.RecordCacheLookup("cache", true)
		}
	})
}
