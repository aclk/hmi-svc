# VLM HMI Go Backend 测试架构设计

## 测试目录结构

```
tests/
├── unit/                          # 单元测试
│   ├── domain/                    # Domain层单元测试
│   │   ├── entity/               # 实体测试
│   │   ├── value_object/         # 值对象测试
│   │   ├── service/              # 领域服务测试
│   │   └── repository/           # 仓储接口测试
│   ├── application/              # Application层单元测试
│   │   ├── command/              # 命令处理器测试
│   │   ├── query/                # 查询处理器测试
│   │   ├── service/              # 应用服务测试
│   │   └── dto/                  # DTO测试
│   ├── infrastructure/           # Infrastructure层单元测试
│   │   ├── database/             # 数据库相关测试
│   │   ├── cache/                # 缓存测试
│   │   ├── http/                 # HTTP处理器测试
│   │   ├── websocket/            # WebSocket测试
│   │   ├── plc/                  # PLC通信测试
│   │   └── external/             # 外部API集成测试
│   └── shared/                   # 共享组件测试
│       ├── utils/                # 工具类测试
│       ├── types/                # 类型测试
│       └── errors/               # 错误处理测试
├── integration/                   # 集成测试
│   ├── api/                      # API集成测试
│   ├── database/                 # 数据库集成测试
│   ├── cache/                    # 缓存集成测试
│   ├── plc/                      # PLC集成测试
│   ├── websocket/                # WebSocket集成测试
│   └── workflow/                 # 业务流程集成测试
├── e2e/                          # 端到端测试
│   ├── scenarios/                # 业务场景测试
│   ├── performance/              # 性能测试
│   ├── load/                     # 负载测试
│   ├── stress/                   # 压力测试
│   └── chaos/                    # 混沌测试
├── contract/                     # 契约测试
│   ├── api/                      # API契约测试
│   └── plc/                      # PLC通信契约测试
├── security/                     # 安全测试
│   ├── auth/                     # 认证测试
│   ├── authorization/            # 授权测试
│   ├── input_validation/         # 输入验证测试
│   └── sql_injection/            # SQL注入测试
└── fixtures/                     # 测试夹具
    ├── data/                     # 测试数据
    ├── configs/                  # 测试配置
    ├── scripts/                  # 测试脚本
    └── mocks/                    # Mock数据
```

## 测试层次策略

### 1. 单元测试（Unit Tests）
- **目标覆盖率**：85%+
- **执行速度**：< 1秒每个测试文件
- **隔离性**：完全隔离，无外部依赖
- **测试范围**：业务逻辑、数据验证、算法

### 2. 集成测试（Integration Tests）
- **目标覆盖率**：主要业务流程100%
- **执行速度**：< 10秒每个测试套件
- **环境要求**：独立测试环境
- **测试范围**：组件间交互、数据库操作、外部API

### 3. 端到端测试（E2E Tests）
- **目标覆盖率**：关键用户路径100%
- **执行速度**：< 1分钟每个场景
- **环境要求**：生产相似环境
- **测试范围**：完整业务流程、用户体验

### 4. 契约测试（Contract Tests）
- **目标覆盖率**：所有API接口
- **执行速度**：< 5秒每个接口
- **环境要求**：Mock外部依赖
- **测试范围**：接口契约兼容性

### 5. 性能测试（Performance Tests）
- **目标覆盖率**：关键接口和操作
- **执行频率**：每日/发布前
- **环境要求**：生产相似环境
- **测试范围**：响应时间、吞吐量、资源使用

### 6. 安全测试（Security Tests）
- **目标覆盖率**：所有安全相关功能
- **执行频率**：每次提交
- **环境要求**：专用安全测试环境
- **测试范围**：认证、授权、输入验证、数据保护