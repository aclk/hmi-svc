//go:build integration
// +build integration

package plc_test

import (
	"context"
	"fmt"
	"sync"
	"testing"
	"time"

	"github.com/goburrow/modbus"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/stretchr/testify/suite"

	"go-backend/internal/domain/plc/entity"
	"go-backend/internal/domain/plc/service"
	"go-backend/internal/infrastructure/plc"
	"go-backend/internal/testing/framework"
	"go-backend/internal/testing/mocks"
)

// PLCCommunicationTestSuite PLC通信测试套件
type PLCCommunicationTestSuite struct {
	framework.TestSuite

	// PLC相关组件
	plcService     service.PLCService
	plcClient      *modbus.TCPClient
	plcSimulator   *PLCSimulator
	modbusHandler  *plc.ModbusHandler

	// 测试配置
	plcConfig      *plc.PLCConfig
	testDevices    []*TestPLCDevice

	// 并发控制
	wg             sync.WaitGroup
	mu             sync.RWMutex
	testResults    map[string]*TestResult
}

// TestPLCDevice 测试PLC设备
type TestPLCDevice struct {
	ID           string
	Name         string
	IPAddress    string
	Port         int
	UnitID       byte
	DeviceType   string
	Tags         []PLCTag
	IsConnected  bool
	LastError    error
}

// PLCTag PLC标签
type PLCTag struct {
	Name        string
	Address     uint16
	Type        string
	Length      uint16
	Value       interface{}
	Quality     string
	Timestamp   time.Time
}

// TestResult 测试结果
type TestResult struct {
	TestName    string
	Success     bool
	Duration    time.Duration
	Error       error
	Metrics     map[string]interface{}
}

// PLCSimulator PLC模拟器
type PLCSimulator struct {
	server       *modbus.TCPServer
	registerData []uint16
	inputData    []uint16
	mu           sync.RWMutex
	running      bool
}

// SetupSuite 设置测试套件
func (suite *PLCCommunicationTestSuite) SetupSuite() {
	suite.Framework = framework.NewTestFramework(suite.T(), &framework.TestOptions{
		UseInMemoryDB:    true,
		AutoMigrate:      true,
		LoadFixtures:     true,
		FixtureSets:      []string{"plc_devices", "plc_tags"},
		EnableWebSocket:  true,
		EnablePLCMock:    false, // 使用真实PLC模拟器
	})

	suite.testResults = make(map[string]*TestResult)

	// 初始化PLC组件
	suite.initializePLCComponents()

	// 启动PLC模拟器
	suite.startPLCSimulator()

	// 创建测试设备
	suite.createTestDevices()
}

// TearDownSuite 清理测试套件
func (suite *PLCCommunicationTestSuite) TearDownSuite() {
	// 停止PLC模拟器
	if suite.plcSimulator != nil {
		suite.plcSimulator.Stop()
	}

	// 关闭PLC连接
	if suite.plcClient != nil {
		suite.plcClient.Close()
	}

	// 清理框架
	if suite.Framework != nil {
		suite.Framework.Cleanup(suite.T())
	}
}

// initializePLCComponents 初始化PLC组件
func (suite *PLCCommunicationTestSuite) initializePLCComponents() {
	// 创建PLC配置
	suite.plcConfig = &plc.PLCConfig{
		Timeout:         30 * time.Second,
		RetryAttempts:   3,
		RetryDelay:      time.Second,
		PollInterval:    time.Second,
		ConnectionPool:  10,
		BufferSize:      1000,
	}

	// 创建Modbus处理器
	suite.modbusHandler = plc.NewModbusHandler(suite.plcConfig, suite.Framework.Logger)

	// 创建PLC服务
	suite.plcService = service.NewPLCService(
		suite.modbusHandler,
		suite.Framework.DB,
		suite.Framework.EventPublisher,
		suite.Framework.Logger,
	)
}

// startPLCSimulator 启动PLC模拟器
func (suite *PLCCommunicationTestSuite) startPLCSimulator() {
	suite.plcSimulator = NewPLCSimulator("localhost", 1502) // 使用不同的端口避免冲突

	err := suite.plcSimulator.Start()
	require.NoError(suite.T(), err, "Failed to start PLC simulator")

	// 等待模拟器启动
	time.Sleep(100 * time.Millisecond)
}

// createTestDevices 创建测试设备
func (suite *PLCCommunicationTestSuite) createTestDevices() {
	suite.testDevices = []*TestPLCDevice{
		{
			ID:         "VLM-PLC-001",
			Name:       "VLM Machine 1 PLC",
			IPAddress:  "localhost",
			Port:       1502,
			UnitID:     1,
			DeviceType: "VerticalLiftModule",
			Tags: []PLCTag{
				{Name: "Status", Address: 0, Type: "uint16", Length: 1},
				{Name: "Position", Address: 1, Type: "uint16", Length: 1},
				{Name: "Speed", Address: 2, Type: "uint16", Length: 1},
				{Name: "Temperature", Address: 10, Type: "int16", Length: 1},
				{Name: "ErrorCode", Address: 20, Type: "uint16", Length: 1},
			},
		},
		{
			ID:         "CONV-PLC-001",
			Name:       "Conveyor System PLC",
			IPAddress:  "localhost",
			Port:       1502,
			UnitID:     2,
			DeviceType: "ConveyorSystem",
			Tags: []PLCTag{
				{Name: "MotorStatus", Address: 0, Type: "uint16", Length: 1},
				{Name: "ConveyorSpeed", Address: 1, Type: "uint16", Length: 1},
				{Name: "SensorState", Address: 2, Type: "uint16", Length: 4},
			},
		},
	}
}

// TestPLCConnection 测试PLC连接
func (suite *PLCCommunicationTestSuite) TestPLCConnection() {
	for _, device := range suite.testDevices {
		suite.Run(fmt.Sprintf("Device_%s", device.ID), func() {
			suite.runTest("PLC_Connection", func() error {
				// 尝试连接设备
				client, err := suite.connectToPLC(device)
				if err != nil {
					return fmt.Errorf("failed to connect to PLC: %w", err)
				}
				defer client.Close()

				// 验证连接
				if !suite.verifyConnection(client, device) {
					return fmt.Errorf("connection verification failed")
				}

				// 测试读写操作
				if err := suite.testReadWriteOperations(client, device); err != nil {
					return fmt.Errorf("read/write operations failed: %w", err)
				}

				return nil
			})
		})
	}
}

// TestPLCTagReading 测试PLC标签读取
func (suite *PLCCommunicationTestSuite) TestPLCTagReading() {
	for _, device := range suite.testDevices {
		suite.Run(fmt.Sprintf("Device_%s", device.ID), func() {
			suite.runTest("PLC_TagReading", func() error {
				client, err := suite.connectToPLC(device)
				if err != nil {
					return fmt.Errorf("failed to connect to PLC: %w", err)
				}
				defer client.Close()

				// 读取所有标签
				for _, tag := range device.Tags {
					value, err := suite.readTag(client, device, &tag)
					if err != nil {
						return fmt.Errorf("failed to read tag %s: %w", tag.Name, err)
					}

					// 验证读取的值
					if err := suite.validateTagValue(&tag, value); err != nil {
						return fmt.Errorf("invalid value for tag %s: %w", tag.Name, err)
					}

					// 更新标签值
					tag.Value = value
					tag.Timestamp = time.Now()
					tag.Quality = "Good"
				}

				return nil
			})
		})
	}
}

// TestPLCTagWriting 测试PLC标签写入
func (suite *PLCCommunicationTestSuite) TestPLCTagWriting() {
	// 只测试允许写入的设备
	writableDevice := suite.testDevices[0] // VLM设备

	suite.runTest("PLC_TagWriting", func() error {
		client, err := suite.connectToPLC(writableDevice)
		if err != nil {
			return fmt.Errorf("failed to connect to PLC: %w", err)
		}
		defer client.Close()

		// 测试写入操作
		testValues := []struct {
			tag   PLCTag
			value interface{}
		}{
			{tag: PLCTag{Name: "Position", Address: 1, Type: "uint16", Length: 1}, value: uint16(100)},
			{tag: PLCTag{Name: "Speed", Address: 2, Type: "uint16", Length: 1}, value: uint16(1500)},
		}

		for _, test := range testValues {
			// 写入新值
			if err := suite.writeTag(client, writableDevice, &test.tag, test.value); err != nil {
				return fmt.Errorf("failed to write tag %s: %w", test.tag.Name, err)
			}

			// 读取验证
			readValue, err := suite.readTag(client, writableDevice, &test.tag)
			if err != nil {
				return fmt.Errorf("failed to read back tag %s: %w", test.tag.Name, err)
			}

			// 验证写入的值
			if !suite.compareValues(test.value, readValue) {
				return fmt.Errorf("written value %v doesn't match read value %v", test.value, readValue)
			}
		}

		return nil
	})
}

// TestPLCConcurrentAccess 测试PLC并发访问
func (suite *PLCCommunicationTestSuite) TestPLCConcurrentAccess() {
	device := suite.testDevices[0]
	concurrency := 10
	operations := 100

	suite.runTest("PLC_ConcurrentAccess", func() error {
		client, err := suite.connectToPLC(device)
		if err != nil {
			return fmt.Errorf("failed to connect to PLC: %w", err)
		}
		defer client.Close()

		var wg sync.WaitGroup
		errors := make(chan error, concurrency)
		successCount := make(chan int, concurrency)

		// 启动多个goroutine进行并发访问
		for i := 0; i < concurrency; i++ {
			wg.Add(1)
			go func(workerID int) {
				defer wg.Done()

				success := 0
				for j := 0; j < operations; j++ {
					tag := &device.Tags[j%len(device.Tags)]
					_, err := suite.readTag(client, device, tag)
					if err == nil {
						success++
					}
				}

				successCount <- success
				errors <- nil
			}(i)
		}

		// 等待所有goroutine完成
		wg.Wait()
		close(errors)
		close(successCount)

		// 收集结果
		totalSuccess := 0
		for err := range errors {
			if err != nil {
				return fmt.Errorf("concurrent access error: %w", err)
			}
		}

		for success := range successCount {
			totalSuccess += success
		}

		expectedSuccess := concurrency * operations
		successRate := float64(totalSuccess) / float64(expectedSuccess)

		// 验证成功率（应该大于95%）
		if successRate < 0.95 {
			return fmt.Errorf("low success rate: %.2f%% (%d/%d)",
				successRate*100, totalSuccess, expectedSuccess)
		}

		return nil
	})
}

// TestPLCErrorHandling 测试PLC错误处理
func (suite *PLCCommunicationTestSuite) TestPLCErrorHandling() {
	suite.runTest("PLC_ErrorHandling", func() error {
		// 测试连接到无效地址
		invalidDevice := &TestPLCDevice{
			ID:        "INVALID-PLC",
			IPAddress: "192.168.999.999", // 无效地址
			Port:      1502,
			UnitID:    1,
		}

		_, err := suite.connectToPLC(invalidDevice)
		if err == nil {
			return fmt.Errorf("expected connection error to invalid address")
		}

		// 测试无效单元ID
		invalidUnitDevice := suite.testDevices[0]
		invalidUnitDevice.UnitID = 255 // 无效单元ID

		client, err := suite.connectToPLC(invalidUnitDevice)
		if err == nil {
			client.Close()
			return fmt.Errorf("expected connection error with invalid unit ID")
		}

		// 测试读取无效地址
		validClient, err := suite.connectToPLC(suite.testDevices[0])
		if err != nil {
			return fmt.Errorf("failed to connect to valid PLC: %w", err)
		}
		defer validClient.Close()

		invalidTag := &PLCTag{
			Name:    "InvalidTag",
			Address: 9999, // 无效地址
			Type:    "uint16",
			Length:  1,
		}

		_, err = suite.readTag(validClient, suite.testDevices[0], invalidTag)
		if err == nil {
			return fmt.Errorf("expected read error with invalid address")
		}

		return nil
	})
}

// TestPLCPerformance 测试PLC性能
func (suite *PLCCommunicationTestSuite) TestPLCPerformance() {
	device := suite.testDevices[0]
	operationCount := 1000

	suite.runTest("PLC_Performance", func() error {
		client, err := suite.connectToPLC(device)
		if err != nil {
			return fmt.Errorf("failed to connect to PLC: %w", err)
		}
		defer client.Close()

		// 测试读取性能
		start := time.Now()
		for i := 0; i < operationCount; i++ {
			tag := &device.Tags[i%len(device.Tags)]
			_, err := suite.readTag(client, device, tag)
			if err != nil {
				return fmt.Errorf("read operation %d failed: %w", i, err)
			}
		}
		duration := time.Since(start)

		// 计算性能指标
		opsPerSecond := float64(operationCount) / duration.Seconds()
		avgLatency := duration / time.Duration(operationCount)

		// 记录性能指标
		suite.recordMetric("ops_per_second", opsPerSecond)
		suite.recordMetric("avg_latency_ms", avgLatency.Milliseconds())

		// 验证性能要求（每秒至少100次操作）
		if opsPerSecond < 100 {
			return fmt.Errorf("performance below requirement: %.2f ops/sec", opsPerSecond)
		}

		// 验证延迟要求（平均延迟小于50ms）
		if avgLatency > 50*time.Millisecond {
			return fmt.Errorf("latency above requirement: %v", avgLatency)
		}

		return nil
	})
}

// TestPLCDataIntegrity 测试PLC数据完整性
func (suite *PLCCommunicationTestSuite) TestPLCDataIntegrity() {
	device := suite.testDevices[0]
	testCycles := 100

	suite.runTest("PLC_DataIntegrity", func() error {
		client, err := suite.connectToPLC(device)
		if err != nil {
			return fmt.Errorf("failed to connect to PLC: %w", err)
		}
		defer client.Close()

		// 数据完整性测试
		for i := 0; i < testCycles; i++ {
			// 写入测试数据
			testValue := uint16(i % 65536)
			tag := &device.Tags[1] // Position tag

			err := suite.writeTag(client, device, tag, testValue)
			if err != nil {
				return fmt.Errorf("write failed at cycle %d: %w", i, err)
			}

			// 读取验证
			readValue, err := suite.readTag(client, device, tag)
			if err != nil {
				return fmt.Errorf("read failed at cycle %d: %w", i, err)
			}

			// 验证数据一致性
			if !suite.compareValues(testValue, readValue) {
				return fmt.Errorf("data integrity violation at cycle %d: expected %v, got %v",
					i, testValue, readValue)
			}

			// 添加延迟模拟真实场景
			time.Sleep(time.Millisecond * 10)
		}

		return nil
	})
}

// TestPLCReconnection 测试PLC重连机制
func (suite *PLCCommunicationTestSuite) TestPLCReconnection() {
	device := suite.testDevices[0]

	suite.runTest("PLC_Reconnection", func() error {
		// 建立初始连接
		client, err := suite.connectToPLC(device)
		if err != nil {
			return fmt.Errorf("failed to establish initial connection: %w", err)
		}

		// 验证连接工作
		if !suite.verifyConnection(client, device) {
			return fmt.Errorf("initial connection verification failed")
		}

		// 模拟连接中断（关闭模拟器）
		suite.plcSimulator.Stop()
		time.Sleep(time.Second)

		// 尝试操作应该失败
		_, err = suite.readTag(client, device, &device.Tags[0])
		if err == nil {
			return fmt.Errorf("expected operation to fail after connection loss")
		}

		// 重启模拟器
		err = suite.plcSimulator.Start()
		if err != nil {
			return fmt.Errorf("failed to restart simulator: %w", err)
		}

		// 等待模拟器启动
		time.Sleep(time.Second * 2)

		// 重连
		client.Close()
		client, err = suite.connectToPLC(device)
		if err != nil {
			return fmt.Errorf("failed to reconnect: %w", err)
		}
		defer client.Close()

		// 验证重连后的操作
		_, err = suite.readTag(client, device, &device.Tags[0])
		if err != nil {
			return fmt.Errorf("failed to read after reconnection: %w", err)
		}

		return nil
	})
}

// 辅助方法

// connectToPLC 连接到PLC设备
func (suite *PLCCommunicationTestSuite) connectToPLC(device *TestPLCDevice) (*modbus.TCPClient, error) {
	handler := modbus.NewTCPClientHandler(fmt.Sprintf("%s:%d", device.IPAddress, device.Port))
	handler.Timeout = suite.plcConfig.Timeout
	handler.SlaveId = device.UnitID

	client := modbus.NewClient(handler)
	err := client.Connect()
	if err != nil {
		return nil, err
	}

	return client, nil
}

// verifyConnection 验证PLC连接
func (suite *PLCCommunicationTestSuite) verifyConnection(client *modbus.TCPClient, device *TestPLCDevice) bool {
	// 读取一个简单的寄存器来验证连接
	_, err := client.ReadHoldingRegisters(0, 1)
	return err == nil
}

// testReadWriteOperations 测试读写操作
func (suite *PLCCommunicationTestSuite) testReadWriteOperations(client *modbus.TCPClient, device *TestPLCDevice) error {
	// 测试读取保持寄存器
	_, err := client.ReadHoldingRegisters(0, 10)
	if err != nil {
		return fmt.Errorf("read holding registers failed: %w", err)
	}

	// 测试读取输入寄存器
	_, err = client.ReadInputRegisters(0, 10)
	if err != nil {
		return fmt.Errorf("read input registers failed: %w", err)
	}

	// 测试读取线圈
	_, err = client.ReadCoils(0, 16)
	if err != nil {
		return fmt.Errorf("read coils failed: %w", err)
	}

	// 测试读取离散输入
	_, err = client.ReadDiscreteInputs(0, 16)
	if err != nil {
		return fmt.Errorf("read discrete inputs failed: %w", err)
	}

	return nil
}

// readTag 读取PLC标签
func (suite *PLCCommunicationTestSuite) readTag(client *modbus.TCPClient, device *TestPLCDevice, tag *PLCTag) (interface{}, error) {
	switch tag.Type {
	case "uint16":
		results, err := client.ReadHoldingRegisters(tag.Address, tag.Length)
		if err != nil {
			return nil, err
		}
		return results[0], nil
	case "int16":
		results, err := client.ReadHoldingRegisters(tag.Address, tag.Length)
		if err != nil {
			return nil, err
		}
		return int16(results[0]), nil
	default:
		return nil, fmt.Errorf("unsupported tag type: %s", tag.Type)
	}
}

// writeTag 写入PLC标签
func (suite *PLCCommunicationTestSuite) writeTag(client *modbus.TCPClient, device *TestPLCDevice, tag *PLCTag, value interface{}) error {
	switch tag.Type {
	case "uint16":
		uintVal, ok := value.(uint16)
		if !ok {
			return fmt.Errorf("invalid value type for uint16 tag")
		}
		_, err := client.WriteSingleRegister(tag.Address, uintVal)
		return err
	default:
		return fmt.Errorf("writing not supported for tag type: %s", tag.Type)
	}
}

// validateTagValue 验证标签值
func (suite *PLCCommunicationTestSuite) validateTagValue(tag *PLCTag, value interface{}) error {
	switch tag.Type {
	case "uint16":
		if _, ok := value.(uint16); !ok {
			return fmt.Errorf("expected uint16, got %T", value)
		}
	case "int16":
		if _, ok := value.(int16); !ok {
			return fmt.Errorf("expected int16, got %T", value)
		}
	default:
		return fmt.Errorf("unknown tag type: %s", tag.Type)
	}
	return nil
}

// compareValues 比较两个值
func (suite *PLCCommunicationTestSuite) compareValues(expected, actual interface{}) bool {
	switch expected := expected.(type) {
	case uint16:
		actualVal, ok := actual.(uint16)
		return ok && expected == actualVal
	case int16:
		actualVal, ok := actual.(int16)
		return ok && expected == actualVal
	default:
		return false
	}
}

// runTest 运行测试并记录结果
func (suite *PLCCommunicationTestSuite) runTest(testName string, testFunc func() error) {
	start := time.Now()
	err := testFunc()
	duration := time.Since(start)

	result := &TestResult{
		TestName: testName,
		Success:  err == nil,
		Duration: duration,
		Error:    err,
		Metrics:  make(map[string]interface{}),
	}

	suite.mu.Lock()
	suite.testResults[testName] = result
	suite.mu.Unlock()

	if err != nil {
		suite.T().Logf("Test %s failed: %v", testName, err)
		suite.Fail(err.Error())
	}

	suite.T().Logf("Test %s passed in %v", testName, duration)
}

// recordMetric 记录测试指标
func (suite *PLCCommunicationTestSuite) recordMetric(name string, value interface{}) {
	suite.mu.Lock()
	defer suite.mu.Unlock()

	// 将指标记录到最后一个测试结果中
	for _, result := range suite.testResults {
		result.Metrics[name] = value
		break
	}
}

// NewPLCSimulator 创建新的PLC模拟器
func NewPLCSimulator(address string, port int) *PLCSimulator {
	simulator := &PLCSimulator{
		registerData: make([]uint16, 65536),
		inputData:    make([]uint16, 65536),
	}

	// 初始化一些默认值
	for i := range simulator.registerData {
		simulator.registerData[i] = uint16(i % 1000)
	}

	for i := range simulator.inputData {
		simulator.inputData[i] = uint16(i % 500)
	}

	return simulator
}

// Start 启动PLC模拟器
func (s *PLCSimulator) Start() error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if s.running {
		return fmt.Errorf("simulator already running")
	}

	// 创建Modbus TCP服务器
	handler := modbus.NewTCPServerHandler()
	handler.RegisterFunctionHandler(modbus.FuncReadHoldingRegisters, s.handleReadHoldingRegisters)
	handler.RegisterFunctionHandler(modbus.FuncReadInputRegisters, s.handleReadInputRegisters)
	handler.RegisterFunctionHandler(modbus.FuncWriteSingleRegister, s.handleWriteSingleRegister)

	s.server = modbus.NewTCPServer(handler)
	s.running = true

	// 启动服务器（在实际实现中需要处理goroutine）
	// go s.server.ListenAndServe("tcp", fmt.Sprintf(":%d", port))

	return nil
}

// Stop 停止PLC模拟器
func (s *PLCSimulator) Stop() error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if !s.running {
		return nil
	}

	s.running = false
	if s.server != nil {
		s.server.Close()
	}

	return nil
}

// Modbus处理函数
func (s *PLCSimulator) handleReadHoldingRegisters(data []byte) ([]byte, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	// 解析请求并返回相应数据
	// 这里需要实现Modbus协议解析
	// 简化实现，返回模拟数据
	return s.registerData[:10], nil
}

func (s *PLCSimulator) handleReadInputRegisters(data []byte) ([]byte, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	return s.inputData[:10], nil
}

func (s *PLCSimulator) handleWriteSingleRegister(data []byte) ([]byte, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	// 解析写入请求并更新寄存器
	// 简化实现
	return []byte{0x00, 0x00}, nil
}

// TestPLCCommunicationTestSuite 运行测试套件
func TestPLCCommunicationTestSuite(t *testing.T) {
	suite.Run(t, new(PLCCommunicationTestSuite))
}