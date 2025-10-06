package metrics

import (
	"time"
)

// BusinessMetricsCollector provides methods to record business-level metrics
type BusinessMetricsCollector struct{}

// NewBusinessMetricsCollector creates a new business metrics collector
func NewBusinessMetricsCollector() *BusinessMetricsCollector {
	return &BusinessMetricsCollector{}
}

// Device Metrics

// SetDevicesTotal sets the total number of devices
func (c *BusinessMetricsCollector) SetDevicesTotal(count float64) {
	vlmDevicesTotal.Set(count)
}

// SetDevicesOnline sets the number of online devices
func (c *BusinessMetricsCollector) SetDevicesOnline(count float64) {
	vlmDevicesOnline.Set(count)
}

// UpdateDeviceMetrics updates both total and online device counts
func (c *BusinessMetricsCollector) UpdateDeviceMetrics(total, online float64) {
	vlmDevicesTotal.Set(total)
	vlmDevicesOnline.Set(online)
}

// Tray Metrics

// SetTraysTotal sets the total number of trays for a specific device
func (c *BusinessMetricsCollector) SetTraysTotal(deviceID string, count float64) {
	vlmTraysTotal.WithLabelValues(deviceID).Set(count)
}

// Instruction Metrics

// RecordInstruction records an instruction by status
func (c *BusinessMetricsCollector) RecordInstruction(status string) {
	vlmInstructionsTotal.WithLabelValues(status).Inc()
}

// RecordInstructionDuration records the execution duration of an instruction
func (c *BusinessMetricsCollector) RecordInstructionDuration(duration time.Duration) {
	vlmInstructionDuration.Observe(duration.Seconds())
}

// RecordInstructionExecution is a helper that records both status and duration
func (c *BusinessMetricsCollector) RecordInstructionExecution(status string, duration time.Duration) {
	c.RecordInstruction(status)
	c.RecordInstructionDuration(duration)
}

// InstructionTimer provides a convenient way to measure instruction execution time
type InstructionTimer struct {
	start     time.Time
	status    string
	collector *BusinessMetricsCollector
}

// NewInstructionTimer creates a new timer for instruction execution
func (c *BusinessMetricsCollector) NewInstructionTimer() *InstructionTimer {
	return &InstructionTimer{
		start:     time.Now(),
		collector: c,
	}
}

// Done completes the timer and records the metrics
func (t *InstructionTimer) Done(status string) {
	duration := time.Since(t.start)
	t.collector.RecordInstructionExecution(status, duration)
}

// PLC Metrics

// RecordPLCOperation records a PLC operation by type
func (c *BusinessMetricsCollector) RecordPLCOperation(operationType string) {
	vlmPLCOperationsTotal.WithLabelValues(operationType).Inc()
}

// RecordPLCError records a PLC error
func (c *BusinessMetricsCollector) RecordPLCError() {
	vlmPLCErrorsTotal.Inc()
}

// Cache Metrics

// RecordCacheHit records a cache hit
func (c *BusinessMetricsCollector) RecordCacheHit(cacheName string) {
	vlmCacheHitsTotal.WithLabelValues(cacheName).Inc()
}

// RecordCacheMiss records a cache miss
func (c *BusinessMetricsCollector) RecordCacheMiss(cacheName string) {
	vlmCacheMissesTotal.WithLabelValues(cacheName).Inc()
}

// SetCacheSize sets the current size of a cache
func (c *BusinessMetricsCollector) SetCacheSize(cacheName string, size float64) {
	vlmCacheSize.WithLabelValues(cacheName).Set(size)
}

// RecordCacheLookup records a cache lookup (either hit or miss)
func (c *BusinessMetricsCollector) RecordCacheLookup(cacheName string, hit bool) {
	if hit {
		c.RecordCacheHit(cacheName)
	} else {
		c.RecordCacheMiss(cacheName)
	}
}

// GetCacheHitRate calculates the cache hit rate (for logging/monitoring)
// Note: This is a helper function and doesn't set any Prometheus metrics
// The actual hit rate should be calculated in Prometheus/Grafana using:
// rate(vlm_cache_hits_total[5m]) / (rate(vlm_cache_hits_total[5m]) + rate(vlm_cache_misses_total[5m]))
func (c *BusinessMetricsCollector) GetCacheHitRate(cacheName string) float64 {
	// This would require storing counters, which is not the purpose of this collector
	// Return -1 to indicate this should be calculated in Prometheus
	return -1
}

// Global business metrics collector instance
var globalBusinessCollector = NewBusinessMetricsCollector()

// GetBusinessCollector returns the global business metrics collector
func GetBusinessCollector() *BusinessMetricsCollector {
	return globalBusinessCollector
}

// Helper functions for convenience (using the global collector)

// RecordInstruction is a convenience function using the global collector
func RecordInstruction(status string) {
	globalBusinessCollector.RecordInstruction(status)
}

// RecordInstructionDuration is a convenience function using the global collector
func RecordInstructionDuration(duration time.Duration) {
	globalBusinessCollector.RecordInstructionDuration(duration)
}

// RecordPLCOperation is a convenience function using the global collector
func RecordPLCOperation(operationType string) {
	globalBusinessCollector.RecordPLCOperation(operationType)
}

// RecordPLCError is a convenience function using the global collector
func RecordPLCError() {
	globalBusinessCollector.RecordPLCError()
}

// RecordCacheHit is a convenience function using the global collector
func RecordCacheHit(cacheName string) {
	globalBusinessCollector.RecordCacheHit(cacheName)
}

// RecordCacheMiss is a convenience function using the global collector
func RecordCacheMiss(cacheName string) {
	globalBusinessCollector.RecordCacheMiss(cacheName)
}

// RecordCacheLookup is a convenience function using the global collector
func RecordCacheLookup(cacheName string, hit bool) {
	globalBusinessCollector.RecordCacheLookup(cacheName, hit)
}

// SetCacheSize is a convenience function using the global collector
func SetCacheSize(cacheName string, size float64) {
	globalBusinessCollector.SetCacheSize(cacheName, size)
}
