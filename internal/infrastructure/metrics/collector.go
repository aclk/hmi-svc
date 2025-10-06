package metrics

import (
	"context"
	"runtime"
	"time"

	"github.com/prometheus/client_golang/prometheus"
)

// SystemCollector collects system-level metrics periodically
type SystemCollector struct {
	interval time.Duration
	stopCh   chan struct{}
}

// NewSystemCollector creates a new system collector with the specified collection interval
func NewSystemCollector(interval time.Duration) *SystemCollector {
	if interval <= 0 {
		interval = 30 * time.Second // Default to 30 seconds
	}

	return &SystemCollector{
		interval: interval,
		stopCh:   make(chan struct{}),
	}
}

// Start begins periodic collection of system metrics
func (sc *SystemCollector) Start(ctx context.Context) {
	ticker := time.NewTicker(sc.interval)
	defer ticker.Stop()

	// Collect immediately on start
	sc.collectSystemMetrics()

	for {
		select {
		case <-ticker.C:
			sc.collectSystemMetrics()
		case <-sc.stopCh:
			return
		case <-ctx.Done():
			return
		}
	}
}

// Stop halts the system collector
func (sc *SystemCollector) Stop() {
	close(sc.stopCh)
}

// collectSystemMetrics collects various system-level metrics
func (sc *SystemCollector) collectSystemMetrics() {
	var memStats runtime.MemStats
	runtime.ReadMemStats(&memStats)

	// Note: Go runtime metrics are automatically collected by the Prometheus Go collector
	// which is registered by default. We don't need to manually create these metrics.
	// The following metrics are automatically available:
	// - go_goroutines: Number of goroutines
	// - go_memstats_*: Memory statistics
	// - process_*: Process statistics
	//
	// This function can be extended to collect custom system metrics if needed.
}

// VLMCollector is a custom Prometheus collector for VLM-specific metrics
// that need to be calculated on-demand rather than continuously tracked
type VLMCollector struct {
	// Define descriptors for on-demand metrics
	deviceStatusDesc *prometheus.Desc
}

// NewVLMCollector creates a new VLM collector
func NewVLMCollector() *VLMCollector {
	return &VLMCollector{
		deviceStatusDesc: prometheus.NewDesc(
			"vlm_device_status",
			"Status of VLM devices (1=online, 0=offline)",
			[]string{"device_id", "device_name"},
			nil,
		),
	}
}

// Describe sends the descriptors of the metrics to the provided channel
func (vc *VLMCollector) Describe(ch chan<- *prometheus.Desc) {
	ch <- vc.deviceStatusDesc
}

// Collect is called by Prometheus to collect metrics
func (vc *VLMCollector) Collect(ch chan<- prometheus.Metric) {
	// This would typically query the database or application state
	// For now, this is a placeholder showing the pattern

	// Example: Report device status
	// In a real implementation, this would query the device service
	// devices := deviceService.GetAllDevices()
	// for _, device := range devices {
	//     status := 0.0
	//     if device.IsOnline {
	//         status = 1.0
	//     }
	//     ch <- prometheus.MustNewConstMetric(
	//         vc.deviceStatusDesc,
	//         prometheus.GaugeValue,
	//         status,
	//         device.ID,
	//         device.Name,
	//     )
	// }
}

// RegisterVLMCollector registers the custom VLM collector with Prometheus
func RegisterVLMCollector() error {
	collector := NewVLMCollector()
	return prometheus.Register(collector)
}

// Note: The VLMCollector above is a template for custom collectors.
// For most use cases, the promauto metrics in prometheus.go are sufficient.
// Custom collectors are useful when:
// 1. You need to calculate metrics on-demand (pull model)
// 2. Metrics depend on external state that changes frequently
// 3. You want to avoid storing all metric state in memory
