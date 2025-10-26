# VLM-HMI 安全配置指南

## 概述

本文档详细说明了 VLM-HMI Go 后端的安全配置优化,包括 JWT 密钥管理、环境变量配置和生产环境安全要求。

## 🔐 安全配置优化 (P1-7)

### 问题修复

#### ❌ 修复前的问题

1. **硬编码的不安全默认值**
   ```go
   // ❌ 不安全 - 有默认值
   viper.SetDefault("jwt.secret", "your-secret-key")
   viper.SetDefault("jwt.refresh_secret", "your-refresh-secret")
   ```

2. **弱验证逻辑**
   - 只检查是否为默认值
   - 没有检查 refresh_secret
   - 没有检查最小密钥长度
   - 生产环境没有强制要求

3. **环境变量不一致**
   - .env.example 缺少 VLM_ 前缀
   - 没有密钥生成指导

#### ✅ 修复后的改进

1. **移除不安全的默认值**
   ```go
   // ✅ 安全 - 无默认值,强制环境变量
   // jwt.secret 和 jwt.refresh_secret 必须通过环境变量提供
   viper.SetDefault("jwt.expiration", "24h")
   viper.SetDefault("jwt.refresh_expiration", "168h")
   viper.SetDefault("jwt.issuer", "vlm-hmi")
   ```

2. **增强配置验证**
   - ✅ 检查 JWT secret 是否存在
   - ✅ 检查 JWT refresh_secret 是否存在
   - ✅ 检查密钥是否使用不安全的默认值
   - ✅ 开发环境: 最小32字符 (警告)
   - ✅ 生产环境: 最小32字符 (强制,否则启动失败)
   - ✅ 确保两个密钥不相同
   - ✅ 生产环境必须配置 WMS API key
   - ✅ 生产环境必须使用 release 模式

3. **完善的文档和工具**
   - ✅ .env.example 添加详细的安全说明
   - ✅ 提供密钥生成命令示例
   - ✅ 自动化设置脚本 (scripts/setup-dev-env.sh)
   - ✅ QUICK_START.md 添加安全配置章节

## 配置验证规则

### 开发环境 (SERVER_MODE=debug)

| 配置项 | 要求 | 不满足时行为 |
|--------|------|------------|
| JWT Secret | 建议 ≥32 字符 | ⚠️ 警告 |
| JWT Refresh Secret | 建议 ≥32 字符 | ⚠️ 警告 |
| 两个密钥不同 | 强制 | ❌ 启动失败 |
| WMS API Key | 可选 | - |

### 生产环境 (SERVER_MODE=release)

| 配置项 | 要求 | 不满足时行为 |
|--------|------|------------|
| JWT Secret | 强制 ≥32 字符 | ❌ 启动失败 |
| JWT Refresh Secret | 强制 ≥32 字符 | ❌ 启动失败 |
| 两个密钥不同 | 强制 | ❌ 启动失败 |
| WMS API Key | 强制 | ❌ 启动失败 |
| 服务器模式 | 必须是 release | ❌ 启动失败 |

## 快速开始

### 方式 1: 自动化脚本 (推荐)

```bash
# 运行自动化设置脚本
cd /Users/vk/vlm-hmi/go-backend
./scripts/setup-dev-env.sh

# 脚本会自动:
# 1. 生成安全的 JWT 密钥 (48字符)
# 2. 创建 .env 文件
# 3. 添加 .env 到 .gitignore
# 4. 显示配置摘要
```

### 方式 2: 手动配置

```bash
# 1. 生成密钥
openssl rand -base64 32  # JWT secret
openssl rand -base64 32  # JWT refresh secret

# 2. 复制模板
cp .env.example .env

# 3. 编辑 .env 文件
# 替换以下行:
VLM_JWT_SECRET=<your-generated-secret-here>
VLM_JWT_REFRESH_SECRET=<your-generated-refresh-secret-here>
```

### 方式 3: 环境变量

```bash
# 设置环境变量
export VLM_JWT_SECRET="$(openssl rand -base64 32)"
export VLM_JWT_REFRESH_SECRET="$(openssl rand -base64 32)"

# 启动应用
make dev
```

## 环境变量配置

### 环境变量优先级

配置加载顺序 (后者覆盖前者):
1. 内置默认值 (非安全配置项)
2. config.yaml 配置文件
3. **环境变量 (带 VLM_ 前缀)** ← 最高优先级

### 环境变量命名规则

```bash
# 命名规则: VLM_<SECTION>_<KEY>
配置项: jwt.secret           → 环境变量: VLM_JWT_SECRET
配置项: jwt.refresh_secret   → 环境变量: VLM_JWT_REFRESH_SECRET
配置项: wms.api_key          → 环境变量: VLM_WMS_API_KEY
配置项: server.mode          → 环境变量: VLM_SERVER_MODE
```

### 必需的环境变量

**开发环境**:
```bash
VLM_JWT_SECRET=<minimum-32-characters>
VLM_JWT_REFRESH_SECRET=<minimum-32-characters>
```

**生产环境**:
```bash
VLM_JWT_SECRET=<minimum-32-characters>
VLM_JWT_REFRESH_SECRET=<minimum-32-characters>
VLM_WMS_API_KEY=<your-production-api-key>
VLM_SERVER_MODE=release
```

## 生产环境部署

### Docker 部署

```dockerfile
# Dockerfile
FROM golang:1.24-alpine AS builder
# ... 构建步骤 ...

FROM alpine:latest
# 不要在镜像中硬编码密钥!
CMD ["./vlm-hmi-server"]
```

```yaml
# docker-compose.yml
version: '3.8'
services:
  vlm-hmi:
    image: vlm-hmi:latest
    environment:
      - VLM_JWT_SECRET=${JWT_SECRET}
      - VLM_JWT_REFRESH_SECRET=${JWT_REFRESH_SECRET}
      - VLM_WMS_API_KEY=${WMS_API_KEY}
      - VLM_SERVER_MODE=release
    env_file:
      - .env.production  # ⚠️ 不要提交到 Git!
```

### Kubernetes 部署

```yaml
# secret.yaml
apiVersion: v1
kind: Secret
metadata:
  name: vlm-secrets
type: Opaque
data:
  jwt-secret: <base64-encoded-secret>
  jwt-refresh-secret: <base64-encoded-refresh-secret>
  wms-api-key: <base64-encoded-api-key>

---
# deployment.yaml
apiVersion: apps/v1
kind: Deployment
metadata:
  name: vlm-hmi
spec:
  template:
    spec:
      containers:
      - name: vlm-hmi
        image: vlm-hmi:latest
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
        - name: VLM_WMS_API_KEY
          valueFrom:
            secretKeyRef:
              name: vlm-secrets
              key: wms-api-key
        - name: VLM_SERVER_MODE
          value: "release"
```

### 密钥管理系统集成

#### AWS Secrets Manager

```bash
# 存储密钥
aws secretsmanager create-secret \
  --name vlm-hmi/jwt-secret \
  --secret-string "$(openssl rand -base64 48)"

# 在应用启动前获取
export VLM_JWT_SECRET=$(aws secretsmanager get-secret-value \
  --secret-id vlm-hmi/jwt-secret \
  --query SecretString \
  --output text)
```

#### HashiCorp Vault

```bash
# 存储密钥
vault kv put secret/vlm-hmi \
  jwt_secret="$(openssl rand -base64 48)" \
  jwt_refresh_secret="$(openssl rand -base64 48)"

# 在应用启动前获取
export VLM_JWT_SECRET=$(vault kv get -field=jwt_secret secret/vlm-hmi)
export VLM_JWT_REFRESH_SECRET=$(vault kv get -field=jwt_refresh_secret secret/vlm-hmi)
```

## 安全最佳实践

### ✅ 正确的做法

1. **使用强密钥**
   ```bash
   # 生成至少32字符的随机密钥
   openssl rand -base64 48
   ```

2. **使用环境变量**
   ```bash
   # 通过环境变量传递密钥
   export VLM_JWT_SECRET="$(openssl rand -base64 32)"
   ```

3. **使用密钥管理系统**
   ```bash
   # AWS Secrets Manager
   VLM_JWT_SECRET=$(aws secretsmanager get-secret-value ...)

   # HashiCorp Vault
   VLM_JWT_SECRET=$(vault kv get -field=jwt_secret ...)
   ```

4. **定期轮换密钥**
   ```bash
   # 每3-6个月轮换一次
   NEW_SECRET=$(openssl rand -base64 48)
   # 更新到密钥管理系统
   # 滚动更新应用
   ```

### ❌ 不要这样做

1. **硬编码在代码中**
   ```go
   // ❌ 危险!
   const JWTSecret = "hardcoded-secret"
   ```

2. **使用弱密钥**
   ```bash
   # ❌ 太短!
   export VLM_JWT_SECRET="12345"
   ```

3. **相同的密钥**
   ```bash
   # ❌ 必须不同!
   export VLM_JWT_SECRET="same-key"
   export VLM_JWT_REFRESH_SECRET="same-key"
   ```

4. **提交到 Git**
   ```bash
   # ❌ 绝对禁止!
   git add .env
   git commit -m "Add environment variables"
   ```

## 常见错误排查

### 错误 1: "JWT secret is required"

**原因**: 未设置环境变量

**解决**:
```bash
export VLM_JWT_SECRET="$(openssl rand -base64 32)"
export VLM_JWT_REFRESH_SECRET="$(openssl rand -base64 32)"
```

### 错误 2: "JWT secret cannot use default value"

**原因**: 使用了 .env.example 中的示例值

**解决**: 生成新密钥
```bash
openssl rand -base64 32
# 复制输出到 .env 文件
```

### 错误 3: "JWT secret must be at least 32 characters in production"

**原因**: 密钥太短

**解决**: 使用更长的密钥
```bash
# 生成48字符的密钥
openssl rand -base64 48
```

### 错误 4: "JWT secret and refresh secret must be different"

**原因**: 使用了相同的密钥

**解决**: 分别生成两个不同的密钥
```bash
export VLM_JWT_SECRET="$(openssl rand -base64 32)"
export VLM_JWT_REFRESH_SECRET="$(openssl rand -base64 32)"
```

### 错误 5: "WMS API key is required in production"

**原因**: 生产环境未配置 WMS API key

**解决**:
```bash
export VLM_WMS_API_KEY="your-production-wms-key"
```

## 测试验证

### 运行安全配置测试

```bash
# 运行所有安全配置测试
go test ./internal/infrastructure/config -v

# 运行特定测试
go test ./internal/infrastructure/config -run TestJWTSecretValidation -v
go test ./internal/infrastructure/config -run TestProductionModeValidation -v
go test ./internal/infrastructure/config -run TestNoDefaultSecrets -v
```

### 验证配置加载

```bash
# 设置测试环境变量
export VLM_JWT_SECRET="test-secret-key-minimum-32-chars"
export VLM_JWT_REFRESH_SECRET="test-refresh-key-minimum-32-chars"

# 启动应用 (开发模式)
make dev

# 检查日志,确保没有警告或错误
```

## 文件清单

### 修改的文件

| 文件 | 修改内容 |
|------|---------|
| `internal/infrastructure/config/config.go` | 移除JWT密钥默认值,增强验证逻辑 |
| `.env.example` | 添加详细的安全说明和密钥生成命令 |
| `config.yaml` | 移除硬编码的JWT密钥,添加安全注释 |
| `QUICK_START.md` | 添加安全配置章节和故障排查指南 |

### 新增的文件

| 文件 | 用途 |
|------|------|
| `scripts/setup-dev-env.sh` | 自动化开发环境设置脚本 |
| `internal/infrastructure/config/config_security_test.go` | 安全配置验证测试 |
| `docs/SECURITY_CONFIG.md` | 安全配置详细文档 (本文件) |

## 合规性和审计

### 安全合规检查清单

- [x] 移除所有硬编码的密钥
- [x] 强制使用环境变量配置密钥
- [x] 生产环境强制最小密钥长度 (32字符)
- [x] 确保 access token 和 refresh token 使用不同密钥
- [x] 生产环境强制配置 WMS API key
- [x] 生产环境强制使用 release 模式
- [x] 添加配置验证测试
- [x] 提供密钥生成工具和文档
- [x] 添加故障排查指南

### 审计日志

配置验证失败时,应用会输出详细的错误信息到日志:

```bash
# 示例错误日志
[ERROR] Failed to load configuration: JWT secret must be at least 32 characters in production (current: 16 chars)
[ERROR] Failed to load configuration: WMS API key is required in production environment (set VLM_WMS_API_KEY)
```

## 总结

### 安全改进亮点

1. **零默认密钥**: JWT 密钥无默认值,强制配置
2. **强度验证**: 生产环境强制32+字符密钥
3. **不同密钥**: 强制 access 和 refresh token 使用不同密钥
4. **环境分离**: 开发和生产环境不同的验证策略
5. **自动化工具**: 提供脚本自动生成安全配置
6. **完善文档**: 详细的配置指南和故障排查
7. **测试覆盖**: 全面的安全配置测试

### 下一步

- [ ] 定期轮换 JWT 密钥 (建议每3-6个月)
- [ ] 集成密钥管理系统 (AWS Secrets Manager / Vault)
- [ ] 启用密钥访问审计日志
- [ ] 添加密钥过期检测
- [ ] 实施密钥备份和恢复流程

---

**最后更新**: 2025-10-06
**负责人**: VLM-HMI 安全团队
**版本**: 1.0.0
