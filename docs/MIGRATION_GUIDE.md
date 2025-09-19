# 架构现代化迁移指南

## 概述

本指南将帮助您从原有的单体架构迁移到基于 DDD (Domain Driven Design) 的现代化分层架构。新架构提供了更好的模块化、可扩展性和维护性。

## 架构对比

### 旧架构 (go-backend/)
```
go-backend/
├── controllers/     # 控制器层，业务逻辑混杂
├── models/         # 数据模型，贫血模型
├── services/       # 服务层，职责不清晰
├── utils/          # 工具函数
└── main.go         # 入口文件
```

### 新架构 (go-backend/v2/)
```
go-backend/v2/
├── cmd/                    # 应用程序入口点
├── internal/               # 内部实现
│   ├── application/        # 应用服务层
│   ├── domain/            # 领域层
│   ├── infrastructure/    # 基础设施层
│   └── shared/            # 共享组件
├── pkg/                   # 公共包
├── examples/              # 示例实现
└── docs/                  # 文档
```

## 核心概念变化

### 1. 从贫血模型到充血模型

**旧方式：**
```go
// models/machine.go
type Machine struct {
    ID       string `json:"id"`
    Name     string `json:"name"`
    Status   string `json:"status"`
    // 只有数据，没有行为
}

// services/machine_service.go
func (s *MachineService) StartMachine(id string) error {
    machine, err := s.repo.GetByID(id)
    if err != nil {
        return err
    }

    // 业务逻辑分散在服务层
    if machine.Status == "running" {
        return errors.New("already running")
    }

    machine.Status = "running"
    return s.repo.Update(machine)
}
```

**新方式：**
```go
// domain/machine/entities/machine.go
type Machine struct {
    id     values.MachineID
    name   values.MachineName
    status values.MachineStatus
    // 私有字段，通过方法访问
}

// 业务逻辑封装在实体内部
func (m *Machine) Start() error {
    if m.status == values.MachineStatusRunning {
        return NewMachineError("ALREADY_RUNNING", "Machine is already running")
    }

    m.status = values.MachineStatusRunning
    m.addEvent(&MachineStartedEvent{...})
    return nil
}
```

### 2. 从简单验证到值对象

**旧方式：**
```go
func validateMachineID(id string) error {
    if id == "" {
        return errors.New("ID cannot be empty")
    }
    if len(id) < 3 {
        return errors.New("ID too short")
    }
    return nil
}
```

**新方式：**
```go
// domain/machine/values/machine_id.go
type MachineID struct {
    value string
}

func NewMachineID(value string) (MachineID, error) {
    id := MachineID{value: strings.TrimSpace(value)}
    if err := id.Validate(); err != nil {
        return MachineID{}, err
    }
    return id, nil
}

func (id MachineID) Validate() error {
    if id.value == "" {
        return fmt.Errorf("machine ID cannot be empty")
    }
    if len(id.value) < 3 || len(id.value) > 20 {
        return fmt.Errorf("machine ID must be between 3 and 20 characters")
    }
    matched, _ := regexp.MatchString(`^[A-Z][A-Z0-9-]*$`, id.value)
    if !matched {
        return fmt.Errorf("invalid machine ID format")
    }
    return nil
}
```

### 3. 从直接数据库操作到仓储模式

**旧方式：**
```go
func (s *MachineService) GetMachines(filter MachineFilter) ([]*Machine, error) {
    query := "SELECT * FROM machines WHERE 1=1"
    args := []interface{}{}

    if filter.Type != "" {
        query += " AND type = ?"
        args = append(args, filter.Type)
    }

    if filter.Status != "" {
        query += " AND status = ?"
        args = append(args, filter.Status)
    }

    // 直接SQL查询
    rows, err := s.db.Query(query, args...)
    // ...
}
```

**新方式：**
```go
// domain/machine/repositories/machine_repository.go
type MachineRepository interface {
    FindByID(ctx context.Context, id values.MachineID) (*entities.Machine, error)
    FindByType(ctx context.Context, machineType values.MachineType) ([]*entities.Machine, error)
    FindByStatus(ctx context.Context, status values.MachineStatus) ([]*entities.Machine, error)
    Save(ctx context.Context, machine *entities.Machine) error
}

// application/machine/services/machine_application_service.go
func (s *MachineApplicationService) ListMachines(ctx context.Context, query *ListMachinesQuery) (*PaginatedMachineResult, error) {
    criteria := &repositories.MachineSearchCriteria{
        Types:    convertToMachineTypes(query.Types),
        Statuses: convertToMachineStatuses(query.Statuses),
    }

    result, err := s.machineRepo.FindWithPagination(ctx, criteria, pagination)
    // ...
}
```

## 迁移步骤

### 步骤 1: 设置新架构目录结构

```bash
# 创建新的v2目录结构
mkdir -p go-backend/v2/{cmd,internal/{application,domain,infrastructure,shared},pkg,examples,docs}

# 复制现有代码到临时目录用于参考
cp -r go-backend/ go-backend-old/
```

### 步骤 2: 迁移领域模型

#### 2.1 识别聚合根
分析现有模型，识别主要的业务实体：
- Machine (机器) - 聚合根
- User (用户) - 聚合根
- Task (任务) - 聚合根
- Grid (格位) - 实体
- Sensor (传感器) - 实体

#### 2.2 创建值对象
将简单属性转换为值对象：

```go
// 旧：string类型的机器ID
type Machine struct {
    ID string `json:"id"`
}

// 新：专门的值对象
type Machine struct {
    id values.MachineID
}
```

#### 2.3 封装业务逻辑
将分散在服务层的业务逻辑移到实体内部：

```go
// 旧：服务层处理业务逻辑
func (s *MachineService) StartMachine(id string) error {
    // 验证逻辑
    // 状态转换逻辑
    // 持久化逻辑
}

// 新：实体内部处理业务逻辑
func (m *Machine) Start() error {
    // 只有纯业务逻辑，不涉及持久化
}
```

### 步骤 3: 实现仓储接口

#### 3.1 定义仓储接口
```go
// domain/machine/repositories/machine_repository.go
type MachineRepository interface {
    Save(ctx context.Context, machine *entities.Machine) error
    FindByID(ctx context.Context, id values.MachineID) (*entities.Machine, error)
    // 其他查询方法
}
```

#### 3.2 实现具体仓储
```go
// infrastructure/persistence/repositories/machine_gorm_repository.go
type MachineGormRepository struct {
    db *gorm.DB
}

func (r *MachineGormRepository) Save(ctx context.Context, machine *entities.Machine) error {
    model := r.entityToModel(machine)
    return r.db.WithContext(ctx).Create(model).Error
}
```

### 步骤 4: 创建应用服务

#### 4.1 迁移控制器逻辑到应用服务
```go
// 旧：控制器直接处理业务逻辑
func (c *MachineController) CreateMachine(ctx *gin.Context) {
    var req CreateMachineRequest
    if err := ctx.ShouldBindJSON(&req); err != nil {
        ctx.JSON(400, gin.H{"error": err.Error()})
        return
    }

    // 验证
    // 业务逻辑
    // 持久化
    // 响应
}

// 新：应用服务处理用例
func (s *MachineApplicationService) CreateMachine(ctx context.Context, cmd *CreateMachineCommand) (*MachineDTO, error) {
    // 验证输入
    // 调用领域对象
    // 协调仓储
    // 发布事件
}
```

#### 4.2 更新控制器调用应用服务
```go
// infrastructure/http/handlers/machine_handler.go
func (h *MachineHandler) CreateMachine(ctx *gin.Context) {
    var cmd services.CreateMachineCommand
    if err := ctx.ShouldBindJSON(&cmd); err != nil {
        response.Error(ctx, errors.NewValidationError("invalid request", err))
        return
    }

    result, err := h.machineService.CreateMachine(ctx.Request.Context(), &cmd)
    if err != nil {
        response.Error(ctx, err)
        return
    }

    response.Success(ctx, result)
}
```

### 步骤 5: 配置依赖注入

#### 5.1 创建Wire配置
```go
// cmd/wire.go
//go:build wireinject
// +build wireinject

func InitializeApp() (*app.Application, error) {
    wire.Build(
        // Infrastructure
        infrastructure.InfrastructureSet,

        // Repositories
        repositories.RepositorySet,

        // Domain Services
        domain.DomainServiceSet,

        // Application Services
        application.ApplicationServiceSet,

        // Handlers
        handlers.HandlerSet,

        // App
        app.ApplicationSet,
    )
    return &app.Application{}, nil
}
```

#### 5.2 定义Provider Sets
```go
// internal/infrastructure/wire.go
var InfrastructureSet = wire.NewSet(
    NewDatabase,
    NewLogger,
    NewEventPublisher,
    NewTransactionManager,
)
```

### 步骤 6: 迁移API端点

#### 6.1 保持API兼容性
确保新实现的API端点与旧版本兼容：

```go
// 测试API兼容性
func TestAPICompatibility(t *testing.T) {
    // 启动旧版本服务器
    oldServer := startOldServer()
    defer oldServer.Close()

    // 启动新版本服务器
    newServer := startNewServer()
    defer newServer.Close()

    // 比较响应
    testCases := []string{
        "/api/machines",
        "/api/machines/MACHINE-001",
        "/api/machines/MACHINE-001/start",
    }

    for _, endpoint := range testCases {
        oldResp := makeRequest(oldServer.URL + endpoint)
        newResp := makeRequest(newServer.URL + endpoint)

        assert.Equal(t, oldResp.StatusCode, newResp.StatusCode)
        // 比较响应结构...
    }
}
```

#### 6.2 渐进式迁移
使用特性开关逐步迁移端点：

```go
// infrastructure/http/router.go
func (r *Router) setupMachineRoutes() {
    group := r.engine.Group("/api/machines")

    if config.UseNewMachineAPI {
        // 使用新的处理器
        group.POST("", r.machineHandler.CreateMachine)
        group.GET("/:id", r.machineHandler.GetMachine)
    } else {
        // 使用旧的处理器
        group.POST("", r.oldMachineController.CreateMachine)
        group.GET("/:id", r.oldMachineController.GetMachine)
    }
}
```

## 测试策略

### 单元测试

#### 领域层测试
```go
// domain/machine/entities/machine_test.go
func TestMachine_Start(t *testing.T) {
    // 创建测试数据
    machine, err := entities.NewMachine(
        values.MustMachineID("MACHINE-001"),
        values.MustMachineName("Test Machine"),
        values.MustMachineType("vertical_lift"),
        values.MustLocation("Warehouse A"),
    )
    require.NoError(t, err)

    // 测试启动
    err = machine.Start()
    require.NoError(t, err)
    assert.Equal(t, values.MachineStatusRunning, machine.GetStatus())

    // 测试重复启动
    err = machine.Start()
    assert.Error(t, err)
    assert.Contains(t, err.Error(), "ALREADY_RUNNING")
}
```

#### 应用服务测试
```go
// application/machine/services/machine_application_service_test.go
func TestMachineApplicationService_CreateMachine(t *testing.T) {
    // 模拟依赖
    mockRepo := &mocks.MockMachineRepository{}
    mockEventPublisher := &mocks.MockEventPublisher{}
    mockLogger := &mocks.MockLogger{}
    mockTxManager := &mocks.MockTransactionManager{}

    service := services.NewMachineApplicationService(
        mockRepo, nil, nil, nil, nil,
        mockEventPublisher, mockLogger, mockTxManager,
    )

    // 设置模拟行为
    mockRepo.On("FindByID", mock.Anything, mock.Anything).Return(nil, gorm.ErrRecordNotFound)
    mockRepo.On("Save", mock.Anything, mock.Anything).Return(nil)
    mockTxManager.On("WithTransaction", mock.Anything, mock.Anything).Return(nil)

    // 执行测试
    cmd := &services.CreateMachineCommand{
        ID:       "MACHINE-001",
        Name:     "Test Machine",
        Type:     "vertical_lift",
        Location: "Warehouse A",
    }

    result, err := service.CreateMachine(context.Background(), cmd)
    require.NoError(t, err)
    assert.Equal(t, "MACHINE-001", result.ID)
}
```

### 集成测试

#### API测试
```go
// test/integration/machine_api_test.go
func TestMachineAPI_CreateMachine(t *testing.T) {
    // 启动测试服务器
    app := setupTestApp(t)
    server := httptest.NewServer(app.Router())
    defer server.Close()

    // 准备请求数据
    payload := map[string]interface{}{
        "id":       "MACHINE-001",
        "name":     "Test Machine",
        "type":     "vertical_lift",
        "location": "Warehouse A",
    }

    // 发送请求
    resp, err := sendPOSTRequest(server.URL+"/api/machines", payload)
    require.NoError(t, err)

    // 验证响应
    assert.Equal(t, http.StatusCreated, resp.StatusCode)

    var result map[string]interface{}
    err = json.NewDecoder(resp.Body).Decode(&result)
    require.NoError(t, err)

    assert.True(t, result["success"].(bool))
    assert.Equal(t, "MACHINE-001", result["data"].(map[string]interface{})["id"])
}
```

## 部署策略

### 蓝绿部署

1. **准备新环境**
   ```bash
   # 部署新版本到绿色环境
   docker build -t vlm-hmi:v2 .
   docker run -d --name vlm-hmi-green -p 8081:8080 vlm-hmi:v2
   ```

2. **健康检查**
   ```bash
   # 验证新版本健康状态
   curl http://localhost:8081/health

   # 运行smoke测试
   go test ./test/smoke/...
   ```

3. **流量切换**
   ```bash
   # 更新负载均衡器配置
   # 将流量从蓝色(旧版本)切换到绿色(新版本)
   ```

### 数据库迁移

#### 兼容性迁移
```sql
-- 添加新字段但保持向后兼容
ALTER TABLE machines ADD COLUMN version INT DEFAULT 1;
ALTER TABLE machines ADD COLUMN created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP;
ALTER TABLE machines ADD COLUMN updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP;

-- 创建新表但不删除旧表
CREATE TABLE machine_events (
    id UUID PRIMARY KEY,
    aggregate_id VARCHAR(255) NOT NULL,
    event_type VARCHAR(255) NOT NULL,
    event_data JSONB NOT NULL,
    version INT NOT NULL,
    occurred_at TIMESTAMP NOT NULL
);
```

#### 数据迁移脚本
```go
// cmd/migrate/main.go
func main() {
    // 连接数据库
    db := setupDatabase()

    // 迁移机器数据
    if err := migrateMachines(db); err != nil {
        log.Fatal("Failed to migrate machines:", err)
    }

    // 迁移用户数据
    if err := migrateUsers(db); err != nil {
        log.Fatal("Failed to migrate users:", err)
    }

    log.Println("Migration completed successfully")
}

func migrateMachines(db *gorm.DB) error {
    var oldMachines []OldMachine
    if err := db.Find(&oldMachines).Error; err != nil {
        return err
    }

    for _, oldMachine := range oldMachines {
        newMachine := convertToNewMachine(oldMachine)
        if err := db.Create(newMachine).Error; err != nil {
            return err
        }
    }

    return nil
}
```

## 最佳实践

### 1. 渐进式迁移
- 一次迁移一个聚合
- 保持旧API的兼容性
- 使用特性开关控制新功能

### 2. 测试优先
- 为每个领域对象编写单元测试
- 保持高测试覆盖率
- 使用集成测试验证端到端功能

### 3. 监控和可观测性
```go
// 添加指标监控
func (s *MachineApplicationService) CreateMachine(ctx context.Context, cmd *CreateMachineCommand) (*MachineDTO, error) {
    start := time.Now()
    defer func() {
        metrics.RecordDuration("machine.create", time.Since(start))
    }()

    s.logger.Info(ctx, "Creating machine", "id", cmd.ID)

    // 业务逻辑...

    metrics.IncrementCounter("machine.created")
    return result, nil
}
```

### 4. 错误处理标准化
```go
// 使用统一的错误处理
func (h *MachineHandler) CreateMachine(ctx *gin.Context) {
    var cmd services.CreateMachineCommand
    if err := ctx.ShouldBindJSON(&cmd); err != nil {
        response.Error(ctx, errors.NewValidationError("invalid request", err))
        return
    }

    result, err := h.machineService.CreateMachine(ctx.Request.Context(), &cmd)
    if err != nil {
        // 统一错误响应格式
        response.Error(ctx, err)
        return
    }

    response.Success(ctx, result)
}
```

## 常见问题和解决方案

### Q1: 如何处理循环依赖？
**A:** 使用接口和依赖注入解耦：
```go
// 错误：直接依赖具体类型
type UserService struct {
    machineService *MachineService  // 循环依赖
}

// 正确：依赖接口
type UserService struct {
    machineRepository repositories.MachineRepository  // 通过仓储接口
}
```

### Q2: 如何处理复杂查询？
**A:** 使用查询对象和规格模式：
```go
// domain/machine/specifications/machine_specifications.go
type MachineSpecification interface {
    IsSatisfiedBy(machine *entities.Machine) bool
}

type RunningMachineSpec struct{}

func (s RunningMachineSpec) IsSatisfiedBy(machine *entities.Machine) bool {
    return machine.GetStatus() == values.MachineStatusRunning
}
```

### Q3: 如何处理事务边界？
**A:** 在应用服务层管理事务：
```go
func (s *MachineApplicationService) ProcessBatch(ctx context.Context, commands []*ProcessCommand) error {
    return s.transactionManager.WithTransaction(ctx, func(txCtx context.Context) error {
        for _, cmd := range commands {
            if err := s.processSingle(txCtx, cmd); err != nil {
                return err  // 回滚整个事务
            }
        }
        return nil
    })
}
```

## 总结

架构现代化迁移是一个渐进的过程，需要：

1. **充分理解现有系统**：分析当前架构的优缺点
2. **合理规划迁移路径**：制定详细的迁移计划
3. **保持系统稳定**：确保迁移过程中系统正常运行
4. **持续测试验证**：通过自动化测试保证质量
5. **监控和反馈**：及时发现和解决问题

通过遵循DDD原则和本指南的建议，您可以构建一个更加健壮、可维护和可扩展的系统架构。