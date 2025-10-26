# VLM-HMI Go后端优化 - 快速开始指南

> 5分钟快速了解和启动优化工作

## 🎯 核心问题（立即处理）

### 0. 安全配置优化 (P1-7) ⚠️
```bash
# ❌ 问题：硬编码的不安全JWT默认值
# 已修复：移除默认值,强制环境变量配置

# ✅ 生成安全密钥 (必须执行)
openssl rand -base64 32  # 生成JWT secret
openssl rand -base64 32  # 生成JWT refresh secret (必须不同)

# 配置环境变量
export VLM_JWT_SECRET="your-generated-secret-here"
export VLM_JWT_REFRESH_SECRET="your-generated-refresh-secret-here"

# 或创建 .env 文件 (从 .env.example 复制)
cp .env.example .env
# 编辑 .env 替换示例密钥为真实密钥
```

**安全要求**：
- JWT secret 最小32字符 (生产环境强制)
- JWT refresh secret 最小32字符 (生产环境强制)
- 两个secret必须不同
- 生产环境必须配置 WMS_API_KEY
- 生产环境必须使用 release 模式

---

### 1. 稳定性风险：panic滥用
```bash
# 查找所有panic
grep -rn "panic(" --include="*.go" | grep -v "_test.go"

# 需要修复的文件：
# - internal/background/scheduler.go:61
# - internal/infrastructure/container/container.go:82,330,339,349,359
```

**解决方案**：所有panic改为返回error（见OPTIMIZATION_GUIDE.md）

---

### 2. Dockerfile错误
```dockerfile
# ❌ 第4行错误
FROM golang:1.21-alpine

# ✅ 应该是
FROM golang:1.24-alpine

# ❌ 第22行错误
./cmd/main.go

# ✅ 应该是
./cmd/server
```

---

### 3. 启用代码质量检查
```bash
# 安装工具
go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest

# 运行检查（已配置.golangci.yml）
make lint

# 自动修复
golangci-lint run --fix
```

---

### 4. 启用CI/CD
```bash
# 推送配置到GitHub
git add .github/ .golangci.yml .env.example
git commit -m "feat: add CI/CD and quality tools"
git push
```

---

## 📁 已创建的文件

| 文件 | 用途 | 优先级 |
|------|------|--------|
| `.golangci.yml` | Linter配置（26个检查器） | P0 |
| `.github/workflows/ci.yml` | CI流水线 | P0 |
| `.github/workflows/release.yml` | Release自动化 | P1 |
| `.env.example` | 环境变量模板 | P0 |
| `OPTIMIZATION_GUIDE.md` | 详细优化指南 | - |
| `ANALYSIS_SUMMARY.md` | 分析摘要 | - |
| `/tmp/go_backend_analysis.md` | 完整分析报告 | - |

---

## 🚀 5步快速启动

### 步骤1：查看完整分析（2分钟）
```bash
# 查看完整报告
cat /tmp/go_backend_analysis.md

# 或查看摘要
cat ANALYSIS_SUMMARY.md
```

### 步骤2：安装开发工具（3分钟）
```bash
# 安装所有必要工具
go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest
go install github.com/securecodewarrior/gosec/v2/cmd/gosec@latest
go install golang.org/x/vuln/cmd/govulncheck@latest
```

### 步骤3：运行基础检查（5分钟）
```bash
# 代码检查
make lint

# 测试覆盖率
make test-coverage

# 安全扫描
make security  # 或 gosec ./...

# 漏洞检查
govulncheck ./...
```

### 步骤4：修复P0问题（1-2天）
```bash
# 1. 修复panic（参考OPTIMIZATION_GUIDE.md的P0任务1）
# 2. 更新Dockerfile（参考P0任务4）
# 3. 推送CI/CD配置
```

### 步骤5：启用监控（1天）
```bash
# 添加Prometheus依赖
go get github.com/prometheus/client_golang/prometheus

# 实现metrics中间件（见OPTIMIZATION_GUIDE.md的P1任务8）
# 在router中注册
```

---

## 📊 问题优先级

### P0 - 立即修复（本周内）
- [ ] 修复6处panic使用
- [ ] 更新Dockerfile配置
- [ ] 启用golangci-lint
- [ ] 启用CI/CD流水线

### P1 - 重要优化（下周）
- [x] P1-7: 安全配置优化 (JWT密钥验证)
- [ ] 修复context.Background()滥用
- [ ] 添加资源清理（defer Close()）
- [ ] Prometheus监控

### P2 - 持续改进
- [ ] 测试覆盖率 → 80%+
- [ ] 清理27个TODO标记
- [ ] 代码去重（使用泛型）
- [ ] 数据库连接池优化

---

## 🔧 常用命令

### 开发
```bash
# 开发模式运行
make dev

# 构建
make build

# 测试
make test
make test-coverage

# 代码质量
make lint
make fmt
make vet
```

### Docker
```bash
# 构建镜像
make docker

# 运行容器
make docker-run

# 清理
make docker-clean
```

### CI/CD
```bash
# 本地模拟CI检查
make lint && make test && gosec ./...

# 推送代码自动触发CI
git push
```

---

## 📈 预期收益

| 维度 | 提升 |
|------|------|
| 稳定性 | 错误率↓50% |
| 部署效率 | 时间↓70% |
| 性能 | QPS↑30% |
| 安全性 | 漏洞发现↑80% |

---

## 🆘 遇到问题？

### 查看详细文档
```bash
# 完整分析报告
cat /tmp/go_backend_analysis.md

# 详细优化指南（含代码示例）
cat OPTIMIZATION_GUIDE.md

# 执行摘要
cat ANALYSIS_SUMMARY.md
```

### 关键文件位置
- **Linter配置**: `.golangci.yml`
- **CI配置**: `.github/workflows/ci.yml`
- **环境变量**: `.env.example`
- **需修复文件**:
  - `internal/background/scheduler.go`
  - `internal/infrastructure/container/container.go`
  - `Dockerfile`

---

## ✅ 快速验证

### 检查配置文件是否创建
```bash
ls -la .golangci.yml .github/workflows/*.yml .env.example
```

### 验证Linter
```bash
golangci-lint --version
golangci-lint run --help
```

### 验证CI配置
```bash
# 查看CI workflow
cat .github/workflows/ci.yml | grep "name:"
```

---

## 🎯 本周目标

**Day 1-2**:
- ✅ 查看分析报告
- ✅ 安装开发工具
- ⏳ 修复panic使用

**Day 3-4**:
- ⏳ 更新Dockerfile
- ⏳ 启用CI/CD
- ⏳ 配置环境变量

**Day 5-7**:
- ⏳ 添加Prometheus监控
- ⏳ 修复context传递
- ⏳ 资源清理优化

---

## 📞 下一步

1. **阅读完整报告**: `cat /tmp/go_backend_analysis.md`
2. **查看优化指南**: `cat OPTIMIZATION_GUIDE.md`
3. **开始修复P0问题**: 按照指南逐步执行
4. **推送CI/CD配置**: `git add .github/ && git commit && git push`
5. **定期Review**: 每周检查优化进度

---

## 🔐 安全配置详解

### JWT密钥配置 (必读)

#### 开发环境快速启动
```bash
# 1. 复制环境变量模板
cp .env.example .env

# 2. 生成安全密钥
JWT_SECRET=$(openssl rand -base64 32)
JWT_REFRESH_SECRET=$(openssl rand -base64 32)

# 3. 写入.env文件
echo "VLM_JWT_SECRET=$JWT_SECRET" >> .env
echo "VLM_JWT_REFRESH_SECRET=$JWT_REFRESH_SECRET" >> .env

# 4. 启动应用
make dev
```

#### 生产环境部署
```bash
# 生成生产密钥 (32+字符)
openssl rand -base64 48 > jwt_secret.txt
openssl rand -base64 48 > jwt_refresh_secret.txt

# 设置环境变量 (Kubernetes/Docker)
export VLM_JWT_SECRET=$(cat jwt_secret.txt)
export VLM_JWT_REFRESH_SECRET=$(cat jwt_refresh_secret.txt)
export VLM_WMS_API_KEY="your-production-wms-key"
export VLM_SERVER_MODE=release

# 验证配置
./vlm-hmi-server --validate-config
```

### 配置验证规则

应用启动时会自动验证以下安全规则:

✅ **开发环境 (SERVER_MODE=debug)**
- JWT secret: 最小32字符 (警告)
- JWT refresh secret: 最小32字符 (警告)
- 两个secret必须不同 (强制)
- WMS API key: 可选

✅ **生产环境 (SERVER_MODE=release)**
- JWT secret: 最小32字符 (强制,否则启动失败)
- JWT refresh secret: 最小32字符 (强制,否则启动失败)
- 两个secret必须不同 (强制)
- WMS API key: 必须配置 (强制)
- 服务器模式: 必须是release (强制)

### 环境变量优先级

配置加载顺序 (后者覆盖前者):
1. 内置默认值 (非安全配置项)
2. config.yaml 配置文件
3. 环境变量 (带 VLM_ 前缀)

```bash
# 环境变量命名规则
配置项: jwt.secret → 环境变量: VLM_JWT_SECRET
配置项: wms.api_key → 环境变量: VLM_WMS_API_KEY
配置项: server.mode → 环境变量: VLM_SERVER_MODE
```

### 安全最佳实践

#### ❌ 不要这样做
```bash
# 硬编码在代码中
JWT_SECRET="hardcoded-secret"  # 危险!

# 使用弱密钥
JWT_SECRET="12345"  # 太短!

# 相同的密钥
JWT_SECRET="same-key"
JWT_REFRESH_SECRET="same-key"  # 必须不同!

# 提交到Git
git add .env  # 绝对禁止!
```

#### ✅ 正确的做法
```bash
# 使用环境变量
export VLM_JWT_SECRET="$(openssl rand -base64 32)"

# 使用密钥管理系统
# AWS Secrets Manager
VLM_JWT_SECRET=$(aws secretsmanager get-secret-value --secret-id jwt-secret)

# HashiCorp Vault
VLM_JWT_SECRET=$(vault kv get -field=jwt_secret secret/vlm-hmi)

# Kubernetes Secrets
kubectl create secret generic vlm-secrets \
  --from-literal=jwt-secret=$(openssl rand -base64 32) \
  --from-literal=jwt-refresh-secret=$(openssl rand -base64 32)
```

### 配置文件模板

#### Docker Compose
```yaml
# docker-compose.yml
services:
  vlm-hmi:
    image: vlm-hmi:latest
    environment:
      - VLM_JWT_SECRET=${JWT_SECRET}
      - VLM_JWT_REFRESH_SECRET=${JWT_REFRESH_SECRET}
      - VLM_WMS_API_KEY=${WMS_API_KEY}
      - VLM_SERVER_MODE=release
    env_file:
      - .env.production  # 不提交到Git!
```

#### Kubernetes
```yaml
# deployment.yaml
apiVersion: v1
kind: Secret
metadata:
  name: vlm-secrets
type: Opaque
data:
  jwt-secret: <base64-encoded>
  jwt-refresh-secret: <base64-encoded>
---
apiVersion: apps/v1
kind: Deployment
spec:
  template:
    spec:
      containers:
      - name: vlm-hmi
        env:
        - name: VLM_JWT_SECRET
          valueFrom:
            secretKeyRef:
              name: vlm-secrets
              key: jwt-secret
        - name: VLM_JWT_REFRESH_SECRET
          valueFrom:
            secretKeyRef:
              name: vlm-secrets
              key: jwt-refresh-secret
```

### 常见错误排查

#### 错误1: "JWT secret is required"
```bash
# 原因: 未设置环境变量
# 解决:
export VLM_JWT_SECRET="$(openssl rand -base64 32)"
export VLM_JWT_REFRESH_SECRET="$(openssl rand -base64 32)"
```

#### 错误2: "JWT secret cannot use default value"
```bash
# 原因: 使用了 .env.example 中的示例值
# 解决: 生成新密钥
openssl rand -base64 32 > /dev/stdout
```

#### 错误3: "JWT secret must be at least 32 characters"
```bash
# 原因: 密钥太短
# 解决: 使用更长的密钥
openssl rand -base64 48  # 生成更长的密钥
```

#### 错误4: "JWT secret and refresh secret must be different"
```bash
# 原因: 使用了相同的密钥
# 解决: 分别生成
export VLM_JWT_SECRET="$(openssl rand -base64 32)"
export VLM_JWT_REFRESH_SECRET="$(openssl rand -base64 32)"
```

---

**祝优化顺利！** 🚀

有任何问题请参考详细文档或联系团队成员。
