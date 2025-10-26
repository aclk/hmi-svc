# VLM HMI Go Backend 测试架构完整指南

## 概述

本文档为VLM HMI Go Backend项目提供完整的测试架构设计方案，涵盖从单元测试到端到端测试的全套测试策略，特别针对工业自动化系统的特殊需求进行了优化。

## 测试架构概览

### 测试金字塔结构

```
    /\
   /  \
  / E2E \     <- 端到端测试 (5%)
 /______\
/        \
/Integration\ <- 集成测试 (15%)
/__________\
/            \
/    Unit     \  <- 单元测试 (80%)
/______________\
```

### 测试分层策略

1. **单元测试 (80%)**
   - 快速执行，隔离测试
   - 覆盖率目标：85%+
   - 执行时间：< 1秒每个文件

2. **集成测试 (15%)**
   - 组件间交互测试
   - 数据库、缓存、外部API集成
   - 执行时间：< 10秒每个套件

3. **端到端测试 (5%)**
   - 完整业务流程验证
   - 用户场景测试
   - 执行时间：< 1分钟每个场景

## 核心设计原则

### 1. 工业自动化系统特殊考虑

#### 实时性要求
- **响应时间测试**：所有API响应时间 < 100ms
- **并发处理测试**：支持1000+并发PLC连接
- **数据一致性测试**：确保PLC数据实时同步

#### 可靠性要求
- **故障恢复测试**：系统断电重启后自动恢复
- **数据完整性测试**：PLC通信中断期间数据保护
- **备份恢复测试**：定期备份和紧急恢复流程

#### 安全性要求
- **权限控制测试**：不同角色的访问权限验证
- **数据加密测试**：敏感数据传输和存储加密
- **审计日志测试**：操作记录完整性和可追溯性

### 2. DDD架构测试策略

#### Domain层测试
```go
// 实体测试
func TestMachineEntity(t *testing.T) {
    machine, err := NewMachine(CreateMachineInput{
        Name: "VLM-001",
        Type: "VerticalLiftModule",
        Code: "VLM001",
    })

    assert.NoError(t, err)
    assert.NotEmpty(t, machine.ID)
    assert.Equal(t, "offline", machine.Status)
}
```

#### Application层测试
```go
// 应用服务测试
func TestMachineApplicationService(t *testing.T) {
    // 使用Mock依赖
    mockRepo := &MockMachineRepository{}
    mockEvent := &MockEventPublisher{}

    service := NewMachineApplicationService(mockRepo, mockEvent)

    // 测试业务逻辑
    result, err := service.CreateMachine(ctx, command)
    assert.NoError(t, err)
    assert.NotNil(t, result)
}
```

#### Infrastructure层测试
```go
// 仓储实现测试
func TestMachineRepository(t *testing.T) {
    // 使用真实数据库连接
    db := setupTestDB(t)
    repo := NewMachineRepository(db)

    // 测试CRUD操作
    machine := createTestMachine()
    err := repo.Create(ctx, machine)
    assert.NoError(t, err)

    found, err := repo.FindByID(ctx, machine.ID)
    assert.NoError(t, err)
    assert.Equal(t, machine.ID, found.ID)
}
```

## 核心测试工具和框架

### 1. 测试框架

#### 基础测试框架
```go
// 测试框架使用示例
func TestComplexScenario(t *testing.T) {
    framework := NewTestFramework(t, &TestOptions{
        UseInMemoryDB:   true,
        EnableWebSocket: true,
        EnablePLCMock:   true,
        LoadFixtures:    true,
        FixtureSets:     []string{"machines", "inventory"},
    })
    defer framework.Cleanup(t)

    // 使用框架提供的客户端和服务
    client := framework.HTTPClient
    browser := framework.CreateBrowser(t)

    // 执行测试逻辑
    response := client.Post("/api/machines", machineData)
    response.AssertStatus(t, http.StatusCreated)
}
```

#### Mock系统
```go
// Mock系统使用示例
func TestWithMockSystem(t *testing.T) {
    mockSystem := NewDefaultMockSystem()

    // 注册测试场景
    mockSystem.RegisterScenario(SuccessScenario())
    mockSystem.LoadScenario("success")

    // 执行测试
    service := NewMachineService(mockSystem.PLCService)
    result, err := service.GetMachineStatus("machine-001")

    assert.NoError(t, err)
    assert.Equal(t, "online", result.Status)

    // 验证Mock调用
    calls := mockSystem.GetCallsByComponent("plc")
    assert.Len(t, calls, 1)
    assert.Equal(t, "ReadStatus", calls[0].Method)
}
```

### 2. 数据生成器

#### 测试数据生成
```go
// 数据生成器使用示例
func TestWithGeneratedData(t *testing.T) {
    generator := NewDataGenerator(time.Now().UnixNano())

    // 生成测试数据
    machines := generator.GenerateMachines(10)
    inventory := generator.GenerateInventoryItems(100)

    // 保存到数据库
    for _, machine := range machines {
        err := machineRepo.Create(ctx, machine)
        assert.NoError(t, err)
    }
}
```

### 3. 性能测试框架

#### 负载测试
```javascript
// K6负载测试脚本示例
import http from 'k6/http';
import { check, sleep } from 'k6';

export let options = {
    vus: 50,
    duration: '2m',
    thresholds: {
        http_req_duration: ['p(95)<200'],
        http_req_failed: ['rate<0.01'],
    },
};

export default function() {
    let response = http.get('http://localhost:8080/api/machines');
    check(response, {
        'status is 200': (r) => r.status === 200,
        'response time < 200ms': (r) => r.timings.duration < 200,
    });
    sleep(1);
}
```

## 测试最佳实践

### 1. 单元测试最佳实践

#### 测试命名规范
```go
// 良好的测试命名
func TestMachineCreation_ValidInput_ShouldCreateMachine(t *testing.T)
func TestMachineCreation_EmptyName_ShouldReturnError(t *testing.T)
func TestMachineStatusChange_ValidTransition_ShouldUpdateStatus(t *testing.T)

// 避免的命名
func TestMachine1(t *testing.T)
func TestMachineFunction(t *testing.T)
```

#### 测试结构（AAA模式）
```go
func TestMachineStatusUpdate(t *testing.T) {
    // Arrange - 准备测试数据
    machine := createTestMachine()
    machine.ChangeStatus("online")

    // Act - 执行测试操作
    err := machine.ChangeStatus("maintenance")

    // Assert - 验证结果
    assert.NoError(t, err)
    assert.Equal(t, "maintenance", machine.Status)
}
```

#### Table-Driven测试
```go
func TestMachineValidation(t *testing.T) {
    tests := []struct {
        name        string
        input       CreateMachineInput
        expectError bool
        errorMsg    string
    }{
        {
            name: "ValidInput",
            input: CreateMachineInput{
                Name: "VLM-001",
                Type: "VerticalLiftModule",
                Code: "VLM001",
            },
            expectError: false,
        },
        {
            name: "EmptyName",
            input: CreateMachineInput{
                Name: "",
                Type: "VerticalLiftModule",
                Code: "VLM001",
            },
            expectError: true,
            errorMsg:    "name is required",
        },
    }

    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            machine, err := NewMachine(tt.input)

            if tt.expectError {
                assert.Error(t, err)
                assert.Contains(t, err.Error(), tt.errorMsg)
            } else {
                assert.NoError(t, err)
                assert.NotNil(t, machine)
            }
        })
    }
}
```

### 2. 集成测试最佳实践

#### 数据库隔离
```go
func TestMachineRepositoryIntegration(t *testing.T) {
    // 使用事务隔离
    db := setupTestDB(t)
    tx := db.Begin()
    defer tx.Rollback()

    repo := NewMachineRepository(tx)

    // 测试逻辑
    machine := createTestMachine()
    err := repo.Create(ctx, machine)
    assert.NoError(t, err)

    found, err := repo.FindByID(ctx, machine.ID)
    assert.NoError(t, err)
    assert.Equal(t, machine.ID, found.ID)
}
```

#### 外部依赖Mock
```go
func TestPLCServiceIntegration(t *testing.T) {
    // 使用测试专用配置
    config := &PLCConfig{
        Host:     "localhost",
        Port:     1502, // 测试端口
        Timeout:  5 * time.Second,
        Retries:  3,
    }

    // 启动PLC模拟器
    simulator := NewPLCSimulator(config.Host, config.Port)
    defer simulator.Stop()

    service := NewPLCService(config)

    // 测试逻辑
    status, err := service.ReadMachineStatus("machine-001")
    assert.NoError(t, err)
    assert.NotEmpty(t, status)
}
```

### 3. E2E测试最佳实践

#### 页面对象模式
```go
// LoginPage 封装登录页面操作
type LoginPage struct {
    browser *BrowserInstance
}

func (p *LoginPage) Navigate(browser *BrowserInstance) error {
    return browser.Navigate("http://localhost:8080/login")
}

func (p *LoginPage) Login(browser *BrowserInstance, username, password string) error {
    browser.InputText("#username", username)
    browser.InputText("#password", password)
    browser.ClickElement("#login-button")
    return browser.WaitForElement(".dashboard", 10*time.Second)
}
```

#### 测试数据管理
```go
func TestOrderProcessingE2E(t *testing.T) {
    // 准备测试数据
    testSuite := &E2ETestSuite{}
    testSuite.SetupSuite()
    defer testSuite.TearDownSuite()

    // 生成测试订单
    order := generateTestOrder()
    err := orderRepo.Create(testSuite.Ctx, order)
    assert.NoError(t, err)

    // 执行E2E测试
    browser := testSuite.CreateBrowser()
    loginPage := &LoginPage{}

    err = loginPage.Navigate(browser)
    assert.NoError(t, err)

    err = loginPage.Login(browser, "operator", "password")
    assert.NoError(t, err)

    // 验证订单处理流程
    orderPage := &OrderPage{}
    err = orderPage.ProcessOrder(browser, order.ID)
    assert.NoError(t, err)
}
```

### 4. 工业自动化系统特殊测试

#### PLC通信测试
```go
func TestPLCCommunicationResilience(t *testing.T) {
    plcService := NewPLCService(config)

    // 测试正常通信
    status, err := plcService.ReadMachineStatus("machine-001")
    assert.NoError(t, err)

    // 模拟通信中断
    simulator.Disconnect()
    time.Sleep(5 * time.Second)

    // 测试重连机制
    status, err = plcService.ReadMachineStatus("machine-001")
    assert.NoError(t, err)
    assert.Equal(t, "unknown", status.Status)
}
```

#### 实时数据同步测试
```go
func TestRealTimeDataSync(t *testing.T) {
    websocket := NewWebSocketClient()
    err := websocket.Connect("ws://localhost:8080/ws")
    assert.NoError(t, err)
    defer websocket.Close()

    // 订阅机器状态
    websocket.SendMessage("subscribe", map[string]interface{}{
        "type": "machine_status",
        "ids":  []string{"machine-001"},
    })

    // 模拟状态变更
    simulator.SetMachineStatus("machine-001", "busy")

    // 验证实时更新
    message, received := websocket.WaitForMessageByType("machine_status_update", 5*time.Second)
    assert.True(t, received)
    assert.Equal(t, "busy", message.Data["status"])
}
```

## 测试环境配置

### 1. 本地开发环境

```bash
# 安装依赖
make deps

# 运行所有测试
make test-all

# 运行特定类型测试
make test-unit
make test-integration
make test-e2e

# 生成覆盖率报告
make test-coverage
```

### 2. CI/CD环境

```yaml
# GitHub Actions工作流
name: Tests
on: [push, pull_request]

jobs:
  test:
    runs-on: ubuntu-latest
    services:
      postgres:
        image: postgres:15
      redis:
        image: redis:7

    steps:
      - uses: actions/checkout@v4
      - uses: actions/setup-go@v5
        with:
          go-version: '1.24'

      - name: Run tests
        run: |
          make test-ci
```

### 3. 性能测试环境

```bash
# 启动负载测试
make test-load

# 运行压力测试
make test-stress

# 查看性能报告
make reports-serve
```

## 测试指标和监控

### 1. 覆盖率指标

- **单元测试覆盖率**: > 85%
- **集成测试覆盖率**: > 70%
- **整体测试覆盖率**: > 80%

### 2. 性能指标

- **API响应时间**: P95 < 200ms
- **数据库查询时间**: P95 < 100ms
- **WebSocket消息延迟**: < 50ms

### 3. 可靠性指标

- **测试通过率**: > 95%
- **测试稳定性**: < 1% flaky rate
- **测试执行时间**: < 30分钟

## 故障排查指南

### 1. 常见问题

#### 测试环境问题
```bash
# 检查服务状态
docker-compose -f docker-compose.test.yml ps

# 查看服务日志
docker-compose -f docker-compose.test.yml logs

# 重启测试环境
make test-env-stop && make test-env-start
```

#### 数据库问题
```bash
# 重置测试数据库
make test-db-reset

# 检查数据库连接
make test-db-setup
```

#### 依赖问题
```bash
# 更新依赖
make deps-update

# 清理缓存
make clean-cache
```

### 2. 调试技巧

#### 启用详细日志
```bash
# 运行测试时启用详细日志
ENV=test LOG_LEVEL=debug make test-unit
```

#### 使用调试器
```bash
# 启用Delve调试器
dlv test ./tests/unit/...
```

#### 生成调试报告
```bash
# 生成测试报告
make reports-generate

# 查看覆盖率详情
make coverage-show
```

## 持续改进

### 1. 测试策略评估

每季度评估测试策略：
- 测试覆盖率趋势
- 测试执行时间
- 缺陷检测效果
- 维护成本分析

### 2. 工具升级

定期升级测试工具：
- Go版本升级
- 测试框架更新
- 新工具引入
- 依赖安全更新

### 3. 团队培训

定期团队培训：
- 测试最佳实践分享
- 新工具使用培训
- 测试案例评审
- 故障案例分析

## 总结

本测试架构设计为VLM HMI Go Backend项目提供了全面、可靠、高效的测试解决方案。通过分层测试策略、专业的测试工具和工业自动化系统特殊的测试考虑，确保系统的高质量和稳定性。

关键成功因素：
1. **全面的测试覆盖**：从单元测试到E2E测试的完整覆盖
2. **工业级可靠性**：针对工业自动化系统的特殊需求优化
3. **高效的执行速度**：合理的测试分层和并行执行策略
4. **持续的质量改进**：定期评估和优化测试策略

通过遵循本指南，团队可以建立一套完善的测试体系，确保VLM HMI系统的高质量交付。