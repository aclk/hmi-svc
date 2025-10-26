# VLM HMI Go Backend - 快速上手指南

## 🚀 快速开始

### 前置条件
- Go 1.24+
- SQLite（或MySQL/PostgreSQL）
- Make工具

### 1. 启动服务

```bash
cd /Users/vk/vlm-hmi/go-backend
make dev
```

服务将在 `http://localhost:8080` 启动

### 2. 访问API文档

浏览器打开：`http://localhost:8080/swagger/index.html`

---

## 📋 新增功能速览

### P0功能（已完成）✅

#### 1. 权限管理系统
提供完整的RBAC权限控制

**核心端点：**
```bash
# 创建权限
POST /api/v1/permissions

# 创建角色
POST /api/v1/permissions/roles

# 分配角色给用户 ⭐
POST /api/v1/permissions/users/{userId}/roles

# 获取用户权限树 ⭐
GET /api/v1/permissions/users/{userId}/tree

# 分配权限给角色 ⭐
POST /api/v1/permissions/roles/{roleId}/permissions

# 创建资源 ⭐
POST /api/v1/permissions/resources
```

#### 2. 队列管理系统
提供完整的队列指令管理

**核心端点：**
```bash
# 查询队列列表 ⭐
GET /api/v1/queues

# 队列详情 ⭐
GET /api/v1/queues/{id}

# 更新队列 ⭐
PUT /api/v1/queues/{id}

# 删除队列 ⭐
DELETE /api/v1/queues/{id}

# 重试队列 ⭐
POST /api/v1/queues/{id}/retry
```

#### 3. WMS签名认证
HMAC-SHA256签名验证机制

**核心端点：**
```bash
# 获取库位信息 ⭐
POST /api/third/getGridByHMI

# 同步物料
POST /api/third/syncAllItem
POST /api/third/syncItem

# 同步库存
POST /api/third/syncInventory
```

---

## 🧪 快速测试

### 测试权限系统

#### 1. 创建自定义角色
```bash
curl -X POST http://localhost:8080/api/v1/permissions/roles \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer YOUR_JWT_TOKEN" \
  -d '{
    "role_code": "warehouse_manager",
    "role_name": "仓库管理员",
    "description": "仓库管理员角色",
    "is_enabled": true,
    "sort_order": 5
  }'
```

#### 2. 为用户分配角色
```bash
curl -X POST http://localhost:8080/api/v1/permissions/users/1/roles \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer YOUR_JWT_TOKEN" \
  -d '{
    "role_ids": [1, 2]
  }'
```

#### 3. 查看用户权限树
```bash
curl http://localhost:8080/api/v1/permissions/users/1/tree \
  -H "Authorization: Bearer YOUR_JWT_TOKEN"
```

### 测试队列系统

#### 1. 查询所有待处理队列
```bash
curl "http://localhost:8080/api/v1/queues?status=pending&page=1&page_size=20" \
  -H "Authorization: Bearer YOUR_JWT_TOKEN"
```

#### 2. 更新队列优先级
```bash
curl -X PUT http://localhost:8080/api/v1/queues/INST001 \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer YOUR_JWT_TOKEN" \
  -d '{
    "priority": 10,
    "notes": "高优先级处理"
  }'
```

#### 3. 重试失败队列
```bash
curl -X POST http://localhost:8080/api/v1/queues/INST001/retry \
  -H "Authorization: Bearer YOUR_JWT_TOKEN"
```

### 测试WMS签名认证

#### Python签名生成示例
```python
import hmac
import hashlib
import time
import requests

def generate_wms_signature(secret_key, method, uri, query_string, timestamp, nonce, app_id):
    """生成WMS签名"""
    sign_string = f"{method}\n{uri}\n{query_string}\n{timestamp}\n{nonce}\n{app_id}"
    signature = hmac.new(
        secret_key.encode(),
        sign_string.encode(),
        hashlib.sha256
    ).hexdigest()
    return signature

# 配置
SECRET_KEY = "your-secret-key"
BASE_URL = "http://localhost:8080"

# 生成签名
timestamp = str(int(time.time()))
nonce = "random-nonce-12345"
app_id = "test-app"
method = "POST"
uri = "/api/third/getGridByHMI"
query_string = ""

signature = generate_wms_signature(
    SECRET_KEY, method, uri, query_string,
    timestamp, nonce, app_id
)

# 发送请求
headers = {
    "X-WMS-Timestamp": timestamp,
    "X-WMS-Nonce": nonce,
    "X-WMS-Signature": signature,
    "X-WMS-AppID": app_id,
    "Content-Type": "application/json"
}

data = {
    "tray_code": "TRAY001",
    "include_all": True
}

response = requests.post(
    f"{BASE_URL}{uri}",
    json=data,
    headers=headers
)

print(response.json())
```

---

## 📁 项目结构

```
go-backend/
├── cmd/server/                    # 应用入口
│   ├── main.go
│   ├── providers.go              # 依赖注入（已更新）✅
│   └── service_providers.go      # 服务提供者（已更新）✅
│
├── internal/
│   ├── domain/                   # 领域层
│   │   ├── auth/                 # 认证和权限（新增）✅
│   │   │   ├── entity/
│   │   │   │   └── permission.go # 权限实体
│   │   │   └── repository/
│   │   │       └── permission_repository.go # 仓储接口
│   │   └── wms/                  # WMS相关
│   │       └── entity/
│   │           └── host_instruction.go
│   │
│   ├── application/              # 应用层
│   │   └── services/
│   │       ├── permission_service.go  # 权限服务（新增）✅
│   │       └── instruction_processing_service.go
│   │
│   └── infrastructure/           # 基础设施层
│       ├── database/
│       │   ├── migrations/
│       │   │   └── 006_add_permission_system.go  # 迁移（新增）✅
│       │   └── repositories/
│       │       └── permission_repository.go  # 仓储实现（新增）✅
│       │
│       └── http/
│           ├── handlers/
│           │   ├── permission_handler.go      # 权限Handler（新增）✅
│           │   ├── queue_handler.go          # 队列Handler（新增）✅
│           │   └── wms_integration_handler.go # WMS Handler（新增）✅
│           └── middleware/
│               └── wms_signature.go          # 签名中间件（新增）✅
│
├── IMPLEMENTATION_SUMMARY.md     # 实现总结（新增）✅
└── QUICK_START_GUIDE.md          # 快速指南（本文件）✅
```

---

## 🔧 配置说明

### config.yaml
```yaml
server:
  port: 8080
  mode: debug

database:
  url: "wms.db"

jwt:
  secret: "your-jwt-secret"
  expiration: 1800

# WMS签名认证配置
wms:
  secret_key: "your-wms-secret-key"
  timestamp_tolerance: 300  # 5分钟
```

---

## 🔐 默认用户和角色

### 默认角色
系统预置4个角色：

| 角色代码 | 角色名称 | 权限级别 | 说明 |
|---------|---------|---------|------|
| admin | 系统管理员 | 最高 | 拥有所有权限 |
| supervisor | 主管 | 高 | 管理和审批权限 |
| operator | 操作员 | 中 | 基本操作权限 |
| viewer | 查看者 | 低 | 只读权限 |

### 默认用户
如果存在admin用户，会自动分配admin角色

---

## 📊 API响应格式

所有API统一使用以下响应格式：

### 成功响应
```json
{
  "code": 200,
  "message": "success",
  "data": {
    // 业务数据
  }
}
```

### 错误响应
```json
{
  "code": 400,
  "message": "Invalid parameters",
  "data": null
}
```

### 分页响应
```json
{
  "code": 200,
  "message": "success",
  "data": {
    "items": [...],
    "total": 100,
    "page": 1,
    "page_size": 20
  }
}
```

---

## 🐛 常见问题

### 1. 数据库迁移失败
```bash
# 删除旧数据库（开发环境）
rm wms.db

# 重新启动服务，自动执行迁移
make dev
```

### 2. 编译错误
```bash
# 清理缓存
make clean

# 重新安装依赖
make deps

# 重新编译
make build
```

### 3. Wire依赖注入错误
```bash
# 重新生成Wire代码
cd cmd/server
wire
```

### 4. WMS签名验证失败
检查：
- 时间戳是否在容忍范围内（默认5分钟）
- 签名算法是否正确
- Secret Key是否一致
- 请求头是否完整

---

## 📚 相关文档

- [完整实现总结](./IMPLEMENTATION_SUMMARY.md)
- [API文档](http://localhost:8080/swagger/index.html)
- [Java原系统参考](http://192.168.118.11:8081/)

---

## 🎯 下一步

### 推荐开发顺序

1. **熟悉API** - 通过Swagger文档测试所有端点
2. **理解权限系统** - 创建角色和权限，测试分配
3. **测试队列管理** - 创建、更新、重试队列指令
4. **集成WMS** - 实现签名认证，测试第三方集成
5. **开发前端** - 使用Vue3+Tauri开发UI界面
6. **性能测试** - 压测和优化
7. **生产部署** - 配置生产环境

### P1功能（待实现）

1. **WebSocket高级功能**
   - 手动定位任务
   - 运行状态轮询
   - 远程健康检查

2. **完善测试**
   - 单元测试 > 80%覆盖率
   - 集成测试
   - 性能测试

3. **监控和日志**
   - Prometheus metrics
   - 分布式追踪
   - 日志聚合

---

## 💡 提示

- 所有新增API都包含完整的Swagger注释
- 使用Postman Collection可以快速测试
- 查看测试用例了解更多用法示例
- 参考Java原系统验证业务逻辑

---

## 🆘 获取帮助

1. 查看 [IMPLEMENTATION_SUMMARY.md](./IMPLEMENTATION_SUMMARY.md) 了解详细实现
2. 查看 Swagger API文档
3. 查看代码注释和测试用例
4. 提交Issue或Pull Request

---

**最后更新**: 2025-10-07
**版本**: v1.0
