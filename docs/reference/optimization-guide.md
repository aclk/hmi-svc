# VLM-HMI Go后端优化指南

## 📋 目录

1. [优先级修复清单](#优先级修复清单)
2. [快速开始](#快速开始)
3. [详细优化步骤](#详细优化步骤)
4. [工具配置](#工具配置)
5. [最佳实践](#最佳实践)

---

## 🎯 优先级修复清单

### P0 - 严重问题（立即修复）

#### 1. 消除panic使用
**文件位置**:
- `internal/background/scheduler.go:61`
- `internal/infrastructure/container/container.go:82,330,339,349,359`

**修复方案**:
```go
// ❌ Before (scheduler.go)
func (s *Scheduler) Register(job Job) {
    s.mu.Lock()
    defer s.mu.Unlock()
    if s.started {
        panic("background scheduler already started; register before Start")
    }
    // ...
}

// ✅ After
func (s *Scheduler) Register(job Job) error {
    s.mu.Lock()
    defer s.mu.Unlock()
    if s.started {
        return fmt.Errorf("background scheduler already started; register before Start")
    }
    s.jobs = append(s.jobs, job)
    s.states[job.Name] = &JobState{}
    return nil
}
```

**验证方法**:
```bash
# 搜索所有panic使用
grep -r "panic(" --include="*.go" | grep -v "_test.go"

# 确保只在main函数和初始化时使用panic
```

---

#### 2. 修正Dockerfile
**问题**: Go版本不匹配，构建路径错误

**修复**:
```dockerfile
# 更新第4行
FROM golang:1.24-alpine AS builder

# 更新第22行
RUN CGO_ENABLED=1 GOOS=linux go build \
    -a -installsuffix cgo \
    -ldflags '-s -w -extldflags "-static"' \
    -o vlm-hmi-backend ./cmd/server
```

**验证**:
```bash
# 测试Docker构建
make docker

# 验证镜像
docker run --rm vlm-hmi-backend:latest --version
```

---

#### 3. 添加Linter配置
已创建 `.golangci.yml`，执行：

```bash
# 安装golangci-lint
go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest

# 运行linter
make lint

# 修复自动可修复的问题
golangci-lint run --fix
```

---

#### 4. 建立CI/CD
已创建 `.github/workflows/ci.yml` 和 `.github/workflows/release.yml`

**激活步骤**:
1. 推送到GitHub仓库
2. 在Settings > Secrets添加需要的密钥
3. 提交代码自动触发CI

---

### P1 - 重要问题（本周完成）

#### 5. 修复Context传递

**问题文件**:
- `internal/application/services/multi_device_service.go`
- `internal/application/services/config_service.go`
- `internal/infrastructure/cache/cache.go`

**修复示例**:
```go
// ❌ Before
func (s *MultiDeviceService) DoSomething() {
    ctx := context.Background()
    s.db.Query(ctx, ...)
}

// ✅ After
func (s *MultiDeviceService) DoSomething(ctx context.Context) error {
    ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
    defer cancel()

    return s.db.Query(ctx, ...)
}
```

**检查工具**:
```bash
# 查找context.Background()使用
grep -r "context.Background()" --include="*.go" | grep -v "_test.go"
```

---

#### 6. 添加资源清理

**检查清单**:
- [ ] 所有HTTP响应体都defer Close()
- [ ] 所有文件都defer Close()
- [ ] 所有数据库行都defer Close()
- [ ] 所有网络连接都defer Close()

**自动检测**:
```bash
# 使用golangci-lint检查
golangci-lint run --enable=bodyclose,sqlclosecheck,rowserrcheck
```

---

#### 7. 环境变量配置
已创建 `.env.example`

**实施步骤**:

1. 更新 `internal/shared/config/config.go`:
```go
func (c *Config) GetJWTSecret() string {
    // 优先环境变量
    if secret := os.Getenv("JWT_SECRET"); secret != "" {
        return secret
    }

    secret := c.viper.GetString("jwt.secret")
    if secret == "" || secret == "change-me" {
        log.Fatal("JWT_SECRET must be set")
    }
    return secret
}
```

2. 生产部署检查:
```bash
# 确保设置了必要的环境变量
required_vars=("JWT_SECRET" "JWT_REFRESH_SECRET" "DATABASE_URL")
for var in "${required_vars[@]}"; do
    if [ -z "${!var}" ]; then
        echo "Error: $var is not set"
        exit 1
    fi
done
```

---

#### 8. 添加Prometheus监控

**新建文件**: `internal/infrastructure/http/middleware/metrics.go`

```go
package middleware

import (
    "strconv"
    "time"

    "github.com/gin-gonic/gin"
    "github.com/prometheus/client_golang/prometheus"
    "github.com/prometheus/client_golang/prometheus/promauto"
)

var (
    httpRequestsTotal = promauto.NewCounterVec(
        prometheus.CounterOpts{
            Name: "http_requests_total",
            Help: "Total HTTP requests",
        },
        []string{"method", "path", "status"},
    )

    httpRequestDuration = promauto.NewHistogramVec(
        prometheus.HistogramOpts{
            Name: "http_request_duration_seconds",
            Help: "HTTP request duration",
            Buckets: prometheus.DefBuckets,
        },
        []string{"method", "path"},
    )
)

func PrometheusMetrics() gin.HandlerFunc {
    return func(c *gin.Context) {
        start := time.Now()
        path := c.FullPath()

        c.Next()

        duration := time.Since(start).Seconds()
        status := strconv.Itoa(c.Writer.Status())

        httpRequestsTotal.WithLabelValues(c.Request.Method, path, status).Inc()
        httpRequestDuration.WithLabelValues(c.Request.Method, path).Observe(duration)
    }
}
```

**在router中注册**:
```go
import "github.com/prometheus/client_golang/prometheus/promhttp"

// 添加到router.go
router.Use(middleware.PrometheusMetrics())
router.GET("/metrics", gin.WrapH(promhttp.Handler()))
```

**更新go.mod**:
```bash
go get github.com/prometheus/client_golang/prometheus
go get github.com/prometheus/client_golang/prometheus/promauto
go get github.com/prometheus/client_golang/prometheus/promhttp
```

---

### P2 - 改进建议（逐步优化）

#### 9. 清理TODO标记

**自动收集TODO**:
```bash
# 生成TODO报告
grep -rn "TODO\|FIXME\|HACK" --include="*.go" | \
    grep -v "_test.go" | \
    awk -F: '{print "- [ ] **"$1":"$2"** - "$3}' > TODO_REPORT.md
```

**创建GitHub Issues**:
```bash
# 使用gh CLI批量创建issues
gh issue create --title "TODO: [描述]" --body "从TODO_REPORT.md提取"
```

---

#### 10. 提升测试覆盖率

**当前状态**: 66.4%
**目标**: 80%+

**策略**:
1. 识别未覆盖的关键路径
```bash
go test -coverprofile=coverage.out ./...
go tool cover -html=coverage.out -o coverage.html
# 在浏览器中打开coverage.html查看
```

2. 优先为以下模块添加测试:
   - 业务逻辑层 (domain/)
   - 应用服务层 (application/services/)
   - 关键中间件 (infrastructure/http/middleware/)

3. 使用表驱动测试模式:
```go
func TestScheduler_Register(t *testing.T) {
    tests := []struct {
        name    string
        started bool
        wantErr bool
    }{
        {"not started", false, false},
        {"already started", true, true},
    }

    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            s := NewScheduler(nil)
            s.started = tt.started
            err := s.Register(Job{Name: "test"})
            if (err != nil) != tt.wantErr {
                t.Errorf("want error %v, got %v", tt.wantErr, err)
            }
        })
    }
}
```

---

#### 11. 代码去重优化

**使用泛型简化container.go**:
```go
// 添加通用泛型方法
func Get[T any](c *Container, name string) (T, error) {
    var zero T
    service, err := c.Get(name)
    if err != nil {
        return zero, err
    }

    typed, ok := service.(T)
    if !ok {
        return zero, fmt.Errorf("service %s type mismatch", name)
    }
    return typed, nil
}

// 简化现有方法
func (c *Container) GetDatabase() (types.Database, error) {
    return Get[types.Database](c, "database")
}
```

---

#### 12. 数据库连接池优化

**更新 `config.yaml`**:
```yaml
database:
  max_open_conns: 100      # 根据CPU核心数调整
  max_idle_conns: 25       # 约为max_open_conns的25%
  conn_max_lifetime: 3600s # 1小时
  conn_max_idle_time: 600s # 10分钟
```

**在database.go中应用**:
```go
func (d *Database) ConfigurePool(cfg *Config) {
    sqlDB, _ := d.DB.DB()

    sqlDB.SetMaxOpenConns(cfg.MaxOpenConns)
    sqlDB.SetMaxIdleConns(cfg.MaxIdleConns)
    sqlDB.SetConnMaxLifetime(cfg.ConnMaxLifetime)
    sqlDB.SetConnMaxIdleTime(cfg.ConnMaxIdleTime)
}
```

---

## 🚀 快速开始

### 第一天：基础设施
```bash
# 1. 设置开发环境
cp .env.example .env
make setup

# 2. 安装工具
go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest
go install github.com/securecodewarrior/gosec/v2/cmd/gosec@latest

# 3. 运行初始检查
make lint
make test-coverage
make security
```

### 第二天：修复P0问题
```bash
# 1. 修复panic使用
# 按照上面的示例修改代码

# 2. 更新Dockerfile
# 已提供完整配置

# 3. 验证构建
make build
make docker
```

### 第三天：CI/CD和监控
```bash
# 1. 推送到GitHub
git add .github/
git commit -m "feat: add CI/CD pipelines"
git push

# 2. 添加Prometheus监控
# 按照P1任务8的步骤操作

# 3. 验证metrics
curl http://localhost:8080/metrics
```

---

## 🛠️ 工具配置

### Pre-commit Hook
创建 `.git/hooks/pre-commit`:
```bash
#!/bin/bash
set -e

echo "Running pre-commit checks..."

# 格式化
make fmt

# Lint
make lint
if [ $? -ne 0 ]; then
    echo "❌ Linting failed"
    exit 1
fi

# 测试
make test
if [ $? -ne 0 ]; then
    echo "❌ Tests failed"
    exit 1
fi

echo "✅ All checks passed"
```

设置可执行权限:
```bash
chmod +x .git/hooks/pre-commit
```

---

### VSCode配置
`.vscode/settings.json`:
```json
{
  "go.lintTool": "golangci-lint",
  "go.lintOnSave": "workspace",
  "go.formatTool": "goimports",
  "go.useLanguageServer": true,
  "go.testFlags": ["-v", "-race"],
  "go.coverOnSave": true,
  "editor.formatOnSave": true,
  "editor.codeActionsOnSave": {
    "source.organizeImports": true
  }
}
```

---

## 📊 监控Dashboard

### Grafana配置
**导入Dashboard JSON**: (保存为 `grafana-dashboard.json`)
```json
{
  "dashboard": {
    "title": "VLM HMI Backend",
    "panels": [
      {
        "title": "Request Rate",
        "targets": [{
          "expr": "rate(http_requests_total[5m])"
        }]
      },
      {
        "title": "P95 Latency",
        "targets": [{
          "expr": "histogram_quantile(0.95, http_request_duration_seconds)"
        }]
      },
      {
        "title": "Error Rate",
        "targets": [{
          "expr": "rate(http_requests_total{status=~\"5..\"}[5m])"
        }]
      }
    ]
  }
}
```

### Prometheus配置
`prometheus.yml`:
```yaml
global:
  scrape_interval: 15s

scrape_configs:
  - job_name: 'vlm-hmi-backend'
    static_configs:
      - targets: ['localhost:8080']
    metrics_path: '/metrics'
```

---

## ✅ 验证清单

### 代码质量
- [ ] 所有panic已替换为error返回
- [ ] golangci-lint无错误
- [ ] gosec安全扫描通过
- [ ] 测试覆盖率 >= 80%

### DevOps
- [ ] CI/CD流水线正常运行
- [ ] Docker镜像构建成功
- [ ] 环境变量配置完整
- [ ] Pre-commit hooks启用

### 监控
- [ ] Prometheus metrics可访问
- [ ] Grafana Dashboard配置
- [ ] 告警规则设置
- [ ] 日志聚合配置

### 安全
- [ ] JWT密钥强度足够（>32字符）
- [ ] 敏感配置使用环境变量
- [ ] 依赖漏洞扫描通过
- [ ] 无SQL注入风险

---

## 📈 性能基准

### 建立基线
```bash
# 运行基准测试
go test -bench=. -benchmem -cpuprofile=cpu.prof -memprofile=mem.prof ./...

# 分析CPU profile
go tool pprof -http=:8081 cpu.prof

# 分析内存profile
go tool pprof -http=:8082 mem.prof
```

### 压力测试
使用 `wrk` 或 `ab`:
```bash
# 安装wrk
brew install wrk  # macOS
sudo apt install wrk  # Ubuntu

# 测试API性能
wrk -t12 -c400 -d30s http://localhost:8080/health

# 查看结果
# Requests/sec: 目标 >= 10000
# Latency P95: 目标 < 100ms
```

---

## 🎯 下一步行动

### 本周（P0+P1）
1. [ ] Day 1: 修复panic，更新Dockerfile
2. [ ] Day 2: 添加CI/CD，配置golangci-lint
3. [ ] Day 3: 修复context传递，添加资源清理
4. [ ] Day 4: 环境变量配置，安全加固
5. [ ] Day 5: 添加Prometheus监控

### 下周（P2）
1. [ ] 提升测试覆盖率到80%
2. [ ] 清理所有TODO标记
3. [ ] 代码去重优化
4. [ ] 数据库连接池调优

### 持续优化
- 每周review CI/CD报告
- 每月更新依赖版本
- 季度性能基准测试
- 定期安全审计

---

## 📚 参考资源

- [Effective Go](https://golang.org/doc/effective_go)
- [Go Code Review Comments](https://github.com/golang/go/wiki/CodeReviewComments)
- [golangci-lint Linters](https://golangci-lint.run/usage/linters/)
- [Prometheus Best Practices](https://prometheus.io/docs/practices/naming/)
- [GitHub Actions Documentation](https://docs.github.com/en/actions)

---

**维护者**: VLM-HMI开发团队
**最后更新**: 2025-10-06
**版本**: 1.0.0
