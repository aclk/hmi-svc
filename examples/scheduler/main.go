package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"go-backend/internal/application/services"
	"go-backend/internal/domain/scheduler/tasks"
	"go-backend/internal/infrastructure/websocket"
	"go-backend/pkg/logger"
)

// MockPLCService 模拟PLC服务
type MockPLCService struct{}

func (m *MockPLCService) WriteSinglePLC(ctx context.Context, info *tasks.HeartBeatInfo) error {
	log.Printf("Mock PLC Write: %s = %s", info.TagName, info.PlcValue)
	return nil
}

func (m *MockPLCService) GetHeartBeatInfo(ctx context.Context) (*tasks.HeartBeatInfo, error) {
	return &tasks.HeartBeatInfo{
		TagName:  "HMI_HEART_BEAT",
		PlcValue: "0",
	}, nil
}

func (m *MockPLCService) GetMultiplePLCValues(ctx context.Context, tags []string) ([]tasks.PLCValue, error) {
	var values []tasks.PLCValue
	for _, tag := range tags {
		values = append(values, tasks.PLCValue{
			TagName:  tag,
			PlcValue: "1",
		})
	}
	return values, nil
}

func (m *MockPLCService) Health(ctx context.Context) error {
	return nil
}

// MockWebSocketManager 模拟WebSocket管理器
type MockWebSocketManager struct{}

func (m *MockWebSocketManager) BroadcastToTopic(topic string, message interface{}) error {
	log.Printf("WebSocket Broadcast to %s: %+v", topic, message)
	return nil
}

// MockCacheManager 模拟缓存管理器
type MockCacheManager struct{}

func (m *MockCacheManager) ClearExpired(ctx context.Context) (int, int64, error) {
	log.Printf("Mock cache cleanup")
	return 5, 1024, nil
}

func (m *MockCacheManager) Stats() (map[string]interface{}, error) {
	return map[string]interface{}{
		"items": 100,
		"size":  10240,
	}, nil
}

func (m *MockCacheManager) Health(ctx context.Context) error {
	return nil
}

// MockLogManager 模拟日志管理器
type MockLogManager struct{}

func (m *MockLogManager) CleanupOldLogs(ctx context.Context, retention time.Duration) (int, int64, error) {
	log.Printf("Mock log cleanup with retention: %v", retention)
	return 3, 2048, nil
}

func (m *MockLogManager) RotateLogs(ctx context.Context) error {
	log.Printf("Mock log rotation")
	return nil
}

func (m *MockLogManager) GetLogStats() (map[string]interface{}, error) {
	return map[string]interface{}{
		"files": 10,
		"size":  5120,
	}, nil
}

func (m *MockLogManager) Health(ctx context.Context) error {
	return nil
}

func main() {
	// 解析命令行参数
	configPath := flag.String("config", "config/scheduler.yaml", "配置文件路径")
	autoStart := flag.Bool("auto-start", true, "自动启动调度器")
	enableMonitoring := flag.Bool("monitoring", true, "启用监控")
	flag.Parse()

	// 创建日志记录器
	logger := logger.NewLogger(logger.LoggerConfig{
		Level:  "info",
		Format: "text",
		Output: "stdout",
	})

	logger.Info("Starting VLM HMI Scheduler Service")

	// 创建依赖项
	dependencies := services.TaskDependencies{
		PLCService:     &MockPLCService{},
		WebSocketManager: &MockWebSocketManager{},
		CacheManager:   &MockCacheManager{},
		LogManager:     &MockLogManager{},
	}

	// 创建调度器服务配置
	config := services.SchedulerConfig{
		ConfigPath:        *configPath,
		AutoStart:         *autoStart,
		EnableMonitoring:  *enableMonitoring,
		EnableConfigWatch: true,
		ShutdownTimeout:   30 * time.Second,
		TaskDependencies:  dependencies,
	}

	// 创建调度器服务
	schedulerService := services.NewSchedulerService(config, logger)

	// 初始化服务
	if err := schedulerService.Initialize(context.Background()); err != nil {
		log.Fatalf("Failed to initialize scheduler service: %v", err)
	}

	// 启动服务
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	if err := schedulerService.Start(ctx); err != nil {
		log.Fatalf("Failed to start scheduler service: %v", err)
	}

	// 等待中断信号
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)

	// 启动状态报告
	go func() {
		ticker := time.NewTicker(30 * time.Second)
		defer ticker.Stop()

		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				status := schedulerService.GetStatus()
				logger.WithFields(map[string]interface{}{
					"status":             status.Status,
					"total_tasks":        len(status.TaskStatuses),
					"monitoring_enabled": status.MonitoringEnabled,
				}).Info("Scheduler service status")
			}
		}
	}()

	logger.Info("VLM HMI Scheduler Service is running. Press Ctrl+C to stop.")

	// 等待信号
	<-sigChan

	logger.Info("Shutting down VLM HMI Scheduler Service...")

	// 停止服务
	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer shutdownCancel()

	if err := schedulerService.Stop(shutdownCtx); err != nil {
		log.Printf("Error during shutdown: %v", err)
	}

	logger.Info("VLM HMI Scheduler Service stopped successfully")
}