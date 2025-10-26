# 二次开发指南 | Secondary Development Guide

本文档为二次开发者提供完整的系统扩展指南,涵盖常见的开发场景和最佳实践。

This document provides a complete system extension guide for secondary developers, covering common development scenarios and best practices.

---

## 🎯 核心扩展点 | Core Extension Points

### 1. 添加新的业务领域 | Add New Business Domain

适用场景: 需要添加全新的业务功能模块

Use case: Need to add completely new business function modules

#### 步骤1: 创建领域目录结构

```bash
# 创建新领域目录 (例如: inventory库存管理)
mkdir -p internal/domain/inventory/{entity,repository,service,dto,valueobject}

# 目录说明:
# entity/          - 领域实体 (核心业务对象)
# repository/      - 仓储接口 (数据访问抽象)
# service/         - 领域服务 (业务逻辑)
# dto/             - 数据传输对象 (API层使用)
# valueobject/     - 值对象 (不可变的领域概念)
```

#### 步骤2: 定义领域实体

```go
// internal/domain/inventory/entity/item.go
package entity

import (
    "time"
    "github.com/google/uuid"
)

// Item 库存物品实体
type Item struct {
    ID          string    // 物品ID
    SKU         string    // 库存单位编码
    Name        string    // 物品名称
    Quantity    int       // 数量
    Location    string    // 存储位置
    CreatedAt   time.Time
    UpdatedAt   time.Time
}

// NewItem 创建新物品 (工厂方法)
func NewItem(sku, name string, quantity int) *Item {
    return &Item{
        ID:        uuid.New().String(),
        SKU:       sku,
        Name:      name,
        Quantity:  quantity,
        CreatedAt: time.Now(),
        UpdatedAt: time.Now(),
    }
}

// UpdateQuantity 更新数量 (业务方法)
func (i *Item) UpdateQuantity(delta int) error {
    newQuantity := i.Quantity + delta
    if newQuantity < 0 {
        return errors.New("quantity cannot be negative")
    }
    i.Quantity = newQuantity
    i.UpdatedAt = time.Now()
    return nil
}

// Validate 验证实体
func (i *Item) Validate() error {
    if i.SKU == "" {
        return errors.New("SKU is required")
    }
    if i.Name == "" {
        return errors.New("name is required")
    }
    if i.Quantity < 0 {
        return errors.New("quantity cannot be negative")
    }
    return nil
}
```

#### 步骤3: 定义仓储接口

```go
// internal/domain/inventory/repository/item_repository.go
package repository

import (
    "context"
    "your-project/internal/domain/inventory/entity"
)

// ItemRepository 物品仓储接口
type ItemRepository interface {
    // 创建
    Create(ctx context.Context, item *entity.Item) error
    
    // 查询
    FindByID(ctx context.Context, id string) (*entity.Item, error)
    FindBySKU(ctx context.Context, sku string) (*entity.Item, error)
    FindAll(ctx context.Context, offset, limit int) ([]*entity.Item, error)
    
    // 更新
    Update(ctx context.Context, item *entity.Item) error
    
    // 删除
    Delete(ctx context.Context, id string) error
    
    // 批量操作
    BatchCreate(ctx context.Context, items []*entity.Item) error
    
    // 统计
    Count(ctx context.Context) (int64, error)
}
```

#### 步骤4: 实现领域服务

```go
// internal/domain/inventory/service/inventory_service.go
package service

import (
    "context"
    "your-project/internal/domain/inventory/entity"
    "your-project/internal/domain/inventory/repository"
    "your-project/pkg/logger"
)

// InventoryService 库存领域服务
type InventoryService struct {
    itemRepo repository.ItemRepository
    logger   logger.Logger
}

// NewInventoryService 创建服务
func NewInventoryService(
    itemRepo repository.ItemRepository,
    logger logger.Logger,
) *InventoryService {
    return &InventoryService{
        itemRepo: itemRepo,
        logger:   logger,
    }
}

// AddStock 添加库存 (业务逻辑)
func (s *InventoryService) AddStock(ctx context.Context, sku string, quantity int) error {
    // 1. 查找物品
    item, err := s.itemRepo.FindBySKU(ctx, sku)
    if err != nil {
        return err
    }
    
    // 2. 更新数量
    if err := item.UpdateQuantity(quantity); err != nil {
        return err
    }
    
    // 3. 持久化
    if err := s.itemRepo.Update(ctx, item); err != nil {
        return err
    }
    
    // 4. 记录日志
    s.logger.Info("Stock added", "sku", sku, "quantity", quantity)
    
    return nil
}

// RemoveStock 移除库存
func (s *InventoryService) RemoveStock(ctx context.Context, sku string, quantity int) error {
    return s.AddStock(ctx, sku, -quantity)
}

// CheckStock 检查库存是否充足
func (s *InventoryService) CheckStock(ctx context.Context, sku string, required int) (bool, error) {
    item, err := s.itemRepo.FindBySKU(ctx, sku)
    if err != nil {
        return false, err
    }
    return item.Quantity >= required, nil
}
```

#### 步骤5: 实现仓储层

```go
// internal/infrastructure/database/repositories/item_repository_impl.go
package repositories

import (
    "context"
    "gorm.io/gorm"
    "your-project/internal/domain/inventory/entity"
    "your-project/internal/domain/inventory/repository"
)

type itemRepositoryImpl struct {
    db *gorm.DB
}

// NewItemRepository 创建仓储实现
func NewItemRepository(db *gorm.DB) repository.ItemRepository {
    return &itemRepositoryImpl{db: db}
}

func (r *itemRepositoryImpl) Create(ctx context.Context, item *entity.Item) error {
    return r.db.WithContext(ctx).Create(item).Error
}

func (r *itemRepositoryImpl) FindByID(ctx context.Context, id string) (*entity.Item, error) {
    var item entity.Item
    err := r.db.WithContext(ctx).First(&item, "id = ?", id).Error
    if err != nil {
        return nil, err
    }
    return &item, nil
}

// ... 实现其他接口方法
```

#### 步骤6: 创建应用服务

```go
// internal/application/services/inventory_app_service.go
package services

import (
    "context"
    "your-project/internal/domain/inventory/service"
    "your-project/internal/domain/inventory/dto"
)

// InventoryAppService 应用服务 (协调多个领域服务)
type InventoryAppService struct {
    inventoryService *service.InventoryService
    // 可以注入其他领域服务
}

// CreateItem 创建物品 (用例)
func (s *InventoryAppService) CreateItem(ctx context.Context, req *dto.CreateItemRequest) (*dto.ItemResponse, error) {
    // 1. 验证请求
    if err := req.Validate(); err != nil {
        return nil, err
    }
    
    // 2. 调用领域服务
    item := entity.NewItem(req.SKU, req.Name, req.Quantity)
    if err := s.inventoryService.CreateItem(ctx, item); err != nil {
        return nil, err
    }
    
    // 3. 返回响应
    return &dto.ItemResponse{
        ID:       item.ID,
        SKU:      item.SKU,
        Name:     item.Name,
        Quantity: item.Quantity,
    }, nil
}
```

#### 步骤7: 创建HTTP处理器

```go
// internal/infrastructure/http/controllers/inventory_controller.go
package controllers

import (
    "github.com/gin-gonic/gin"
    "your-project/internal/application/services"
    "your-project/pkg/response"
)

type InventoryController struct {
    appService *services.InventoryAppService
}

func NewInventoryController(appService *services.InventoryAppService) *InventoryController {
    return &InventoryController{appService: appService}
}

// CreateItem 创建物品API
// @Summary 创建库存物品
// @Tags Inventory
// @Accept json
// @Produce json
// @Param request body dto.CreateItemRequest true "创建请求"
// @Success 200 {object} response.Response{data=dto.ItemResponse}
// @Router /api/v1/inventory/items [post]
func (c *InventoryController) CreateItem(ctx *gin.Context) {
    var req dto.CreateItemRequest
    if err := ctx.ShouldBindJSON(&req); err != nil {
        response.Error(ctx, err)
        return
    }
    
    result, err := c.appService.CreateItem(ctx.Request.Context(), &req)
    if err != nil {
        response.Error(ctx, err)
        return
    }
    
    response.Success(ctx, result)
}
```

#### 步骤8: 注册路由

```go
// internal/infrastructure/http/router/router.go

func RegisterRoutes(r *gin.Engine, controllers *Controllers) {
    // ...existing routes
    
    // 库存管理路由
    inventoryGroup := r.Group("/api/v1/inventory")
    {
        inventoryGroup.POST("/items", controllers.Inventory.CreateItem)
        inventoryGroup.GET("/items/:id", controllers.Inventory.GetItem)
        inventoryGroup.PUT("/items/:id", controllers.Inventory.UpdateItem)
        inventoryGroup.DELETE("/items/:id", controllers.Inventory.DeleteItem)
        inventoryGroup.GET("/items", controllers.Inventory.ListItems)
    }
}
```

#### 步骤9: 配置依赖注入

```go
// cmd/server/wire.go
//go:build wireinject
// +build wireinject

package main

import (
    "github.com/google/wire"
    // ... 其他导入
    "your-project/internal/domain/inventory/service"
    "your-project/internal/infrastructure/database/repositories"
)

func initializeApp() (*Application, error) {
    wire.Build(
        // ... 现有的providers
        
        // 新增库存模块
        repositories.NewItemRepository,              // 仓储实现
        service.NewInventoryService,                // 领域服务
        services.NewInventoryAppService,            // 应用服务
        controllers.NewInventoryController,          // 控制器
    )
    return &Application{}, nil
}
```

#### 步骤10: 生成Wire代码并测试

```bash
# 生成依赖注入代码
make wire

# 或直接运行
wire gen ./cmd/server

# 启动服务测试
make dev

# 测试API
curl -X POST http://localhost:8080/api/v1/inventory/items \
  -H "Content-Type: application/json" \
  -d '{
    "sku": "ITEM001",
    "name": "Test Item",
    "quantity": 100
  }'
```

---

### 2. 扩展现有业务领域 | Extend Existing Domain

适用场景: 在现有模块添加新功能

#### 示例: 为Machine领域添加维护记录功能

```go
// 1. 添加新实体
// internal/domain/machine/entity/maintenance_record.go
type MaintenanceRecord struct {
    ID          string
    MachineID   string
    Type        string    // "preventive", "corrective"
    Description string
    PerformedAt time.Time
    PerformedBy string
}

// 2. 扩展仓储接口
// internal/domain/machine/repository/maintenance_repository.go
type MaintenanceRepository interface {
    Create(ctx context.Context, record *entity.MaintenanceRecord) error
    FindByMachineID(ctx context.Context, machineID string) ([]*entity.MaintenanceRecord, error)
}

// 3. 添加领域服务方法
// internal/domain/machine/service/machine_service.go
func (s *MachineService) RecordMaintenance(
    ctx context.Context,
    machineID string,
    maintenanceType string,
    description string,
) error {
    record := &entity.MaintenanceRecord{
        ID:          uuid.New().String(),
        MachineID:   machineID,
        Type:        maintenanceType,
        Description: description,
        PerformedAt: time.Now(),
    }
    return s.maintenanceRepo.Create(ctx, record)
}

// 4. 添加API端点
// internal/infrastructure/http/controllers/machine_controller.go
func (c *MachineController) RecordMaintenance(ctx *gin.Context) {
    // ... 处理逻辑
}
```

---

### 3. 添加新的外部集成 | Add External Integration

适用场景: 集成新的第三方系统

#### 示例: 集成ERP系统

```go
// 1. 定义客户端接口
// internal/infrastructure/external/erp/client.go
package erp

type Client interface {
    SyncInventory(ctx context.Context, items []Item) error
    GetOrders(ctx context.Context, startDate, endDate time.Time) ([]Order, error)
}

// 2. 实现客户端
type clientImpl struct {
    baseURL    string
    apiKey     string
    httpClient *http.Client
}

func NewClient(baseURL, apiKey string) Client {
    return &clientImpl{
        baseURL:    baseURL,
        apiKey:     apiKey,
        httpClient: &http.Client{Timeout: 30 * time.Second},
    }
}

func (c *clientImpl) SyncInventory(ctx context.Context, items []Item) error {
    // 实现同步逻辑
    req, err := http.NewRequestWithContext(ctx, "POST", 
        c.baseURL+"/api/inventory/sync", 
        toJSON(items))
    if err != nil {
        return err
    }
    
    req.Header.Set("Authorization", "Bearer "+c.apiKey)
    req.Header.Set("Content-Type", "application/json")
    
    resp, err := c.httpClient.Do(req)
    if err != nil {
        return err
    }
    defer resp.Body.Close()
    
    if resp.StatusCode != http.StatusOK {
        return fmt.Errorf("sync failed: %d", resp.StatusCode)
    }
    
    return nil
}

// 3. 在应用服务中使用
// internal/application/services/integration_service.go
type IntegrationService struct {
    erpClient erp.Client
}

func (s *IntegrationService) SyncToERP(ctx context.Context) error {
    // 获取库存数据
    items, err := s.getInventoryItems(ctx)
    if err != nil {
        return err
    }
    
    // 同步到ERP
    return s.erpClient.SyncInventory(ctx, items)
}
```

---

### 4. 添加自定义中间件 | Add Custom Middleware

适用场景: 实现横切关注点 (日志、认证、限流等)

#### 示例: IP白名单中间件

```go
// internal/infrastructure/http/middleware/ip_whitelist.go
package middleware

import (
    "github.com/gin-gonic/gin"
    "net/http"
)

// IPWhitelist IP白名单中间件
func IPWhitelist(allowedIPs []string) gin.HandlerFunc {
    // 将允许的IP转为map以提高查找效率
    ipMap := make(map[string]bool)
    for _, ip := range allowedIPs {
        ipMap[ip] = true
    }
    
    return func(c *gin.Context) {
        clientIP := c.ClientIP()
        
        // 检查IP是否在白名单中
        if !ipMap[clientIP] {
            c.JSON(http.StatusForbidden, gin.H{
                "error": "Access denied: IP not in whitelist",
            })
            c.Abort()
            return
        }
        
        c.Next()
    }
}

// 使用示例:
// router.Use(middleware.IPWhitelist([]string{"192.168.1.100", "10.0.0.1"}))
```

#### 示例: 请求限流中间件

```go
// internal/infrastructure/http/middleware/rate_limiter.go
package middleware

import (
    "github.com/gin-gonic/gin"
    "golang.org/x/time/rate"
    "net/http"
    "sync"
)

// RateLimiter 限流中间件
func RateLimiter(requestsPerSecond int, burst int) gin.HandlerFunc {
    // 为每个IP创建独立的限流器
    limiters := make(map[string]*rate.Limiter)
    mu := &sync.Mutex{}
    
    return func(c *gin.Context) {
        clientIP := c.ClientIP()
        
        mu.Lock()
        limiter, exists := limiters[clientIP]
        if !exists {
            limiter = rate.NewLimiter(rate.Limit(requestsPerSecond), burst)
            limiters[clientIP] = limiter
        }
        mu.Unlock()
        
        if !limiter.Allow() {
            c.JSON(http.StatusTooManyRequests, gin.H{
                "error": "Rate limit exceeded",
            })
            c.Abort()
            return
        }
        
        c.Next()
    }
}

// 使用示例:
// router.Use(middleware.RateLimiter(100, 200)) // 100 req/s, burst 200
```

---

### 5. 自定义验证规则 | Custom Validation Rules

适用场景: 业务特定的数据验证

```go
// pkg/validator/custom_validators.go
package validator

import (
    "github.com/go-playground/validator/v10"
    "regexp"
)

// RegisterCustomValidators 注册自定义验证器
func RegisterCustomValidators(v *validator.Validate) {
    // SKU格式验证
    v.RegisterValidation("sku", validateSKU)
    
    // 中国手机号验证
    v.RegisterValidation("phone_cn", validateChinesePhone)
    
    // 工作日验证
    v.RegisterValidation("weekday", validateWeekday)
}

// validateSKU SKU格式: ABC-12345
func validateSKU(fl validator.FieldLevel) bool {
    sku := fl.Field().String()
    matched, _ := regexp.MatchString(`^[A-Z]{3}-\d{5}$`, sku)
    return matched
}

// validateChinesePhone 中国手机号
func validateChinesePhone(fl validator.FieldLevel) bool {
    phone := fl.Field().String()
    matched, _ := regexp.MatchString(`^1[3-9]\d{9}$`, phone)
    return matched
}

// validateWeekday 工作日 (1-5)
func validateWeekday(fl validator.FieldLevel) bool {
    day := fl.Field().Int()
    return day >= 1 && day <= 5
}

// 使用示例:
type CreateItemRequest struct {
    SKU     string `json:"sku" validate:"required,sku"`
    Phone   string `json:"phone" validate:"required,phone_cn"`
    PickDay int    `json:"pick_day" validate:"required,weekday"`
}
```

---

## 📝 开发最佳实践 | Development Best Practices

### 1. 领域模型设计原则

- **富领域模型**: 实体应包含业务逻辑,不只是数据容器
- **单一职责**: 每个实体只负责一个业务概念
- **不变性**: 尽可能使用值对象和不可变数据
- **验证**: 实体创建时必须处于有效状态

### 2. 依赖注入原则

- **接口隔离**: 只依赖需要的接口方法
- **构造函数注入**: 使用构造函数注入依赖
- **Wire生成**: 使用Wire自动生成依赖注入代码

### 3. 错误处理原则

- **自定义错误**: 使用pkg/errors包定义业务错误
- **错误包装**: 使用fmt.Errorf("%w", err)包装错误
- **日志记录**: 在服务层记录错误日志

### 4. 测试策略

- **单元测试**: 测试领域服务和实体
- **集成测试**: 测试仓储实现和API
- **Mock**: 使用gomock生成mock对象

---

## 🔧 开发工具 | Development Tools

### 代码生成

```bash
# 生成Wire依赖注入代码
make wire

# 生成Swagger API文档
make swagger

# 生成Mock对象 (需要安装mockgen)
go install github.com/golang/mock/mockgen@latest
mockgen -source=internal/domain/inventory/repository/item_repository.go \
  -destination=internal/testing/mocks/mock_item_repository.go
```

### 代码检查

```bash
# 运行linter
make lint

# 格式化代码
make fmt

# 代码审查
make vet
```

---

## 📚 参考资源 | References

- [架构设计](../architecture/README.md) - DDD架构详解
- [扩展点文档](extension-points.md) - 系统扩展点总览
- [编码规范](coding-standards.md) - Go代码风格指南
- [测试指南](testing.md) - 单元测试和集成测试
- [API文档](../api/rest-api.md) - REST API设计规范

---

**祝开发顺利!** 🚀

如有疑问,请参考其他文档或提交Issue。
