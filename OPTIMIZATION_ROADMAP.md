# VLM HMI Go Backend - 优化路线图

> **基于对现有代码库的深度分析，Java 功能已 100% 迁移完成**
> 本文档提供系统性的扩展优化建议

---

## 📊 当前系统评估

### 代码库统计
- **总文件数**: 195 个 Go 文件
- **代码总量**: 64,412 行
- **测试覆盖**: 9 个测试文件 (**4.6%** - ⚠️ 严重不足)
- **最大文件**: `warehouse_handler.go` (1,643行 - 需要拆分)
- **TODO注释**: 16 个待完成项

### 架构评分

| 维度 | 评分 | 说明 |
|------|------|------|
| **架构设计** | ⭐⭐⭐⭐⭐ | DDD + CQRS + Event Sourcing 完整实现 |
| **代码质量** | ⭐⭐⭐⭐ | 良好的分层和命名规范 |
| **测试覆盖** | ⭐ | 仅 4.6%，急需提升 |
| **性能优化** | ⭐⭐⭐ | 有基础优化，缺少深度调优 |
| **可观测性** | ⭐⭐ | 基础监控存在，缺少 metrics/tracing |
| **安全性** | ⭐⭐⭐⭐ | 完善的认证鉴权，需要加固 |
| **文档完整性** | ⭐⭐ | 代码文档齐全，缺少 API 文档和部署文档 |

---

## 🎯 优化建议（按优先级分级）

### 🔴 P0 - 紧急（1-2周内必须完成）

#### 1. **测试覆盖率提升至 70%+**
**问题**: 195 文件仅 9 个测试，无法保证代码质量

**行动计划**:
```bash
# 第一周：核心业务逻辑
测试目标: 30% 覆盖率
- authentication_service_test.go
- user_management_service_test.go
- warehouse_service_test.go
- plc_monitoring_service_test.go
- instruction_processing_service_test.go

# 第二周：领域服务 + Repository
测试目标: 50% 覆盖率
- domain/*/service/*_test.go
- persistence/gorm/*_test.go

# 第三-四周：Handler + 集成测试
测试目标: 70%+ 覆盖率
- handlers/*_test.go
- integration tests
```

**技术栈**:
```go
// 推荐测试工具组合
- github.com/stretchr/testify  // 断言 + Mock
- github.com/DATA-DOG/go-sqlmock // 数据库 Mock
- github.com/h2non/gock         // HTTP Mock
- github.com/golang/mock        // 接口 Mock 生成
```

**示例测试**:
```go
// internal/application/services/authentication_service_test.go
package services_test

import (
    "context"
    "testing"
    "time"

    "github.com/stretchr/testify/assert"
    "github.com/stretchr/testify/mock"

    "go-backend/internal/application/services"
    "go-backend/internal/domain/core/entity"
)

// Mock repositories
type MockUserRepository struct {
    mock.Mock
}

func (m *MockUserRepository) FindByUsername(ctx context.Context, username string) (*entity.User, error) {
    args := m.Called(ctx, username)
    if args.Get(0) == nil {
        return nil, args.Error(1)
    }
    return args.Get(0).(*entity.User), args.Error(1)
}

func TestAuthenticationService_Login(t *testing.T) {
    // Setup
    mockUserRepo := new(MockUserRepository)
    mockSessionRepo := new(MockSessionRepository)
    mockLogRepo := new(MockOperationLogRepository)
    mockLogger := new(MockLogger)
    mockEventBus := new(MockEventPublisher)

    service := services.NewAuthenticationService(
        mockLogger, mockEventBus,
        mockUserRepo, mockSessionRepo, mockLogRepo,
    )

    ctx := context.Background()

    t.Run("successful login with valid credentials", func(t *testing.T) {
        // Given
        expectedUser := &entity.User{
            ID: 1,
            Username: "admin",
            Password: "$2a$10$hashedpassword", // bcrypt hash
            Status: "active",
        }

        mockUserRepo.On("FindByUsername", ctx, "admin").Return(expectedUser, nil)
        mockSessionRepo.On("Create", mock.Anything, mock.Anything).Return(nil)
        mockLogRepo.On("Create", mock.Anything, mock.Anything).Return(nil)

        cmd := &services.LoginCommand{
            Username: "admin",
            Password: "password123",
            IPAddress: "127.0.0.1",
            UserAgent: "test-agent",
        }

        // When
        result, err := service.Login(ctx, cmd)

        // Then
        assert.NoError(t, err)
        assert.NotNil(t, result)
        assert.NotEmpty(t, result.SessionToken)
        assert.Equal(t, expectedUser.ID, result.User.ID)

        mockUserRepo.AssertExpectations(t)
        mockSessionRepo.AssertExpectations(t)
    })

    t.Run("failed login with invalid password", func(t *testing.T) {
        // Given
        expectedUser := &entity.User{
            ID: 1,
            Username: "admin",
            Password: "$2a$10$hashedpassword",
            Status: "active",
        }

        mockUserRepo.On("FindByUsername", ctx, "admin").Return(expectedUser, nil)

        cmd := &services.LoginCommand{
            Username: "admin",
            Password: "wrongpassword",
            IPAddress: "127.0.0.1",
        }

        // When
        result, err := service.Login(ctx, cmd)

        // Then
        assert.Error(t, err)
        assert.Nil(t, result)
        assert.Contains(t, err.Error(), "invalid credentials")
    })

    t.Run("failed login with inactive user", func(t *testing.T) {
        // 测试非活跃用户登录
    })

    t.Run("failed login with non-existent user", func(t *testing.T) {
        // 测试不存在的用户
    })
}
```

**集成测试示例**:
```go
// tests/integration/auth_integration_test.go
package integration_test

import (
    "bytes"
    "encoding/json"
    "net/http"
    "net/http/httptest"
    "testing"

    "github.com/stretchr/testify/assert"
    "gorm.io/gorm"
)

func TestAuthIntegration(t *testing.T) {
    // Setup test database
    db := setupTestDB(t)
    defer cleanupTestDB(t, db)

    // Setup test server
    router := setupTestRouter(t, db)

    t.Run("complete login flow", func(t *testing.T) {
        // 1. Register user
        registerPayload := map[string]interface{}{
            "username": "testuser",
            "password": "Test1234!",
            "email": "test@example.com",
        }
        body, _ := json.Marshal(registerPayload)

        req := httptest.NewRequest("POST", "/v2/auth/register", bytes.NewBuffer(body))
        req.Header.Set("Content-Type", "application/json")
        w := httptest.NewRecorder()

        router.ServeHTTP(w, req)
        assert.Equal(t, http.StatusOK, w.Code)

        // 2. Login
        loginPayload := map[string]interface{}{
            "username": "testuser",
            "password": "Test1234!",
        }
        body, _ = json.Marshal(loginPayload)

        req = httptest.NewRequest("POST", "/v2/auth/login", bytes.NewBuffer(body))
        req.Header.Set("Content-Type", "application/json")
        w = httptest.NewRecorder()

        router.ServeHTTP(w, req)
        assert.Equal(t, http.StatusOK, w.Code)

        var loginResp map[string]interface{}
        json.Unmarshal(w.Body.Bytes(), &loginResp)
        token := loginResp["data"].(map[string]interface{})["session_token"].(string)
        assert.NotEmpty(t, token)

        // 3. Access protected resource
        req = httptest.NewRequest("GET", "/v2/users/me", nil)
        req.Header.Set("Authorization", "Bearer "+token)
        w = httptest.NewRecorder()

        router.ServeHTTP(w, req)
        assert.Equal(t, http.StatusOK, w.Code)
    })
}
```

---

#### 2. **完善可观测性体系**
**问题**: 缺少 Prometheus Metrics 和 OpenTelemetry Tracing

**实现方案**:

**A. Prometheus Metrics 集成**

```go
// internal/infrastructure/metrics/prometheus.go
package metrics

import (
    "time"

    "github.com/prometheus/client_golang/prometheus"
    "github.com/prometheus/client_golang/prometheus/promauto"
)

var (
    // HTTP metrics
    HTTPRequestsTotal = promauto.NewCounterVec(
        prometheus.CounterOpts{
            Name: "vlm_http_requests_total",
            Help: "Total number of HTTP requests",
        },
        []string{"method", "path", "status"},
    )

    HTTPRequestDuration = promauto.NewHistogramVec(
        prometheus.HistogramOpts{
            Name: "vlm_http_request_duration_seconds",
            Help: "HTTP request duration in seconds",
            Buckets: prometheus.DefBuckets,
        },
        []string{"method", "path"},
    )

    // Business metrics
    PLCTasksTotal = promauto.NewCounterVec(
        prometheus.CounterOpts{
            Name: "vlm_plc_tasks_total",
            Help: "Total number of PLC tasks",
        },
        []string{"task_type", "status"},
    )

    PLCTaskDuration = promauto.NewHistogramVec(
        prometheus.HistogramOpts{
            Name: "vlm_plc_task_duration_seconds",
            Help: "PLC task execution duration",
            Buckets: []float64{0.1, 0.5, 1, 2, 5, 10, 30},
        },
        []string{"task_type"},
    )

    DatabaseQueriesTotal = promauto.NewCounterVec(
        prometheus.CounterOpts{
            Name: "vlm_database_queries_total",
            Help: "Total number of database queries",
        },
        []string{"operation", "table"},
    )

    ActiveConnections = promauto.NewGauge(
        prometheus.GaugeOpts{
            Name: "vlm_active_connections",
            Help: "Current number of active connections",
        },
    )

    TrayQueueSize = promauto.NewGauge(
        prometheus.GaugeOpts{
            Name: "vlm_tray_queue_size",
            Help: "Current size of tray queue",
        },
    )
)

// RecordHTTPRequest records HTTP request metrics
func RecordHTTPRequest(method, path string, status int, duration time.Duration) {
    HTTPRequestsTotal.WithLabelValues(method, path, strconv.Itoa(status)).Inc()
    HTTPRequestDuration.WithLabelValues(method, path).Observe(duration.Seconds())
}

// RecordPLCTask records PLC task metrics
func RecordPLCTask(taskType, status string, duration time.Duration) {
    PLCTasksTotal.WithLabelValues(taskType, status).Inc()
    PLCTaskDuration.WithLabelValues(taskType).Observe(duration.Seconds())
}
```

**Prometheus 中间件**:
```go
// internal/infrastructure/http/middleware/prometheus.go
package middleware

import (
    "strconv"
    "time"

    "github.com/gin-gonic/gin"
    "go-backend/internal/infrastructure/metrics"
)

func PrometheusMiddleware() gin.HandlerFunc {
    return func(c *gin.Context) {
        start := time.Now()
        path := c.Request.URL.Path
        method := c.Request.Method

        c.Next()

        status := c.Writer.Status()
        duration := time.Since(start)

        metrics.RecordHTTPRequest(method, path, status, duration)
    }
}
```

**暴露 Metrics 端点**:
```go
// cmd/server/main.go
import (
    "github.com/prometheus/client_golang/prometheus/promhttp"
)

func setupRouter() *gin.Engine {
    r := gin.Default()

    // Prometheus metrics endpoint
    r.GET("/metrics", gin.WrapH(promhttp.Handler()))

    // ... 其他路由

    return r
}
```

**B. OpenTelemetry Tracing 集成**

```go
// internal/infrastructure/tracing/tracer.go
package tracing

import (
    "context"

    "go.opentelemetry.io/otel"
    "go.opentelemetry.io/otel/exporters/jaeger"
    "go.opentelemetry.io/otel/sdk/resource"
    tracesdk "go.opentelemetry.io/otel/sdk/trace"
    semconv "go.opentelemetry.io/otel/semconv/v1.4.0"
)

func InitTracer(serviceName, jaegerEndpoint string) (*tracesdk.TracerProvider, error) {
    // Create Jaeger exporter
    exp, err := jaeger.New(jaeger.WithCollectorEndpoint(jaeger.WithEndpoint(jaegerEndpoint)))
    if err != nil {
        return nil, err
    }

    tp := tracesdk.NewTracerProvider(
        tracesdk.WithBatcher(exp),
        tracesdk.WithResource(resource.NewWithAttributes(
            semconv.SchemaURL,
            semconv.ServiceNameKey.String(serviceName),
        )),
    )

    otel.SetTracerProvider(tp)
    return tp, nil
}

// StartSpan starts a new span
func StartSpan(ctx context.Context, spanName string) (context.Context, trace.Span) {
    tracer := otel.Tracer("vlm-hmi")
    return tracer.Start(ctx, spanName)
}
```

**Tracing 中间件**:
```go
// internal/infrastructure/http/middleware/tracing.go
package middleware

import (
    "github.com/gin-gonic/gin"
    "go.opentelemetry.io/contrib/instrumentation/github.com/gin-gonic/gin/otelgin"
)

func TracingMiddleware(serviceName string) gin.HandlerFunc {
    return otelgin.Middleware(serviceName)
}
```

**在业务代码中使用 Tracing**:
```go
// internal/application/services/warehouse_service.go
func (s *WarehouseService) ExecuteInboundTask(ctx context.Context, cmd *ExecuteInboundCommand) (*entity.PLCTask, error) {
    ctx, span := tracing.StartSpan(ctx, "WarehouseService.ExecuteInboundTask")
    defer span.End()

    span.SetAttributes(
        attribute.String("tray_code", cmd.TrayCode),
        attribute.String("grid_code", cmd.TargetGridCode),
    )

    // Business logic...

    span.AddEvent("PLC task created", trace.WithAttributes(
        attribute.Int("task_id", int(task.ID)),
    ))

    return task, nil
}
```

**Docker Compose 配置**:
```yaml
# docker-compose.yml
version: '3.8'

services:
  vlm-backend:
    build: .
    ports:
      - "8080:8080"
    environment:
      - JAEGER_ENDPOINT=http://jaeger:14268/api/traces

  prometheus:
    image: prom/prometheus:latest
    ports:
      - "9090:9090"
    volumes:
      - ./prometheus.yml:/etc/prometheus/prometheus.yml
      - prometheus_data:/prometheus
    command:
      - '--config.file=/etc/prometheus/prometheus.yml'

  grafana:
    image: grafana/grafana:latest
    ports:
      - "3000:3000"
    volumes:
      - grafana_data:/var/lib/grafana
    environment:
      - GF_SECURITY_ADMIN_PASSWORD=admin

  jaeger:
    image: jaegertracing/all-in-one:latest
    ports:
      - "16686:16686"  # Jaeger UI
      - "14268:14268"  # Collector HTTP
    environment:
      - COLLECTOR_OTLP_ENABLED=true

volumes:
  prometheus_data:
  grafana_data:
```

**Prometheus 配置**:
```yaml
# prometheus.yml
global:
  scrape_interval: 15s

scrape_configs:
  - job_name: 'vlm-hmi'
    static_configs:
      - targets: ['vlm-backend:8080']
    metrics_path: '/metrics'
```

---

#### 3. **完成 TODO 项并移除技术债务**
**当前**: 16 个 TODO 注释分散在代码中

**清理计划**:
```go
// ❌ 移除这些 TODO
// internal/application/services/plc_monitoring_service.go:318
// TODO: 实现标签历史查询逻辑

// internal/application/services/plc_monitoring_service.go:374
// TODO: 实现值范围验证逻辑

// internal/domain/warehouse/service/plc_service.go
// TODO: 实现真实PLC通信逻辑

// internal/application/services/warehouse_service.go
// TODO: 从数据库查询库位信息
// TODO: 从数据库查询真实数据
// TODO: 从配置或数据库查询实际出口位置
```

**实现建议**:

```go
// ✅ 实现标签历史查询
// internal/application/services/plc_monitoring_service.go

// PLCTagHistory 标签历史表
type PLCTagHistory struct {
    ID        uint      `gorm:"primaryKey"`
    TagID     uint      `gorm:"not null;index:idx_tag_time"`
    TagName   string    `gorm:"size:50;not null"`
    Value     string    `gorm:"type:text"`
    Quality   string    `gorm:"size:32"`
    Timestamp time.Time `gorm:"autoCreateTime;index:idx_tag_time"`
}

func (s *PLCMonitoringService) GetTagHistory(ctx context.Context, tagName string, startTime, endTime time.Time) ([]*PLCTagHistory, error) {
    var history []*PLCTagHistory

    err := s.db.Where("tag_name = ? AND timestamp BETWEEN ? AND ?", tagName, startTime, endTime).
        Order("timestamp DESC").
        Limit(1000).
        Find(&history).Error

    if err != nil {
        return nil, fmt.Errorf("查询标签历史失败: %w", err)
    }

    return history, nil
}

// ✅ 实现值范围验证
func (s *PLCMonitoringService) ValidateTagValue(ctx context.Context, tagName string, value interface{}) (bool, error) {
    tag, err := s.tagRepo.FindByTagName(ctx, tagName)
    if err != nil {
        return false, fmt.Errorf("查询标签失败: %w", err)
    }

    // 转换值为 float64
    var numValue float64
    switch v := value.(type) {
    case int, int32, int64:
        numValue = float64(reflect.ValueOf(v).Int())
    case float32, float64:
        numValue = reflect.ValueOf(v).Float()
    default:
        return true, nil // 非数值类型不验证
    }

    // 检查范围
    if tag.MinValue != nil && numValue < *tag.MinValue {
        return false, fmt.Errorf("值 %.2f 低于最小值 %.2f", numValue, *tag.MinValue)
    }

    if tag.MaxValue != nil && numValue > *tag.MaxValue {
        return false, fmt.Errorf("值 %.2f 超过最大值 %.2f", numValue, *tag.MaxValue)
    }

    return true, nil
}
```

---

### 🟡 P1 - 重要（2-4周内完成）

#### 4. **性能优化与基准测试**

**A. 添加基准测试**

```go
// internal/application/services/warehouse_service_bench_test.go
package services_test

import (
    "context"
    "testing"

    "go-backend/internal/application/services"
)

func BenchmarkWarehouseService_ExecuteInboundTask(b *testing.B) {
    service := setupWarehouseService(b)
    ctx := context.Background()

    cmd := &services.ExecuteInboundCommand{
        TrayCode: "TRAY001",
        TargetGridCode: "A01-01-01",
    }

    b.ResetTimer()
    for i := 0; i < b.N; i++ {
        _, _ = service.ExecuteInboundTask(ctx, cmd)
    }
}

func BenchmarkPLCMonitoringService_BatchUpdateTags(b *testing.B) {
    service := setupPLCService(b)
    ctx := context.Background()

    tags := make(map[string]interface{})
    for i := 0; i < 100; i++ {
        tags[fmt.Sprintf("TAG_%03d", i)] = float64(i)
    }

    cmd := &services.BatchUpdateTagsCommand{
        Tags: tags,
    }

    b.ResetTimer()
    for i := 0; i < b.N; i++ {
        _ = service.BatchUpdateTags(ctx, cmd)
    }
}
```

**B. 数据库查询优化**

```go
// ❌ 当前实现（N+1 查询问题）
func (s *WarehouseService) ListTraysWithDetails(ctx context.Context) ([]*entity.Tray, error) {
    trays, err := s.trayRepo.List(ctx, 0, 100)
    if err != nil {
        return nil, err
    }

    // N+1 问题！每个 tray 单独查询
    for _, tray := range trays {
        grid, _ := s.gridRepo.FindByCode(ctx, tray.GridCode)
        tray.Grid = grid
    }

    return trays, nil
}

// ✅ 优化后（使用 GORM Preload）
func (s *WarehouseService) ListTraysWithDetails(ctx context.Context) ([]*entity.Tray, error) {
    var trays []*entity.Tray

    err := s.db.WithContext(ctx).
        Preload("Grid").
        Preload("Items").
        Limit(100).
        Find(&trays).Error

    return trays, err
}
```

**C. 缓存策略优化**

```go
// internal/infrastructure/cache/redis_cache.go
package cache

import (
    "context"
    "encoding/json"
    "time"

    "github.com/redis/go-redis/v9"
)

type RedisCache struct {
    client *redis.Client
}

func NewRedisCache(addr string) *RedisCache {
    client := redis.NewClient(&redis.Options{
        Addr: addr,
        DB:   0,
    })

    return &RedisCache{client: client}
}

// GetOrSet 获取缓存，如果不存在则执行函数并缓存结果
func (c *RedisCache) GetOrSet(ctx context.Context, key string, ttl time.Duration, fn func() (interface{}, error)) (interface{}, error) {
    // 尝试从缓存获取
    val, err := c.client.Get(ctx, key).Result()
    if err == nil {
        var result interface{}
        json.Unmarshal([]byte(val), &result)
        return result, nil
    }

    // 缓存未命中，执行函数
    result, err := fn()
    if err != nil {
        return nil, err
    }

    // 缓存结果
    data, _ := json.Marshal(result)
    c.client.Set(ctx, key, data, ttl)

    return result, nil
}

// 在服务中使用缓存
func (s *WarehouseService) GetTray(ctx context.Context, trayCode string) (*entity.Tray, error) {
    cacheKey := fmt.Sprintf("tray:%s", trayCode)

    result, err := s.cache.GetOrSet(ctx, cacheKey, 5*time.Minute, func() (interface{}, error) {
        return s.trayRepo.FindByCode(ctx, trayCode)
    })

    if err != nil {
        return nil, err
    }

    return result.(*entity.Tray), nil
}
```

**D. 并发优化**

```go
// ❌ 当前实现（串行处理）
func (s *PLCMonitoringService) BatchUpdateTags(ctx context.Context, cmd *BatchUpdateTagsCommand) error {
    for tagName, value := range cmd.Tags {
        updateCmd := &UpdateTagValueCommand{
            TagName: tagName,
            Value:   value,
        }
        _, _ = s.UpdateTagValue(ctx, updateCmd)
    }
    return nil
}

// ✅ 优化后（并发处理 + errgroup）
import (
    "golang.org/x/sync/errgroup"
)

func (s *PLCMonitoringService) BatchUpdateTags(ctx context.Context, cmd *BatchUpdateTagsCommand) error {
    g, ctx := errgroup.WithContext(ctx)
    g.SetLimit(10) // 限制并发数

    for tagName, value := range cmd.Tags {
        tagName, value := tagName, value // 捕获循环变量

        g.Go(func() error {
            updateCmd := &UpdateTagValueCommand{
                TagName: tagName,
                Value:   value,
            }
            _, err := s.UpdateTagValue(ctx, updateCmd)
            return err
        })
    }

    return g.Wait()
}
```

---

#### 5. **API 文档完善**

**Swagger 文档自动生成**:

```bash
# 安装 swag
go install github.com/swaggo/swag/cmd/swag@latest

# 生成文档
swag init -g cmd/server/main.go -o ./api/swagger
```

**完善 Swagger 注释**:

```go
// internal/infrastructure/http/handlers/auth_v2_handler.go

// Login godoc
// @Summary      用户登录
// @Description  用户使用用户名和密码进行登录认证
// @Tags         认证
// @Accept       json
// @Produce      json
// @Param        request  body      LoginV2Request  true  "登录请求"
// @Success      200      {object}  response.Response{data=LoginV2Response}  "登录成功"
// @Failure      400      {object}  response.Response  "请求参数错误"
// @Failure      401      {object}  response.Response  "认证失败"
// @Router       /v2/auth/login [post]
func (h *AuthV2Handler) Login(c *gin.Context) {
    // ...
}
```

**生成 OpenAPI 3.0 文档**:

```go
// cmd/server/main.go
import (
    _ "go-backend/api/swagger" // swagger docs
    swaggerFiles "github.com/swaggo/files"
    ginSwagger "github.com/swaggo/gin-swagger"
)

// @title           VLM HMI Backend API
// @version         2.0
// @description     VLM 垂直升降机 HMI 后端服务 API
// @termsOfService  http://swagger.io/terms/

// @contact.name   API Support
// @contact.email  support@example.com

// @license.name  Apache 2.0
// @license.url   http://www.apache.org/licenses/LICENSE-2.0.html

// @host      localhost:8080
// @BasePath  /

// @securityDefinitions.apikey BearerAuth
// @in header
// @name Authorization
// @description Type "Bearer" followed by a space and JWT token.

func main() {
    r := gin.Default()

    // Swagger endpoint
    r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

    // ...
}
```

访问: `http://localhost:8080/swagger/index.html`

---

#### 6. **安全加固**

**A. 限流和防暴力破解**

```go
// internal/infrastructure/http/middleware/rate_limiter.go
package middleware

import (
    "sync"
    "time"

    "github.com/gin-gonic/gin"
    "golang.org/x/time/rate"
)

type RateLimiter struct {
    mu       sync.RWMutex
    limiters map[string]*rate.Limiter
    rate     rate.Limit
    burst    int
}

func NewRateLimiter(r rate.Limit, b int) *RateLimiter {
    return &RateLimiter{
        limiters: make(map[string]*rate.Limiter),
        rate:     r,
        burst:    b,
    }
}

func (rl *RateLimiter) getLimiter(key string) *rate.Limiter {
    rl.mu.Lock()
    defer rl.mu.Unlock()

    limiter, exists := rl.limiters[key]
    if !exists {
        limiter = rate.NewLimiter(rl.rate, rl.burst)
        rl.limiters[key] = limiter
    }

    return limiter
}

func (rl *RateLimiter) Middleware() gin.HandlerFunc {
    return func(c *gin.Context) {
        // 基于 IP 地址限流
        key := c.ClientIP()
        limiter := rl.getLimiter(key)

        if !limiter.Allow() {
            response.TooManyRequests(c, "Rate limit exceeded")
            c.Abort()
            return
        }

        c.Next()
    }
}

// 使用
func setupRouter() *gin.Engine {
    r := gin.Default()

    // 全局限流：每秒 100 请求，突发 200
    globalLimiter := NewRateLimiter(100, 200)
    r.Use(globalLimiter.Middleware())

    // 登录接口严格限流：每分钟 5 次
    loginLimiter := NewRateLimiter(rate.Every(12*time.Second), 5)
    auth := r.Group("/v2/auth")
    auth.POST("/login", loginLimiter.Middleware(), authHandler.Login)

    return r
}
```

**B. SQL 注入防护（已有 GORM，进一步加固）**

```go
// ✅ 使用参数化查询
func (r *UserRepository) FindByUsernameSecure(ctx context.Context, username string) (*entity.User, error) {
    var user entity.User

    // GORM 自动参数化，安全
    err := r.db.WithContext(ctx).
        Where("username = ?", username).
        First(&user).Error

    if err != nil {
        return nil, err
    }

    return &user, nil
}

// ❌ 避免原始 SQL
func (r *UserRepository) UnsafeFind(username string) (*entity.User, error) {
    // 危险！SQL 注入风险
    query := fmt.Sprintf("SELECT * FROM users WHERE username = '%s'", username)
    // ...
}
```

**C. XSS 防护**

```go
// pkg/sanitizer/sanitizer.go
package sanitizer

import (
    "html"
    "regexp"
    "strings"
)

func SanitizeHTML(input string) string {
    // HTML 实体编码
    return html.EscapeString(input)
}

func SanitizeSQL(input string) string {
    // 移除潜在的 SQL 注入字符
    dangerousChars := regexp.MustCompile(`[;'"\-\-]`)
    return dangerousChars.ReplaceAllString(input, "")
}

func SanitizeFilename(input string) string {
    // 移除路径遍历字符
    input = strings.ReplaceAll(input, "../", "")
    input = strings.ReplaceAll(input, "..\\", "")
    return regexp.MustCompile(`[^a-zA-Z0-9._-]`).ReplaceAllString(input, "")
}
```

**D. CORS 配置优化**

```go
// config.yaml
server:
  cors:
    # 生产环境严格配置
    allow_origins:
      - "https://production-domain.com"
      - "https://app.production-domain.com"
    allow_methods:
      - "GET"
      - "POST"
      - "PUT"
      - "DELETE"
    allow_headers:
      - "Origin"
      - "Content-Type"
      - "Authorization"
    allow_credentials: true
    max_age: 3600
```

---

### 🟢 P2 - 可选（1-2个月内完成）

#### 7. **代码质量提升**

**A. Linter 配置**

```yaml
# .golangci.yml
linters:
  enable:
    - gofmt
    - goimports
    - govet
    - errcheck
    - staticcheck
    - unused
    - gosimple
    - structcheck
    - varcheck
    - ineffassign
    - deadcode
    - typecheck
    - gosec
    - dupl
    - goconst
    - gocyclo
    - misspell
    - unparam
    - nakedret

linters-settings:
  gocyclo:
    min-complexity: 15
  dupl:
    threshold: 100
  goconst:
    min-len: 3
    min-occurrences: 3

issues:
  exclude-rules:
    - path: _test\.go
      linters:
        - dupl
        - gosec
```

**B. 代码重构（大文件拆分）**

```bash
# 当前大文件
warehouse_handler.go   1,643 行  ❌
system_handler.go      1,501 行  ❌
machine_handler.go     1,144 行  ❌

# 重构建议
warehouse_handler/
  ├── inbound.go        (入库相关 ~300行)
  ├── outbound.go       (出库相关 ~300行)
  ├── inventory.go      (盘点相关 ~300行)
  ├── tray.go           (托盘相关 ~300行)
  └── grid.go           (库位相关 ~300行)
```

**C. 添加 Pre-commit Hook**

```bash
# .git/hooks/pre-commit
#!/bin/bash

echo "Running pre-commit checks..."

# Format code
go fmt ./...

# Lint
golangci-lint run

# Run tests
go test ./... -short

if [ $? -ne 0 ]; then
    echo "❌ Pre-commit checks failed"
    exit 1
fi

echo "✅ Pre-commit checks passed"
```

---

#### 8. **部署和运维优化**

**A. 健康检查增强**

```go
// internal/infrastructure/http/handlers/health_handler.go

type HealthStatus struct {
    Status      string                 `json:"status"`
    Version     string                 `json:"version"`
    Uptime      string                 `json:"uptime"`
    Timestamp   time.Time              `json:"timestamp"`
    Checks      map[string]CheckResult `json:"checks"`
}

type CheckResult struct {
    Status   string                 `json:"status"` // healthy, degraded, unhealthy
    Message  string                 `json:"message,omitempty"`
    Duration time.Duration          `json:"duration"`
    Details  map[string]interface{} `json:"details,omitempty"`
}

func (h *HealthHandler) DetailedHealth(c *gin.Context) {
    startTime := time.Now()

    checks := make(map[string]CheckResult)

    // Database check
    dbCheck := h.checkDatabase(c.Request.Context())
    checks["database"] = dbCheck

    // Redis check (if enabled)
    if h.config.Redis.Enabled {
        redisCheck := h.checkRedis(c.Request.Context())
        checks["redis"] = redisCheck
    }

    // PLC connection check
    plcCheck := h.checkPLC(c.Request.Context())
    checks["plc"] = plcCheck

    // WMS connection check
    wmsCheck := h.checkWMS(c.Request.Context())
    checks["wms"] = wmsCheck

    // Determine overall status
    overallStatus := "healthy"
    for _, check := range checks {
        if check.Status == "unhealthy" {
            overallStatus = "unhealthy"
            break
        } else if check.Status == "degraded" && overallStatus != "unhealthy" {
            overallStatus = "degraded"
        }
    }

    status := HealthStatus{
        Status:    overallStatus,
        Version:   h.version,
        Uptime:    time.Since(h.startTime).String(),
        Timestamp: time.Now(),
        Checks:    checks,
    }

    statusCode := http.StatusOK
    if overallStatus == "unhealthy" {
        statusCode = http.StatusServiceUnavailable
    }

    c.JSON(statusCode, status)
}

func (h *HealthHandler) checkDatabase(ctx context.Context) CheckResult {
    start := time.Now()

    db, err := h.db.DB()
    if err != nil {
        return CheckResult{
            Status:   "unhealthy",
            Message:  "Failed to get database connection",
            Duration: time.Since(start),
        }
    }

    if err := db.PingContext(ctx); err != nil {
        return CheckResult{
            Status:   "unhealthy",
            Message:  fmt.Sprintf("Database ping failed: %v", err),
            Duration: time.Since(start),
        }
    }

    stats := db.Stats()

    return CheckResult{
        Status:   "healthy",
        Duration: time.Since(start),
        Details: map[string]interface{}{
            "open_connections": stats.OpenConnections,
            "in_use":          stats.InUse,
            "idle":            stats.Idle,
        },
    }
}
```

**B. Graceful Shutdown**

```go
// cmd/server/main.go

func main() {
    // 初始化应用
    app, err := InitializeApplication()
    if err != nil {
        log.Fatalf("Failed to initialize application: %v", err)
    }

    // 启动 HTTP 服务器
    srv := &http.Server{
        Addr:    fmt.Sprintf(":%d", app.Config.GetInt("server.port")),
        Handler: app.Router,
    }

    // 在 goroutine 中启动服务器
    go func() {
        app.Logger.Info("Starting server", "port", app.Config.GetInt("server.port"))
        if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
            app.Logger.Fatal("Server failed", "error", err)
        }
    }()

    // 等待中断信号
    quit := make(chan os.Signal, 1)
    signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
    <-quit

    app.Logger.Info("Shutting down server...")

    // 优雅关闭，最多等待 30 秒
    ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
    defer cancel()

    // 停止接受新请求
    if err := srv.Shutdown(ctx); err != nil {
        app.Logger.Fatal("Server forced to shutdown", "error", err)
    }

    // 关闭数据库连接
    if db, err := app.DB.DB(); err == nil {
        db.Close()
    }

    // 刷新日志
    if closer, ok := app.Logger.(io.Closer); ok {
        closer.Close()
    }

    app.Logger.Info("Server exited")
}
```

**C. Kubernetes 部署配置**

```yaml
# k8s/deployment.yaml
apiVersion: apps/v1
kind: Deployment
metadata:
  name: vlm-hmi-backend
  labels:
    app: vlm-hmi
spec:
  replicas: 3
  selector:
    matchLabels:
      app: vlm-hmi
  template:
    metadata:
      labels:
        app: vlm-hmi
    spec:
      containers:
      - name: backend
        image: vlm-hmi-backend:latest
        ports:
        - containerPort: 8080
          name: http
        - containerPort: 9090
          name: metrics
        env:
        - name: SERVER_MODE
          value: "release"
        - name: DB_HOST
          valueFrom:
            secretKeyRef:
              name: vlm-secrets
              key: db-host
        livenessProbe:
          httpGet:
            path: /health
            port: 8080
          initialDelaySeconds: 30
          periodSeconds: 10
        readinessProbe:
          httpGet:
            path: /health/ready
            port: 8080
          initialDelaySeconds: 5
          periodSeconds: 5
        resources:
          requests:
            memory: "256Mi"
            cpu: "250m"
          limits:
            memory: "512Mi"
            cpu: "500m"
---
apiVersion: v1
kind: Service
metadata:
  name: vlm-hmi-service
spec:
  selector:
    app: vlm-hmi
  ports:
  - name: http
    port: 80
    targetPort: 8080
  - name: metrics
    port: 9090
    targetPort: 9090
  type: LoadBalancer
```

---

#### 9. **日志优化**

**结构化日志**:

```go
// internal/infrastructure/logging/structured_logger.go
package logging

import (
    "context"
    "os"

    "github.com/sirupsen/logrus"
)

type StructuredLogger struct {
    logger *logrus.Logger
}

func NewStructuredLogger() *StructuredLogger {
    logger := logrus.New()

    logger.SetFormatter(&logrus.JSONFormatter{
        TimestampFormat: "2006-01-02T15:04:05.000Z07:00",
        FieldMap: logrus.FieldMap{
            logrus.FieldKeyTime:  "timestamp",
            logrus.FieldKeyLevel: "level",
            logrus.FieldKeyMsg:   "message",
        },
    })

    logger.SetOutput(os.Stdout)
    logger.SetLevel(logrus.InfoLevel)

    return &StructuredLogger{logger: logger}
}

func (l *StructuredLogger) WithContext(ctx context.Context) *logrus.Entry {
    entry := l.logger.WithFields(logrus.Fields{})

    // 提取上下文信息
    if requestID := ctx.Value("request_id"); requestID != nil {
        entry = entry.WithField("request_id", requestID)
    }

    if userID := ctx.Value("user_id"); userID != nil {
        entry = entry.WithField("user_id", userID)
    }

    if traceID := ctx.Value("trace_id"); traceID != nil {
        entry = entry.WithField("trace_id", traceID)
    }

    return entry
}

// 使用
func (s *WarehouseService) ExecuteInboundTask(ctx context.Context, cmd *ExecuteInboundCommand) (*entity.PLCTask, error) {
    logger := s.logger.WithContext(ctx).WithFields(logrus.Fields{
        "operation":   "ExecuteInboundTask",
        "tray_code":   cmd.TrayCode,
        "grid_code":   cmd.TargetGridCode,
    })

    logger.Info("Starting inbound task")

    // ... 业务逻辑

    logger.WithField("task_id", task.ID).Info("Inbound task completed")

    return task, nil
}
```

---

#### 10. **数据库迁移工具**

```go
// internal/infrastructure/database/migrator.go
package database

import (
    "embed"
    "fmt"

    "github.com/golang-migrate/migrate/v4"
    "github.com/golang-migrate/migrate/v4/database/sqlite3"
    "github.com/golang-migrate/migrate/v4/source/iofs"
    "gorm.io/gorm"
)

//go:embed migrations/*.sql
var migrationsFS embed.FS

func RunMigrations(db *gorm.DB) error {
    sqlDB, err := db.DB()
    if err != nil {
        return fmt.Errorf("failed to get database connection: %w", err)
    }

    driver, err := sqlite3.WithInstance(sqlDB, &sqlite3.Config{})
    if err != nil {
        return fmt.Errorf("failed to create migration driver: %w", err)
    }

    sourceDriver, err := iofs.New(migrationsFS, "migrations")
    if err != nil {
        return fmt.Errorf("failed to create migration source: %w", err)
    }

    m, err := migrate.NewWithInstance("iofs", sourceDriver, "sqlite3", driver)
    if err != nil {
        return fmt.Errorf("failed to create migrator: %w", err)
    }

    if err := m.Up(); err != nil && err != migrate.ErrNoChange {
        return fmt.Errorf("migration failed: %w", err)
    }

    return nil
}
```

---

## 📈 预期效果总结

完成上述优化后，系统将获得：

### 质量提升
- ✅ **测试覆盖率**: 4.6% → 70%+
- ✅ **代码质量**: Linter 通过率 100%
- ✅ **文档完整**: API 文档 + 部署文档 100% 覆盖

### 性能提升
- ✅ **响应时间**: P95 < 100ms (缓存优化)
- ✅ **并发能力**: 支持 1000+ QPS (并发优化)
- ✅ **数据库性能**: N+1 查询消除，查询时间减少 80%

### 可观测性
- ✅ **Metrics**: Prometheus + Grafana 实时监控
- ✅ **Tracing**: Jaeger 分布式追踪
- ✅ **Logging**: 结构化日志 + ELK 集成

### 安全性
- ✅ **限流**: 防暴力破解 + DDoS 防护
- ✅ **XSS/CSRF**: 全面防护
- ✅ **SQL注入**: 参数化查询 100%

### 运维能力
- ✅ **健康检查**: 深度健康检查
- ✅ **优雅关闭**: 零停机部署
- ✅ **K8s支持**: 容器化 + 自动扩缩容

---

## 🛠 工具链推荐

```bash
# 开发工具
golangci-lint   # 代码检查
gosec          # 安全扫描
swag           # API文档生成
mockgen        # Mock生成
migrate        # 数据库迁移

# 测试工具
testify        # 断言 + Mock
go-sqlmock     # 数据库Mock
gock           # HTTP Mock

# 监控工具
prometheus     # Metrics收集
grafana        # 可视化
jaeger         # 分布式追踪
ELK            # 日志聚合

# 部署工具
docker         # 容器化
k8s            # 容器编排
helm           # K8s包管理
```

---

## 📅 实施时间表

```
Week 1-2:  P0 优化 (测试覆盖 + 可观测性 + TODO清理)
Week 3-4:  P1 优化 (性能优化 + API文档 + 安全加固)
Week 5-8:  P2 优化 (代码质量 + 部署优化 + 日志优化)
```

---

**总结**: 当前 Go 后端虽然功能完整、架构优秀，但在**测试覆盖、可观测性、性能优化**三个方面有显著提升空间。按照本路线图实施，可以将系统从"功能完整"提升到"生产就绪"级别。
