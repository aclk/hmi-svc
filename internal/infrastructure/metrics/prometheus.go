package metrics

import (
	"sync"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
)

var (
	once sync.Once

	// HTTP指标
	httpRequestsTotal = promauto.NewCounterVec(
		prometheus.CounterOpts{
			Name: "http_requests_total",
			Help: "Total number of HTTP requests by method, path, and status code",
		},
		[]string{"method", "path", "status"},
	)

	httpRequestDuration = promauto.NewHistogramVec(
		prometheus.HistogramOpts{
			Name:    "http_request_duration_seconds",
			Help:    "HTTP request latency in seconds",
			Buckets: prometheus.DefBuckets,
		},
		[]string{"method", "path"},
	)

	httpRequestsInFlight = promauto.NewGauge(
		prometheus.GaugeOpts{
			Name: "http_requests_in_flight",
			Help: "Current number of HTTP requests being processed",
		},
	)

	// VLM业务指标 - 设备
	vlmDevicesTotal = promauto.NewGauge(
		prometheus.GaugeOpts{
			Name: "vlm_devices_total",
			Help: "Total number of VLM devices",
		},
	)

	vlmDevicesOnline = promauto.NewGauge(
		prometheus.GaugeOpts{
			Name: "vlm_devices_online",
			Help: "Number of online VLM devices",
		},
	)

	// VLM业务指标 - 托盘
	vlmTraysTotal = promauto.NewGaugeVec(
		prometheus.GaugeOpts{
			Name: "vlm_trays_total",
			Help: "Total number of trays by device",
		},
		[]string{"device_id"},
	)

	// VLM业务指标 - 指令
	vlmInstructionsTotal = promauto.NewCounterVec(
		prometheus.CounterOpts{
			Name: "vlm_instructions_total",
			Help: "Total number of instructions by status",
		},
		[]string{"status"},
	)

	vlmInstructionDuration = promauto.NewHistogram(
		prometheus.HistogramOpts{
			Name:    "vlm_instruction_duration_seconds",
			Help:    "Instruction execution duration in seconds",
			Buckets: []float64{0.1, 0.5, 1, 2, 5, 10, 30},
		},
	)

	// VLM业务指标 - PLC操作
	vlmPLCOperationsTotal = promauto.NewCounterVec(
		prometheus.CounterOpts{
			Name: "vlm_plc_operations_total",
			Help: "Total number of PLC operations by type",
		},
		[]string{"operation_type"},
	)

	vlmPLCErrorsTotal = promauto.NewCounter(
		prometheus.CounterOpts{
			Name: "vlm_plc_errors_total",
			Help: "Total number of PLC errors",
		},
	)

	// VLM业务指标 - 缓存
	vlmCacheHitsTotal = promauto.NewCounterVec(
		prometheus.CounterOpts{
			Name: "vlm_cache_hits_total",
			Help: "Total number of cache hits by cache name",
		},
		[]string{"cache_name"},
	)

	vlmCacheMissesTotal = promauto.NewCounterVec(
		prometheus.CounterOpts{
			Name: "vlm_cache_misses_total",
			Help: "Total number of cache misses by cache name",
		},
		[]string{"cache_name"},
	)

	vlmCacheSize = promauto.NewGaugeVec(
		prometheus.GaugeOpts{
			Name: "vlm_cache_size",
			Help: "Current cache size by cache name",
		},
		[]string{"cache_name"},
	)
)

// Init initializes Prometheus metrics
// This is called automatically by promauto, but we keep this function
// for potential future custom initialization needs
func Init() {
	once.Do(func() {
		// Future: Register custom collectors here if needed
	})
}

// GetMetrics returns all metric collectors for external use
func GetMetrics() Metrics {
	return Metrics{
		HTTPRequestsTotal:      httpRequestsTotal,
		HTTPRequestDuration:    httpRequestDuration,
		HTTPRequestsInFlight:   httpRequestsInFlight,
		VLMDevicesTotal:        vlmDevicesTotal,
		VLMDevicesOnline:       vlmDevicesOnline,
		VLMTraysTotal:          vlmTraysTotal,
		VLMInstructionsTotal:   vlmInstructionsTotal,
		VLMInstructionDuration: vlmInstructionDuration,
		VLMPLCOperationsTotal:  vlmPLCOperationsTotal,
		VLMPLCErrorsTotal:      vlmPLCErrorsTotal,
		VLMCacheHitsTotal:      vlmCacheHitsTotal,
		VLMCacheMissesTotal:    vlmCacheMissesTotal,
		VLMCacheSize:           vlmCacheSize,
	}
}

// Metrics contains all Prometheus metric collectors
type Metrics struct {
	// HTTP metrics
	HTTPRequestsTotal    *prometheus.CounterVec
	HTTPRequestDuration  *prometheus.HistogramVec
	HTTPRequestsInFlight prometheus.Gauge

	// Business metrics - Devices
	VLMDevicesTotal  prometheus.Gauge
	VLMDevicesOnline prometheus.Gauge

	// Business metrics - Trays
	VLMTraysTotal *prometheus.GaugeVec

	// Business metrics - Instructions
	VLMInstructionsTotal   *prometheus.CounterVec
	VLMInstructionDuration prometheus.Histogram

	// Business metrics - PLC
	VLMPLCOperationsTotal *prometheus.CounterVec
	VLMPLCErrorsTotal     prometheus.Counter

	// Business metrics - Cache
	VLMCacheHitsTotal   *prometheus.CounterVec
	VLMCacheMissesTotal *prometheus.CounterVec
	VLMCacheSize        *prometheus.GaugeVec
}
