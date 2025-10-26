# Extension Points Guide / 系统扩展点指南

This guide describes the key extension points in the WMS Operator Go Backend for secondary development.

本指南描述了WMS Operator Go后端的关键扩展点,用于二次开发。

---

## Overview / 概述

The Go Backend is designed with extensibility in mind. You can add new features without modifying core code by leveraging these extension points:

Go后端设计时考虑了可扩展性。您可以通过利用这些扩展点添加新功能,而无需修改核心代码:

1. **Domain Extensions** / 领域扩展
2. **API Endpoints** / API端点
3. **Middleware** / 中间件
4. **Services** / 服务
5. **Database Models** / 数据库模型
6. **PLC Operations** / PLC操作
7. **WMS Integration** / WMS集成

---

## 1. Adding New Domain / 添加新领域

### When to Add a New Domain / 何时添加新领域

Add a new domain when you have a cohesive set of business logic that doesn't fit existing domains.

当您有一组不适合现有领域的内聚业务逻辑时,添加新领域。

**Example Scenarios / 示例场景:**
- New equipment type management / 新设备类型管理
- Order processing system / 订单处理系统
- Inventory forecasting / 库存预测
- Quality control module / 质量控制模块

### Step-by-Step Guide / 分步指南

#### Step 1: Create Domain Structure / 创建领域结构

```bash
# Create domain directory structure
mkdir -p internal/domain/mynewdomain/{entity,repository,service,dto}

# Create domain files
touch internal/domain/mynewdomain/entity/main_entity.go
touch internal/domain/mynewdomain/repository/interfaces.go
touch internal/domain/mynewdomain/service/domain_service.go
touch internal/domain/mynewdomain/dto/request.go
touch internal/domain/mynewdomain/dto/response.go
```

#### Step 2: Define Domain Entity / 定义领域实体

```go
// internal/domain/mynewdomain/entity/main_entity.go
package entity

import (
    "time"
    "gorm.io/gorm"
)

// MyNewEntity represents the core domain entity
// MyNewEntity 代表核心领域实体
type MyNewEntity struct {
    ID          uint           `gorm:"primaryKey" json:"id"`
    Name        string         `gorm:"size:100;not null" json:"name"`
    Description string         `gorm:"type:text" json:"description"`
    Status      string         `gorm:"size:20;default:'active'" json:"status"`
    CreatedAt   time.Time      `json:"created_at"`
    UpdatedAt   time.Time      `json:"updated_at"`
    DeletedAt   gorm.DeletedAt `gorm:"index" json:"deleted_at,omitempty"`
}

// TableName specifies the table name
func (MyNewEntity) TableName() string {
    return "my_new_entities"
}

// Business logic methods
// 业务逻辑方法
func (e *MyNewEntity) IsActive() bool {
    return e.Status == "active"
}

func (e *MyNewEntity) Activate() error {
    if e.Status == "active" {
        return ErrAlreadyActive
    }
    e.Status = "active"
    return nil
}
```

#### Step 3: Define Repository Interface / 定义仓储接口

```go
// internal/domain/mynewdomain/repository/interfaces.go
package repository

import (
    "context"
    "go-backend/internal/domain/mynewdomain/entity"
)

// MyNewEntityRepository defines data access interface
// MyNewEntityRepository 定义数据访问接口
type MyNewEntityRepository interface {
    // Create methods / 创建方法
    Create(ctx context.Context, entity *entity.MyNewEntity) error
    CreateBatch(ctx context.Context, entities []*entity.MyNewEntity) error

    // Read methods / 读取方法
    FindByID(ctx context.Context, id uint) (*entity.MyNewEntity, error)
    FindAll(ctx context.Context) ([]*entity.MyNewEntity, error)
    FindByName(ctx context.Context, name string) (*entity.MyNewEntity, error)

    // Update methods / 更新方法
    Update(ctx context.Context, entity *entity.MyNewEntity) error
    UpdateStatus(ctx context.Context, id uint, status string) error

    // Delete methods / 删除方法
    Delete(ctx context.Context, id uint) error
    SoftDelete(ctx context.Context, id uint) error
}
```

#### Step 4: Implement Repository / 实现仓储

```go
// internal/infrastructure/database/repositories/mynewentity_repository.go
package repositories

import (
    "context"
    "go-backend/internal/domain/mynewdomain/entity"
    "go-backend/internal/domain/mynewdomain/repository"
    "gorm.io/gorm"
)

type myNewEntityRepository struct {
    db *gorm.DB
}

// NewMyNewEntityRepository creates a new repository instance
// NewMyNewEntityRepository 创建新的仓储实例
func NewMyNewEntityRepository(db *gorm.DB) repository.MyNewEntityRepository {
    return &myNewEntityRepository{db: db}
}

func (r *myNewEntityRepository) Create(ctx context.Context, entity *entity.MyNewEntity) error {
    return r.db.WithContext(ctx).Create(entity).Error
}

func (r *myNewEntityRepository) FindByID(ctx context.Context, id uint) (*entity.MyNewEntity, error) {
    var entity entity.MyNewEntity
    err := r.db.WithContext(ctx).First(&entity, id).Error
    if err != nil {
        return nil, err
    }
    return &entity, nil
}

// Implement other methods...
```

#### Step 5: Create Domain Service / 创建领域服务

```go
// internal/domain/mynewdomain/service/domain_service.go
package service

import (
    "context"
    "go-backend/internal/domain/mynewdomain/entity"
    "go-backend/internal/domain/mynewdomain/repository"
)

// MyNewDomainService encapsulates domain business logic
// MyNewDomainService 封装领域业务逻辑
type MyNewDomainService struct {
    repo repository.MyNewEntityRepository
}

func NewMyNewDomainService(repo repository.MyNewEntityRepository) *MyNewDomainService {
    return &MyNewDomainService{repo: repo}
}

// ActivateEntity activates an entity with business rules
// ActivateEntity 激活实体并应用业务规则
func (s *MyNewDomainService) ActivateEntity(ctx context.Context, id uint) error {
    // Get entity
    entity, err := s.repo.FindByID(ctx, id)
    if err != nil {
        return err
    }

    // Apply business logic
    if err := entity.Activate(); err != nil {
        return err
    }

    // Persist changes
    return s.repo.Update(ctx, entity)
}

// ProcessEntity contains complex business logic
// ProcessEntity 包含复杂业务逻辑
func (s *MyNewDomainService) ProcessEntity(ctx context.Context, id uint) error {
    // 1. Validate preconditions
    // 2. Apply business rules
    // 3. Update related entities
    // 4. Persist changes
    return nil
}
```

#### Step 6: Add Database Migration / 添加数据库迁移

```go
// internal/database/database.go
// Add to AutoMigrate call / 添加到AutoMigrate调用

import "go-backend/internal/domain/mynewdomain/entity"

func InitDB(config *config.Database) (*gorm.DB, error) {
    // ... existing code ...

    // Add new entity to migration
    err = db.AutoMigrate(
        // ... existing models ...
        &entity.MyNewEntity{},  // Add this line / 添加这一行
    )

    return db, nil
}
```

---

## 2. Adding New API Endpoints / 添加新API端点

### Step-by-Step Guide / 分步指南

#### Step 1: Create Controller / 创建控制器

```go
// internal/controllers/mynewdomain_controller.go
package controllers

import (
    "net/http"
    "github.com/gin-gonic/gin"
    "go-backend/internal/domain/mynewdomain/service"
    "go-backend/internal/domain/mynewdomain/dto"
)

// MyNewDomainController handles HTTP requests
// MyNewDomainController 处理HTTP请求
type MyNewDomainController struct {
    service *service.MyNewDomainService
}

func NewMyNewDomainController(service *service.MyNewDomainService) *MyNewDomainController {
    return &MyNewDomainController{service: service}
}

// CreateEntity godoc
// @Summary Create new entity
// @Description Create a new entity in the system
// @Tags MyNewDomain
// @Accept json
// @Produce json
// @Param request body dto.CreateEntityRequest true "Entity creation request"
// @Success 200 {object} dto.CreateEntityResponse
// @Failure 400 {object} ErrorResponse
// @Router /api/v1/mynewdomain [post]
func (c *MyNewDomainController) CreateEntity(ctx *gin.Context) {
    var req dto.CreateEntityRequest
    if err := ctx.ShouldBindJSON(&req); err != nil {
        ctx.JSON(http.StatusBadRequest, ErrorResponse{
            Code:    400,
            Message: "Invalid request",
            Error:   err.Error(),
        })
        return
    }

    // Call service layer
    result, err := c.service.CreateEntity(ctx.Request.Context(), &req)
    if err != nil {
        ctx.JSON(http.StatusInternalServerError, ErrorResponse{
            Code:    500,
            Message: "Failed to create entity",
            Error:   err.Error(),
        })
        return
    }

    ctx.JSON(http.StatusOK, dto.CreateEntityResponse{
        Code:    200,
        Message: "success",
        Data:    result,
    })
}

// GetEntity godoc
// @Summary Get entity by ID
// @Description Get entity details by ID
// @Tags MyNewDomain
// @Produce json
// @Param id path int true "Entity ID"
// @Success 200 {object} dto.GetEntityResponse
// @Failure 404 {object} ErrorResponse
// @Router /api/v1/mynewdomain/{id} [get]
func (c *MyNewDomainController) GetEntity(ctx *gin.Context) {
    // Implementation...
}
```

#### Step 2: Register Routes / 注册路由

```go
// internal/router/router.go
import "go-backend/internal/controllers"

func SetupRouter(
    // ... existing controllers ...
    myNewDomainCtrl *controllers.MyNewDomainController,
) *gin.Engine {
    r := gin.Default()

    // ... existing routes ...

    // New domain routes / 新领域路由
    myNewDomainGroup := r.Group("/api/v1/mynewdomain")
    {
        myNewDomainGroup.POST("", myNewDomainCtrl.CreateEntity)
        myNewDomainGroup.GET("/:id", myNewDomainCtrl.GetEntity)
        myNewDomainGroup.PUT("/:id", myNewDomainCtrl.UpdateEntity)
        myNewDomainGroup.DELETE("/:id", myNewDomainCtrl.DeleteEntity)
        myNewDomainGroup.GET("", myNewDomainCtrl.ListEntities)
    }

    return r
}
```

#### Step 3: Update Dependency Injection / 更新依赖注入

```go
// cmd/server/wire.go
//go:build wireinject
// +build wireinject

package main

import (
    "github.com/google/wire"
    "go-backend/internal/controllers"
    "go-backend/internal/domain/mynewdomain/service"
    "go-backend/internal/infrastructure/database/repositories"
)

// Add provider set / 添加提供者集
var myNewDomainSet = wire.NewSet(
    repositories.NewMyNewEntityRepository,
    service.NewMyNewDomainService,
    controllers.NewMyNewDomainController,
)

func InitializeApp() (*App, error) {
    wire.Build(
        // ... existing sets ...
        myNewDomainSet,  // Add this line / 添加这一行
        NewApp,
    )
    return &App{}, nil
}
```

#### Step 4: Generate Swagger Documentation / 生成Swagger文档

```bash
# Install swag if not installed
go install github.com/swaggo/swag/cmd/swag@latest

# Generate swagger docs
swag init -g cmd/main.go

# Verify swagger UI
# Open: http://localhost:8080/swagger/index.html
```

---

## 3. Adding Custom Middleware / 添加自定义中间件

### Example: Request Logging Middleware / 示例:请求日志中间件

```go
// internal/middleware/custom_logger.go
package middleware

import (
    "time"
    "github.com/gin-gonic/gin"
    "go-backend/pkg/logger"
)

// CustomLogger logs requests with custom format
// CustomLogger 使用自定义格式记录请求
func CustomLogger() gin.HandlerFunc {
    return func(c *gin.Context) {
        startTime := time.Now()
        path := c.Request.URL.Path
        method := c.Request.Method

        // Process request
        c.Next()

        // Log after request
        latency := time.Since(startTime)
        statusCode := c.Writer.Status()
        clientIP := c.ClientIP()

        logger.Info("HTTP Request",
            "method", method,
            "path", path,
            "status", statusCode,
            "latency", latency,
            "ip", clientIP,
        )
    }
}
```

### Register Middleware / 注册中间件

```go
// internal/router/router.go
func SetupRouter() *gin.Engine {
    r := gin.Default()

    // Global middleware / 全局中间件
    r.Use(middleware.CustomLogger())
    r.Use(middleware.CORS())
    r.Use(middleware.ErrorHandler())

    // Route-specific middleware / 路由特定中间件
    authorized := r.Group("/api/v1")
    authorized.Use(middleware.JWTAuth())
    {
        // Protected routes...
    }

    return r
}
```

---

## 4. Extending PLC Operations / 扩展PLC操作

### Adding New PLC Tag Types / 添加新PLC标签类型

```go
// internal/models/plc_tag.go
const (
    TagTypeInput    = "INPUT"
    TagTypeOutput   = "OUTPUT"
    TagTypeMemory   = "MEMORY"
    TagTypeCustom   = "CUSTOM"  // Add new type / 添加新类型
)

// Custom tag processing
type CustomTagProcessor struct {
    client *modbus.Client
}

func (p *CustomTagProcessor) Read(tag *PLCTag) (interface{}, error) {
    // Custom read logic / 自定义读取逻辑
    return nil, nil
}

func (p *CustomTagProcessor) Write(tag *PLCTag, value interface{}) error {
    // Custom write logic / 自定义写入逻辑
    return nil
}
```

### Adding New PLC Operations / 添加新PLC操作

```go
// internal/services/machine_service.go
func (s *MachineService) CustomPLCOperation(ctx context.Context, params *CustomOperationParams) error {
    // 1. Validate parameters / 验证参数
    if err := params.Validate(); err != nil {
        return err
    }

    // 2. Get PLC connection / 获取PLC连接
    client := s.plcPool.Get()
    defer s.plcPool.Put(client)

    // 3. Execute custom operation / 执行自定义操作
    // ... implementation ...

    // 4. Log operation / 记录操作
    s.logger.Info("Custom PLC operation executed", "params", params)

    return nil
}
```

---

## 5. Extending WMS Integration / 扩展WMS集成

### Adding New WMS Sync Task / 添加新WMS同步任务

```go
// internal/services/wms_service.go
func (s *WMSService) SyncCustomData(ctx context.Context) error {
    // 1. Fetch data from WMS / 从WMS获取数据
    wmsData, err := s.wmsClient.FetchCustomData()
    if err != nil {
        return err
    }

    // 2. Transform data / 转换数据
    localData := s.transformCustomData(wmsData)

    // 3. Validate data / 验证数据
    if err := s.validateCustomData(localData); err != nil {
        return err
    }

    // 4. Save to local database / 保存到本地数据库
    return s.customDataRepo.SaveBatch(ctx, localData)
}

// Schedule periodic sync / 调度周期同步
func (s *WMSService) StartCustomDataSync() {
    ticker := time.NewTicker(5 * time.Minute)
    go func() {
        for range ticker.C {
            if err := s.SyncCustomData(context.Background()); err != nil {
                s.logger.Error("Custom data sync failed", "error", err)
            }
        }
    }()
}
```

---

## 6. Adding Business Validation / 添加业务验证

### Custom Validator / 自定义验证器

```go
// internal/infrastructure/http/validator/custom_validator.go
package validator

import (
    "github.com/go-playground/validator/v10"
)

// RegisterCustomValidators registers all custom validators
// RegisterCustomValidators 注册所有自定义验证器
func RegisterCustomValidators(v *validator.Validate) {
    v.RegisterValidation("tray_code", validateTrayCode)
    v.RegisterValidation("grid_position", validateGridPosition)
}

func validateTrayCode(fl validator.FieldLevel) bool {
    code := fl.Field().String()
    // Custom validation logic / 自定义验证逻辑
    // Example: Must be alphanumeric and 8 characters
    if len(code) != 8 {
        return false
    }
    // Additional checks...
    return true
}
```

### Usage in DTOs / 在DTO中使用

```go
// internal/domain/mynewdomain/dto/request.go
type CreateEntityRequest struct {
    Name     string `json:"name" binding:"required,min=3,max=100"`
    TrayCode string `json:"tray_code" binding:"required,tray_code"`
    Position string `json:"position" binding:"required,grid_position"`
}
```

---

## 7. Event-Driven Extensions / 事件驱动扩展

### Define Domain Events / 定义领域事件

```go
// internal/domain/mynewdomain/events/events.go
package events

import "time"

// EntityCreatedEvent is published when a new entity is created
// EntityCreatedEvent 在创建新实体时发布
type EntityCreatedEvent struct {
    EntityID  uint
    Name      string
    CreatedBy string
    Timestamp time.Time
}

// EntityActivatedEvent is published when entity is activated
type EntityActivatedEvent struct {
    EntityID  uint
    Timestamp time.Time
}
```

### Event Handler / 事件处理器

```go
// internal/infrastructure/events/handlers/entity_handler.go
package handlers

type EntityEventHandler struct {
    notificationService *NotificationService
    auditService       *AuditService
}

func (h *EntityEventHandler) HandleEntityCreated(event *events.EntityCreatedEvent) error {
    // Send notification / 发送通知
    h.notificationService.NotifyEntityCreated(event.EntityID)

    // Audit log / 审计日志
    h.auditService.LogEntityCreation(event)

    return nil
}
```

### Publish Events / 发布事件

```go
// In domain service / 在领域服务中
func (s *MyNewDomainService) CreateEntity(ctx context.Context, req *dto.CreateEntityRequest) error {
    // Create entity...
    entity := &entity.MyNewEntity{...}
    if err := s.repo.Create(ctx, entity); err != nil {
        return err
    }

    // Publish event / 发布事件
    event := &events.EntityCreatedEvent{
        EntityID:  entity.ID,
        Name:      entity.Name,
        Timestamp: time.Now(),
    }
    s.eventBus.Publish(event)

    return nil
}
```

---

## Best Practices / 最佳实践

### 1. Code Organization / 代码组织

- ✅ Keep domain logic in domain layer / 保持领域逻辑在领域层
- ✅ Use dependency injection / 使用依赖注入
- ✅ Follow naming conventions / 遵循命名约定
- ❌ Don't put business logic in controllers / 不要在控制器中放置业务逻辑

### 2. Testing / 测试

- ✅ Write unit tests for domain logic / 为领域逻辑编写单元测试
- ✅ Use mocks for external dependencies / 使用模拟对象处理外部依赖
- ✅ Test edge cases / 测试边缘情况
- ❌ Don't test infrastructure code in unit tests / 不要在单元测试中测试基础设施代码

### 3. Documentation / 文档

- ✅ Add Swagger comments for APIs / 为API添加Swagger注释
- ✅ Document complex business logic / 文档化复杂业务逻辑
- ✅ Maintain changelog / 维护变更日志
- ❌ Don't commit without documentation / 不要在没有文档的情况下提交

### 4. Performance / 性能

- ✅ Use database indexes / 使用数据库索引
- ✅ Implement caching where appropriate / 适当实现缓存
- ✅ Profile before optimizing / 优化前先进行性能分析
- ❌ Don't premature optimize / 不要过早优化

---

## Example: Complete Feature Implementation / 示例:完整功能实现

See the examples directory for complete implementations:

查看examples目录获取完整实现:

- `examples/domain/` - Complete domain implementation / 完整领域实现
- `examples/application/` - Application service examples / 应用服务示例
- `examples/api/` - API endpoint examples / API端点示例

---

## Next Steps / 下一步

1. Review [Coding Standards](coding-standards.md) / 查看编码规范
2. Read [Testing Guide](testing.md) / 阅读测试指南
3. Check [Common Tasks](common-tasks.md) / 查看常见任务
4. Explore [Architecture Overview](../architecture/README.md) / 探索架构概述

---

**Last Updated**: 2025-10-07
**Version**: 1.0.0
