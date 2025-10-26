package monitoring

import (
	"context"
	"fmt"
	"net/http"
	"runtime"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/prometheus/client_golang/api"
	v1 "github.com/prometheus/client_golang/api/prometheus/v1"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

// PrometheusMetrics Prometheus指标收集器
type PrometheusMetrics struct {
	// HTTP指标
	HTTPRequestTotal    *prometheus.CounterVec
	HTTPRequestDuration *prometheus.HistogramVec
	HTTPRequestSize    *prometheus.HistogramVec
	HTTPResponseSize   *prometheus.HistogramVec
	HTTPConnections    *prometheus.GaugeVec

	// 业务指标
	DeviceStatus           *prometheus.GaugeVec
	TaskExecution          *prometheus.CounterVec
	TaskDuration           *prometheus.HistogramVec
	InventoryOperations    *prometheus.CounterVec
	InventorySize          *prometheus.GaugeVec
	PLCOperations          *prometheus.CounterVec
	PLCErrors              *prometheus.CounterVec
	PLCResponseTime        *prometheus.HistogramVec

	// 缓存指标
	CacheHits       *prometheus.CounterVec
	CacheMisses     *prometheus.CounterVec
	CacheOperations *prometheus.CounterVec
	CacheSize       *prometheus.GaugeVec
	CacheTTL        *prometheus.HistogramVec

	// 数据库指标
	DatabaseConnections    *prometheus.GaugeVec
	DatabaseQueries        *prometheus.CounterVec
	DatabaseQueryDuration  *prometheus.HistogramVec
	DatabaseTransactions   *prometheus.CounterVec
	DatabaseErrors         *prometheus.CounterVec

	// 系统指标
	CPUUsage      *prometheus.GaugeVec
	MemoryUsage   *prometheus.GaugeVec
	GoroutineCount prometheus.Gauge
	GCStats       *prometheus.GaugeVec

	// WebSocket指标
	WebSocketConnections   prometheus.Gauge
	WebSocketMessages      *prometheus.CounterVec
	WebSocketErrors        *prometheus.CounterVec
	WebSocketLatency       *prometheus.HistogramVec

	// 自定义指标
	CustomMetrics map[string]prometheus.Collector
	mu            sync.RWMutex
}

// NewPrometheusMetrics 创建Prometheus指标收集器
func NewPrometheusMetrics() *PrometheusMetrics {
	return &PrometheusMetrics{
		CustomMetrics: make(map[string]prometheus.Collector),
	}
}

// InitHTTPMetrics 初始化HTTP指标
func (pm *PrometheusMetrics) InitHTTPMetrics() {
	pm.HTTPRequestTotal = promauto.NewCounterVec(
		prometheus.CounterOpts{
			Name: "http_requests_total",
			Help: "Total number of HTTP requests",
		},
		[]string{"method", "endpoint", "status", "handler"},
	)

	pm.HTTPRequestDuration = promauto.NewHistogramVec(
		prometheus.HistogramOpts{
			Name:    "http_request_duration_seconds",
			Help:    "HTTP request duration in seconds",
			Buckets: prometheus.DefBuckets,
		},
		[]string{"method", "endpoint", "handler"},
	)

	pm.HTTPRequestSize = promauto.NewHistogramVec(
		prometheus.HistogramOpts{
			Name:    "http_request_size_bytes",
			Help:    "HTTP request size in bytes",
			Buckets: []float64{100, 500, 1000, 5000, 10000, 50000, 100000},
		},
		[]string{"method", "endpoint"},
	)

	pm.HTTPResponseSize = promauto.NewHistogramVec(
		prometheus.HistogramOpts{
			Name:    "http_response_size_bytes",
			Help:    "HTTP response size in bytes",
			Buckets: []float64{100, 500, 1000, 5000, 10000, 50000, 100000},
		},
		[]string{"method", "endpoint"},
	)

	pm.HTTPConnections = promauto.NewGaugeVec(
		prometheus.GaugeOpts{
			Name: "http_connections_active",
			Help: "Number of active HTTP connections",
		},
		[]string{"state"},
	)
}

// InitBusinessMetrics 初始化业务指标
func (pm *PrometheusMetrics) InitBusinessMetrics() {
	pm.DeviceStatus = promauto.NewGaugeVec(
		prometheus.GaugeOpts{
			Name: "device_status",
			Help: "Device status (1=online, 0=offline)",
		},
		[]string{"device_id", "device_type", "location"},
	)

	pm.TaskExecution = promauto.NewCounterVec(
		prometheus.CounterOpts{
			Name: "task_executions_total",
			Help: "Total number of task executions",
		},
		[]string{"task_type", "status", "device_id"},
	)

	pm.TaskDuration = promauto.NewHistogramVec(
		prometheus.HistogramOpts{
			Name:    "task_duration_seconds",
			Help:    "Task execution duration in seconds",
			Buckets: []float64{0.1, 0.5, 1, 2, 5, 10, 30, 60, 300},
		},
		[]string{"task_type", "device_id"},
	)

	pm.InventoryOperations = promauto.NewCounterVec(
		prometheus.CounterOpts{
			Name: "inventory_operations_total",
			Help: "Total number of inventory operations",
		},
		[]string{"operation_type", "item_type", "status"},
	)

	pm.InventorySize = promauto.NewGaugeVec(
		prometheus.GaugeOpts{
			Name: "inventory_size",
			Help: "Current inventory size",
		},
		[]string{"location", "item_type"},
	)

	pm.PLCOperations = promauto.NewCounterVec(
		prometheus.CounterOpts{
			Name: "plc_operations_total",
			Help: "Total number of PLC operations",
		},
		[]string{"operation_type", "device_id", "status"},
	)

	pm.PLCErrors = promauto.NewCounterVec(
		prometheus.CounterOpts{
			Name: "plc_errors_total",
			Help: "Total number of PLC errors",
		},
		[]string{"error_type", "device_id"},
	)

	pm.PLCResponseTime = promauto.NewHistogramVec(
		prometheus.HistogramOpts{
			Name:    "plc_response_time_seconds",
			Help:    "PLC response time in seconds",
			Buckets: []float64{0.001, 0.005, 0.01, 0.05, 0.1, 0.5, 1, 5},
		},
		[]string{"operation_type", "device_id"},
	)
}

// InitCacheMetrics 初始化缓存指标
func (pm *PrometheusMetrics) InitCacheMetrics() {
	pm.CacheHits = promauto.NewCounterVec(
		prometheus.CounterOpts{
			Name: "cache_hits_total",
			Help: "Total number of cache hits",
		},
		[]string{"cache_type", "cache_name"},
	)

	pm.CacheMisses = promauto.NewCounterVec(
		prometheus.CounterOpts{
			Name: "cache_misses_total",
			Help: "Total number of cache misses",
		},
		[]string{"cache_type", "cache_name"},
	)

	pm.CacheOperations = promauto.NewCounterVec(
		prometheus.CounterOpts{
			Name: "cache_operations_total",
			Help: "Total number of cache operations",
		},
		[]string{"operation", "cache_type", "cache_name"},
	)

	pm.CacheSize = promauto.NewGaugeVec(
		prometheus.GaugeOpts{
			Name: "cache_size",
			Help: "Current cache size",
		},
		[]string{"cache_type", "cache_name"},
	)

	pm.CacheTTL = promauto.NewHistogramVec(
		prometheus.HistogramOpts{
			Name:    "cache_ttl_seconds",
			Help:    "Cache TTL in seconds",
			Buckets: []float64{1, 10, 60, 300, 600, 1800, 3600, 7200},
		},
		[]string{"cache_type", "cache_name"},
	)
}

// InitDatabaseMetrics 初始化数据库指标
func (pm *PrometheusMetrics) InitDatabaseMetrics() {
	pm.DatabaseConnections = promauto.NewGaugeVec(
		prometheus.GaugeOpts{
			Name: "database_connections_active",
			Help: "Number of active database connections",
		},
		[]string{"database", "state"},
	)

	pm.DatabaseQueries = promauto.NewCounterVec(
		prometheus.CounterOpts{
			Name: "database_queries_total",
			Help: "Total number of database queries",
		},
		[]string{"database", "operation", "table"},
	)

	pm.DatabaseQueryDuration = promauto.NewHistogramVec(
		prometheus.HistogramOpts{
			Name:    "database_query_duration_seconds",
			Help:    "Database query duration in seconds",
			Buckets: []float64{0.001, 0.005, 0.01, 0.05, 0.1, 0.5, 1, 5, 10},
		},
		[]string{"database", "operation", "table"},
	)

	pm.DatabaseTransactions = promauto.NewCounterVec(
		prometheus.CounterOpts{
			Name: "database_transactions_total",
			Help: "Total number of database transactions",
		},
		[]string{"database", "status"},
	)

	pm.DatabaseErrors = promauto.NewCounterVec(
		prometheus.CounterOpts{
			Name: "database_errors_total",
			Help: "Total number of database errors",
		},
		[]string{"database", "error_type"},
	)
}

// InitSystemMetrics 初始化系统指标
func (pm *PrometheusMetrics) InitSystemMetrics() {
	pm.CPUUsage = promauto.NewGaugeVec(
		prometheus.GaugeOpts{
			Name: "system_cpu_usage_percent",
			Help: "System CPU usage percentage",
		},
		[]string{"core"},
	)

	pm.MemoryUsage = promauto.NewGaugeVec(
		prometheus.GaugeOpts{
			Name: "system_memory_usage_bytes",
			Help: "System memory usage in bytes",
		},
		[]string{"type"},
	)

	pm.GoroutineCount = promauto.NewGauge(
		prometheus.GaugeOpts{
			Name: "go_goroutines",
			Help: "Number of goroutines",
		},
	)

	pm.GCStats = promauto.NewGaugeVec(
		prometheus.GaugeOpts{
			Name: "go_gc_stats",
			Help: "Go GC statistics",
		},
		[]string{"stat"},
	)
}

// InitWebSocketMetrics 初始化WebSocket指标
func (pm *PrometheusMetrics) InitWebSocketMetrics() {
	pm.WebSocketConnections = promauto.NewGauge(
		prometheus.GaugeOpts{
			Name: "websocket_connections_active",
			Help: "Number of active WebSocket connections",
		},
	)

	pm.WebSocketMessages = promauto.NewCounterVec(
		prometheus.CounterOpts{
			Name: "websocket_messages_total",
			Help: "Total number of WebSocket messages",
		},
		[]string{"direction", "message_type"},
	)

	pm.WebSocketErrors = promauto.NewCounterVec(
		prometheus.CounterOpts{
			Name: "websocket_errors_total",
			Help: "Total number of WebSocket errors",
		},
		[]string{"error_type"},
	)

	pm.WebSocketLatency = promauto.NewHistogramVec(
		prometheus.HistogramOpts{
			Name:    "websocket_latency_seconds",
			Help:    "WebSocket message latency in seconds",
			Buckets: []float64{0.001, 0.005, 0.01, 0.05, 0.1, 0.5, 1},
		},
		[]string{"message_type"},
	)
}

// RegisterCustomMetric 注册自定义指标
func (pm *PrometheusMetrics) RegisterCustomMetric(name string, metric prometheus.Collector) {
	pm.mu.Lock()
	defer pm.mu.Unlock()

	pm.CustomMetrics[name] = metric
	prometheus.MustRegister(metric)
}

// GetMetrics 获取所有指标
func (pm *PrometheusMetrics) GetMetrics() map[string]prometheus.Collector {
	pm.mu.RLock()
	defer pm.mu.RUnlock()

	metrics := make(map[string]prometheus.Collector)

	// HTTP指标
	if pm.HTTPRequestTotal != nil {
		metrics["http_requests_total"] = pm.HTTPRequestTotal
	}
	if pm.HTTPRequestDuration != nil {
		metrics["http_request_duration_seconds"] = pm.HTTPRequestDuration
	}
	if pm.HTTPRequestSize != nil {
		metrics["http_request_size_bytes"] = pm.HTTPRequestSize
	}
	if pm.HTTPResponseSize != nil {
		metrics["http_response_size_bytes"] = pm.HTTPResponseSize
	}
	if pm.HTTPConnections != nil {
		metrics["http_connections_active"] = pm.HTTPConnections
	}

	// 业务指标
	if pm.DeviceStatus != nil {
		metrics["device_status"] = pm.DeviceStatus
	}
	if pm.TaskExecution != nil {
		metrics["task_executions_total"] = pm.TaskExecution
	}
	if pm.TaskDuration != nil {
		metrics["task_duration_seconds"] = pm.TaskDuration
	}
	if pm.InventoryOperations != nil {
		metrics["inventory_operations_total"] = pm.InventoryOperations
	}
	if pm.InventorySize != nil {
		metrics["inventory_size"] = pm.InventorySize
	}
	if pm.PLCOperations != nil {
		metrics["plc_operations_total"] = pm.PLCOperations
	}
	if pm.PLCErrors != nil {
		metrics["plc_errors_total"] = pm.PLCErrors
	}
	if pm.PLCResponseTime != nil {
		metrics["plc_response_time_seconds"] = pm.PLCResponseTime
	}

	// 缓存指标
	if pm.CacheHits != nil {
		metrics["cache_hits_total"] = pm.CacheHits
	}
	if pm.CacheMisses != nil {
		metrics["cache_misses_total"] = pm.CacheMisses
	}
	if pm.CacheOperations != nil {
		metrics["cache_operations_total"] = pm.CacheOperations
	}
	if pm.CacheSize != nil {
		metrics["cache_size"] = pm.CacheSize
	}
	if pm.CacheTTL != nil {
		metrics["cache_ttl_seconds"] = pm.CacheTTL
	}

	// 数据库指标
	if pm.DatabaseConnections != nil {
		metrics["database_connections_active"] = pm.DatabaseConnections
	}
	if pm.DatabaseQueries != nil {
		metrics["database_queries_total"] = pm.DatabaseQueries
	}
	if pm.DatabaseQueryDuration != nil {
		metrics["database_query_duration_seconds"] = pm.DatabaseQueryDuration
	}
	if pm.DatabaseTransactions != nil {
		metrics["database_transactions_total"] = pm.DatabaseTransactions
	}
	if pm.DatabaseErrors != nil {
		metrics["database_errors_total"] = pm.DatabaseErrors
	}

	// 系统指标
	if pm.CPUUsage != nil {
		metrics["system_cpu_usage_percent"] = pm.CPUUsage
	}
	if pm.MemoryUsage != nil {
		metrics["system_memory_usage_bytes"] = pm.MemoryUsage
	}
	if pm.GoroutineCount != nil {
		metrics["go_goroutines"] = pm.GoroutineCount
	}
	if pm.GCStats != nil {
		metrics["go_gc_stats"] = pm.GCStats
	}

	// WebSocket指标
	if pm.WebSocketConnections != nil {
		metrics["websocket_connections_active"] = pm.WebSocketConnections
	}
	if pm.WebSocketMessages != nil {
		metrics["websocket_messages_total"] = pm.WebSocketMessages
	}
	if pm.WebSocketErrors != nil {
		metrics["websocket_errors_total"] = pm.WebSocketErrors
	}
	if pm.WebSocketLatency != nil {
		metrics["websocket_latency_seconds"] = pm.WebSocketLatency
	}

	// 自定义指标
	for name, metric := range pm.CustomMetrics {
		metrics[name] = metric
	}

	return metrics
}

// PrometheusMonitor Prometheus监控器
type PrometheusMonitor struct {
	config    *PrometheusConfig
	metrics   *PrometheusMetrics
	server    *http.Server
	collector *MetricCollector
}

// PrometheusConfig Prometheus配置
type PrometheusConfig struct {
	Enabled         bool          `yaml:"enabled"`
	Port            int           `yaml:"port"`
	Path            string        `yaml:"path"`
	Namespace       string        `yaml:"namespace"`
	Subsystem       string        `yaml:"subsystem"`
	CollectInterval time.Duration `yaml:"collect_interval"`
	PushGateway     struct {
		Enabled  bool          `yaml:"enabled"`
		URL      string        `yaml:"url"`
		Interval time.Duration `yaml:"interval"`
		Job      string        `yaml:"job"`
	} `yaml:"push_gateway"`
}

// NewPrometheusMonitor 创建Prometheus监控器
func NewPrometheusMonitor(config *PrometheusConfig) *PrometheusMonitor {
	if config == nil {
		config = &PrometheusConfig{
			Enabled:         true,
			Port:            9090,
			Path:            "/metrics",
			Namespace:       "vlm",
			Subsystem:       "hmi",
			CollectInterval: 15 * time.Second,
		}
	}

	monitor := &PrometheusMonitor{
		config:  config,
		metrics: NewPrometheusMetrics(),
	}

	return monitor
}

// Start 启动Prometheus监控
func (pm *PrometheusMonitor) Start() error {
	if !pm.config.Enabled {
		return nil
	}

	// 初始化所有指标
	pm.metrics.InitHTTPMetrics()
	pm.metrics.InitBusinessMetrics()
	pm.metrics.InitCacheMetrics()
	pm.metrics.InitDatabaseMetrics()
	pm.metrics.InitSystemMetrics()
	pm.metrics.InitWebSocketMetrics()

	// 创建指标收集器
	pm.collector = NewMetricCollector(pm.metrics, pm.config.CollectInterval)
	go pm.collector.Start()

	// 创建HTTP服务器
	mux := http.NewServeMux()
	mux.Handle(pm.config.Path, promhttp.Handler())

	pm.server = &http.Server{
		Addr:    fmt.Sprintf(":%d", pm.config.Port),
		Handler: mux,
	}

	// 启动HTTP服务器
	go func() {
		if err := pm.server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			// Log error
		}
	}()

	// 如果启用了Push Gateway
	if pm.config.PushGateway.Enabled {
		go pm.startPushGateway()
	}

	return nil
}

// Stop 停止Prometheus监控
func (pm *PrometheusMonitor) Stop(ctx context.Context) error {
	if pm.server != nil {
		return pm.server.Shutdown(ctx)
	}

	if pm.collector != nil {
		pm.collector.Stop()
	}

	return nil
}

// GetMetrics 获取指标收集器
func (pm *PrometheusMonitor) GetMetrics() *PrometheusMetrics {
	return pm.metrics
}

// startPushGateway 启动Push Gateway
func (pm *PrometheusMonitor) startPushGateway() {
	ticker := time.NewTicker(pm.config.PushGateway.Interval)
	defer ticker.Stop()

	for range ticker.C {
		// Push metrics to gateway
		// Implementation depends on pushgateway client
	}
}

// PrometheusQuery Prometheus查询器
type PrometheusQuery struct {
	client v1.API
}

// NewPrometheusQuery 创建Prometheus查询器
func NewPrometheusQuery(address string) (*PrometheusQuery, error) {
	client, err := api.NewClient(api.Config{
		Address: address,
	})
	if err != nil {
		return nil, err
	}

	return &PrometheusQuery{
		client: v1.NewAPI(client),
	}, nil
}

// Query 执行查询
func (pq *PrometheusQuery) Query(ctx context.Context, query string) (interface{}, error) {
	result, warnings, err := pq.client.Query(ctx, query, time.Now())
	if err != nil {
		return nil, err
	}

	if len(warnings) > 0 {
		// Log warnings
	}

	return result, nil
}

// QueryRange 执行范围查询
func (pq *PrometheusQuery) QueryRange(ctx context.Context, query string, start, end time.Time, step time.Duration) (interface{}, error) {
	r := v1.Range{
		Start: start,
		End:   end,
		Step:  step,
	}

	result, warnings, err := pq.client.QueryRange(ctx, query, r)
	if err != nil {
		return nil, err
	}

	if len(warnings) > 0 {
		// Log warnings
	}

	return result, nil
}

// MetricCollector 指标收集器
type MetricCollector struct {
	metrics  *PrometheusMetrics
	interval time.Duration
	ticker   *time.Ticker
	stop     chan bool
}

// NewMetricCollector 创建指标收集器
func NewMetricCollector(metrics *PrometheusMetrics, interval time.Duration) *MetricCollector {
	return &MetricCollector{
		metrics:  metrics,
		interval: interval,
		stop:     make(chan bool),
	}
}

// Start 启动收集器
func (mc *MetricCollector) Start() {
	mc.ticker = time.NewTicker(mc.interval)
	defer mc.ticker.Stop()

	for {
		select {
		case <-mc.ticker.C:
			mc.collect()
		case <-mc.stop:
			return
		}
	}
}

// Stop 停止收集器
func (mc *MetricCollector) Stop() {
	close(mc.stop)
}

// collect 收集指标
func (mc *MetricCollector) collect() {
	// 收集系统指标
	mc.collectSystemMetrics()
}

// collectSystemMetrics 收集系统指标
func (mc *MetricCollector) collectSystemMetrics() {
	// 收集Goroutine数量
	if mc.metrics.GoroutineCount != nil {
		mc.metrics.GoroutineCount.Set(float64(runtime.NumGoroutine()))
	}

	// 收集内存统计
	var m runtime.MemStats
	runtime.ReadMemStats(&m)

	if mc.metrics.MemoryUsage != nil {
		mc.metrics.MemoryUsage.WithLabelValues("heap").Set(float64(m.HeapAlloc))
		mc.metrics.MemoryUsage.WithLabelValues("stack").Set(float64(m.StackInuse))
		mc.metrics.MemoryUsage.WithLabelValues("sys").Set(float64(m.Sys))
	}

	// 收集GC统计
	if mc.metrics.GCStats != nil {
		mc.metrics.GCStats.WithLabelValues("num_gc").Set(float64(m.NumGC))
		mc.metrics.GCStats.WithLabelValues("pause_total").Set(float64(m.PauseTotalNs) / 1e9)
	}
}