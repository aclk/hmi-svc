# 快速开始指南 | Quick Start Guide

本指南帮助您在5分钟内快速部署和运行VLM HMI Go后端服务。

This guide helps you deploy and run the VLM HMI Go backend service in 5 minutes.

---

## ⚡ 快速启动 | Quick Launch

### 前置要求 | Prerequisites

- **Go 1.24+** - [安装Go](https://go.dev/dl/)
- **Git** - 代码版本控制
- **Make** (可选) - 使用Makefile简化命令

### 一键启动 | One-Command Start

```bash
# 进入go-backend目录
cd go-backend

# 复制配置文件
cp config.example.yaml config.yaml

# 生成JWT密钥(必须执行)
export VLM_JWT_SECRET="$(openssl rand -base64 32)"
export VLM_JWT_REFRESH_SECRET="$(openssl rand -base64 32)"

# 启动开发服务器
make dev
```

服务将在 `http://localhost:8080` 启动

Service will start at `http://localhost:8080`

---

## 🔧 详细步骤 | Detailed Steps

### 1. 安装依赖 | Install Dependencies

```bash
# 下载Go模块依赖
go mod download

# 或使用make命令
make deps
```

### 2. 配置服务 | Configure Service

编辑 `config.yaml` 文件:

```yaml
server:
  port: 8080              # 服务端口
  mode: debug             # 模式: debug/release

database:
  driver: sqlite          # 数据库驱动
  url: "wms.db"          # 数据库文件

jwt:
  secret: ""              # 通过环境变量VLM_JWT_SECRET配置
  expiration: 1800        # Token过期时间(秒)

plc:
  ip: "192.168.1.100"    # PLC IP地址
  port: 502               # Modbus TCP端口

wms:
  host: "192.168.118.16" # WMS主机
  port: 8089              # WMS端口

monitoring:
  enabled: true           # 启用监控
  metrics_path: "/metrics"
```

**重要**: JWT密钥必须通过环境变量配置,不要hardcode在配置文件中!

### 3. 安全配置 | Security Configuration

```bash
# 生成安全的JWT密钥(至少32字符)
openssl rand -base64 32

# 设置环境变量
export VLM_JWT_SECRET="your-generated-secret-here"
export VLM_JWT_REFRESH_SECRET="your-another-secret-here"

# 或创建 .env 文件
cat > .env << 'ENVEOF'
VLM_JWT_SECRET=your-generated-secret-here
VLM_JWT_REFRESH_SECRET=your-another-secret-here
ENVEOF
```

### 4. 启动服务 | Start Service

```bash
# 开发模式 (自动重载)
make dev

# 或直接运行
go run cmd/server/main.go

# 生产模式
make build
./build/vlm-hmi-backend
```

### 5. 验证服务 | Verify Service

```bash
# 检查健康状态
curl http://localhost:8080/health

# 查看Prometheus指标
curl http://localhost:8080/metrics

# 访问Swagger文档 (浏览器)
open http://localhost:8080/swagger/index.html

# 测试登录API
curl -X POST http://localhost:8080/gw/screenDev/v1/sys/tologining \
  -H "Content-Type: application/json" \
  -d '{"username":"admin","password":"admin123"}'
```

**默认账户 | Default Credentials:**
- Username: `admin`
- Password: `admin123`

---

## 📊 启用监控 | Enable Monitoring

### 启动Prometheus和Grafana

```bash
# 使用Docker Compose启动监控栈
docker-compose -f docker-compose.monitoring.yml up -d

# 访问监控界面:
# Prometheus: http://localhost:9090
# Grafana: http://localhost:3000 (admin/admin)
# Metrics端点: http://localhost:8080/metrics
```

详细监控配置见: [监控快速启动](monitoring-quickstart.md)

---

## 🐳 Docker快速部署 | Docker Quick Deploy

### 使用Docker运行

```bash
# 构建镜像
docker build -t vlm-hmi-backend:latest .

# 运行容器
docker run -d \
  -p 8080:8080 \
  -e VLM_JWT_SECRET="$(openssl rand -base64 32)" \
  -e VLM_JWT_REFRESH_SECRET="$(openssl rand -base64 32)" \
  -v $(pwd)/config.yaml:/app/config.yaml \
  -v $(pwd)/wms.db:/app/wms.db \
  --name vlm-backend \
  vlm-hmi-backend:latest

# 查看日志
docker logs -f vlm-backend
```

### 使用Docker Compose

```bash
# 启动完整服务栈
docker-compose up -d

# 包含: Go后端 + Prometheus + Grafana
```

---

## 🧪 快速测试 | Quick Testing

### 运行测试套件

```bash
# 运行所有测试
make test

# 测试覆盖率
make test-coverage

# 测试特定模块
go test ./internal/domain/auth/... -v
```

### API兼容性测试

```bash
# 运行完整API测试 (需要服务运行中)
./scripts/test_api_compatibility.sh

# 测试120+个API端点
```

---

## 🔍 常见问题 | Common Issues

### 1. JWT密钥配置错误

```bash
# 错误: JWT secret is required
# 解决: 确保设置环境变量
export VLM_JWT_SECRET="$(openssl rand -base64 32)"
export VLM_JWT_REFRESH_SECRET="$(openssl rand -base64 32)"
```

### 2. 端口占用

```bash
# 错误: address already in use
# 解决: 修改config.yaml中的端口
server:
  port: 8081
```

### 3. 数据库权限错误

```bash
# 错误: unable to open database file
# 解决: 确保当前用户有写权限
chmod 666 wms.db
```

### 4. PLC连接失败

```bash
# 错误: dial tcp: connect: connection refused
# 解决: 检查PLC配置和网络连接
# 1. 验证PLC IP和端口
# 2. 检查防火墙设置
# 3. 使用telnet测试:
telnet 192.168.1.100 502
```

---

## 📚 下一步 | Next Steps

### 深入学习

1. **架构设计**: [Architecture Overview](../architecture/README.md)
   - 了解DDD设计模式
   - 理解分层架构

2. **开发指南**: [Development Guide](../development/common-tasks.md)
   - 添加新API端点
   - 扩展业务领域
   - 编写单元测试

3. **API文档**: [REST API Reference](../api/rest-api.md)
   - 完整API列表
   - 请求/响应示例
   - 错误码说明

4. **部署运维**: [Deployment Guide](../deployment/docker.md)
   - 生产环境部署
   - 性能优化
   - 监控告警

### 二次开发资源

- [扩展点文档](../development/extension-points.md) - 系统可扩展的关键点
- [常见任务](../development/common-tasks.md) - 常见开发场景示例
- [测试指南](../development/testing.md) - 单元测试和集成测试
- [编码规范](../development/coding-standards.md) - Go代码风格指南

---

## ⚡ Make命令参考 | Make Commands

```bash
# 开发相关
make dev                # 启动开发服务器
make build              # 构建生产版本
make clean              # 清理构建文件

# 测试相关
make test               # 运行所有测试
make test-coverage      # 生成覆盖率报告

# 代码质量
make fmt                # 格式化代码
make lint               # 代码检查
make vet                # 代码审查

# 工具相关
make swagger            # 生成Swagger文档
make wire               # 生成依赖注入代码
make deps               # 下载依赖
```

完整命令列表见: [CLI Commands Reference](../reference/cli-commands.md)

---

**快速开始完成!** 🎉

现在您已经成功运行了VLM HMI Go后端。建议接下来阅读[架构概览](../architecture/README.md)深入了解系统设计。
