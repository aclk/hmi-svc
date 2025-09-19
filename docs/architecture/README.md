# 🏗️ VLM HMI 现代化架构设计

## 📋 架构概述

本项目采用 **领域驱动设计 (DDD)** 和 **清洁架构 (Clean Architecture)** 原则，实现高度模块化、可扩展、可测试的现代化 API 系统。

## 📁 目录结构

```
go-backend/v2/
├── cmd/                           # 应用程序入口
│   └── server/                    # 主服务器应用
│       ├── main.go               # 应用启动点
│       └── wire.go               # 依赖注入配置
│
├── internal/                      # 内部模块 (不对外暴露)
│   ├── domain/                   # 领域层 - 业务核心
│   │   ├── auth/                 # 认证领域
│   │   │   ├── entity/           # 领域实体
│   │   │   ├── repository/       # 仓储接口
│   │   │   ├── service/          # 领域服务
│   │   │   └── dto/              # 数据传输对象
│   │   ├── machine/              # 机器控制领域
│   │   ├── warehouse/            # 仓储管理领域
│   │   ├── integration/          # 第三方集成领域
│   │   └── system/               # 系统管理领域
│   │
│   ├── application/              # 应用层 - 业务编排
│   │   ├── commands/             # 命令处理器 (写操作)
│   │   ├── queries/              # 查询处理器 (读操作)
│   │   └── services/             # 应用服务
│   │
│   ├── infrastructure/           # 基础设施层 - 技术实现
│   │   ├── http/                 # HTTP 传输层
│   │   │   ├── handlers/         # HTTP 处理器
│   │   │   ├── middleware/       # 中间件
│   │   │   ├── router/           # 路由器
│   │   │   └── validator/        # 输入验证
│   │   ├── database/             # 数据库
│   │   │   ├── migrations/       # 数据迁移
│   │   │   └── repositories/     # 仓储实现
│   │   ├── external/             # 外部服务
│   │   │   ├── plc/              # PLC 通信
│   │   │   ├── wms/              # WMS 集成
│   │   │   └── websocket/        # WebSocket 服务
│   │   └── config/               # 配置管理
│   │
│   └── shared/                   # 共享组件
│       ├── constants/            # 常量定义
│       ├── utils/                # 工具函数
│       └── types/                # 通用类型
│
├── api/                          # API 规范
│   ├── openapi/                  # OpenAPI 规范文件
│   └── docs/                     # API 文档
│
├── pkg/                          # 公共库 (可对外暴露)
│   ├── logger/                   # 日志库
│   ├── errors/                   # 错误处理
│   └── response/                 # 响应格式
│
└── docs/                         # 项目文档
    └── architecture/             # 架构文档
```

## 🎯 设计原则

### 1. 领域驱动设计 (DDD)
- **领域分离**: 按业务领域划分模块 (auth, machine, warehouse, integration, system)
- **领域实体**: 封装业务规则和约束
- **领域服务**: 处理跨实体的业务逻辑
- **仓储模式**: 抽象数据访问层

### 2. 清洁架构 (Clean Architecture)
- **依赖倒置**: 内层不依赖外层，通过接口解耦
- **分层隔离**: 每层职责明确，边界清晰
- **测试友好**: 核心业务逻辑易于单元测试

### 3. SOLID 原则
- **单一职责**: 每个类/模块只有一个变化理由
- **开闭原则**: 对扩展开放，对修改关闭
- **接口隔离**: 接口精简，客户端不依赖不需要的方法
- **依赖倒置**: 依赖抽象而不是具体实现

## 🔄 数据流向

```mermaid
graph TD
    A[HTTP Request] --> B[Router]
    B --> C[Middleware Chain]
    C --> D[Handler]
    D --> E[Application Service]
    E --> F[Domain Service]
    F --> G[Repository Interface]
    G --> H[Database Implementation]

    I[External Service] --> J[Infrastructure Layer]
    J --> E

    K[WebSocket] --> L[Event Handler]
    L --> E
```

## 📦 领域模块详解

### 🔐 Auth 领域 (认证授权)
- **实体**: User, Role, Permission
- **服务**: AuthenticationService, AuthorizationService
- **仓储**: UserRepository, RoleRepository
- **用例**: 登录、注销、权限验证、用户管理

### 🏭 Machine 领域 (机器控制)
- **实体**: Machine, Tag, Position, Configuration
- **服务**: PLCService, MachineControlService
- **仓储**: MachineRepository, TagRepository
- **用例**: PLC通信、设备控制、状态监控、配置管理

### 📦 Warehouse 领域 (仓储管理)
- **实体**: Grid, Tray, Goods, Instruction
- **服务**: InventoryService, InstructionService
- **仓储**: GridRepository, TrayRepository
- **用例**: 库存管理、指令执行、货物追踪

### 🔗 Integration 领域 (第三方集成)
- **实体**: SyncTask, ExternalSystem
- **服务**: WMSIntegrationService, DataSyncService
- **仓储**: SyncTaskRepository
- **用例**: WMS同步、数据交换、外部系统集成

### ⚙️ System 领域 (系统管理)
- **实体**: Configuration, Dictionary, Menu
- **服务**: SystemConfigService, DictionaryService
- **仓储**: ConfigRepository, DictionaryRepository
- **用例**: 系统配置、数据字典、菜单管理

## 🌐 API 设计规范

### RESTful 端点设计
```
资源操作模式:
GET    /api/v1/machines           # 获取机器列表
GET    /api/v1/machines/{id}      # 获取特定机器
POST   /api/v1/machines           # 创建新机器
PUT    /api/v1/machines/{id}      # 更新机器
DELETE /api/v1/machines/{id}      # 删除机器

子资源操作:
GET    /api/v1/machines/{id}/tags # 获取机器标签
POST   /api/v1/machines/{id}/tags # 创建机器标签

批量操作:
POST   /api/v1/machines/batch     # 批量创建
PUT    /api/v1/machines/batch     # 批量更新
DELETE /api/v1/machines/batch     # 批量删除

动作操作:
POST   /api/v1/machines/{id}/start    # 启动机器
POST   /api/v1/machines/{id}/stop     # 停止机器
POST   /api/v1/machines/{id}/reset    # 重置机器
```

### 统一响应格式
```json
{
  "success": true,
  "data": { ... },
  "meta": {
    "timestamp": "2025-09-19T12:00:00Z",
    "request_id": "req_123456",
    "version": "v1",
    "pagination": {
      "page": 1,
      "size": 20,
      "total": 100,
      "pages": 5
    }
  },
  "errors": []
}
```

## 🔧 技术栈

### 核心框架
- **Web框架**: Gin (高性能HTTP路由)
- **依赖注入**: Google Wire (编译时依赖注入)
- **ORM**: GORM v2 (类型安全的ORM)
- **配置管理**: Viper (多格式配置支持)

### 中间件 & 工具
- **输入验证**: go-playground/validator v10
- **日志**: logrus + 结构化日志
- **API文档**: swaggo/swag (自动生成OpenAPI)
- **测试**: testify (断言库) + gomock (Mock生成)

### 外部集成
- **数据库**: SQLite (开发) / PostgreSQL (生产)
- **缓存**: Redis (会话存储 + 缓存)
- **监控**: Prometheus + Grafana
- **链路追踪**: Jaeger

## 🚀 开发指南

### 1. 添加新领域
```bash
# 创建新领域目录结构
mkdir -p internal/domain/newdomain/{entity,repository,service,dto}

# 定义领域实体
touch internal/domain/newdomain/entity/main_entity.go

# 定义仓储接口
touch internal/domain/newdomain/repository/interfaces.go

# 实现领域服务
touch internal/domain/newdomain/service/domain_service.go
```

### 2. 添加新API端点
```bash
# 创建HTTP处理器
touch internal/infrastructure/http/handlers/newdomain_handler.go

# 注册路由
# 在 internal/infrastructure/http/router/ 中添加路由定义

# 更新依赖注入配置
# 在 cmd/server/wire.go 中添加新服务的注入
```

### 3. 数据库迁移
```bash
# 创建新迁移文件
touch internal/infrastructure/database/migrations/YYYYMMDD_create_new_table.sql

# 运行迁移
go run cmd/migrate/main.go up
```

## 📊 架构优势

### 🎯 业务价值
- **快速迭代**: 模块化设计支持并行开发
- **易于测试**: 清晰的依赖关系，单元测试覆盖率高
- **性能优化**: 分层缓存，异步处理，批量操作
- **扩展性强**: 新功能只需新增模块，不影响现有代码

### 🔧 技术优势
- **类型安全**: 编译时依赖注入，运行时错误减少
- **API优先**: OpenAPI驱动的接口设计
- **可观测性**: 全链路日志、指标、追踪
- **云原生**: 支持容器化部署，微服务拆分

### 🛡️ 质量保证
- **代码复用**: 共享组件减少重复代码
- **一致性**: 统一的错误处理、响应格式、日志格式
- **安全性**: 多层次的认证授权机制
- **稳定性**: 熔断、限流、重试机制

---

**下一步**: 开始实现核心组件，从统一响应格式和错误处理框架开始。